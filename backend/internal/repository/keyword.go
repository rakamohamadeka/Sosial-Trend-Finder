package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
)

// ErrNotFound juga dipakai untuk data milik pengguna lain, agar keberadaannya tidak bocor.
var ErrNotFound = errors.New("data tidak ditemukan")

type KeywordRepository interface {
	// List mengembalikan satu halaman keyword milik userID beserta jumlah totalnya.
	// Batas limit ditentukan oleh pemanggil (service).
	List(ctx context.Context, userID string, limit, offset int) ([]model.Keyword, int64, error)
	FindByID(ctx context.Context, userID, id string) (*model.Keyword, error)
}

type keywordRepository struct{ db *gorm.DB }

func NewKeywordRepository(db *gorm.DB) KeywordRepository {
	return &keywordRepository{db: db}
}

func (r *keywordRepository) List(ctx context.Context, userID string, limit, offset int) ([]model.Keyword, int64, error) {
	db := r.db.WithContext(ctx)

	var total int64
	if err := db.Model(&model.Keyword{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count keywords: %w", err)
	}

	items := []model.Keyword{} // slice kosong, bukan null di JSON
	err := db.Where("user_id = ?", userID).
		Order("created_at DESC, id").
		Limit(limit).Offset(offset).
		Find(&items).Error
	if err != nil {
		return nil, 0, fmt.Errorf("list keywords: %w", err)
	}
	return items, total, nil
}

func (r *keywordRepository) FindByID(ctx context.Context, userID, id string) (*model.Keyword, error) {
	var k model.Keyword
	err := r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Take(&k).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find keyword: %w", err)
	}
	return &k, nil
}
