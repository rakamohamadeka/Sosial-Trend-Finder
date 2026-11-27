package handler

import (
	"github.com/gofiber/fiber/v3"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/middleware"
)

type MeHandler struct{}

func NewMeHandler() *MeHandler {
	return &MeHandler{}
}

func (h *MeHandler) Get(c fiber.Ctx) error {
	userID, _ := c.Locals(middleware.CtxUserID).(string)
	email, _ := c.Locals(middleware.CtxEmail).(string)

	return c.JSON(fiber.Map{
		"user_id": userID,
		"email":   email,
	})
}