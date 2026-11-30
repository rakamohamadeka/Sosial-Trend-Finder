package provider

import (
	"context"
	"os"
	"testing"

	"github.com/joho/godotenv"
)

// Uji manual terhadap API asli; 2 request. Jalankan dari backend/ dengan WIKIPEDIA_LIVE=1:
//
//	go test ./internal/provider -run WikipediaLive -v -count=1
func TestWikipediaLive(t *testing.T) {
	if os.Getenv("WIKIPEDIA_LIVE") != "1" {
		t.Skip("set WIKIPEDIA_LIVE=1 untuk memakai API asli")
	}
	_ = godotenv.Load("../../.env")
	p, err := NewWikipedia(os.Getenv("WIKIPEDIA_CONTACT"), nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := p.FetchTrend(context.Background(), TrendQuery{Term: "kopi", Region: "ID"})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("params: %v", res.Params)
	t.Logf("titik data: %d", len(res.Metrics))
	for _, m := range res.Metrics {
		if m.Value != nil {
			t.Logf("%s: %.0f", m.ObservedAt.Format("2006-01-02"), *m.Value)
		}
	}
	if len(res.Metrics) == 0 {
		t.Error("tidak ada data; periksa judul artikel dan bentuk respons")
	}
}

// Dijalankan dengan WIKIPEDIA_LIVE=1; maksimal 2 request per keyword:
//
//	go test ./internal/provider -run WikipediaRelatedLive -v -count=1
func TestWikipediaRelatedLive(t *testing.T) {
	if os.Getenv("WIKIPEDIA_LIVE") != "1" {
		t.Skip("set WIKIPEDIA_LIVE=1 untuk memakai API asli")
	}
	_ = godotenv.Load("../../.env")
	p, err := NewWikipedia(os.Getenv("WIKIPEDIA_CONTACT"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, term := range []string{"kopi", "skincare", "mobil listrik", "mager"} {
		related, err := p.FetchRelated(context.Background(), TrendQuery{Term: term, Region: "ID"})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%q: %d hasil", term, len(related))
		for _, r := range related {
			t.Logf("  %.2f %s", *r.Score, r.Term)
		}
	}
}
