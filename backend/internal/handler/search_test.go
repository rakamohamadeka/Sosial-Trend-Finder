package handler

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/middleware"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/service"
)

type fakeSearches struct{ repository.SearchRepository }

func (fakeSearches) PlatformID(context.Context, string) (int16, error) { return 1, nil }

// Hanya user-a yang diterima, agar user_id dari body ketahuan bila dipakai.
func (fakeSearches) Create(_ context.Context, s repository.NewSearch) (string, string, error) {
	if s.UserID != "user-a" {
		return "", "", repository.ErrNotFound
	}
	return ownedID, "pending", nil
}

func (fakeSearches) FindByJobID(_ context.Context, userID, id string) (*repository.Search, error) {
	if userID == "user-a" && id == ownedID {
		return &repository.Search{JobID: id, Status: "pending"}, nil
	}
	return nil, repository.ErrNotFound
}

func (fakeSearches) List(_ context.Context, userID string, limit, offset int) ([]repository.Search, int64, error) {
	if userID != "user-a" || limit != 100 || offset != 100 {
		return nil, 0, repository.ErrNotFound
	}
	return []repository.Search{}, 0, nil
}

func TestSearch(t *testing.T) {
	h := NewSearchHandler(service.NewSearchService(fakeSearches{}))
	const ok = `{"term":"kopi","platform":"youtube","time_range":"7d"`

	tests := []struct {
		name, user, method, path, body string
		status                         int
	}{
		{"buat", "user-a", "POST", "/search", ok + `}`, 202},
		{"user_id di body diabaikan", "user-a", "POST", "/search", ok + `,"user_id":"user-b"}`, 202},
		{"platform nonaktif", "user-a", "POST", "/search", `{"term":"kopi","platform":"google_trends","time_range":"7d"}`, 400},
		{"rentang salah", "user-a", "POST", "/search", `{"term":"kopi","platform":"youtube","time_range":"1y"}`, 400},
		{"term spasi saja", "user-a", "POST", "/search", `{"term":"  ","platform":"youtube","time_range":"7d"}`, 400},
		{"bukan JSON", "user-a", "POST", "/search", `kopi`, 400},
		{"status milik sendiri", "user-a", "GET", "/search/" + ownedID, "", 200},
		{"status milik orang lain", "user-b", "GET", "/search/" + ownedID, "", 404},
		{"id bukan uuid", "user-a", "GET", "/search/abc", "", 400},
		{"riwayat: pemilik dari token, limit dipotong", "user-a", "GET", "/history?page=2&limit=5000&user_id=user-b", "", 200},
		{"riwayat: page salah", "user-a", "GET", "/history?page=0", "", 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler(zap.NewNop())})
			app.Use(func(c fiber.Ctx) error {
				c.Locals(middleware.CtxUserID, tt.user)
				return c.Next()
			})
			app.Post("/search", h.Create)
			app.Get("/search/:id", h.Get)
			app.Get("/history", h.History)

			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			res, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != tt.status {
				body, _ := io.ReadAll(res.Body)
				t.Errorf("status %d, ingin %d: %s", res.StatusCode, tt.status, body)
			}
		})
	}
}
