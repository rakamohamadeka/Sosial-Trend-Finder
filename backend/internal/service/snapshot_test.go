package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/provider"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
)

type ownedKeywordRepo struct{ repository.KeywordRepository }

func (ownedKeywordRepo) FindByID(_ context.Context, userID, id string) (*model.Keyword, error) {
	if userID != "user-a" || id != "kw-1" {
		return nil, repository.ErrNotFound
	}
	return &model.Keyword{ID: id, UserID: userID, Term: "kopi", Region: "ID"}, nil
}

type fakeSnapshotRepo struct {
	saved   map[repository.SnapshotKey]*model.TrendSnapshot
	metrics []model.TrendMetric
	purged  string
	before  time.Time
}

func (f *fakeSnapshotRepo) PlatformID(context.Context, string) (int16, error) { return 1, nil }

func (f *fakeSnapshotRepo) FindFresh(_ context.Context, k repository.SnapshotKey, since time.Time) (*model.TrendSnapshot, error) {
	if s := f.saved[k]; s != nil && s.CapturedAt.After(since) {
		return s, nil
	}
	return nil, repository.ErrNotFound
}

func (f *fakeSnapshotRepo) Save(_ context.Context, k repository.SnapshotKey, _ time.Time, s *model.TrendSnapshot, m []model.TrendMetric) (*model.TrendSnapshot, bool, error) {
	f.saved[k], f.metrics = s, m
	return s, true, nil
}

func (f *fakeSnapshotRepo) DeleteOlderThan(_ context.Context, code string, before time.Time) (int64, error) {
	f.purged, f.before = code, before
	return 0, nil
}

type fakeProvider struct {
	calls int
	query provider.TrendQuery
	res   provider.TrendResult
	err   error
}

func (*fakeProvider) Name() string { return provider.YouTube }

func (*fakeProvider) FetchRelated(context.Context, provider.TrendQuery) ([]provider.RelatedKeyword, error) {
	return nil, provider.ErrNotSupported
}

func (p *fakeProvider) FetchTrend(_ context.Context, q provider.TrendQuery) (*provider.TrendResult, error) {
	p.calls++
	p.query = q
	if p.err != nil {
		return nil, p.err
	}
	res := p.res
	res.CapturedAt = time.Now()
	return &res, nil
}

func newSnapshotTest(p *fakeProvider) (*SnapshotService, *fakeSnapshotRepo) {
	repo := &fakeSnapshotRepo{saved: map[repository.SnapshotKey]*model.TrendSnapshot{}}
	return NewSnapshotService(ownedKeywordRepo{}, repo, provider.Registry{provider.YouTube: p}), repo
}

func TestCaptureSavesAndDeduplicates(t *testing.T) {
	value := 5.0
	p := &fakeProvider{res: provider.TrendResult{
		Params: map[string]any{"publishedAfter": "x"}, Raw: json.RawMessage(`{}`),
		Metrics: []provider.Metric{{Name: "total_views", Value: &value}, {Name: "total_likes", Label: "hidden"}},
	}}
	svc, repo := newSnapshotTest(p)
	req := CaptureRequest{Platform: provider.YouTube}

	capture := func(r CaptureRequest) (*model.TrendSnapshot, bool) {
		t.Helper()
		s, created, err := svc.Capture(context.Background(), "user-a", "kw-1", r)
		if err != nil {
			t.Fatal(err)
		}
		return s, created
	}

	snap, created := capture(req)
	var params map[string]any
	if err := json.Unmarshal(snap.QueryParams, &params); err != nil {
		t.Fatal(err)
	}
	if !created || snap.UserID != "user-a" || snap.Region != "ID" || params["term"] != "kopi" ||
		params["publishedAfter"] != "x" || params["requested_range"] != "default" {
		t.Errorf("snapshot salah: created=%v %+v %v", created, snap, params)
	}
	if len(repo.metrics) != 2 || repo.metrics[0].UserID != "user-a" || repo.metrics[0].Label != nil ||
		repo.metrics[1].Value != nil || repo.metrics[1].Label == nil || *repo.metrics[1].Label != "hidden" {
		t.Errorf("metrik salah: %+v", repo.metrics)
	}

	if _, created := capture(req); created || p.calls != 1 {
		t.Errorf("harus dipakai ulang: created=%v calls=%d", created, p.calls)
	}

	snap.CapturedAt = time.Now().Add(-dedupWindow - time.Minute)
	if _, created := capture(req); !created || p.calls != 2 {
		t.Errorf("snapshot basi harus diambil ulang: created=%v calls=%d", created, p.calls)
	}

	// Rentang berbeda adalah kunci berbeda; jam diabaikan.
	day := time.Date(2026, 11, 1, 15, 30, 0, 0, time.UTC)
	capture(CaptureRequest{Platform: provider.YouTube, From: day, To: day})
	capture(CaptureRequest{Platform: provider.YouTube, From: day.Add(time.Hour), To: day.Add(time.Hour)})
	if p.calls != 3 || p.query.From.Format(time.RFC3339) != "2026-11-01T00:00:00Z" || p.query.To.Format(time.RFC3339) != "2026-11-01T23:59:59Z" {
		t.Errorf("rentang salah: calls=%d %+v", p.calls, p.query)
	}
}

func TestCaptureFailures(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name        string
		user        string
		req         CaptureRequest
		providerErr error
		want        error
		wantCalls   int
	}{
		{"keyword orang lain", "user-b", CaptureRequest{Platform: provider.YouTube}, nil, repository.ErrNotFound, 0},
		{"platform tak dikenal", "user-a", CaptureRequest{Platform: "x"}, nil, provider.ErrUnknownProvider, 0},
		{"rentang terbalik", "user-a", CaptureRequest{Platform: provider.YouTube, From: now, To: now.AddDate(0, 0, -2)}, nil, ErrInvalidRange, 0},
		{"kuota habis", "user-a", CaptureRequest{Platform: provider.YouTube}, provider.ErrQuotaExceeded, provider.ErrQuotaExceeded, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &fakeProvider{err: tt.providerErr}
			svc, repo := newSnapshotTest(p)
			_, _, err := svc.Capture(context.Background(), tt.user, "kw-1", tt.req)
			if !errors.Is(err, tt.want) || p.calls != tt.wantCalls || len(repo.saved) != 0 {
				t.Errorf("err=%v calls=%d saved=%d", err, p.calls, len(repo.saved))
			}
		})
	}
}

func TestPurgeExpired(t *testing.T) {
	svc, repo := newSnapshotTest(&fakeProvider{})
	if _, err := svc.PurgeExpired(context.Background()); err != nil {
		t.Fatal(err)
	}
	age := time.Since(repo.before)
	if repo.purged != provider.YouTube || age < youtubeRetention || age > youtubeRetention+time.Minute {
		t.Errorf("purge salah: %q umur %v", repo.purged, age)
	}
}
