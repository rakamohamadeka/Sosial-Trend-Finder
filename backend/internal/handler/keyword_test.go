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
	h := NewKeywordHandler(service.NewKeywordService(fakeKeywords{}), zap.NewNop())

	tests := []struct {
		name, user, id string
		status         int
		body           string
	}{
		{"milik sendiri", "user-a", ownedID, 200, `"term":"kopi"`},
		{"milik orang lain", "user-b", ownedID, 404, `"code":"not_found"`},
		{"id bukan uuid", "user-a", "abc", 404, `"code":"not_found"`},
		{"error database", "user-a", brokenID, 500, `"code":"internal_error"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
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
