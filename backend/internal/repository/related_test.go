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
func TestRelatedQueries(t *testing.T) {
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
	_, _ = NewRelatedRepository(db).FindFresh(context.Background(), "user-a", "kw-1", 2, time.Now())
	for _, want := range []string{"user_id = $", "keyword_id = $", "platform_id = $", "captured_at > $", "score DESC"} {
		if !strings.Contains(sql, want) {
			t.Errorf("FindFresh tanpa %q: %s", want, sql)
		}
	}
}
