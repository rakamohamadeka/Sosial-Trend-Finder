package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	wikipediaProject      = "id.wikipedia"
	wikipediaSearchURL    = "https://id.wikipedia.org/w/api.php"
	wikipediaPageviewsURL = "https://wikimedia.org/api/rest_v1/metrics/pageviews/per-article/"
	wikipediaDays         = 30
	wikipediaTimeout      = 10 * time.Second
	wikipediaRelated      = 10
	// SourceWikipediaMorelike adalah nilai related_keywords.source dari provider ini.
	SourceWikipediaMorelike = "wikipedia_morelike"
	// 200 request/menit; request juga dikirim satu per satu.
	// shortcut: batas ini per proses; bagi lewat penyimpanan bersama bila API dan worker sama-sama ramai.
	wikipediaInterval = time.Minute / 200
	wikipediaBackoff  = 5 * time.Second // dipakai bila 429 tanpa Retry-After
)

// WikipediaProvider mengambil kunjungan harian artikel id.wikipedia.
// Cakupannya terbatas pada topik yang punya artikel.
type WikipediaProvider struct {
	userAgent string
	client    http.Client

	slot         chan struct{} // kapasitas 1; pemegangnya boleh mengakses dua field di bawah
	next         time.Time     // paling cepat request berikutnya boleh dikirim
	blockedUntil time.Time     // dari Retry-After
}

// NewWikipedia membuat provider. contact (email atau URL) wajib menurut aturan
// User-Agent Wikimedia. client boleh nil.
func NewWikipedia(contact string, client *http.Client) (*WikipediaProvider, error) {
	contact = strings.TrimSpace(contact)
	if contact == "" {
		return nil, errors.New("wikipedia: WIKIPEDIA_CONTACT kosong")
	}
	p := &WikipediaProvider{
		userAgent: "SocialTrendFinderBot/0.1 (" + contact + ")",
		slot:      make(chan struct{}, 1),
	}
	if client != nil {
		p.client = *client
	}
	if p.client.Timeout == 0 {
		p.client.Timeout = wikipediaTimeout
	}
	// User-Agent memuat kontak, jadi redirect tidak diikuti.
	p.client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return p, nil
}

// Name mengembalikan kode platform.
func (p *WikipediaProvider) Name() string { return Wikipedia }

// FetchRelated mengembalikan judul artikel yang isinya mirip (CirrusSearch "morelike")
// dengan artikel yang cocok untuk q.Term. Score = 1/peringkat: penanda urutan, bukan popularitas.
// Hasil kosong (bukan error) bila tidak ada artikel. From/To diabaikan.
func (p *WikipediaProvider) FetchRelated(ctx context.Context, q TrendQuery) ([]RelatedKeyword, error) {
	term := strings.TrimSpace(q.Term)
	if term == "" {
		return nil, errors.New("wikipedia: term wajib diisi")
	}
	if q.Region != "" && !strings.EqualFold(q.Region, "ID") {
		return nil, fmt.Errorf("wikipedia region %q: %w", q.Region, ErrNotSupported)
	}
	title, _, err := p.findTitle(ctx, term)
	if err != nil || title == "" {
		return nil, err
	}

	query := url.Values{
		"action": {"query"}, "list": {"search"}, "srsearch": {"morelike:" + title},
		"srlimit": {strconv.Itoa(wikipediaRelated)}, "srnamespace": {"0"}, "srprop": {""}, "format": {"json"},
	}
	status, body, err := p.get(ctx, "morelike", wikipediaSearchURL+"?"+query.Encode())
	if err != nil {
		return nil, err
	}
	var out struct {
		Query *struct {
			Search []struct {
				Title string `json:"title"`
			} `json:"search"`
		} `json:"query"`
	}
	// Error API berstatus 200 tanpa "query"; jangan dianggap hasil kosong.
	if status != http.StatusOK || json.Unmarshal(body, &out) != nil || out.Query == nil {
		return nil, fmt.Errorf("wikipedia morelike: respons tidak dikenali, status %d", status)
	}
	var related []RelatedKeyword
	for _, it := range out.Query.Search {
		if strings.TrimSpace(it.Title) == "" || it.Title == title {
			continue
		}
		score := 1 / float64(len(related)+1)
		related = append(related, RelatedKeyword{Term: it.Title, Score: &score, Source: SourceWikipediaMorelike})
	}
	return related, nil
}

