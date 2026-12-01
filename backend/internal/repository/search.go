package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
)

const jobFetchTrend = "fetch_trend"

// NewSearch adalah pencarian yang sudah divalidasi service.
type NewSearch struct {
	UserID     string
	Term       string
	Region     string
	Platform   string
	PlatformID int16
	TimeRange  string
}

// Search adalah status satu pencarian milik pengguna.
type Search struct {
	JobID     string    `json:"job_id"`
	Status    string    `json:"status"`
	KeywordID string    `json:"keyword_id"`
	Term      string    `json:"term"`
	Platform  string    `json:"platform"`
	TimeRange string    `json:"time_range"`
	CreatedAt time.Time `json:"created_at"`
}

type SearchRepository interface {
	// PlatformID mengembalikan ErrNotFound bila platform tidak ada atau nonaktif.
	PlatformID(ctx context.Context, code string) (int16, error)
	// Create membuat keyword (bila belum ada), job, dan riwayat dalam satu transaksi.
	// Bila job yang sama masih pending/running, job itu dikembalikan tanpa menulis job baru.
	Create(ctx context.Context, s NewSearch) (jobID, status string, err error)
	FindByJobID(ctx context.Context, userID, jobID string) (*Search, error)
	// List mengembalikan satu halaman riwayat milik userID beserta jumlah totalnya.
	// JobID dan Status kosong bila job-nya sudah dihapus.
	List(ctx context.Context, userID string, limit, offset int) ([]Search, int64, error)
}

type searchRepository struct{ db *gorm.DB }

func NewSearchRepository(db *gorm.DB) SearchRepository {
	return &searchRepository{db: db}
}

func (r *searchRepository) PlatformID(ctx context.Context, code string) (int16, error) {
	return platformID(r.db.WithContext(ctx), code)
}

func (r *searchRepository) Create(ctx context.Context, s NewSearch) (string, string, error) {
	var jobID, status string
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		kw := model.Keyword{UserID: s.UserID, Term: s.Term, Region: s.Region}
		// Upsert ini juga mengunci baris keyword sampai commit, sehingga dua request
		// bersamaan untuk keyword yang sama diproses bergantian.
		err := tx.Clauses(
			clause.OnConflict{
				Columns:   []clause.Column{{Name: "user_id"}, {Name: "term"}, {Name: "region"}},
				DoUpdates: clause.AssignmentColumns([]string{"updated_at"}),
			},
			clause.Returning{},
		).Create(&kw).Error
		if err != nil {
			return fmt.Errorf("upsert keyword: %w", err)
		}

		active, err := takeSearch(searchScope(tx, s.UserID).
			Where("h.keyword_id = ? AND h.platform_id = ? AND h.time_range = ?", kw.ID, s.PlatformID, s.TimeRange).
			Where("j.status IN ?", []string{"pending", "running"}))
		if err == nil {
			jobID, status = active.JobID, active.Status
			return nil
		}
		if !errors.Is(err, ErrNotFound) {
			return err
		}

		payload, err := json.Marshal(map[string]string{
			"keyword_id": kw.ID, "platform": s.Platform, "time_range": s.TimeRange,
		})
		if err != nil {
			return fmt.Errorf("encode payload: %w", err)
		}
		job := model.SearchJob{UserID: s.UserID, Type: jobFetchTrend, Payload: payload}
		if err := tx.Create(&job).Error; err != nil {
			return fmt.Errorf("create search job: %w", err)
		}
		history := model.SearchHistory{
			UserID: s.UserID, KeywordID: kw.ID, PlatformID: s.PlatformID,
			JobID: &job.ID, TimeRange: s.TimeRange,
		}
		if err := tx.Create(&history).Error; err != nil {
			return fmt.Errorf("create search history: %w", err)
		}
		jobID, status = job.ID, job.Status
		return nil
	})
	if err != nil {
		return "", "", fmt.Errorf("create search: %w", err)
	}
	return jobID, status, nil
}

// searchScope menggabungkan riwayat dengan job-nya, hanya milik userID.
// LEFT JOIN agar riwayat tetap ada setelah job dibersihkan.
func searchScope(db *gorm.DB, userID string) *gorm.DB {
	return db.Table("search_histories AS h").
		Select("COALESCE(j.id::text, '') AS job_id, COALESCE(j.status, '') AS status, h.keyword_id, k.term, p.code AS platform, h.time_range, h.created_at").
		Joins("LEFT JOIN search_jobs j ON j.id = h.job_id AND j.user_id = h.user_id").
		Joins("JOIN keywords k ON k.id = h.keyword_id AND k.user_id = h.user_id").
		Joins("JOIN platforms p ON p.id = h.platform_id").
		Where("h.user_id = ?", userID)
}

// takeSearch mengembalikan baris pertama query, atau ErrNotFound.
func takeSearch(db *gorm.DB) (*Search, error) {
	var rows []Search
	if err := db.Limit(1).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("find search: %w", err)
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return &rows[0], nil
}

func (r *searchRepository) List(ctx context.Context, userID string, limit, offset int) ([]Search, int64, error) {
	db := r.db.WithContext(ctx)

	var total int64
	if err := db.Model(&model.SearchHistory{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count search histories: %w", err)
	}

	items := []Search{} // slice kosong, bukan null di JSON
	err := searchScope(db, userID).
		Order("h.created_at DESC, h.id").
		Limit(limit).Offset(offset).
		Scan(&items).Error
	if err != nil {
		return nil, 0, fmt.Errorf("list search histories: %w", err)
	}
	return items, total, nil
}

func (r *searchRepository) FindByJobID(ctx context.Context, userID, jobID string) (*Search, error) {
	return takeSearch(searchScope(r.db.WithContext(ctx), userID).Where("h.job_id = ?", jobID))
}
