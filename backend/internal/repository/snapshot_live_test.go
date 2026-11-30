package repository_test

import (
	"context"
	"os"
	"net/http"
	"testing"

	"github.com/joho/godotenv"

	"github.com/rakamohamadeka/social-trend-finder/backend/internal/model"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/pkg/database"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/provider"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/repository"
	"github.com/rakamohamadeka/social-trend-finder/backend/internal/service"
)

// Uji manual yang MENULIS ke database asli (keyword "kopi" dan satu snapshot per platform
// milik SNAPSHOT_USER_ID). Jalankan dari backend/ dengan SNAPSHOT_LIVE=1 dan
// SNAPSHOT_USER_ID=<uuid>. Wikipedia saja secara bawaan; tambah YOUTUBE_LIVE=1 untuk
// YouTube (1 search.list + 1 unit videos.list bila belum ada snapshot segar):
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
	providers := []provider.TrendProvider{wiki}
	var youtubeCalls []string // endpoint yang benar-benar dipanggil, untuk mengukur kuota
	if os.Getenv("YOUTUBE_LIVE") == "1" {
		yt, err := provider.NewYouTube(os.Getenv("YOUTUBE_API_KEY"), &http.Client{
			Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
				youtubeCalls = append(youtubeCalls, r.URL.Path)
				return http.DefaultTransport.RoundTrip(r)
			}),
		})
		if err != nil {
			t.Fatal(err)
		}
		providers = append(providers, yt)
	}
	registry, err := provider.NewRegistry(providers...)
	if err != nil {
		t.Fatal(err)
	}
	kw := model.Keyword{UserID: userID, Term: "kopi", Region: "ID"}
	if err := db.Where(&kw).FirstOrCreate(&kw).Error; err != nil {
		t.Fatal(err)
	}

	svc := service.NewSnapshotService(repository.NewKeywordRepository(db), repository.NewSnapshotRepository(db), registry)
	for _, p := range providers {
		var ids []string
		for i := range 2 {
			snap, created, err := svc.Capture(context.Background(), userID, kw.ID, service.CaptureRequest{Platform: p.Name()})
			if err != nil {
				t.Fatal(err)
			}
			var metrics []model.TrendMetric
			if err := db.Where("user_id = ? AND snapshot_id = ?", userID, snap.ID).Find(&metrics).Error; err != nil {
				t.Fatal(err)
			}
			t.Logf("%s panggilan %d: snapshot %s created=%v metrik=%d diambil=%s", p.Name(), i+1, snap.ID, created, len(metrics), snap.CapturedAt.Format("2006-01-02 15:04"))
			if i == 0 && p.Name() == provider.YouTube {
				for _, m := range metrics {
					if m.Value != nil {
						t.Logf("  %s: %.0f", m.Name, *m.Value)
					}
				}
			}
			if i == 1 && created {
				t.Error("panggilan kedua seharusnya memakai ulang snapshot")
			}
			ids = append(ids, snap.ID)
		}
		if ids[0] != ids[1] {
			t.Errorf("%s: snapshot berbeda: %v", p.Name(), ids)
		}
	}
	t.Logf("request YouTube: %d %v", len(youtubeCalls), youtubeCalls)
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Uji manual yang MENULIS ke database asli (related keywords "kopi" milik SNAPSHOT_USER_ID,
// menggantikan daftar lama). Jalankan dari backend/ dengan RELATED_LIVE=1:
//
//	go test ./internal/repository -run RelatedLive -v -count=1
func TestRelatedLive(t *testing.T) {
	if os.Getenv("RELATED_LIVE") != "1" {
		t.Skip("set RELATED_LIVE=1 untuk menulis ke database asli")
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

	svc := service.NewRelatedService(repository.NewKeywordRepository(db), repository.NewRelatedRepository(db), registry)
	for i := range 2 {
		rows, refreshed, err := svc.Refresh(context.Background(), userID, kw.ID)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("panggilan %d: refreshed=%v jumlah=%d", i+1, refreshed, len(rows))
		for _, r := range rows {
			t.Logf("  %s %s", r.ID, r.Term)
		}
		if len(rows) == 0 || (i == 1 && refreshed) {
			t.Error("harus ada hasil, dan panggilan kedua memakai ulang")
		}
	}
}
