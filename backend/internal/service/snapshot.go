package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/provider"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
)

const (
	// dedupWindow: dalam jendela ini snapshot yang sama dipakai ulang tanpa memanggil provider.
	dedupWindow = 24 * time.Hour
	// Batas kebijakan YouTube 30 hari; disisakan satu hari untuk jeda pembersihan.
	youtubeRetention = 29 * 24 * time.Hour
)

// ErrInvalidRange berarti From setelah To.
var ErrInvalidRange = errors.New("rentang waktu tidak valid")

// CaptureRequest adalah permintaan snapshot. From/To opsional, berketelitian hari (UTC, inklusif).
type CaptureRequest struct {
	Platform string
	From, To time.Time
}

type SnapshotService struct {
	keywords  repository.KeywordRepository
	snapshots repository.SnapshotRepository
	providers provider.Registry
}

func NewSnapshotService(k repository.KeywordRepository, s repository.SnapshotRepository, p provider.Registry) *SnapshotService {
	return &SnapshotService{keywords: k, snapshots: s, providers: p}
}

// Capture mengembalikan snapshot untuk keyword milik userID. created = false berarti
// snapshot yang masih segar dipakai ulang. Keyword orang lain: repository.ErrNotFound.
func (s *SnapshotService) Capture(ctx context.Context, userID, keywordID string, req CaptureRequest) (*model.TrendSnapshot, bool, error) {
	from, to, label, err := dayRange(req.From, req.To)
	if err != nil {
		return nil, false, err
	}
	kw, err := s.keywords.FindByID(ctx, userID, keywordID)
	if err != nil {
		return nil, false, err
	}
	p, err := s.providers.Get(req.Platform)
	if err != nil {
		return nil, false, err
	}
	platformID, err := s.snapshots.PlatformID(ctx, req.Platform)
	if err != nil {
		return nil, false, fmt.Errorf("platform %q: %w", req.Platform, err)
	}

	key := repository.SnapshotKey{UserID: userID, KeywordID: kw.ID, PlatformID: platformID, Range: label}
	since := time.Now().Add(-dedupWindow)
	// Dicek sebelum memanggil provider agar kuota tidak terpakai.
	existing, err := s.snapshots.FindFresh(ctx, key, since)
	if err == nil {
		return existing, false, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, false, err
	}

	res, err := p.FetchTrend(ctx, provider.TrendQuery{Term: kw.Term, Region: kw.Region, From: from, To: to})
	if err != nil {
		return nil, false, err
	}

	params := maps.Clone(res.Params)
	if params == nil {
		params = map[string]any{}
	}
	params["term"], params["region"], params[repository.RangeParam] = kw.Term, kw.Region, label
	encoded, err := json.Marshal(params)
	if err != nil {
		return nil, false, fmt.Errorf("encode query params: %w", err)
	}

	snap := &model.TrendSnapshot{
		UserID: userID, KeywordID: kw.ID, PlatformID: platformID, Region: kw.Region,
		QueryParams: encoded, RawData: res.Raw, CapturedAt: res.CapturedAt,
	}
	metrics := make([]model.TrendMetric, len(res.Metrics))
	for i, m := range res.Metrics {
		metrics[i] = model.TrendMetric{
			UserID: userID, KeywordID: kw.ID,
			Name: m.Name, Value: m.Value, ObservedAt: m.ObservedAt,
		}
		if m.Label != "" {
			metrics[i].Label = &m.Label
		}
	}
	return s.snapshots.Save(ctx, key, since, snap, metrics)
}

// PurgeExpired menghapus data YouTube yang melewati batas penyimpanan.
func (s *SnapshotService) PurgeExpired(ctx context.Context) (int64, error) {
	return s.snapshots.DeleteOlderThan(ctx, provider.YouTube, time.Now().Add(-youtubeRetention))
}

// dayRange membulatkan rentang ke hari penuh dan membuat labelnya. Nilai nol tetap nol
// (bawaan provider), sehingga label rentang bawaan tidak berubah dari waktu ke waktu.
func dayRange(from, to time.Time) (time.Time, time.Time, string, error) {
	const day = 24 * time.Hour
	var a, b string
	if !from.IsZero() {
		from = from.UTC().Truncate(day)
		a = from.Format(time.DateOnly)
	}
	if !to.IsZero() {
		to = to.UTC().Truncate(day).Add(day - time.Second)
		b = to.Format(time.DateOnly)
	}
	if a != "" && b != "" && from.After(to) {
		return from, to, "", ErrInvalidRange
	}
	if a == "" && b == "" {
		return from, to, "default", nil
	}
	return from, to, a + "/" + b, nil
}