// FetchTrend mengambil kunjungan harian artikel yang paling cocok dengan q.Term.
// From/To adalah tanggal kunjungan (UTC, inklusif), default 30 hari sampai kemarin.
// Hari yang tidak dikirim API (nol atau belum dimuat) tidak diisi.
// Region hanya "ID" atau kosong; angkanya per edisi bahasa, bukan per negara pembaca.
func (p *WikipediaProvider) FetchTrend(ctx context.Context, q TrendQuery) (*TrendResult, error) {
	term := strings.TrimSpace(q.Term)
	if term == "" {
		return nil, errors.New("wikipedia: term wajib diisi")
	}
	if q.Region != "" && !strings.EqualFold(q.Region, "ID") {
		return nil, fmt.Errorf("wikipedia region %q: %w", q.Region, ErrNotSupported)
	}
	now := time.Now().UTC()
	if q.To.IsZero() {
		q.To = now.AddDate(0, 0, -1)
	}
	if q.From.IsZero() {
		q.From = q.To.UTC().AddDate(0, 0, 1-wikipediaDays)
	}
	start, end := q.From.UTC().Format("20060102"), q.To.UTC().Format("20060102")
	if start > end {
		return nil, errors.New("wikipedia: From setelah To")
	}

	res := &TrendResult{CapturedAt: now, Params: map[string]any{
		"term": term, "region": "ID", "project": wikipediaProject,
		"access": "all-access", "agent": "user", "granularity": "daily",
		"start": start, "end": end,
	}}

	title, searchRaw, err := p.findTitle(ctx, term)
	if err != nil {
		return nil, err
	}
	raw := map[string]json.RawMessage{"opensearch": searchRaw}

	if title != "" {
		res.Params["article"] = title
		endpoint := wikipediaPageviewsURL + wikipediaProject + "/all-access/user/" +
			url.PathEscape(strings.ReplaceAll(title, " ", "_")) + "/daily/" + start + "/" + end
		status, body, err := p.get(ctx, "pageviews", endpoint)
		if err != nil {
			return nil, err
		}
		// 404: tidak ada view atau data rentang itu belum dimuat.
		if status != http.StatusNotFound {
			var views struct {
				Items []struct {
					Timestamp string   `json:"timestamp"`
					Views     *float64 `json:"views"`
				} `json:"items"`
			}
			if err := json.Unmarshal(body, &views); err != nil {
				return nil, fmt.Errorf("wikipedia pageviews: decode: %w", err)
			}
			for _, it := range views.Items {
				day, err := time.Parse("2006010215", it.Timestamp)
				if err != nil {
					return nil, fmt.Errorf("wikipedia pageviews: parse timestamp: %w", err)
				}
				res.Metrics = append(res.Metrics, Metric{Name: "pageviews", Value: it.Views, ObservedAt: day})
			}
			raw["pageviews"] = body
		}
	}

	if res.Raw, err = json.Marshal(raw); err != nil {
		return nil, fmt.Errorf("wikipedia: encode raw: %w", err)
	}
	return res, nil
}

// findTitle memetakan keyword ke judul artikel (redirect diselesaikan).
// Judul kosong berarti tidak ada artikel yang cocok.
func (p *WikipediaProvider) findTitle(ctx context.Context, term string) (string, json.RawMessage, error) {
	query := url.Values{
		"action": {"opensearch"}, "search": {term}, "limit": {"1"},
		"namespace": {"0"}, "redirects": {"resolve"}, "format": {"json"},
	}
	status, body, err := p.get(ctx, "opensearch", wikipediaSearchURL+"?"+query.Encode())
	if err != nil {
		return "", nil, err
	}
	// Bentuk respons: [term, [judul], [deskripsi], [url]]. Error API berstatus 200 berbentuk objek.
	var parts []json.RawMessage
	var titles []string
	if status != http.StatusOK || json.Unmarshal(body, &parts) != nil || len(parts) < 2 || json.Unmarshal(parts[1], &titles) != nil {
		return "", nil, fmt.Errorf("wikipedia opensearch: respons tidak dikenali, status %d", status)
	}
	if len(titles) == 0 {
		return "", body, nil
	}
	return titles[0], body, nil
}

// get mengirim satu request sesuai batas laju. Hanya status 200 dan 404 yang bukan error.
func (p *WikipediaProvider) get(ctx context.Context, op, endpoint string) (int, []byte, error) {
	fail := func(err error) (int, []byte, error) {
		return 0, nil, transportError(Wikipedia, op, err)
	}
	select {
	case p.slot <- struct{}{}:
		defer func() { <-p.slot }()
	case <-ctx.Done():
		return fail(ctx.Err())
	}
	if time.Now().Before(p.blockedUntil) {
		return 0, nil, fmt.Errorf("wikipedia %s: menunggu Retry-After: %w", op, ErrRateLimited)
	}
	select {
	case <-time.After(time.Until(p.next)):
	case <-ctx.Done():
		return fail(ctx.Err())
	}
	defer func() { p.next = time.Now().Add(wikipediaInterval) }()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fail(err)
	}
	req.Header.Set("User-Agent", p.userAgent)
	resp, err := p.client.Do(req)
	if err != nil {
		return fail(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		return fail(err)
	}

	retryAfter := resp.Header.Get("Retry-After")
	switch {
	case resp.StatusCode == http.StatusOK, resp.StatusCode == http.StatusNotFound:
		return resp.StatusCode, body, nil
	case resp.StatusCode == http.StatusTooManyRequests,
		resp.StatusCode == http.StatusServiceUnavailable && retryAfter != "":
		wait := wikipediaBackoff
		if s, err := strconv.Atoi(retryAfter); err == nil && s > 0 {
			wait = time.Duration(s) * time.Second
		}
		p.blockedUntil = time.Now().Add(wait)
		return 0, nil, fmt.Errorf("wikipedia %s: status %d: %w", op, resp.StatusCode, ErrRateLimited)
	}
	return 0, nil, fmt.Errorf("wikipedia %s: status %d", op, resp.StatusCode)
}
