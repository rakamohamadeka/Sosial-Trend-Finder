package service

import (
	"context"
	"fmt"
	"time"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/provider"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
)

// relatedSource: sumber fallback. Bukan YouTube, karena menurunkan keyword dari judul
// video termasuk data turunan (Developer Policies III.E.4.h).
const relatedSource = provider.Wikipedia

type RelatedService struct {
	keywords  repository.KeywordRepository
	related   repository.RelatedRepository
	providers provider.Registry
}

func NewRelatedService(k repository.KeywordRepository, r repository.RelatedRepository, p provider.Registry) *RelatedService {
	return &RelatedService{keywords: k, related: r, providers: p}
}

// Refresh mengembalikan related keywords untuk keyword milik userID. refreshed = false
// berarti daftar yang masih segar dipakai ulang. Keyword orang lain: repository.ErrNotFound.
func (s *RelatedService) Refresh(ctx context.Context, userID, keywordID string) ([]model.RelatedKeyword, bool, error) {
	kw, err := s.keywords.FindByID(ctx, userID, keywordID)
	if err != nil {
		return nil, false, err
	}
	p, err := s.providers.Get(relatedSource)
	if err != nil {
		return nil, false, err
	}
	platformID, err := s.related.PlatformID(ctx, relatedSource)
	if err != nil {
		return nil, false, fmt.Errorf("platform %q: %w", relatedSource, err)
	}

	since := time.Now().Add(-dedupWindow)
	existing, err := s.related.FindFresh(ctx, userID, kw.ID, platformID, since)
	if err != nil {
		return nil, false, err
	}
	if len(existing) > 0 {
		return existing, false, nil
	}

	// shortcut: hasil kosong tidak meninggalkan baris, jadi provider dipanggil lagi;
	// catat waktu pengambilan bila sumbernya berkuota.
	found, err := p.FetchRelated(ctx, provider.TrendQuery{Term: kw.Term, Region: kw.Region})
	if err != nil {
		return nil, false, err
	}
	now := time.Now()
	rows := make([]model.RelatedKeyword, len(found))
	for i, f := range found {
		rows[i] = model.RelatedKeyword{
			UserID: userID, KeywordID: kw.ID, PlatformID: platformID,
			Term: f.Term, Score: f.Score, Source: f.Source, CapturedAt: now,
		}
	}
	return s.related.Replace(ctx, userID, kw.ID, platformID, since, rows)
}
