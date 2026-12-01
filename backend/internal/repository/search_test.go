package repository

import (
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DryRun: SQL dibangun tanpa koneksi database.
func TestSearchQueriesFilterByOwner(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost"}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	sql := db.ToSQL(func(tx *gorm.DB) *gorm.DB {
		var rows []Search
		return searchScope(tx, "user-a").Where("h.job_id = ?", "job-1").Limit(1).Scan(&rows)
	})
	for _, want := range []string{"h.user_id = 'user-a'", "j.user_id = h.user_id", "k.user_id = h.user_id", "h.job_id = 'job-1'"} {
		if !strings.Contains(sql, want) {
			t.Errorf("SQL tanpa %q: %s", want, sql)
		}
	}
}
