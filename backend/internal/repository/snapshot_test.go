package repository

import (
	"context"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DryRun: SQL dibangun tanpa koneksi database.
func TestSnapshotQueries(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost"}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true, SkipDefaultTransaction: true})
	if err != nil {
		t.Fatal(err)
	}
	var sql string
	capture := func(tx *gorm.DB) { sql = tx.Statement.SQL.String() }
	if err := db.Callback().Query().After("gorm:query").Register("capture", capture); err != nil {
		t.Fatal(err)
	}
	if err := db.Callback().Delete().After("gorm:delete").Register("capture", capture); err != nil {
		t.Fatal(err)
	}
	repo := NewSnapshotRepository(db)

	_, _ = repo.FindFresh(context.Background(), SnapshotKey{"user-a", "kw-1", 1, "default"}, time.Now())
	for _, want := range []string{"user_id = $", "keyword_id = $", "platform_id = $", "requested_range", "captured_at > $"} {
		if !strings.Contains(sql, want) {
			t.Errorf("FindFresh tanpa %q: %s", want, sql)
		}
	}

	sql = ""
	_, _ = repo.DeleteOlderThan(context.Background(), "youtube", time.Now())
	for _, want := range []string{"DELETE FROM", "code = $", "captured_at < $"} {
		if !strings.Contains(sql, want) {
			t.Errorf("DeleteOlderThan tanpa %q: %s", want, sql)
		}
	}
}
