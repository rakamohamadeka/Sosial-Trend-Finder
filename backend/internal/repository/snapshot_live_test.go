package repository_test

import (
	"context"
	"os"
	"testing"

	"github.com/joho/godotenv"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/pkg/database"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/provider"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/service"
)

// Uji manual yang MENULIS ke database asli (keyword "kopi" dan satu snapshot Wikipedia
// milik SNAPSHOT_USER_ID). Tidak memakai kuota YouTube. Jalankan dari backend/ dengan
// SNAPSHOT_LIVE=1 dan SNAPSHOT_USER_ID=<uuid>:
//
//	go test ./internal/repository -run SnapshotLive -v -count=1
func TestSnapshotLive(t *testing.T) {
	if os.Getenv("SNAPSHOT_LIVE") != "1" {
		t.Skip("set SNAPSHOT_LIVE=1 untuk menulis ke database asli")
	}
	_ = godotenv.Load("../../.env")
	userID := os.Getenv("SNAPSHOT_USER_ID")
	if userID == "" {
		t.Fatal("SNAPSHOT_USER_ID kosong")
	}
	db, err := database.New(os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	wiki, err := provider.NewWikipedia(os.Getenv("WIKIPEDIA_CONTACT"), nil)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := provider.NewRegistry(wiki)
	if err != nil {
		t.Fatal(err)
	}
	kw := model.Keyword{UserID: userID, Term: "kopi", Region: "ID"}
	if err := db.Where(&kw).FirstOrCreate(&kw).Error; err != nil {
		t.Fatal(err)
	}

	svc := service.NewSnapshotService(repository.NewKeywordRepository(db), repository.NewSnapshotRepository(db), registry)
	var ids []string
	for i := range 2 {
		snap, created, err := svc.Capture(context.Background(), userID, kw.ID, service.CaptureRequest{Platform: provider.Wikipedia})
		if err != nil {
			t.Fatal(err)
		}
		var n int64
		if err := db.Model(&model.TrendMetric{}).Where("user_id = ? AND snapshot_id = ?", userID, snap.ID).Count(&n).Error; err != nil {
			t.Fatal(err)
		}
		t.Logf("panggilan %d: snapshot %s created=%v metrik=%d params=%s", i+1, snap.ID, created, n, snap.QueryParams)
		if i == 1 && created {
			t.Error("panggilan kedua seharusnya memakai ulang snapshot")
		}
		ids = append(ids, snap.ID)
	}
	if ids[0] != ids[1] {
		t.Errorf("snapshot berbeda: %v", ids)
	}
}
