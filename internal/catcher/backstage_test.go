package catcher

import (
	"context"
	"errors"
	"testing"

	homerun "github.com/stuttgart-things/homerun-library/v4"
	"github.com/stuttgart-things/homerun2-backstage-catcher/internal/backstage"
	"github.com/stuttgart-things/homerun2-backstage-catcher/internal/models"
	"github.com/stuttgart-things/homerun2-backstage-catcher/internal/rules"
)

type fakeSender struct {
	err  error
	sent []backstage.Request
}

func (f *fakeSender) Send(_ context.Context, r backstage.Request) error {
	f.sent = append(f.sent, r)
	return f.err
}

func testRules(t *testing.T) *rules.Config {
	t.Helper()
	cfg, err := rules.Parse([]byte(`
rules:
  - name: orders
    match: {system: machinery-order-service}
    recipients: ["{field:assigneename}"]
    link: ["/orders/{tag:order}"]
    topic: orders
`))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func caught(system string) models.CaughtMessage {
	return models.CaughtMessage{
		ObjectID: "messages:abc",
		Message: homerun.Message{
			Title: "Order ord-1 is Ready", Message: "Ready.", Severity: "success",
			System: system, AssigneeName: "user:default/alice", Tags: "order,ready,order=ord-1",
		},
	}
}

func TestBackstageHandler(t *testing.T) {
	ctx := context.Background()

	t.Run("sends with the message id as scope", func(t *testing.T) {
		s := &fakeSender{}
		if err := BackstageHandler(testRules(t), s)(ctx, caught("machinery-order-service")); err != nil {
			t.Fatal(err)
		}
		if len(s.sent) != 1 {
			t.Fatalf("sent %d", len(s.sent))
		}
		r := s.sent[0]
		if r.Recipients.Type != "entity" || r.Recipients.EntityRef[0] != "user:default/alice" ||
			r.Payload.Scope != "messages:abc" || r.Payload.Link != "/orders/ord-1" || r.Payload.Severity != "normal" {
			t.Errorf("%+v", r)
		}
	})
	t.Run("no rule, nothing sent", func(t *testing.T) {
		s := &fakeSender{}
		if err := BackstageHandler(testRules(t), s)(ctx, caught("other")); err != nil || len(s.sent) != 0 {
			t.Errorf("err %v, sent %d", err, len(s.sent))
		}
	})
	t.Run("unreachable keeps the message pending", func(t *testing.T) {
		s := &fakeSender{err: &backstage.StatusError{StatusCode: 503}}
		if err := BackstageHandler(testRules(t), s)(ctx, caught("machinery-order-service")); err == nil {
			t.Error("no error: the message would be acknowledged")
		}
		s.err = errors.New("connection refused")
		if err := BackstageHandler(testRules(t), s)(ctx, caught("machinery-order-service")); err == nil {
			t.Error("no error for a connection error")
		}
	})
	t.Run("refused is dropped", func(t *testing.T) {
		s := &fakeSender{err: &backstage.StatusError{StatusCode: 400}}
		if err := BackstageHandler(testRules(t), s)(ctx, caught("machinery-order-service")); err != nil {
			t.Errorf("err %v: a 400 would be retried forever", err)
		}
	})
}
