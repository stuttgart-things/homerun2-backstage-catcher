// Package rules decides who gets a Backstage notification for a homerun2
// message: a list of rules from a YAML file (RULES_FILE), the first rule
// whose filter matches wins. The filter semantics and the {field:…} /
// {tag:…} placeholders are those of homerun2-notification-catcher, so a
// rule reads the same in both catchers.
package rules

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	homerun "github.com/stuttgart-things/homerun-library/v4"
	"gopkg.in/yaml.v3"
)

const (
	sevCritical = "critical"
	sevHigh     = "high"
	sevNormal   = "normal"
	sevLow      = "low"
)

// Backstage notification severities.
var backstageSeverities = []string{sevCritical, sevHigh, sevNormal, sevLow}

// homerun2 severities by rank, as in homerun2-notification-catcher.
var severityRanks = map[string]int{
	"debug":     0,
	"info":      1,
	"success":   1,
	"warning":   2,
	"error":     3,
	sevCritical: 4,
}

// Config is the rules file.
type Config struct {
	Rules []Rule `yaml:"rules"`
}

// Rule maps the messages its filter matches to a Backstage notification.
type Rule struct {
	Name string `yaml:"name"`

	// Filter; all parts AND together, an empty filter matches everything.
	Match       map[string]string `yaml:"match"`        // field -> value, case-insensitive
	TagsContain []string          `yaml:"tags_contain"` // at least one substring in tags
	TagsExclude []string          `yaml:"tags_exclude"` // none of these substrings in tags
	SeverityMin string            `yaml:"severity_min"` // homerun2 severity floor

	// Drop matches the messages no notification is sent for (and stops
	// there, like any matching rule).
	Drop bool `yaml:"drop"`

	// Recipients are entity refs (user:…, group:…; Backstage expands a
	// group to its members). A template whose placeholders do not all
	// resolve, or that renders empty, is left out.
	Recipients []string `yaml:"recipients"`
	// Link candidates: the first whose placeholders all resolve. Relative
	// links are relative to Backstage's frontend.
	Link Templates `yaml:"link"`
	// Severity of the notification: a Backstage severity (critical, high,
	// normal, low); empty maps the message's severity (see Severity).
	Severity string `yaml:"severity"`
	// Topic lets users mute the notifications in Backstage's settings.
	Topic string `yaml:"topic"`
	// Title and Description candidates; default the message's title and
	// message.
	Title       Templates `yaml:"title"`
	Description Templates `yaml:"description"`
}

// Templates is one template or a list of candidates.
type Templates []string

// UnmarshalYAML takes a scalar or a sequence.
func (t *Templates) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		*t = Templates{n.Value}
		return nil
	}
	var l []string
	if err := n.Decode(&l); err != nil {
		return err
	}
	*t = l
	return nil
}

// Load reads and validates a rules file.
func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

