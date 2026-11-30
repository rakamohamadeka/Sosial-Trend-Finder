package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
)

type RelatedRepository interface {
	// PlatformID mengembalikan ErrNotFound bila platform tidak ada atau nonaktif.
	PlatformID(ctx context.Context, code string) (int16, error)
	// FindFresh mengembalikan related keyword sejak since, urut skor; kosong bila tidak ada.
	FindFresh(ctx context.Context, userID, keywordID string, platformID int16, since time.Time) ([]model.RelatedKeyword, error)
	// Replace mengganti daftar lama dengan rows dalam satu transaksi. Bila daftar segar
	// sudah ada, tidak ada yang ditulis; yang lama dikembalikan dengan replaced = false.
	Replace(ctx context.Context, userID, keywordID string, platformID int16, since time.Time, rows []model.RelatedKeyword) (saved []model.RelatedKeyword, replaced bool, err error)
}

type relatedRepository struct{ db *gorm.DB }

func NewRelatedRepository(db *gorm.DB) RelatedRepository {
	return &relatedRepository{db: db}
}

func (r *relatedRepository) PlatformID(ctx context.Context, code string) (int16, error) {
	return platformID(r.db.WithContext(ctx), code)
}

func (r *relatedRepository) FindFresh(ctx context.Context, userID, keywordID string, platformID int16, since time.Time) ([]model.RelatedKeyword, error) {
	return findRelated(r.db.WithContext(ctx), userID, keywordID, platformID, since)
}

func relatedScope(db *gorm.DB, userID, keywordID string, platformID int16) *gorm.DB {
	return db.Where("user_id = ? AND keyword_id = ? AND platform_id = ?", userID, keywordID, platformID)
}

func findRelated(db *gorm.DB, userID, keywordID string, platformID int16, since time.Time) ([]model.RelatedKeyword, error) {
	var rows []model.RelatedKeyword
	err := relatedScope(db, userID, keywordID, platformID).
		Where("captured_at > ?", since).
		Order("score DESC NULLS LAST, term").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("find related keywords: %w", err)
	}
	return rows, nil
}

func (r *relatedRepository) Replace(ctx context.Context, userID, keywordID string, platformID int16, since time.Time, rows []model.RelatedKeyword) ([]model.RelatedKeyword, bool, error) {
	saved, replaced := rows, false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Lock dilepas saat transaksi selesai, jadi aman di transaction pooler.
		lock := fmt.Sprintf("related:%s:%s:%d", userID, keywordID, platformID)
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", lock).Error; err != nil {
			return fmt.Errorf("lock related keywords: %w", err)
		}
		existing, err := findRelated(tx, userID, keywordID, platformID, since)
		if err != nil {
			return err
		}
		if len(existing) > 0 {
			saved = existing
			return nil
		}
		if err := relatedScope(tx, userID, keywordID, platformID).Delete(&model.RelatedKeyword{}).Error; err != nil {
			return fmt.Errorf("delete related keywords: %w", err)
		}
		if len(rows) > 0 {
			if err := tx.Create(&rows).Error; err != nil {
				return fmt.Errorf("create related keywords: %w", err)
			}
		}
		replaced = true
		return nil
	})
	if err != nil {
		return nil, false, fmt.Errorf("replace related keywords: %w", err)
	}
	return saved, replaced, nil
}
