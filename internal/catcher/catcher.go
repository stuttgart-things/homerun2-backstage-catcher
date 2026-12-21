package catcher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
	homerun "github.com/stuttgart-things/homerun-library/v4"
	"github.com/stuttgart-things/homerun2-backstage-catcher/internal/models"
	"github.com/stuttgart-things/redisqueue"
)

// MessageHandler processes a caught message. An error leaves the message
// pending in the consumer group: it is delivered again once it has been
// idle for the visibility timeout. Return one only for a failure that a
// later attempt may fix.
type MessageHandler func(ctx context.Context, msg models.CaughtMessage) error

// Options tune the consumer.
type Options struct {
	// VisibilityTimeout is how long a message that failed (or whose
	// consumer died) stays pending before it is delivered again; 0 means
	// DefaultVisibilityTimeout.
	VisibilityTimeout time.Duration
	// StartID is where a new consumer group starts: "$" (only new
	// messages, the default) or "0" (the whole stream). An existing group
	// goes on where it stopped.
	StartID string
}

// DefaultVisibilityTimeout is the default of Options.VisibilityTimeout.
const DefaultVisibilityTimeout = time.Minute

// Catcher defines the interface for message consumption backends.
type Catcher interface {
	Run()
	Shutdown()
	Errors() <-chan error
}

// RedisCatcher consumes messages from Redis Streams and resolves full payloads from Redis JSON.
type RedisCatcher struct {
	consumer    *redisqueue.Consumer
	redisClient *redis.Client
	stream      string
	handlers    []MessageHandler
}

// NewRedisCatcher creates a consumer connected to the given Redis stream.
func NewRedisCatcher(
	rc homerun.RedisConfig, groupName, consumerName string, opts Options, handlers ...MessageHandler,
) (*RedisCatcher, error) {
	if consumerName == "" {
		hostname, _ := os.Hostname()
		consumerName = hostname
	}

	addr := fmt.Sprintf("%s:%s", rc.Addr, rc.Port)

	visibility := opts.VisibilityTimeout
	if visibility <= 0 {
		visibility = DefaultVisibilityTimeout
	}
	startID := opts.StartID
	if startID == "" {
		startID = "$"
	}

	consumer, err := redisqueue.NewConsumerWithOptions(&redisqueue.ConsumerOptions{
		Name:        consumerName,
		GroupName:   groupName,
		BufferSize:  100,
		Concurrency: 10,
		// Without it a message whose handler failed is never delivered
		// again (redisqueue reclaims nothing at 0).
		VisibilityTimeout: visibility,
		RedisOptions: &redisqueue.RedisOptions{
			Addr:     addr,
			Password: rc.Password,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create redis consumer: %w", err)
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: rc.Password,
	})

	c := &RedisCatcher{
		consumer:    consumer,
		redisClient: redisClient,
		stream:      rc.Stream,
		handlers:    handlers,
	}

	// redisqueue's Register starts a new group at "0": a first start
	// would notify everything the stream still holds.
	consumer.RegisterWithLastID(rc.Stream, startID, c.handleMessage)

	return c, nil
}

// Run starts the consumer. Blocks until Shutdown is called.
func (c *RedisCatcher) Run() {
	c.consumer.Run()
}

// Shutdown gracefully stops the consumer and closes the Redis client.
func (c *RedisCatcher) Shutdown() {
	c.consumer.Shutdown()
	if c.redisClient != nil {
		c.redisClient.Close()
	}
}

// Errors returns the consumer's error channel.
func (c *RedisCatcher) Errors() <-chan error {
	return c.consumer.Errors
}

// handleMessage is called for each message received from the stream.
func (c *RedisCatcher) handleMessage(msg *redisqueue.Message) error {
	messageID, ok := msg.Values["messageID"]
	if !ok {
		slog.Warn("stream entry missing messageID field", "id", msg.ID)
		return nil
	}

	messageIDStr, ok := messageID.(string)
	if !ok {
		slog.Warn("messageID is not a string", "id", msg.ID, "messageID", messageID)
		return nil
	}

	payload, err := c.resolveMessage(messageIDStr)
	if err != nil {
		slog.Warn("failed to resolve message from Redis JSON",
			"messageID", messageIDStr,
			"error", err,
		)
		return nil
	}

	caught := models.CaughtMessage{
		Message:  *payload,
		ObjectID: messageIDStr,
		StreamID: msg.ID,
		CaughtAt: time.Now(),
	}

	var errs []error
	for _, h := range c.handlers {
		if err := h(context.Background(), caught); err != nil {
			errs = append(errs, err)
		}
	}

	// not acknowledged: the message stays pending and comes back after
	// the visibility timeout
	return errors.Join(errs...)
}

// resolveMessage fetches the full message payload from Redis JSON using JSON.GET.
func (c *RedisCatcher) resolveMessage(messageID string) (*homerun.Message, error) {
	ctx := context.Background()

	result, err := c.redisClient.Do(ctx, "JSON.GET", messageID, ".").Text()
	if err != nil {
		return nil, fmt.Errorf("JSON.GET %s: %w", messageID, err)
	}

	var msg homerun.Message
	if err := json.Unmarshal([]byte(result), &msg); err != nil {
		return nil, fmt.Errorf("unmarshal message: %w", err)
	}

	return &msg, nil
}
