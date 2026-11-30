package middleware

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

// RateLimit membatasi request per user ID, jadi harus dipasang setelah Auth.Require.
// IP tidak dipakai karena semua request datang dari proxy Nuxt.
// shortcut: hitungan ada di memori per proses; pakai storage bersama bila API lebih dari satu instance.
func RateLimit(max int, window time.Duration) fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: window,
		KeyGenerator: func(c fiber.Ctx) string {
			userID, _ := c.Locals(CtxUserID).(string)
			return userID
		},
		LimitReached: func(fiber.Ctx) error {
			return fiber.NewError(fiber.StatusTooManyRequests, "terlalu banyak request, coba lagi nanti")
		},
	})
}
