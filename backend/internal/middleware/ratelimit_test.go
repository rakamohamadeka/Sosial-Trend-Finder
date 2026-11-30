package middleware

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func TestRateLimitPerUser(t *testing.T) {
	app := fiber.New()
	app.Use(func(c fiber.Ctx) error {
		c.Locals(CtxUserID, c.Get("X-Test-User"))
		return c.Next()
	}, RateLimit(2, time.Minute))
	app.Get("/", func(c fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

	// user-b tidak boleh terkena kuota user-a, walau IP-nya sama.
	steps := []struct {
		user string
		want int
	}{{"user-a", 200}, {"user-a", 200}, {"user-a", 429}, {"user-b", 200}}
	for i, s := range steps {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("X-Test-User", s.user)
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != s.want {
			t.Errorf("langkah %d (%s): status %d, ingin %d", i, s.user, res.StatusCode, s.want)
		}
	}
}
