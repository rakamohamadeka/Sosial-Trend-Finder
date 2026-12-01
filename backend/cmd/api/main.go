package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/gofiber/fiber/v3/middleware/cors"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/middleware"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/config"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/handler"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/pkg/database"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/pkg/logger"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/service"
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

		auth, err := middleware.NewAuth(cfg.SupabaseJWKSURL, cfg.SupabaseJWTIssuer)
	if err != nil {
		return err
	}
	log.Info("JWKS dimuat")

	app := fiber.New(fiber.Config{AppName: "Social Trend Finder API", ErrorHandler: handler.ErrorHandler(log)})
	app.Use(recoverer.New())

	healthHandler := handler.NewHealthHandler(db)
	meHandler := handler.NewMeHandler(service.NewProfileService(repository.NewProfileRepository(db)))
	keywordHandler := handler.NewKeywordHandler(service.NewKeywordService(repository.NewKeywordRepository(db)))
	searchHandler := handler.NewSearchHandler(service.NewSearchService(repository.NewSearchRepository(db)))

	// Publik
	app.Get("/health", healthHandler.Check)

	// Terproteksi
	// Daftar kosong berarti "*" bagi Fiber, jadi CORS hanya dipasang bila origin diisi.
	// Dipasang sebelum auth agar preflight OPTIONS tidak ditolak.
	if len(cfg.CORSAllowedOrigins) > 0 {
		app.Use("/api/v1", cors.New(cors.Config{
			AllowOrigins: cfg.CORSAllowedOrigins,
			AllowHeaders: []string{"Authorization", "Content-Type"},
		}))
	}
	api := app.Group("/api/v1", auth.Require(), middleware.RateLimit(120, time.Minute))
	api.Get("/me", meHandler.Get)
	api.Get("/keywords", keywordHandler.List)
	api.Get("/keywords/:id", keywordHandler.Get)
	api.Post("/search", searchHandler.Create)
	api.Get("/search/:id", searchHandler.Get)
	api.Get("/history", searchHandler.History)

	// shortcut: dijalankan API selama worker belum ada; pindahkan ke cmd/worker di Sprint 5.
	purgeCtx, stopPurge := context.WithCancel(context.Background())
	defer stopPurge()
	go purgeExpired(purgeCtx, log, service.NewSnapshotService(nil, repository.NewSnapshotRepository(db), nil))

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

// purgeExpired menghapus data kedaluwarsa saat start lalu tiap jam, sampai ctx dibatalkan.
func purgeExpired(ctx context.Context, log *zap.Logger, snapshots *service.SnapshotService) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if n, err := snapshots.PurgeExpired(ctx); err != nil {
			log.Error("gagal menghapus data kedaluwarsa", zap.Error(err))
		} else if n > 0 {
			log.Info("data kedaluwarsa dihapus", zap.Int64("snapshots", n))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}