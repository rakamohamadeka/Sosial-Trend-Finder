package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
)

const (
	maxTermLength = 100
	defaultRegion = "ID"
)

// ErrInvalidTerm berarti keyword kosong, terlalu panjang, atau memuat karakter kontrol.
var ErrInvalidTerm = errors.New("keyword tidak valid")

type SearchService struct{ repo repository.SearchRepository }

func NewSearchService(repo repository.SearchRepository) *SearchService {
	return &SearchService{repo: repo}
}

// Create hanya mencatat job; provider dipanggil worker. platform dan timeRange divalidasi handler.
func (s *SearchService) Create(ctx context.Context, userID, term, platform, timeRange string) (string, string, error) {
	term = strings.Join(strings.Fields(strings.ToLower(term)), " ")
	if term == "" || utf8.RuneCountInString(term) > maxTermLength || strings.ContainsFunc(term, unicode.IsControl) {
		return "", "", ErrInvalidTerm
	}
	platformID, err := s.repo.PlatformID(ctx, platform)
	if err != nil {
		return "", "", fmt.Errorf("platform %q: %w", platform, err)
	}
	return s.repo.Create(ctx, repository.NewSearch{
		UserID: userID, Term: term, Region: defaultRegion,
		Platform: platform, PlatformID: platformID, TimeRange: timeRange,
	})
}

type HistoryPage struct {
	Items []repository.Search
	Page  int
	Limit int
	Total int64
}

func (s *SearchService) History(ctx context.Context, userID string, page, limit int) (*HistoryPage, error) {
	page, limit = normalizePage(page, limit)

	items, total, err := s.repo.List(ctx, userID, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	return &HistoryPage{Items: items, Page: page, Limit: limit, Total: total}, nil
}

// Get mengembalikan repository.ErrNotFound bila job tidak ada atau milik pengguna lain.
func (s *SearchService) Get(ctx context.Context, userID, jobID string) (*repository.Search, error) {
	return s.repo.FindByJobID(ctx, userID, jobID)
}