// Parse parses and validates rules YAML.
func Parse(b []byte) (*Config, error) {
	var c Config
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("rules: %w", err)
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

// Validate checks every rule.
func (c *Config) Validate() error {
	if len(c.Rules) == 0 {
		return fmt.Errorf("rules: no rules")
	}
	for i, r := range c.Rules {
		name := r.Name
		if name == "" {
			name = fmt.Sprintf("#%d", i+1)
		}
		if r.SeverityMin != "" {
			if _, ok := severityRanks[strings.ToLower(r.SeverityMin)]; !ok {
				return fmt.Errorf("rules: rule %s: unknown severity_min %q", name, r.SeverityMin)
			}
		}
		if r.Drop {
			continue
		}
		if len(r.Recipients) == 0 {
			return fmt.Errorf("rules: rule %s: no recipients", name)
		}
		if r.Severity != "" && !isBackstageSeverity(r.Severity) {
			return fmt.Errorf("rules: rule %s: severity %q is not one of %s", name, r.Severity, strings.Join(backstageSeverities, ", "))
		}
		for _, k := range keys(r.Match) {
			if !knownField(k) {
				return fmt.Errorf("rules: rule %s: unknown field %q in match", name, k)
			}
		}
	}
	return nil
}

// Notification is what a rule makes of a message.
type Notification struct {
	Rule        string
	Recipients  []string
	Title       string
	Description string
	Link        string
	Severity    string
	Topic       string
}

// Decide returns the notification for msg from the first matching rule;
// ok is false when no rule matches, the rule drops the message, or no
// recipient resolves.
func (c *Config) Decide(msg homerun.Message) (n Notification, ok bool) {
	for _, r := range c.Rules {
		if !r.Matches(msg) {
			continue
		}
		if r.Drop {
			return Notification{Rule: r.Name}, false
		}
		lookup := Lookup(msg)
		n = Notification{Rule: r.Name, Topic: r.Topic}
		seen := map[string]bool{}
		for _, t := range r.Recipients {
			out, ok := Render(t, lookup)
			out = strings.TrimSpace(out)
			if ok && out != "" && !seen[out] {
				seen[out] = true
				n.Recipients = append(n.Recipients, out)
			}
		}
		n.Title = first(r.Title, lookup, msg.Title)
		if n.Title == "" {
			n.Title = msg.Message
		}
		n.Description = first(r.Description, lookup, msg.Message)
		n.Link = first(r.Link, lookup, "")
		n.Severity = r.Severity
		if n.Severity == "" {
			n.Severity = Severity(msg.Severity)
		}
		return n, len(n.Recipients) > 0 && n.Title != ""
	}
	return Notification{}, false
}

// Matches reports whether msg passes r's filter.
func (r Rule) Matches(msg homerun.Message) bool {
	if r.SeverityMin != "" {
		minRank := severityRanks[strings.ToLower(r.SeverityMin)]
		rank, ok := severityRanks[strings.ToLower(strings.TrimSpace(msg.Severity))]
		if !ok {
			rank = severityRanks["info"]
		}
		if rank < minRank {
			return false
		}
	}
	for k, want := range r.Match {
		if !strings.EqualFold(strings.TrimSpace(Field(msg, k)), strings.TrimSpace(want)) {
			return false
		}
	}
	if len(r.TagsContain) > 0 && !anySubstring(msg.Tags, r.TagsContain) {
		return false
	}
	if len(r.TagsExclude) > 0 && anySubstring(msg.Tags, r.TagsExclude) {
		return false
	}
	return true
}

// Severity maps a homerun2 severity to a Backstage one: critical stays
// critical, error and warning are high, debug is low, the rest normal.
func Severity(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case sevCritical:
		return sevCritical
	case "error", "warning":
		return sevHigh
	case "debug":
		return sevLow
	default:
		return sevNormal
	}
}

var placeholder = regexp.MustCompile(`\{(field|tag):([A-Za-z0-9_.-]+)\}`)

// Render fills the {field:x} and {tag:x} placeholders of tpl; ok is false
// when one of them is empty.
func Render(tpl string, lookup func(kind, key string) string) (string, bool) {
	ok := true
	out := placeholder.ReplaceAllStringFunc(tpl, func(m string) string {
		p := placeholder.FindStringSubmatch(m)
		v := lookup(p[1], p[2])
		if strings.TrimSpace(v) == "" {
			ok = false
		}
		return v
	})
	return out, ok
}

// Lookup resolves placeholders against msg: {tag:x} is the value of a
// x=value tag, {field:x} a message field.
func Lookup(msg homerun.Message) func(kind, key string) string {
	return func(kind, key string) string {
		if kind == "tag" {
			return TagValue(msg.Tags, key)
		}
		return Field(msg, key)
	}
}

// TagValue is the value of the key=value tag key in comma-separated tags.
func TagValue(tags, key string) string {
	key = strings.TrimSpace(key)
	for _, t := range strings.Split(tags, ",") {
		k, v, ok := strings.Cut(t, "=")
		if ok && strings.EqualFold(strings.TrimSpace(k), key) {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

var fields = []string{
	"title", "message", "severity", "author", "timestamp", "system",
	"tags", "assigneeaddress", "assigneename", "artifacts", "url",
}

// Field is a message field by its JSON name, case-insensitive.
func Field(msg homerun.Message, key string) string {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "title":
		return msg.Title
	case "message":
		return msg.Message
	case "severity":
		return msg.Severity
	case "author":
		return msg.Author
	case "timestamp":
		return msg.Timestamp
	case "system":
		return msg.System
	case "tags":
		return msg.Tags
	case "assigneeaddress":
		return msg.AssigneeAddress
	case "assigneename":
		return msg.AssigneeName
	case "artifacts":
		return msg.Artifacts
	case "url":
		return msg.URL
	}
	return ""
}

func knownField(k string) bool {
	k = strings.ToLower(strings.TrimSpace(k))
	for _, f := range fields {
		if f == k {
			return true
		}
	}
	return false
}

func isBackstageSeverity(s string) bool {
	for _, b := range backstageSeverities {
		if b == s {
			return true
		}
	}
	return false
}

func first(ts Templates, lookup func(kind, key string) string, def string) string {
	for _, t := range ts {
		if out, ok := Render(t, lookup); ok {
			return out
		}
	}
	return def
}

func anySubstring(haystack string, needles []string) bool {
	h := strings.ToLower(haystack)
	for _, n := range needles {
		if n != "" && strings.Contains(h, strings.ToLower(n)) {
			return true
		}
	}
	return false
}

func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
