package provider

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

const testKey = "kunci-palsu"

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func reply(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
}

func newTestYouTube(t *testing.T, rt roundTrip) *YouTubeProvider {
	t.Helper()
	p, err := NewYouTube(testKey, &http.Client{Transport: rt})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

const searchBody = `{"items":[{"id":{"videoId":"a"}},{"id":{"videoId":"b"}}]}`

func TestYouTubeFetchTrend(t *testing.T) {
	calls := 0
	p := newTestYouTube(t, func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Header.Get("X-Goog-Api-Key") != testKey || strings.Contains(r.URL.String(), testKey) {
			t.Errorf("key harus di header saja: %s", r.URL)
		}
		q := r.URL.Query()
		if strings.HasSuffix(r.URL.Path, "/search") {
			want := map[string]string{
				"q": "kopi susu", "regionCode": "ID", "type": "video", "order": "viewCount",
				"relevanceLanguage": "id", "maxResults": "50",
				"publishedAfter": "2026-01-01T00:00:00Z", "publishedBefore": "2026-01-08T00:00:00Z",
			}
			for k, v := range want {
				if q.Get(k) != v {
					t.Errorf("%s = %q, want %q", k, q.Get(k), v)
				}
			}
			return reply(200, searchBody), nil
		}
		if q.Get("id") != "a,b" || q.Get("part") != "statistics" {
			t.Errorf("videos query = %v", q)
		}
		// Video kedua menyembunyikan likes; tidak ada yang punya komentar.
		return reply(200, `{"items":[{"statistics":{"viewCount":"100","likeCount":"7"}},{"statistics":{"viewCount":"50"}}]}`), nil
	})

	res, err := p.FetchTrend(context.Background(), TrendQuery{
		Term: " kopi susu ", To: time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d", calls)
	}
	got := map[string]any{}
	for _, m := range res.Metrics {
		if m.Value == nil {
			got[m.Name] = nil
		} else {
			got[m.Name] = *m.Value
		}
	}
	want := map[string]any{"video_count": 2.0, "total_views": 150.0, "total_likes": 7.0, "total_comments": nil}
	if len(got) != len(want) {
		t.Fatalf("metrics = %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %v, want %v", k, got[k], v)
		}
	}
	params, err := json.Marshal(res.Params)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(res.Raw) || strings.Contains(string(res.Raw)+string(params), testKey) {
		t.Fatal("raw/params tidak valid atau memuat key")
	}
}

func TestYouTubeEmptyResult(t *testing.T) {
	calls := 0
	p := newTestYouTube(t, func(*http.Request) (*http.Response, error) {
		calls++
		return reply(200, `{"items":[]}`), nil
	})
	res, err := p.FetchTrend(context.Background(), TrendQuery{Term: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 || len(res.Metrics) != 0 || !json.Valid(res.Raw) {
		t.Fatalf("calls = %d, res = %+v", calls, res)
	}
}

func TestYouTubeErrors(t *testing.T) {
	apiErr := func(status int, reason string) roundTrip {
		return func(*http.Request) (*http.Response, error) {
			return reply(status, `{"error":{"errors":[{"reason":"`+reason+`"}]}}`), nil
		}
	}
	tests := []struct {
		name string
		rt   roundTrip
		want error // nil = error lain, bukan salah satu sentinel
	}{
		{"kuota", apiErr(403, "quotaExceeded"), ErrQuotaExceeded},
		{"limit harian", apiErr(403, "dailyLimitExceeded"), ErrQuotaExceeded},
		{"rate limit", apiErr(403, "rateLimitExceeded"), ErrRateLimited},
		{"429 tanpa body", func(*http.Request) (*http.Response, error) { return reply(429, ""), nil }, ErrRateLimited},
		{"kuota di videos", func(r *http.Request) (*http.Response, error) {
			if strings.HasSuffix(r.URL.Path, "/search") {
				return reply(200, searchBody), nil
			}
			return apiErr(403, "quotaExceeded")(r)
		}, ErrQuotaExceeded},
		{"timeout", func(*http.Request) (*http.Response, error) { return nil, context.DeadlineExceeded }, ErrTimeout},
		{"key ditolak", apiErr(400, "badRequest"), nil},
		{"redirect", func(r *http.Request) (*http.Response, error) {
			if r.URL.Host != "www.googleapis.com" {
				t.Errorf("redirect diikuti ke %s", r.URL.Host)
			}
			resp := reply(302, "")
			resp.Header.Set("Location", "https://contoh.invalid/")
			return resp, nil
		}, nil},
		{"body rusak", func(*http.Request) (*http.Response, error) { return reply(200, "<html>"), nil }, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newTestYouTube(t, tt.rt).FetchTrend(context.Background(), TrendQuery{Term: "x"})
			if err == nil {
				t.Fatal("harus error")
			}
			for _, s := range []error{ErrQuotaExceeded, ErrRateLimited, ErrTimeout} {
				if errors.Is(err, s) != (s == tt.want) {
					t.Errorf("errors.Is(%v, %v) = %v", err, s, errors.Is(err, s))
				}
			}
			if strings.Contains(err.Error(), testKey) {
				t.Errorf("error memuat key: %v", err)
			}
		})
	}
}

func TestYouTubeClientTimeout(t *testing.T) {
	p, err := NewYouTube(testKey, &http.Client{
		Timeout: 10 * time.Millisecond,
		Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
			<-r.Context().Done()
			return nil, r.Context().Err()
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.FetchTrend(context.Background(), TrendQuery{Term: "x"}); !errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v, want ErrTimeout", err)
	}
}

func TestYouTubeGuards(t *testing.T) {
	if _, err := NewYouTube("", nil); err == nil {
		t.Error("key kosong harus ditolak")
	}
	p := newTestYouTube(t, func(*http.Request) (*http.Response, error) {
		t.Error("tidak boleh memanggil API")
		return reply(500, ""), nil
	})
	if _, err := p.FetchTrend(context.Background(), TrendQuery{Term: "  "}); err == nil {
		t.Error("term kosong harus ditolak")
	}
	if _, err := p.FetchRelated(context.Background(), TrendQuery{Term: "x"}); !errors.Is(err, ErrNotSupported) {
		t.Errorf("err = %v, want ErrNotSupported", err)
	}
}
