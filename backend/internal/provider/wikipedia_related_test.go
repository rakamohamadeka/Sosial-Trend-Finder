package provider

import (
	"context"
	"net/http"
	"testing"
)

func TestWikipediaFetchRelated(t *testing.T) {
	tests := []struct {
		name, open, search string
		want               []string
		wantErr            bool
		calls              int
	}{
		{"hasil, artikel asal dibuang", openBody, `{"query":{"search":[{"title":"AC/DC band?"},{"title":"Rock"},{"title":"Metal"}]}}`, []string{"Rock", "Metal"}, false, 2},
		{"tanpa artikel", emptyOpen, "", nil, false, 1},
		{"tidak ada yang mirip", openBody, `{"query":{"search":[]}}`, nil, false, 2},
		{"error API berstatus 200", openBody, `{"error":{"code":"x"}}`, nil, true, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			p := newTestWikipedia(t, func(r *http.Request) (*http.Response, error) {
				calls++
				if r.URL.Query().Get("action") == "opensearch" {
					return reply(200, tt.open), nil
				}
				if got := r.URL.Query().Get("srsearch"); got != "morelike:AC/DC band?" {
					t.Errorf("srsearch = %q", got)
				}
				return reply(200, tt.search), nil
			})
			got, err := p.FetchRelated(context.Background(), TrendQuery{Term: "acdc"})
			if (err != nil) != tt.wantErr || calls != tt.calls || len(got) != len(tt.want) {
				t.Fatalf("got=%v err=%v calls=%d", got, err, calls)
			}
			for i, r := range got {
				if r.Term != tt.want[i] || *r.Score != 1/float64(i+1) || r.Source != SourceWikipediaMorelike {
					t.Errorf("hasil %d = %+v", i, r)
				}
			}
		})
	}
}
