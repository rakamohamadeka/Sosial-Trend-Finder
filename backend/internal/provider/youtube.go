package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	youtubeBaseURL = "https://www.googleapis.com/youtube/v3/"
	// shortcut: satu halaman saja; tiap halaman tambahan memakan jatah 100 search.list/hari.
	youtubeMaxResults = 50
	youtubeWindow     = 7 * 24 * time.Hour
	youtubeTimeout    = 10 * time.Second
)

// YouTubeProvider mengambil tren keyword dari YouTube Data API v3.
type YouTubeProvider struct {
	apiKey string
	client http.Client
}

// NewYouTube membuat provider. client boleh nil.
func NewYouTube(apiKey string, client *http.Client) (*YouTubeProvider, error) {
	if apiKey == "" {
		return nil, errors.New("youtube: YOUTUBE_API_KEY kosong")
	}
	p := &YouTubeProvider{apiKey: apiKey}
	if client != nil {
		p.client = *client
	}
	if p.client.Timeout == 0 {
		p.client.Timeout = youtubeTimeout
	}
	// Header kustom ikut terbawa saat redirect lintas domain, jadi redirect tidak diikuti.
	p.client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return p, nil
}

// Name mengembalikan kode platform.
func (p *YouTubeProvider) Name() string { return YouTube }

// FetchRelated tidak didukung: keyword dari judul video termasuk data turunan (III.E.4.h).
func (p *YouTubeProvider) FetchRelated(context.Context, TrendQuery) ([]RelatedKeyword, error) {
	return nil, fmt.Errorf("youtube related: %w", ErrNotSupported)
}

// FetchTrend menjumlahkan statistik video teratas (menurut views) untuk q.Term.
// From/To menyaring tanggal terbit video (default 7 hari terakhir); angka statistik
// adalah total saat pengambilan, bukan perolehan selama rentang tersebut.
func (p *YouTubeProvider) FetchTrend(ctx context.Context, q TrendQuery) (*TrendResult, error) {
	term := strings.TrimSpace(q.Term)
	if term == "" {
		return nil, errors.New("youtube: term wajib diisi")
	}
	now := time.Now().UTC()
	if q.Region == "" {
		q.Region = "ID"
	}
	if q.To.IsZero() {
		q.To = now
	}
	if q.From.IsZero() {
		q.From = q.To.Add(-youtubeWindow)
	}

	params := map[string]string{
		"part":              "snippet",
		"type":              "video",
		"q":                 term,
		"regionCode":        q.Region,
		"relevanceLanguage": "id",
		"order":             "viewCount",
		"maxResults":        strconv.Itoa(youtubeMaxResults),
		"publishedAfter":    q.From.UTC().Format(time.RFC3339),
		"publishedBefore":   q.To.UTC().Format(time.RFC3339),
	}

	var search struct {
		Items []struct {
			ID struct {
				VideoID string `json:"videoId"`
			} `json:"id"`
		} `json:"items"`
	}
	searchRaw, err := p.get(ctx, "search", params, &search)
	if err != nil {
		return nil, err
	}

	res := &TrendResult{Params: make(map[string]any, len(params)), CapturedAt: now}
	for k, v := range params {
		res.Params[k] = v
	}
	raw := map[string]json.RawMessage{"search": searchRaw}

	ids := make([]string, 0, len(search.Items))
	for _, it := range search.Items {
		if it.ID.VideoID != "" {
			ids = append(ids, it.ID.VideoID)
		}
	}

	if len(ids) > 0 {
		var videos struct {
			Items []struct {
				Statistics map[string]string `json:"statistics"`
			} `json:"items"`
		}
		raw["videos"], err = p.get(ctx, "videos", map[string]string{"part": "statistics", "id": strings.Join(ids, ",")}, &videos)
		if err != nil {
			return nil, err
		}
		if n := float64(len(videos.Items)); n > 0 {
			res.Metrics = append(res.Metrics, Metric{Name: "video_count", Value: &n, ObservedAt: now})
			for _, m := range []struct{ name, field string }{
				{"total_views", "viewCount"},
				{"total_likes", "likeCount"},
				{"total_comments", "commentCount"},
			} {
				// Value tetap nil bila semua video menyembunyikan angkanya.
				var total *float64
				for _, v := range videos.Items {
					s, ok := v.Statistics[m.field]
					if !ok {
						continue
					}
					x, err := strconv.ParseFloat(s, 64)
					if err != nil {
						return nil, fmt.Errorf("youtube videos: parse %s: %w", m.field, err)
					}
					if total == nil {
						total = new(float64)
					}
					*total += x
				}
				res.Metrics = append(res.Metrics, Metric{Name: m.name, Value: total, ObservedAt: now})
			}
		}
	}

	if res.Raw, err = json.Marshal(raw); err != nil {
		return nil, fmt.Errorf("youtube: encode raw: %w", err)
	}
	return res, nil
}

// get memanggil satu endpoint, mengisi out, dan mengembalikan body mentah.
// API key hanya dikirim lewat header agar tidak muncul di URL atau pesan error.
func (p *YouTubeProvider) get(ctx context.Context, path string, params map[string]string, out any) (json.RawMessage, error) {
	query := url.Values{}
	for k, v := range params {
		query.Set(k, v)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, youtubeBaseURL+path+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("youtube %s: %w", path, err)
	}
	req.Header.Set("X-Goog-Api-Key", p.apiKey)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, transportError(YouTube, path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		return nil, transportError(YouTube, path, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, youtubeError(path, resp.StatusCode, body)
	}
	if err := json.Unmarshal(body, out); err != nil {
		return nil, fmt.Errorf("youtube %s: decode: %w", path, err)
	}
	return body, nil
}

func transportError(name, path string, err error) error {
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return fmt.Errorf("%s %s: %w: %w", name, path, ErrTimeout, err)
	}
	return fmt.Errorf("%s %s: %w", name, path, err)
}

// youtubeError hanya meneruskan status dan reason, bukan pesan dari server.
func youtubeError(path string, status int, body []byte) error {
	var e struct {
		Error struct {
			Errors []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	reason := ""
	if json.Unmarshal(body, &e) == nil && len(e.Error.Errors) > 0 {
		reason = e.Error.Errors[0].Reason
	}
	msg := fmt.Sprintf("youtube %s: status %d, reason %q", path, status, reason)
	switch {
	case reason == "quotaExceeded" || reason == "dailyLimitExceeded":
		return fmt.Errorf("%s: %w", msg, ErrQuotaExceeded)
	case status == http.StatusTooManyRequests || reason == "rateLimitExceeded" || reason == "userRateLimitExceeded":
		return fmt.Errorf("%s: %w", msg, ErrRateLimited)
	}
	return errors.New(msg)
}
