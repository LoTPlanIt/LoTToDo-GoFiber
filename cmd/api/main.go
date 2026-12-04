package main

import (
	"LoTToDo-GoFiber/internal/bootstrap"
	"LoTToDo-GoFiber/internal/platform/config"
	"LoTToDo-GoFiber/internal/platform/database"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const shutdownTimeout = 10 * time.Second

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(log)

	if err := run(log); err != nil {
		log.Error("server stopped with error", "err", err)
		os.Exit(1)
	}
}
func run(log *slog.Logger) error {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("config: %w", err)
	}

	db, err := database.NewPostgres(cfg)
	if err != nil {
		return fmt.Errorf("connect db: %w", err)
	}
	defer func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}()

	// Composition root: outbound -> application -> inbound
	app, err := bootstrap.NewApp(cfg, db, log)
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}

	// รอสัญญาณ SIGINT (Ctrl+C) / SIGTERM (docker stop, k8s)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Info("server starting", "port", cfg.Port)
		errCh <- app.Listen(":" + cfg.Port)
	}()

	select {
	case err := <-errCh:
		return err // Listen ล้มเหลว เช่น port ถูกใช้อยู่
	case <-ctx.Done():
		log.Info("shutting down...")
	}

	if err := app.ShutdownWithTimeout(shutdownTimeout); err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("shutdown: %w", err)
	}
	log.Info("server stopped")
	return nil
}
