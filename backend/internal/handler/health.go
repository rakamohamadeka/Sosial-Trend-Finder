package handler

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

type HealthHandler struct {
	db *gorm.DB
}

func NewHealthHandler(db *gorm.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) Check(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	dbStatus := "ok"
	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		dbStatus = "down"
	}

	code := fiber.StatusOK
	status := "ok"
	if dbStatus != "ok" {
		code = fiber.StatusServiceUnavailable
		status = "degraded"
	}

	return c.Status(code).JSON(fiber.Map{
		"status": status,
		"db":     dbStatus,
	})
}