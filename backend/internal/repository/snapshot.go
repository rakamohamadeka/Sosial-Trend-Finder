package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
)

// RangeParam adalah kunci di query_params untuk rentang yang diminta, bagian dari kunci deduplikasi.
const RangeParam = "requested_range"

// SnapshotKey menentukan kapan dua pengambilan dianggap sama.
type SnapshotKey struct {
	UserID     string
	KeywordID  string
	PlatformID int16
	Range      string
}

type SnapshotRepository interface {
	// PlatformID mengembalikan ErrNotFound bila platform tidak ada atau nonaktif.
	PlatformID(ctx context.Context, code string) (int16, error)
	// FindFresh mengembalikan snapshot terbaru sejak since, atau ErrNotFound.
	FindFresh(ctx context.Context, key SnapshotKey, since time.Time) (*model.TrendSnapshot, error)
	// Save menyimpan snapshot dan metriknya dalam satu transaksi. Bila snapshot segar
	// sudah ada, tidak ada yang ditulis; yang lama dikembalikan dengan created = false.
	Save(ctx context.Context, key SnapshotKey, since time.Time, s *model.TrendSnapshot, metrics []model.TrendMetric) (saved *model.TrendSnapshot, created bool, err error)
	// DeleteOlderThan menghapus snapshot satu platform milik SEMUA pengguna (pemeliharaan
	// sistem; jangan dipanggil dari handler). Metrik ikut terhapus lewat cascade.
	DeleteOlderThan(ctx context.Context, platformCode string, before time.Time) (int64, error)
}

type snapshotRepository struct{ db *gorm.DB }

func NewSnapshotRepository(db *gorm.DB) SnapshotRepository {
	return &snapshotRepository{db: db}
}

func (r *snapshotRepository) PlatformID(ctx context.Context, code string) (int16, error) {
	return platformID(r.db.WithContext(ctx), code)
}

func platformID(db *gorm.DB, code string) (int16, error) {
	var p model.Platform
	err := db.Where("code = ? AND is_active", code).Take(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("find platform: %w", err)
	}
	return p.ID, nil
}

func (r *snapshotRepository) FindFresh(ctx context.Context, key SnapshotKey, since time.Time) (*model.TrendSnapshot, error) {
	return findFresh(r.db.WithContext(ctx), key, since)
}

func findFresh(db *gorm.DB, key SnapshotKey, since time.Time) (*model.TrendSnapshot, error) {
	var s model.TrendSnapshot
	err := db.Where("user_id = ? AND keyword_id = ? AND platform_id = ?", key.UserID, key.KeywordID, key.PlatformID).
		Where("query_params ->> '"+RangeParam+"' = ? AND captured_at > ?", key.Range, since).
		Order("captured_at DESC").
		Take(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find snapshot: %w", err)
	}
	return &s, nil
}

func (r *snapshotRepository) Save(ctx context.Context, key SnapshotKey, since time.Time, s *model.TrendSnapshot, metrics []model.TrendMetric) (*model.TrendSnapshot, bool, error) {
	saved, created := s, false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock dilepas saat transaksi selesai, jadi aman di transaction pooler.
		lock := fmt.Sprintf("snapshot:%s:%s:%d:%s", key.UserID, key.KeywordID, key.PlatformID, key.Range)
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", lock).Error; err != nil {
			return fmt.Errorf("lock snapshot: %w", err)
		}
		existing, err := findFresh(tx, key, since)
		if err == nil {
			saved = existing
			return nil
		}
		if !errors.Is(err, ErrNotFound) {
			return err
		}
		if err := tx.Create(s).Error; err != nil {
			return fmt.Errorf("create snapshot: %w", err)
		}
		if len(metrics) > 0 {
			for i := range metrics {
				metrics[i].SnapshotID = s.ID
			}
			if err := tx.CreateInBatches(metrics, 500).Error; err != nil {
				return fmt.Errorf("create metrics: %w", err)
			}
		}
		created = true
		return nil
	})
	if err != nil {
		return nil, false, fmt.Errorf("save snapshot: %w", err)
	}
	return saved, created, nil
}

func (r *snapshotRepository) DeleteOlderThan(ctx context.Context, platformCode string, before time.Time) (int64, error) {
	res := r.db.WithContext(ctx).
		Where("platform_id = (SELECT id FROM platforms WHERE code = ?) AND captured_at < ?", platformCode, before).
		Delete(&model.TrendSnapshot{})
	if res.Error != nil {
		return 0, fmt.Errorf("delete old snapshots: %w", res.Error)
	}
	return res.RowsAffected, nil
}
