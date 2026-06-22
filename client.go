package siftingio

import (
	"context"
	"net/http"
	"time"
)

const (
	defaultBaseURL    = "https://api.sifting.io"
	defaultWSURL      = "wss://stream.sifting.io/ws/v1"
	defaultTimeout    = 30 * time.Second
	defaultMaxRetries = 2
	userAgent         = "siftingio-go/0.1.0"
)

// Client is the SiftingIO API client. Construct it with New and use the
// resource fields (Last, Stocks, …). It is safe for concurrent use.
type Client struct {
	apiKey         string
	apiKeyProvider func(context.Context) (string, error)
	baseURL        string
	wsURL          string
	httpClient     *http.Client
	maxRetries     int
	timeout        time.Duration
	headers        map[string]string

	// Last is live market data: /v1/last/*.
	Last *LastService
	// Stocks is US equities fundamentals + history: /v1/fnd/stocks/*, /v1/hist/stocks/*.
	Stocks *StocksService
	// Filers is 13F institutional holdings: /v1/fnd/filers/*.
	Filers *FilersService
	// Markets is the market catalog, status, hours, calendars: /v1/fnd/markets/*.
	Markets *MarketsService
	// Forex is FX OHLC bars: /v1/hist/forex/*.
	Forex *ForexService
	// Commodities is commodity OHLC bars: /v1/hist/commodities/*.
	Commodities *CommoditiesService
	// Crypto is crypto OHLCV bars: /v1/hist/crypto/*.
	Crypto *CryptoService
	// Dex is on-chain wallet portfolios: /v1/fnd/dex/*.
	Dex *DexService
	// EconomicCalendar is US macro events: /v1/fnd/economic-calendar.
	EconomicCalendar *EconomicCalendarService
}

// Option configures a Client.
type Option func(*Client)

// WithAPIKey sets the API key sent as the X-API-Key header.
func WithAPIKey(key string) Option {
	return func(c *Client) { c.apiKey = key }
}

// WithAPIKeyProvider sets a function resolving the API key per request. It takes
// precedence over WithAPIKey — useful for short-lived or rotating keys.
func WithAPIKeyProvider(f func(context.Context) (string, error)) Option {
	return func(c *Client) { c.apiKeyProvider = f }
}

// WithBaseURL overrides the REST base URL (no trailing /v1). Useful for proxies
// and staging. Default: https://api.sifting.io.
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = trimRightSlash(u) }
}

// WithWSURL overrides the WebSocket URL. Default: wss://stream.sifting.io/ws/v1.
func WithWSURL(u string) Option {
	return func(c *Client) { c.wsURL = u }
}

// WithHTTPClient supplies a custom *http.Client (for proxies, transports, tests).
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.httpClient = h }
}

// WithTimeout sets the per-request timeout (applied via context). 0 disables it.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) { c.timeout = d }
}

// WithMaxRetries sets the number of automatic retries for 429 and 5xx responses.
func WithMaxRetries(n int) Option {
	return func(c *Client) { c.maxRetries = n }
}

// WithHeader adds a header sent on every request.
func WithHeader(key, value string) Option {
	return func(c *Client) { c.headers[key] = value }
}

// New creates a Client. Pass WithAPIKey (or WithAPIKeyProvider) to authenticate.
func New(opts ...Option) *Client {
	c := &Client{
		baseURL:    defaultBaseURL,
		wsURL:      defaultWSURL,
		timeout:    defaultTimeout,
		maxRetries: defaultMaxRetries,
		headers:    map[string]string{},
	}
	for _, o := range opts {
		o(c)
	}
	if c.httpClient == nil {
		c.httpClient = &http.Client{}
	}

	c.Last = &LastService{c}
	c.Stocks = &StocksService{c}
	c.Filers = &FilersService{c}
	c.Markets = &MarketsService{c}
	c.Forex = &ForexService{c}
	c.Commodities = &CommoditiesService{c}
	c.Crypto = &CryptoService{c}
	c.Dex = &DexService{c}
	c.EconomicCalendar = &EconomicCalendarService{c}
	return c
}

func (c *Client) resolveKey(ctx context.Context) (string, error) {
	if c.apiKeyProvider != nil {
		return c.apiKeyProvider(ctx)
	}
	return c.apiKey, nil
}

func trimRightSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}
