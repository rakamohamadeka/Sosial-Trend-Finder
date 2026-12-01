package handler

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/middleware"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/service"
)

type searchRequest struct {
	Term      string `json:"term" validate:"required"`
	Platform  string `json:"platform" validate:"required,oneof=youtube wikipedia"`
	TimeRange string `json:"time_range" validate:"required,oneof=default 7d 30d 90d"`
}

type SearchHandler struct{ searches *service.SearchService }

func NewSearchHandler(searches *service.SearchService) *SearchHandler {
	return &SearchHandler{searches: searches}
}

func (h *SearchHandler) Create(c fiber.Ctx) error {
	userID, _ := c.Locals(middleware.CtxUserID).(string)

	var req searchRequest
	if c.Bind().Body(&req) != nil || validate.Struct(req) != nil {
		return fiber.NewError(fiber.StatusBadRequest,
			"term wajib diisi, platform: youtube atau wikipedia, time_range: default, 7d, 30d, atau 90d")
	}

	jobID, status, err := h.searches.Create(c.Context(), userID, req.Term, req.Platform, req.TimeRange)
	if errors.Is(err, service.ErrInvalidTerm) {
		return fiber.NewError(fiber.StatusBadRequest, "term harus 1 sampai 100 karakter")
	}
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{"data": fiber.Map{"job_id": jobID, "status": status}})
}

func (h *SearchHandler) History(c fiber.Ctx) error {
	userID, _ := c.Locals(middleware.CtxUserID).(string)

	page, limit, err := parseList(c)
	if err != nil {
		return err
	}
	result, err := h.searches.History(c.Context(), userID, page, limit)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{
		"data": result.Items,
		"meta": fiber.Map{"page": result.Page, "limit": result.Limit, "total": result.Total},
	})
}

func (h *SearchHandler) Get(c fiber.Ctx) error {
	userID, _ := c.Locals(middleware.CtxUserID).(string)

	id := c.Params("id")
	if uuid.Validate(id) != nil {
		return fiber.NewError(fiber.StatusBadRequest, "id harus berupa UUID")
	}

	search, err := h.searches.Get(c.Context(), userID, id)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"data": search})
}
