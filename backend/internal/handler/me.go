package handler

import (
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/middleware"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/service"
)

type MeHandler struct {
	profiles *service.ProfileService
	log      *zap.Logger
}

func NewMeHandler(profiles *service.ProfileService, log *zap.Logger) *MeHandler {
	return &MeHandler{profiles: profiles, log: log}
}

func (h *MeHandler) Get(c fiber.Ctx) error {
	userID, _ := c.Locals(middleware.CtxUserID).(string)
	email, _ := c.Locals(middleware.CtxEmail).(string)

	p, err := h.profiles.EnsureProfile(c.Context(), userID, email)
	if err != nil {
		h.log.Error("ensure profile", zap.Error(err))
		return writeError(c, fiber.StatusInternalServerError, "internal_error", "terjadi kesalahan")
	}
	return c.JSON(fiber.Map{
		"user_id":    p.ID,
		"email":      p.Email,
		"created_at": p.CreatedAt,
		"updated_at": p.UpdatedAt,
	})
}
