package app

import (
	"context"
	"log/slog"
	"os"

	"github.com/joqd/axios/internal/platform/sqlite"
	"github.com/joqd/axios/internal/telegram"
)

// Run loads configuration, opens storage and runs the bot until ctx is cancelled.
func Run(ctx context.Context, logger *slog.Logger) error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}
	if logger == nil {
		logger = slog.Default()
	}

	return run(ctx, cfg, logger)
}

func run(ctx context.Context, cfg Config, logger *slog.Logger) error {
	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("close database", "error", err)
		}
	}()

	bot, err := telegram.New(cfg.BotToken, cfg.TelegramProxyURL, logger)
	if err != nil {
		return err
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		bot.Start()
	}()

	logger.Info("bot started", "env", cfg.Environment)
	select {
	case <-ctx.Done():
		logger.Info("shutting down")
		bot.Stop()
		<-done
	case <-done:
	}

	return nil
}
