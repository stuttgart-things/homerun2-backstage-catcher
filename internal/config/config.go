package config

import (
	"log/slog"
	"os"
	"strings"
	"time"

	homerun "github.com/stuttgart-things/homerun-library/v4"
)

func LoadRedisConfig() homerun.RedisConfig {
	return homerun.RedisConfig{
		Addr:     homerun.GetEnv("REDIS_ADDR", "localhost"),
		Port:     homerun.GetEnv("REDIS_PORT", "6379"),
		Password: homerun.GetEnv("REDIS_PASSWORD", ""),
		Stream:   homerun.GetEnv("REDIS_STREAM", "messages"),
	}
}

// SetupLogging configures slog as the default logger based on LOG_FORMAT and LOG_LEVEL env vars.
func SetupLogging() {
	format := strings.ToLower(homerun.GetEnv("LOG_FORMAT", "json"))
	levelStr := strings.ToLower(homerun.GetEnv("LOG_LEVEL", "info"))

	var level slog.Level
	switch levelStr {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: level}

	var handler slog.Handler
	if format == "text" {
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	slog.SetDefault(slog.New(handler))
}

// BackstageConfig is where notifications go (BACKSTAGE_URL,
// BACKSTAGE_TOKEN) and by which rules (RULES_FILE).
type BackstageConfig struct {
	URL       string
	Token     string
	RulesFile string
}

// LoadBackstageConfig reads the Backstage settings. An empty URL means
// log-only: no notifications are sent.
func LoadBackstageConfig() BackstageConfig {
	return BackstageConfig{
		URL:       homerun.GetEnv("BACKSTAGE_URL", ""),
		Token:     homerun.GetEnv("BACKSTAGE_TOKEN", ""),
		RulesFile: homerun.GetEnv("RULES_FILE", "/etc/homerun2-backstage-catcher/rules.yaml"),
	}
}

// VisibilityTimeout is VISIBILITY_TIMEOUT (a Go duration, e.g. 1m): how
// long a message whose notification failed stays pending before it is
// delivered again. Invalid or empty is 0 (the catcher's default).
func VisibilityTimeout() time.Duration {
	v := strings.TrimSpace(homerun.GetEnv("VISIBILITY_TIMEOUT", ""))
	if v == "" {
		return 0
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		slog.Warn("invalid VISIBILITY_TIMEOUT, using the default", "value", v)
		return 0
	}
	return d
}
