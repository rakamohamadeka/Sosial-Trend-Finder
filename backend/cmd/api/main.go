package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/config"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/handler"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/pkg/database"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log, err := logger.New(cfg.AppEnv)
	if err != nil {
		return err
	}
	defer log.Sync()

	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	log.Info("database terhubung")

	app := fiber.New(fiber.Config{AppName: "Social Trend Finder API"})

	healthHandler := handler.NewHealthHandler(db)
	app.Get("/health", healthHandler.Check)

	errCh := make(chan error, 1)
	go func() { errCh <- app.Listen(":" + cfg.Port) }()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return err
	case <-quit:
		log.Info("menghentikan server...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := app.ShutdownWithContext(ctx); err != nil {
			return err
		}
	}

	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	return nil
}