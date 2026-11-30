package repository

import (
	"context"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
)

// Upsert tidak boleh menimpa created_at.
func TestProfileUpsertKeepsCreatedAt(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost"}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true})
	if err != nil {
		t.Fatal(err)
	}
	var sql string
	err = db.Callback().Create().After("gorm:create").Register("capture", func(tx *gorm.DB) {
		sql = tx.Statement.SQL.String()
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := NewProfileRepository(db).Upsert(context.Background(), &model.Profile{ID: "user-a"}); err != nil {
		t.Fatal(err)
	}

	_, update, found := strings.Cut(sql, "DO UPDATE SET")
	update, _, _ = strings.Cut(update, "RETURNING")
	if !found || !strings.Contains(update, `"email"`) || strings.Contains(update, "created_at") {
		t.Errorf("klausa update salah: %s", sql)
	}
}
