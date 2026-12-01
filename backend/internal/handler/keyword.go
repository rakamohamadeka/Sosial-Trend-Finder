package handler

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/middleware"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/service"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

// Pointer membedakan "tidak dikirim" dari 0. Limit di atas maksimum dipotong oleh service.
type listQuery struct {
	Page  *int `query:"page" validate:"omitempty,min=1"`
	Limit *int `query:"limit" validate:"omitempty,min=1"`
}

// parseList membaca page dan limit; 0 berarti tidak dikirim.
func parseList(c fiber.Ctx) (page, limit int, err error) {
	var q listQuery
	if c.Bind().Query(&q) != nil || validate.Struct(q) != nil {
		return 0, 0, fiber.NewError(fiber.StatusBadRequest, "page dan limit harus bilangan bulat minimal 1")
	}
	if q.Page != nil {
		page = *q.Page
	}
	if q.Limit != nil {
		limit = *q.Limit
	}
	return page, limit, nil
}

type KeywordHandler struct{ keywords *service.KeywordService }

func NewKeywordHandler(keywords *service.KeywordService) *KeywordHandler {
	return &KeywordHandler{keywords: keywords}
}

func (h *KeywordHandler) List(c fiber.Ctx) error {
	userID, _ := c.Locals(middleware.CtxUserID).(string)

	page, limit, err := parseList(c)
	if err != nil {
		return err
	}

	result, err := h.keywords.List(c.Context(), userID, page, limit)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{
		"data": result.Items,
		"meta": fiber.Map{"page": result.Page, "limit": result.Limit, "total": result.Total},
	})
}

func (h *KeywordHandler) Get(c fiber.Ctx) error {
	userID, _ := c.Locals(middleware.CtxUserID).(string)

	id := c.Params("id")
	if uuid.Validate(id) != nil {
		return fiber.NewError(fiber.StatusBadRequest, "id harus berupa UUID")
	}

	k, err := h.keywords.Get(c.Context(), userID, id)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"data": k})
}
