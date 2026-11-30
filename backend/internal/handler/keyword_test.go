package handler

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/middleware"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/service"
)

const (
	ownedID  = "11111111-1111-1111-1111-111111111111"
	brokenID = "22222222-2222-2222-2222-222222222222"
)

type fakeKeywords struct{ repository.KeywordRepository }

func (fakeKeywords) List(context.Context, string, int, int) ([]model.Keyword, int64, error) {
	return []model.Keyword{}, 0, nil
}

func (fakeKeywords) FindByID(_ context.Context, userID, id string) (*model.Keyword, error) {
	if id == brokenID {
		return nil, errors.New("rahasia internal")
	}
	if userID == "user-a" && id == ownedID {
		return &model.Keyword{ID: id, UserID: userID, Term: "kopi"}, nil
	}
	return nil, repository.ErrNotFound
}

func TestKeywordGet(t *testing.T) {
	h := NewKeywordHandler(service.NewKeywordService(fakeKeywords{}))

	tests := []struct {
		name, user, id string
		status         int
		body           string
	}{
		{"milik sendiri", "user-a", ownedID, 200, `"term":"kopi"`},
		{"milik orang lain", "user-b", ownedID, 404, `"code":"not_found"`},
		{"id bukan uuid", "user-a", "abc", 400, `"code":"bad_request"`},
		{"error database", "user-a", brokenID, 500, `"code":"internal_error"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler(zap.NewNop())})
			app.Get("/keywords/:id", func(c fiber.Ctx) error {
				c.Locals(middleware.CtxUserID, tt.user)
				return h.Get(c)
			})
			res, err := app.Test(httptest.NewRequest("GET", "/keywords/"+tt.id, nil))
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(res.Body)
			if res.StatusCode != tt.status || !strings.Contains(string(body), tt.body) {
				t.Errorf("dapat %d %s", res.StatusCode, body)
			}
			if strings.Contains(string(body), "rahasia") {
				t.Errorf("detail internal bocor: %s", body)
			}
		})
	}
}

func TestKeywordListQueryValidation(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler(zap.NewNop())})
	app.Get("/keywords", NewKeywordHandler(service.NewKeywordService(fakeKeywords{})).List)

	tests := map[string]int{
		"": 200, "?page=2&limit=5": 200, "?limit=5000": 200,
		"?page=0": 400, "?limit=-1": 400, "?page=abc": 400,
	}
	for query, want := range tests {
		res, err := app.Test(httptest.NewRequest("GET", "/keywords"+query, nil))
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != want {
			t.Errorf("%q: status %d, ingin %d", query, res.StatusCode, want)
		}
	}
}
