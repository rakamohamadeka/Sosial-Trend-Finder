// Package model memetakan tabel dari backend/migrations. Schema hanya diubah lewat migration.
package model

import (
	"encoding/json"
	"time"
)

// Kolom UUID yang diisi database diberi default:gen_random_uuid() agar tidak dikirim saat kosong.
// JSONB memakai serializer:json karena simple protocol mengirim []byte sebagai bytea.

type Profile struct {
	ID        string    `gorm:"primaryKey" json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Platform struct {
	ID        int16 `gorm:"primaryKey"`
	Code      string
	Name      string
	IsActive  bool
	CreatedAt time.Time
}

type Keyword struct {
	ID        string    `gorm:"primaryKey;default:gen_random_uuid()" json:"id"`
	UserID    string    `json:"user_id"`
	Term      string    `json:"term"`
	Region    string    `gorm:"default:ID" json:"region"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SearchJob struct {
	ID          string `gorm:"primaryKey;default:gen_random_uuid()"`
	UserID      string
	Type        string
	Payload     json.RawMessage `gorm:"serializer:json;default:'{}'"`
	Status      string          `gorm:"default:pending"`
	Attempts    int
	MaxAttempts int       `gorm:"default:3"`
	RunAt       time.Time `gorm:"default:now()"`
	LockedAt    *time.Time
	LastError   *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type SearchHistory struct {
	ID         string `gorm:"primaryKey;default:gen_random_uuid()"`
	UserID     string
	KeywordID  string
	PlatformID int16
	JobID      *string
	TimeRange  string
	CreatedAt  time.Time
}

type TrendSnapshot struct {
	ID          string `gorm:"primaryKey;default:gen_random_uuid()"`
	UserID      string
	KeywordID   string
	PlatformID  int16
	Region      string
	QueryParams json.RawMessage `gorm:"serializer:json;default:'{}'"`
	RawData     json.RawMessage `gorm:"serializer:json"`
	CapturedAt  time.Time       `gorm:"default:now()"`
	CreatedAt   time.Time
}

type TrendMetric struct {
	ID         string `gorm:"primaryKey;default:gen_random_uuid()"`
	UserID     string
	KeywordID  string
	SnapshotID string
	Name       string
	Value      *float64
	Label      *string
	ObservedAt time.Time
	CreatedAt  time.Time
}

type RelatedKeyword struct {
	ID         string `gorm:"primaryKey;default:gen_random_uuid()"`
	UserID     string
	KeywordID  string
	PlatformID int16
	Term       string
	Score      *float64
	Source     string
	CapturedAt time.Time `gorm:"default:now()"`
	CreatedAt  time.Time
}

type AIAnalysis struct {
	ID               string `gorm:"primaryKey;default:gen_random_uuid()"`
	UserID           string
	KeywordID        string
	JobID            *string
	DataHash         string
	Model            string
	Result           json.RawMessage `gorm:"serializer:json"`
	PromptTokens     int
	CompletionTokens int
	CreatedAt        time.Time
}

// Ditulis eksplisit agar tidak bergantung pada aturan jamak GORM untuk "analysis".
func (AIAnalysis) TableName() string { return "ai_analyses" }
