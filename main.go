package main

import (
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/stuttgart-things/homerun2-backstage-catcher/internal/backstage"
	"github.com/stuttgart-things/homerun2-backstage-catcher/internal/banner"
	"github.com/stuttgart-things/homerun2-backstage-catcher/internal/catcher"
	"github.com/stuttgart-things/homerun2-backstage-catcher/internal/config"
	"github.com/stuttgart-things/homerun2-backstage-catcher/internal/rules"

	homerun "github.com/stuttgart-things/homerun-library/v4"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	banner.Show()
	config.SetupLogging()

	slog.Info("starting homerun2-backstage-catcher",
		"version", version,
		"commit", commit,
		"date", date,
		"go", runtime.Version(),
	)

	redisConfig := config.LoadRedisConfig()
	consumerGroup := homerun.GetEnv("CONSUMER_GROUP", "homerun2-backstage-catcher")
	consumerName := homerun.GetEnv("CONSUMER_NAME", "")

	handlers := []catcher.MessageHandler{catcher.LogHandler()}
	bc := config.LoadBackstageConfig()
	if bc.URL == "" {
		slog.Warn("BACKSTAGE_URL is not set: messages are only logged, no notifications are sent")
	} else {
		rs, err := rules.Load(bc.RulesFile)
		if err != nil {
			slog.Error("failed to load rules", "file", bc.RulesFile, "error", err)
			os.Exit(1)
		}
		if bc.Token == "" {
			slog.Warn("BACKSTAGE_TOKEN is not set: Backstage will refuse the notifications")
		}
		handlers = append(handlers, catcher.BackstageHandler(rs, &backstage.Client{BaseURL: bc.URL, Token: bc.Token}))
		slog.Info("backstage notifications on", "url", bc.URL, "rules_file", bc.RulesFile, "rules", len(rs.Rules))
	}

	c, err := catcher.NewRedisCatcher(redisConfig, consumerGroup, consumerName,
		catcher.Options{VisibilityTimeout: config.VisibilityTimeout()}, handlers...)
	if err != nil {
		slog.Error("failed to create catcher", "error", err)
		os.Exit(1)
	}

	slog.Info("catcher configured",
		"redis_addr", redisConfig.Addr,
		"redis_port", redisConfig.Port,
		"stream", redisConfig.Stream,
		"consumer_group", consumerGroup,
	)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for err := range c.Errors() {
			slog.Error("consumer error", "error", err)
		}
	}()

	go func() {
		<-quit
		slog.Info("shutting down catcher")
		c.Shutdown()
	}()

	slog.Info("catcher running, waiting for messages...")
	c.Run()
	slog.Info("catcher exited gracefully")
}
