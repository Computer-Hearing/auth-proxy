package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Computer-Hearing/auth-proxy/proxy/internal/app"
	"github.com/Computer-Hearing/auth-proxy/proxy/internal/config"
	"github.com/Computer-Hearing/auth-proxy/shared/logging"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	logger := logging.New("proxy", cfg.LogLevel, cfg.Env)

	startupCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	application, err := app.New(startupCtx, cfg, logger)
	cancel()
	if err != nil {
		logger.Error("init proxy service", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := application.Run(ctx); err != nil {
		logger.Error("run proxy service", "error", err)
		os.Exit(1)
	}
}
