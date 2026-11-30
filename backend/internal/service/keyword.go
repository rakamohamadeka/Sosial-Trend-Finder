package service

import (
	"context"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
)

const (
	defaultLimit = 20
	maxLimit     = 100
	maxPage      = 1_000_000 // mencegah offset overflow menjadi negatif
)

type KeywordPage struct {
	Items []model.Keyword
	Page  int
	Limit int
	Total int64
}

type KeywordService struct{ repo repository.KeywordRepository }

func NewKeywordService(repo repository.KeywordRepository) *KeywordService {
	return &KeywordService{repo: repo}
}

// List menormalkan page dan limit: nilai di bawah 1 memakai bawaan, nilai terlalu besar dipotong.
func (s *KeywordService) List(ctx context.Context, userID string, page, limit int) (*KeywordPage, error) {
	if limit < 1 {
		limit = defaultLimit
	}
	limit = min(limit, maxLimit)
	page = min(max(page, 1), maxPage)

	items, total, err := s.repo.List(ctx, userID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	return &KeywordPage{Items: items, Page: page, Limit: limit, Total: total}, nil
}

// Get mengembalikan repository.ErrNotFound bila keyword tidak ada atau milik pengguna lain.
func (s *KeywordService) Get(ctx context.Context, userID, id string) (*model.Keyword, error) {
	return s.repo.FindByID(ctx, userID, id)
}
