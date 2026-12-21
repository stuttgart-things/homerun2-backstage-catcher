// Package backstage sends notifications through Backstage's notifications
// REST API (POST /api/notifications/notifications). The token is a static
// token of backend.auth.externalAccess; the backend accepts only service
// principals there, and its subject becomes the notification's origin.
package backstage

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Recipients selects who gets a notification: Backstage resolves the
// entity refs (a group to its members, an entity to its owner) to users.
type Recipients struct {
	Type      string   `json:"type"`
	EntityRef []string `json:"entityRef,omitempty"`
}

// Payload is the notification itself.
type Payload struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Link        string `json:"link,omitempty"`
	Severity    string `json:"severity,omitempty"`
	Topic       string `json:"topic,omitempty"`
	// Scope: a second notification with the same scope and origin replaces
	// the first for that user instead of adding another one.
	Scope string `json:"scope,omitempty"`
}

// Request is the body of POST /api/notifications/notifications.
type Request struct {
	Recipients Recipients `json:"recipients"`
	Payload    Payload    `json:"payload"`
}

// Client talks to one Backstage backend.
type Client struct {
	// BaseURL is the backend's base URL, e.g.
	// http://backstage.backstage.svc.cluster.local:7007.
	BaseURL string
	Token   string
	// HTTP defaults to a client with a 10s timeout.
	HTTP *http.Client
}

// maxErrorBody is how much of an error answer goes into a StatusError.
const maxErrorBody = 512

// StatusError is a non-2xx answer.
type StatusError struct {
	StatusCode int
	Body       string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("backstage answered %d: %s", e.StatusCode, e.Body)
}

// Retryable reports whether sending again may succeed: connection errors
// and timeouts, 408, 425, 429 and 5xx. Any other answer (a bad token, a
// rejected payload) is final.
func Retryable(err error) bool {
	if err == nil || errors.Is(err, context.Canceled) {
		return false
	}
	var se *StatusError
	if errors.As(err, &se) {
		c := se.StatusCode
		return c == http.StatusRequestTimeout || c == http.StatusTooEarly ||
			c == http.StatusTooManyRequests || c >= 500
	}
	return true
}

// Send posts r.
func (c *Client) Send(ctx context.Context, r Request) error {
	body, err := json.Marshal(r)
	if err != nil {
		return err
	}
	url := strings.TrimRight(c.BaseURL, "/") + "/api/notifications/notifications"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		return &StatusError{StatusCode: resp.StatusCode, Body: strings.TrimSpace(string(b))}
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}
