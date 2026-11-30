package provider

import (
	"context"
	"os"
	"testing"

	"github.com/joho/godotenv"
)

// Uji manual terhadap API asli; memakai 1 search.list dan 1 unit videos.list.
// Jalankan dari backend/ dengan YOUTUBE_LIVE=1:
//
//	go test ./internal/provider -run YouTubeLive -v -count=1
func TestYouTubeLive(t *testing.T) {
	if os.Getenv("YOUTUBE_LIVE") != "1" {
		t.Skip("set YOUTUBE_LIVE=1 untuk memakai API asli")
	}
	_ = godotenv.Load("../../.env")
	p, err := NewYouTube(os.Getenv("YOUTUBE_API_KEY"), nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := p.FetchTrend(context.Background(), TrendQuery{Term: "kopi", Region: "ID"})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("params: %v", res.Params)
	t.Logf("raw: %d byte", len(res.Raw))
	for _, m := range res.Metrics {
		if m.Value == nil {
			t.Logf("%s: null", m.Name)
			continue
		}
		t.Logf("%s: %.0f", m.Name, *m.Value)
	}
}
