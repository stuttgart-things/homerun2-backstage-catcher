package catcher

import (
	"context"
	"log/slog"

	"github.com/stuttgart-things/homerun2-backstage-catcher/internal/backstage"
	"github.com/stuttgart-things/homerun2-backstage-catcher/internal/models"
	"github.com/stuttgart-things/homerun2-backstage-catcher/internal/rules"
)

// Sender sends a notification request to Backstage.
type Sender interface {
	Send(ctx context.Context, r backstage.Request) error
}

// BackstageHandler turns a message into a Backstage notification by the
// first matching rule. A failure that sending again may fix (Backstage
// unreachable, 5xx, 429) is returned, so the message stays pending; any
// other failure is logged and the message is done.
//
// The notification's scope is the message's ID: a message delivered again
// (after a failure or a restart) replaces its notification instead of
// adding a second one.
func BackstageHandler(cfg *rules.Config, s Sender) MessageHandler {
	return func(ctx context.Context, msg models.CaughtMessage) error {
		n, ok := cfg.Decide(msg.Message)
		if !ok {
			slog.Debug("no notification for message",
				"objectId", msg.ObjectID, "rule", n.Rule, "system", msg.System, "title", msg.Title)
			return nil
		}
		req := backstage.Request{
			Recipients: backstage.Recipients{Type: "entity", EntityRef: n.Recipients},
			Payload: backstage.Payload{
				Title:       n.Title,
				Description: n.Description,
				Link:        n.Link,
				Severity:    n.Severity,
				Topic:       n.Topic,
				Scope:       msg.ObjectID,
			},
		}
		if err := s.Send(ctx, req); err != nil {
			if backstage.Retryable(err) {
				slog.Warn("backstage notification failed, message stays pending",
					"objectId", msg.ObjectID, "rule", n.Rule, "error", err)
				return err
			}
			slog.Error("backstage refused notification, message dropped",
				"objectId", msg.ObjectID, "rule", n.Rule, "recipients", n.Recipients, "error", err)
			return nil
		}
		slog.Info("backstage notification sent",
			"objectId", msg.ObjectID, "rule", n.Rule, "recipients", n.Recipients, "title", n.Title)
		return nil
	}
}
