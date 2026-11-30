package provider

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

const testContact = "kontak@contoh.invalid"

const (
	openBody  = `["x",["AC/DC band?"],[""],["https://id.wikipedia.org/wiki/x"]]`
	emptyOpen = `["x",[],[],[]]`
)

func newTestWikipedia(t *testing.T, rt roundTrip) *WikipediaProvider {
	t.Helper()
	p, err := NewWikipedia(testContact, &http.Client{Transport: rt})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestWikipediaFetchTrend(t *testing.T) {
	var sent []time.Time
	p := newTestWikipedia(t, func(r *http.Request) (*http.Response, error) {
		sent = append(sent, time.Now())
		if ua := r.Header.Get("User-Agent"); !strings.Contains(ua, testContact) {
			t.Errorf("User-Agent = %q", ua)
		}
		if r.URL.Host == "id.wikipedia.org" {
			q := r.URL.Query()
			if q.Get("search") != "acdc" || q.Get("redirects") != "resolve" || q.Get("limit") != "1" {
				t.Errorf("query = %v", q)
			}
			return reply(200, openBody), nil
		}
		want := "/api/rest_v1/metrics/pageviews/per-article/id.wikipedia/all-access/user/AC%2FDC_band%3F/daily/20251210/20260108"
		if got := r.URL.EscapedPath(); got != want {
			t.Errorf("path = %s", got)
		}
		return reply(200, `{"items":[{"timestamp":"2026010100","views":12},{"timestamp":"2026010300","views":5}]}`), nil
	})

	res, err := p.FetchTrend(context.Background(), TrendQuery{Term: " acdc ", To: time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Metrics) != 2 {
		t.Fatalf("metrics = %v", res.Metrics)
	}
	m := res.Metrics[1]
	if m.Name != "pageviews" || m.Value == nil || *m.Value != 5 || !m.ObservedAt.Equal(time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("metric = %+v", m)
	}
	if res.Params["article"] != "AC/DC band?" || res.Params["start"] != "20251210" {
		t.Errorf("params = %v", res.Params)
	}
	params, err := json.Marshal(res.Params)
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(res.Raw) || strings.Contains(string(res.Raw)+string(params), testContact) {
		t.Error("raw/params tidak valid atau memuat kontak")
	}
	if gap := sent[1].Sub(sent[0]); gap < wikipediaInterval-20*time.Millisecond {
		t.Errorf("jarak antar-request %v", gap)
	}
}

func TestWikipediaEmptyResult(t *testing.T) {
	tests := []struct {
		name, open string
		calls      int
	}{
		{"tidak ada artikel", emptyOpen, 1},
		{"pageviews 404", openBody, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			p := newTestWikipedia(t, func(r *http.Request) (*http.Response, error) {
				calls++
				if r.URL.Host == "id.wikipedia.org" {
					return reply(200, tt.open), nil
				}
				return reply(404, "bukan json"), nil
			})
			res, err := p.FetchTrend(context.Background(), TrendQuery{Term: "x", Region: "id"})
			if err != nil {
				t.Fatal(err)
			}
			if calls != tt.calls || len(res.Metrics) != 0 || !json.Valid(res.Raw) {
				t.Fatalf("calls = %d, res = %+v", calls, res)
			}
		})
	}
}

func TestWikipediaErrors(t *testing.T) {
	status := func(code int, body string) roundTrip {
		return func(*http.Request) (*http.Response, error) { return reply(code, body), nil }
	}
	tests := []struct {
		name string
		rt   roundTrip
		want error // nil = error lain, bukan salah satu sentinel
	}{
		{"429", status(429, ""), ErrRateLimited},
		{"timeout", func(*http.Request) (*http.Response, error) { return nil, context.DeadlineExceeded }, ErrTimeout},
		{"403", status(403, ""), nil},
		{"opensearch 404", status(404, ""), nil},
		{"error API berstatus 200", status(200, `{"error":{"code":"x"}}`), nil},
		{"pageviews rusak", func(r *http.Request) (*http.Response, error) {
			if r.URL.Host == "id.wikipedia.org" {
				return reply(200, openBody), nil
			}
			return reply(200, "<html>"), nil
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newTestWikipedia(t, tt.rt).FetchTrend(context.Background(), TrendQuery{Term: "x"})
			if err == nil {
				t.Fatal("harus error")
			}
			for _, s := range []error{ErrRateLimited, ErrTimeout} {
				if errors.Is(err, s) != (s == tt.want) {
					t.Errorf("errors.Is(%v, %v) = %v", err, s, errors.Is(err, s))
				}
			}
			if strings.Contains(err.Error(), testContact) {
				t.Errorf("error memuat kontak: %v", err)
			}
		})
	}
}

func TestWikipediaRetryAfter(t *testing.T) {
	calls := 0
	p := newTestWikipedia(t, func(*http.Request) (*http.Response, error) {
		calls++
		resp := reply(429, "")
		resp.Header.Set("Retry-After", "60")
		return resp, nil
	})
	for range 2 {
		if _, err := p.FetchTrend(context.Background(), TrendQuery{Term: "x"}); !errors.Is(err, ErrRateLimited) {
			t.Fatalf("err = %v", err)
		}
	}
	if calls != 1 || time.Until(p.blockedUntil) < 50*time.Second {
		t.Fatalf("calls = %d, blockedUntil = %v", calls, p.blockedUntil)
	}
}

func TestWikipediaGuards(t *testing.T) {
	if _, err := NewWikipedia(" ", nil); err == nil {
		t.Error("kontak kosong harus ditolak")
	}
	p := newTestWikipedia(t, func(*http.Request) (*http.Response, error) {
		t.Error("tidak boleh memanggil API")
		return reply(500, ""), nil
	})
	ctx := context.Background()
	if _, err := p.FetchTrend(ctx, TrendQuery{Term: " "}); err == nil {
		t.Error("term kosong harus ditolak")
	}
	if _, err := p.FetchTrend(ctx, TrendQuery{Term: "x", Region: "US"}); !errors.Is(err, ErrNotSupported) {
		t.Errorf("region: %v", err)
	}
	day := time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC)
	if _, err := p.FetchTrend(ctx, TrendQuery{Term: "x", From: day, To: day.AddDate(0, 0, -1)}); err == nil {
		t.Error("From setelah To harus ditolak")
	}
	if _, err := p.FetchRelated(ctx, TrendQuery{Term: " "}); err == nil {
		t.Error("related: term kosong harus ditolak")
	}
	if _, err := p.FetchRelated(ctx, TrendQuery{Term: "x", Region: "US"}); !errors.Is(err, ErrNotSupported) {
		t.Errorf("related region: %v", err)
	}
}
