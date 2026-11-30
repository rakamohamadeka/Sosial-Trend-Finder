package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/provider"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
)

type fakeRelatedRepo struct {
	rows     []model.RelatedKeyword
	replaces int
}

func (*fakeRelatedRepo) PlatformID(context.Context, string) (int16, error) { return 2, nil }

func (f *fakeRelatedRepo) FindFresh(_ context.Context, _, _ string, _ int16, since time.Time) ([]model.RelatedKeyword, error) {
	if len(f.rows) > 0 && f.rows[0].CapturedAt.After(since) {
		return f.rows, nil
	}
	return nil, nil
}

func (f *fakeRelatedRepo) Replace(_ context.Context, _, _ string, _ int16, _ time.Time, rows []model.RelatedKeyword) ([]model.RelatedKeyword, bool, error) {
	f.rows = rows
	f.replaces++
	return rows, true, nil
}

type fakeRelatedProvider struct {
	provider.TrendProvider
	calls int
	err   error
}

func (*fakeRelatedProvider) Name() string { return provider.Wikipedia }

func (p *fakeRelatedProvider) FetchRelated(context.Context, provider.TrendQuery) ([]provider.RelatedKeyword, error) {
	p.calls++
	if p.err != nil {
		return nil, p.err
	}
	score := 1.0
	return []provider.RelatedKeyword{{Term: "Espresso", Score: &score, Source: "s"}}, nil
}

func TestRelatedRefresh(t *testing.T) {
	p := &fakeRelatedProvider{}
	repo := &fakeRelatedRepo{}
	svc := NewRelatedService(ownedKeywordRepo{}, repo, provider.Registry{provider.Wikipedia: p})
	ctx := context.Background()

	if _, _, err := svc.Refresh(ctx, "user-b", "kw-1"); !errors.Is(err, repository.ErrNotFound) || p.calls != 0 {
		t.Fatalf("keyword orang lain: err=%v calls=%d", err, p.calls)
	}

	rows, refreshed, err := svc.Refresh(ctx, "user-a", "kw-1")
	if err != nil || !refreshed || len(rows) != 1 {
		t.Fatalf("rows=%v refreshed=%v err=%v", rows, refreshed, err)
	}
	if r := rows[0]; r.UserID != "user-a" || r.KeywordID != "kw-1" || r.PlatformID != 2 ||
		r.Term != "Espresso" || r.Source != "s" || r.Score == nil || r.CapturedAt.IsZero() {
		t.Errorf("baris salah: %+v", r)
	}

	if _, refreshed, _ := svc.Refresh(ctx, "user-a", "kw-1"); refreshed || p.calls != 1 {
		t.Errorf("harus dipakai ulang: refreshed=%v calls=%d", refreshed, p.calls)
	}

	// Gagal mengambil data baru tidak boleh menghapus yang lama.
	repo.rows[0].CapturedAt = time.Now().Add(-dedupWindow - time.Minute)
	p.err = provider.ErrRateLimited
	if _, _, err := svc.Refresh(ctx, "user-a", "kw-1"); !errors.Is(err, provider.ErrRateLimited) || repo.replaces != 1 || len(repo.rows) != 1 {
		t.Errorf("err=%v replaces=%d rows=%d", err, repo.replaces, len(repo.rows))
	}
}
