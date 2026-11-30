// Package provider berisi adapter sumber data eksternal di balik TrendProvider.
package provider

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// Error yang bisa dibedakan pemanggil dengan errors.Is.
var (
	ErrQuotaExceeded = errors.New("provider quota exceeded") // jangan coba lagi sampai kuota direset
	ErrRateLimited   = errors.New("provider rate limited")   // coba lagi dengan jeda
	ErrTimeout       = errors.New("provider timeout")
	ErrNotSupported  = errors.New("not supported by provider")
)

// Kode platform; harus sama dengan seed tabel platforms (migration 000002).
const (
	YouTube      = "youtube"
	Wikipedia    = "wikipedia"
	GoogleTrends = "google_trends"
)

// TrendProvider mengambil tren satu keyword dari satu platform.
type TrendProvider interface {
	// Name mengembalikan kode platform.
	Name() string
	// FetchTrend mengembalikan Metrics kosong, bukan error, bila data tidak ditemukan.
	FetchTrend(ctx context.Context, q TrendQuery) (*TrendResult, error)
	FetchRelated(ctx context.Context, q TrendQuery) ([]RelatedKeyword, error)
}

// TrendQuery adalah permintaan untuk satu keyword. Term wajib diisi.
type TrendQuery struct {
	Term   string
	Region string // mis. "ID"
	From   time.Time
	To     time.Time
}

// TrendResult menjadi satu baris trend_snapshots beserta baris trend_metrics-nya.
type TrendResult struct {
	Params     map[string]any  // query_params: yang benar-benar dipakai, mis. judul artikel
	Raw        json.RawMessage // raw_data: wajib JSON valid, juga saat hasil kosong
	CapturedAt time.Time
	Metrics    []Metric
}

// Metric adalah satu baris trend_metrics.
type Metric struct {
	Name       string
	Value      *float64 // nil = NULL
	Label      string   // kosong = NULL
	ObservedAt time.Time
}

// RelatedKeyword adalah satu baris related_keywords.
type RelatedKeyword struct {
	Term   string
	Score  *float64
	Source string
}
