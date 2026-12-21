package rules

import (
	"testing"

	homerun "github.com/stuttgart-things/homerun-library/v4"
)

// mos is a message as machinery-order-service pitches it (internal/notify).
func mos(title, severity, tags, url string) homerun.Message {
	return homerun.Message{
		Title:        title,
		Message:      title + ".",
		Severity:     severity,
		System:       "machinery-order-service",
		Author:       "machinery-order-service",
		AssigneeName: "user:default/alice",
		Tags:         tags,
		URL:          url,
	}
}

// The default rules the KCL module ships (kcl/files/rules.yaml).
func TestDefaultRules(t *testing.T) {
	cfg, err := Load("../../kcl/files/rules.yaml")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name       string
		msg        homerun.Message
		rule       string
		recipients []string
		link       string
		severity   string
	}{
		{
			name:       "order awaits approval",
			msg:        mos("Order ord-1 waits for approval", "warning", "order,propen,machinery-labul,VirtualMachine,order=ord-1,approval,awaitingapproval", "https://pr/1"),
			rule:       "order-awaiting-approval",
			recipients: []string{"group:default/backstage-platform"},
			link:       "/approvals",
			severity:   "high",
		},
		{
			name:       "teardown awaits approval",
			msg:        mos("Teardown of order ord-1 waits for approval", "warning", "order,teardownpropen,order=ord-1,approval,teardownawaitingapproval", ""),
			rule:       "order-awaiting-approval",
			recipients: []string{"group:default/backstage-platform"},
			link:       "/approvals",
			severity:   "high",
		},
		{
			name:       "change awaits approval",
			msg:        mos("Change of order ord-1 waits for approval", "warning", "order,changepropen,order=ord-1,change,approval,changeawaitingapproval", ""),
			rule:       "order-awaiting-approval",
			recipients: []string{"group:default/backstage-platform"},
			link:       "/approvals",
			severity:   "high",
		},
		{
			name:       "rejected goes to the orderer",
			msg:        mos("Order ord-1 rejected", "error", "order,cancelled,order=ord-1,approval,rejected", "https://pr/1"),
			rule:       "order-events",
			recipients: []string{"user:default/alice"},
			link:       "/orders/ord-1",
			severity:   "high",
		},
		{
			name:       "ready goes to the orderer",
			msg:        mos("Order ord-1 is Ready", "success", "order,ready,machinery-labul,order=ord-1", "https://mos/ui/orders/ord-1"),
			rule:       "order-events",
			recipients: []string{"user:default/alice"},
			link:       "/orders/ord-1",
			severity:   "normal",
		},
		{
			name:       "without the order tag the message url",
			msg:        mos("Order ord-1 failed", "error", "order,failed", "https://mos/ui/orders/ord-1"),
			rule:       "order-events",
			recipients: []string{"user:default/alice"},
			link:       "https://mos/ui/orders/ord-1",
			severity:   "high",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n, ok := cfg.Decide(c.msg)
			if !ok {
				t.Fatalf("no notification: %+v", n)
			}
			if n.Rule != c.rule || n.Link != c.link || n.Severity != c.severity || n.Topic != "orders" {
				t.Errorf("got rule %q link %q severity %q topic %q", n.Rule, n.Link, n.Severity, n.Topic)
			}
			if len(n.Recipients) != len(c.recipients) || n.Recipients[0] != c.recipients[0] {
				t.Errorf("recipients %v, want %v", n.Recipients, c.recipients)
			}
			if n.Title != c.msg.Title || n.Description != c.msg.Message {
				t.Errorf("title %q description %q", n.Title, n.Description)
			}
		})
	}

	t.Run("other systems are not notified", func(t *testing.T) {
		m := mos("Flux failed", "error", "flux", "")
		m.System = "homerun2-k8s-pitcher"
		if n, ok := cfg.Decide(m); ok {
			t.Errorf("notified: %+v", n)
		}
	})
	t.Run("no recipient, no notification", func(t *testing.T) {
		m := mos("Order ord-1 is Ready", "success", "order,ready", "")
		m.AssigneeName = ""
		if n, ok := cfg.Decide(m); ok {
			t.Errorf("notified: %+v", n)
		}
	})
}

func TestRulesFilter(t *testing.T) {
	cfg, err := Parse([]byte(`
rules:
  - name: drop-debug
    severity_min: debug
    tags_contain: [noise]
    drop: true
  - name: errors
    severity_min: error
    tags_exclude: [test]
    recipients: ["group:default/ops", "group:default/ops", "{field:assigneename}"]
    title: ["{tag:kind} failed", "{field:title}"]
    description: "{field:message} ({field:system})"
    severity: critical
`))
	if err != nil {
		t.Fatal(err)
	}
	m := homerun.Message{Title: "x", Message: "boom", Severity: "error", System: "s", Tags: "kind=VM"}
	n, ok := cfg.Decide(m)
	if !ok {
		t.Fatal("no notification")
	}
	if len(n.Recipients) != 1 || n.Recipients[0] != "group:default/ops" {
		t.Errorf("recipients %v", n.Recipients)
	}
	if n.Title != "VM failed" || n.Description != "boom (s)" || n.Severity != "critical" || n.Link != "" {
		t.Errorf("%+v", n)
	}
	m.Tags = "noise"
	if _, ok := cfg.Decide(m); ok {
		t.Error("dropped message notified")
	}
	m.Tags, m.Severity = "", "warning"
	if _, ok := cfg.Decide(m); ok {
		t.Error("below severity_min notified")
	}
	m.Severity, m.Tags = "error", "test"
	if _, ok := cfg.Decide(m); ok {
		t.Error("tags_exclude ignored")
	}
}

func TestParseRefuses(t *testing.T) {
	for name, y := range map[string]string{
		"empty":            "rules: []",
		"unknown key":      "rules:\n  - name: a\n    recipient: [x]\n",
		"no recipients":    "rules:\n  - name: a\n",
		"bad severity":     "rules:\n  - name: a\n    recipients: [x]\n    severity: error\n",
		"bad severity_min": "rules:\n  - name: a\n    recipients: [x]\n    severity_min: loud\n",
		"unknown field":    "rules:\n  - name: a\n    recipients: [x]\n    match: {colour: red}\n",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(y)); err == nil {
				t.Error("accepted")
			}
		})
	}
}

func TestSeverity(t *testing.T) {
	for in, want := range map[string]string{"critical": "critical", "error": "high", "WARNING": "high", "success": "normal", "info": "normal", "": "normal", "debug": "low"} {
		if got := Severity(in); got != want {
			t.Errorf("Severity(%q) = %q, want %q", in, got, want)
		}
	}
}
