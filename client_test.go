package siftingio

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestTradeRequest(t *testing.T) {
	var gotPath, gotKey, gotAcceptEnc string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotKey = r.Header.Get("X-API-Key")
		gotAcceptEnc = r.Header.Get("Accept-Encoding")
		_ = json.NewEncoder(w).Encode(map[string]any{"s": "BTCUSDT", "p": "45000", "P": "1", "t": 1})
	}))
	defer srv.Close()

	c := New(WithAPIKey("sft_test"), WithBaseURL(srv.URL))
	trade, err := c.Last.Trade(context.Background(), "crypto", "BTCUSDT")
	if err != nil {
		t.Fatal(err)
	}
	if trade.Symbol != "BTCUSDT" || trade.Price != "45000" {
		t.Fatalf("unexpected trade: %+v", trade)
	}
	if gotPath != "/v1/last/trade/crypto/BTCUSDT" {
		t.Errorf("path = %q", gotPath)
	}
	if gotKey != "sft_test" {
		t.Errorf("X-API-Key = %q", gotKey)
	}
	if gotAcceptEnc != "gzip" {
		t.Errorf("Accept-Encoding = %q", gotAcceptEnc)
	}
}

func TestQueryParams(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []any{}, "meta": map[string]any{"as_of": "x"}})
	}))
	defer srv.Close()

	c := New(WithAPIKey("k"), WithBaseURL(srv.URL))
	_, err := c.Stocks.Filings(context.Background(), "AAPL", &FilingsParams{Form: "10-K", From: "2024-01-01", Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	q, _ := parseQuery(gotQuery)
	if q["form"] != "10-K" || q["from"] != "2024-01-01" || q["limit"] != "5" {
		t.Errorf("query = %q", gotQuery)
	}
	if _, ok := q["cursor"]; ok {
		t.Errorf("empty cursor should be omitted: %q", gotQuery)
	}
}

func TestAPIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "req-1")
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "unknown_ticker", "message": "no such ticker"})
	}))
	defer srv.Close()

	c := New(WithAPIKey("k"), WithBaseURL(srv.URL), WithMaxRetries(0))
	_, err := c.Stocks.Profile(context.Background(), "NOPE")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.Status != 404 || apiErr.Code != "unknown_ticker" || apiErr.RequestID != "req-1" {
		t.Errorf("unexpected: %+v", apiErr)
	}
}

func TestRateLimitRetryAfter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": "rate_limit_exceeded", "retry_after": 9})
	}))
	defer srv.Close()

	c := New(WithAPIKey("k"), WithBaseURL(srv.URL), WithMaxRetries(0))
	_, err := c.Last.Trade(context.Background(), "crypto", "BTCUSDT")
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.Code != "rate_limit_exceeded" || apiErr.RetryAfter != 9 {
		t.Errorf("unexpected: %+v", apiErr)
	}
}

func TestRetryThenSuccess(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "stale_snapshot"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"s": "BTCUSDT", "p": "1", "P": "1", "t": 1})
	}))
	defer srv.Close()

	c := New(WithAPIKey("k"), WithBaseURL(srv.URL), WithMaxRetries(2))
	trade, err := c.Last.Trade(context.Background(), "crypto", "BTCUSDT")
	if err != nil {
		t.Fatal(err)
	}
	if trade.Symbol != "BTCUSDT" {
		t.Errorf("unexpected: %+v", trade)
	}
	if got := atomic.LoadInt32(&calls); got != 2 {
		t.Errorf("calls = %d, want 2", got)
	}
}

func TestAutoPaginate(t *testing.T) {
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"accession": "a"}, {"accession": "b"}},
				"meta": map[string]any{"as_of": "x", "next_cursor": "c1"},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]any{{"accession": "c"}},
			"meta": map[string]any{"as_of": "x"},
		})
	}))
	defer srv.Close()

	c := New(WithAPIKey("k"), WithBaseURL(srv.URL))
	var seen []string
	for filing, err := range AutoPaginate(context.Background(),
		func(ctx context.Context, cursor string) ([]Filing, string, error) {
			page, err := c.Stocks.Filings(ctx, "AAPL", &FilingsParams{Cursor: cursor})
			if err != nil {
				return nil, "", err
			}
			return page.Data, page.Meta.NextCursor, nil
		}) {
		if err != nil {
			t.Fatal(err)
		}
		seen = append(seen, filing.Accession)
	}
	if len(seen) != 3 || seen[0] != "a" || seen[2] != "c" {
		t.Errorf("seen = %v", seen)
	}
}

// parseQuery is a tiny helper that returns the first value of each query key.
func parseQuery(raw string) (map[string]string, error) {
	out := map[string]string{}
	if raw == "" {
		return out, nil
	}
	for _, pair := range splitAmp(raw) {
		k, v := splitEq(pair)
		out[k] = v
	}
	return out, nil
}

func splitAmp(s string) []string {
	var parts []string
	cur := ""
	for _, ch := range s {
		if ch == '&' {
			parts = append(parts, cur)
			cur = ""
		} else {
			cur += string(ch)
		}
	}
	return append(parts, cur)
}

func splitEq(s string) (string, string) {
	for i, ch := range s {
		if ch == '=' {
			return s[:i], s[i+1:]
		}
	}
	return s, ""
}
