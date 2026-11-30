package handler

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/middleware"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/service"
)

type KeywordHandler struct {
	keywords *service.KeywordService
	log      *zap.Logger
}

func NewKeywordHandler(keywords *service.KeywordService, log *zap.Logger) *KeywordHandler {
	return &KeywordHandler{keywords: keywords, log: log}
}

func (h *KeywordHandler) List(c fiber.Ctx) error {
	userID, _ := c.Locals(middleware.CtxUserID).(string)

	// Nilai yang bukan angka menjadi 0, lalu service memakai bawaan.
	page, err := h.keywords.List(c.Context(), userID, fiber.Query[int](c, "page"), fiber.Query[int](c, "limit"))
	if err != nil {
		return h.fail(c, err)
	}
	return c.JSON(fiber.Map{
		"data": page.Items,
		"meta": fiber.Map{"page": page.Page, "limit": page.Limit, "total": page.Total},
	})
}

func (h *KeywordHandler) Get(c fiber.Ctx) error {
	userID, _ := c.Locals(middleware.CtxUserID).(string)

	id := c.Params("id")
	// ID yang bukan UUID tidak mungkin ada; tanpa cek ini database mengembalikan error (500).
	if uuid.Validate(id) != nil {
		return h.fail(c, repository.ErrNotFound)
	}

	k, err := h.keywords.Get(c.Context(), userID, id)
	if err != nil {
		return h.fail(c, err)
	}
	return c.JSON(fiber.Map{"data": k})
}

func (h *KeywordHandler) fail(c fiber.Ctx, err error) error {
	if errors.Is(err, repository.ErrNotFound) {
		return writeError(c, fiber.StatusNotFound, "not_found", "keyword tidak ditemukan")
	}
	h.log.Error("keyword request", zap.Error(err))
	return writeError(c, fiber.StatusInternalServerError, "internal_error", "terjadi kesalahan")
}
