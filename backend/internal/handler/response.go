package handler

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
)

var errorCodes = map[int]string{
	fiber.StatusBadRequest:       "bad_request",
	fiber.StatusUnauthorized:     "unauthorized",
	fiber.StatusNotFound:         "not_found",
	fiber.StatusMethodNotAllowed: "method_not_allowed",
	fiber.StatusTooManyRequests:  "rate_limited",
}

// ErrorHandler adalah satu-satunya tempat error diubah menjadi respons.
// Handler dan middleware cukup mengembalikan error.
func ErrorHandler(log *zap.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		status, message := fiber.StatusInternalServerError, "terjadi kesalahan"

		var fe *fiber.Error
		switch {
		case errors.Is(err, repository.ErrNotFound):
			status, message = fiber.StatusNotFound, "data tidak ditemukan"
		case errors.As(err, &fe) && fe.Code < fiber.StatusInternalServerError:
			status, message = fe.Code, fe.Message
		default:
			// Detail hanya masuk log, tidak ke klien.
			log.Error("request gagal", zap.String("method", c.Method()), zap.String("path", c.Path()), zap.Error(err))
		}

		code, ok := errorCodes[status]
		if !ok {
			code = "internal_error"
			if status < fiber.StatusInternalServerError {
				code = "request_error"
			}
		}
		return c.Status(status).JSON(fiber.Map{"error": fiber.Map{"code": code, "message": message}})
	}
}
