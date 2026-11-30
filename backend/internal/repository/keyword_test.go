package repository

import (
	"context"
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DryRun: SQL dibangun tanpa koneksi database.
func TestKeywordQueriesFilterByOwner(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost"}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	var queries []string
	err = db.Callback().Query().After("gorm:query").Register("capture", func(tx *gorm.DB) {
		queries = append(queries, tx.Statement.SQL.String())
	})
	if err != nil {
		t.Fatal(err)
	}

	repo := NewKeywordRepository(db)
	_, _, _ = repo.List(context.Background(), "user-a", 10, 0)
	_, _ = repo.FindByID(context.Background(), "user-a", "kw-1")

	if len(queries) != 3 {
		t.Fatalf("jumlah query = %d, ingin 3: %v", len(queries), queries)
	}
	for _, q := range queries {
		if !strings.Contains(q, "user_id = $") {
			t.Errorf("query tanpa filter pemilik: %s", q)
		}
	}
}
