package service

import (
	"context"
	"math"
	"testing"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
)

type fakeKeywordRepo struct {
	repository.KeywordRepository
	userID        string
	limit, offset int
}

func (f *fakeKeywordRepo) List(_ context.Context, userID string, limit, offset int) ([]model.Keyword, int64, error) {
	f.userID, f.limit, f.offset = userID, limit, offset
	return nil, 0, nil
}

func TestKeywordListPagination(t *testing.T) {
	tests := []struct {
		name                  string
		page, limit           int
		wantLimit, wantOffset int
	}{
		{"bawaan", 0, 0, 20, 0},
		{"negatif", -3, -1, 20, 0},
		{"halaman ketiga", 3, 10, 10, 20},
		{"limit dipotong", 1, 5000, 100, 0},
		{"page raksasa", math.MaxInt, 100, 100, (maxPage - 1) * 100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeKeywordRepo{}
			if _, err := NewKeywordService(repo).List(context.Background(), "user-a", tt.page, tt.limit); err != nil {
				t.Fatal(err)
			}
			if repo.userID != "user-a" || repo.limit != tt.wantLimit || repo.offset != tt.wantOffset {
				t.Errorf("repo menerima (%q, %d, %d), ingin (user-a, %d, %d)",
					repo.userID, repo.limit, repo.offset, tt.wantLimit, tt.wantOffset)
			}
		})
	}
}
