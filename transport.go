package siftingio

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// get performs an authenticated GET and decodes the JSON body into out.
// path is relative to the host (e.g. "/v1/last/trade/crypto/BTCUSDT").
func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	fullURL := c.baseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	for attempt := 0; ; attempt++ {
		retry, err := c.doOnce(ctx, fullURL, out)
		if err == nil {
			return nil
		}
		if !retry || attempt >= c.maxRetries {
			return err
		}
		// Honor Retry-After when the error carried it; otherwise back off.
		wait := backoff(attempt + 1)
		if apiErr, ok := err.(*APIError); ok && apiErr.RetryAfter > 0 {
			wait = time.Duration(apiErr.RetryAfter * float64(time.Second))
		}
		select {
		case <-ctx.Done():
			return &ConnectionError{Err: ctx.Err(), Timeout: true}
		case <-time.After(wait):
		}
	}
}

// doOnce performs a single attempt. The bool reports whether the failure is
// retryable.
func (c *Client) doOnce(ctx context.Context, fullURL string, out any) (retry bool, err error) {
	reqCtx := ctx
	var cancel context.CancelFunc
	if c.timeout > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, c.timeout)
		defer cancel()
	}

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, fullURL, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Accept", "application/json")
	// Six endpoints (screener, financials[/concept], hist bars) 406 without
	// gzip. We request it explicitly and decompress below, so it works even
	// behind a custom Transport with compression disabled.
	req.Header.Set("Accept-Encoding", "gzip")
	req.Header.Set("User-Agent", userAgent)
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	key, err := c.resolveKey(reqCtx)
	if err != nil {
		return false, err
	}
	if key != "" {
		req.Header.Set("X-API-Key", key)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		timeout := reqCtx.Err() != nil
		return true, &ConnectionError{Err: err, Timeout: timeout}
	}
	defer resp.Body.Close()

	body, err := readBody(resp)
	if err != nil {
		return true, &ConnectionError{Err: err}
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out == nil || len(body) == 0 {
			return false, nil
		}
		if err := json.Unmarshal(body, out); err != nil {
			return false, err
		}
		return false, nil
	}

	apiErr := decodeError(resp, body)
	return retryableStatus(resp.StatusCode), apiErr
}

// readBody reads the response body, transparently decompressing gzip.
func readBody(resp *http.Response) ([]byte, error) {
	var r io.Reader = resp.Body
	if strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") {
		gz, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, err
		}
		defer gz.Close()
		r = gz
	}
	return io.ReadAll(r)
}

func decodeError(resp *http.Response, body []byte) *APIError {
	e := &APIError{
		Status:    resp.StatusCode,
		Code:      "http_" + strconv.Itoa(resp.StatusCode),
		Message:   "request failed with status " + strconv.Itoa(resp.StatusCode),
		RequestID: resp.Header.Get("X-Request-Id"),
	}

	var parsed map[string]any
	if json.Unmarshal(body, &parsed) == nil && parsed != nil {
		e.Body = parsed
		if s, ok := parsed["error"].(string); ok {
			e.Code = s
			e.Message = s
		}
		if m, ok := parsed["message"].(string); ok {
			e.Message = m
		}
	}

	if ra := parseRetryAfter(resp.Header.Get("Retry-After")); ra > 0 {
		e.RetryAfter = ra
	} else if parsed != nil {
		for _, f := range []string{"retry_after", "retry_after_seconds"} {
			if v, ok := parsed[f].(float64); ok {
				e.RetryAfter = v
				break
			}
		}
	}
	return e
}

func retryableStatus(status int) bool {
	return status == http.StatusTooManyRequests || (status >= 500 && status != http.StatusNotImplemented)
}

func parseRetryAfter(v string) float64 {
	if v == "" {
		return 0
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0
	}
	return f
}

func backoff(attempt int) time.Duration {
	base := math.Min(10_000, 200*math.Pow(2, float64(attempt-1)))
	return time.Duration(rand.Float64()*base) * time.Millisecond
}

// query helpers — append only non-empty values.

func setStr(q url.Values, key, val string) {
	if val != "" {
		q.Set(key, val)
	}
}

func setInt(q url.Values, key string, val int) {
	if val != 0 {
		q.Set(key, strconv.Itoa(val))
	}
}
