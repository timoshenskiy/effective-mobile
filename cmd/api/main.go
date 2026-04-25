// @title    Subscriptions API
// @version  1.0
// @BasePath /api/v1
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/effective-mobile/subscriptions/internal/config"
	"github.com/effective-mobile/subscriptions/internal/handler"
	"github.com/effective-mobile/subscriptions/internal/logger"
	"github.com/effective-mobile/subscriptions/internal/repository/postgres"
	"github.com/effective-mobile/subscriptions/internal/server"
	"github.com/effective-mobile/subscriptions/internal/service"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logger.New(cfg.Log.Level, cfg.Log.Format)
	slog.SetDefault(log)

	log.Info("starting service", "name", cfg.App.Name, "env", cfg.App.Env)

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(rootCtx, cfg.Postgres)
	if err != nil {
		return err
	}
	defer pool.Close()

	repo := postgres.NewSubscriptionRepository(pool)
	svc := service.NewSubscriptionService(repo, log)
	subHandler := handler.NewSubscriptionHandler(svc)

	srv := server.New(cfg.HTTP, log, subHandler)
	return server.Run(rootCtx, srv, cfg.HTTP.ShutdownTimeout, log)
}
