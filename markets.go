package siftingio

import (
	"context"
	"fmt"
	"net/url"
)

// MarketsService accesses the market catalog, status, hours and calendars:
// /v1/fnd/markets/*.
type MarketsService struct{ client *Client }

// MarketStats are exchange-level statistics.
type MarketStats struct {
	MarketCapUSD    int64  `json:"market_cap_usd"`
	ListedCompanies int    `json:"listed_companies"`
	Currency        string `json:"currency"`
	AsOf            string `json:"as_of"`
}

// Market is a supported market/venue in the catalog.
type Market struct {
	Market    string       `json:"market"`
	Name      string       `json:"name"`
	Type      string       `json:"type"`
	Timezone  string       `json:"timezone"`
	Region    string       `json:"region"`
	Exchanges []string     `json:"exchanges,omitempty"`
	Stats     *MarketStats `json:"stats,omitempty"`
}

// MarketStatus is the open/closed snapshot for one market.
type MarketStatus struct {
	Market    string       `json:"market"`
	Type      string       `json:"type"`
	IsOpen    bool         `json:"is_open"`
	State     string       `json:"state"`
	Session   string       `json:"session,omitempty"`
	NextOpen  string       `json:"next_open,omitempty"`
	NextClose string       `json:"next_close,omitempty"`
	Timezone  string       `json:"timezone"`
	Stats     *MarketStats `json:"stats,omitempty"`
}

// HoursBreak is an intra-session break (e.g. lunch).
type HoursBreak struct {
	Open  string `json:"open"`
	Close string `json:"close"`
}

// HoursSpec is a session's open/close (venue local, HH:MM).
type HoursSpec struct {
	Open   string       `json:"open"`
	Close  string       `json:"close"`
	Breaks []HoursBreak `json:"breaks,omitempty"`
}

// ForexSession is a named forex trading session (UTC, HH:MM).
type ForexSession struct {
	Name  string `json:"name"`
	Start string `json:"start"`
	End   string `json:"end"`
}

// MarketHoursBlock holds an exchange's regular/pre/post sessions.
type MarketHoursBlock struct {
	Regular    *HoursSpec `json:"regular,omitempty"`
	PreMarket  *HoursSpec `json:"pre_market,omitempty"`
	PostMarket *HoursSpec `json:"post_market,omitempty"`
}

// MarketHours is a market's trading-hours schedule. Exchange vs forex populate
// different fields.
type MarketHours struct {
	Market    string            `json:"market"`
	Type      string            `json:"type"`
	Timezone  string            `json:"timezone"`
	Hours     *MarketHoursBlock `json:"hours,omitempty"`
	OpensAt   string            `json:"opens_at,omitempty"`
	ClosesAt  string            `json:"closes_at,omitempty"`
	Sessions  []ForexSession    `json:"sessions,omitempty"`
	Exchanges []string          `json:"exchanges,omitempty"`
}

// CalendarDay is a holiday or half-day on a market calendar.
type CalendarDay struct {
	Date       string `json:"date"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	State      string `json:"state"`
	EarlyClose string `json:"early_close,omitempty"`
}

// MarketsEnvelope wraps markets responses: {data, meta}. Meta varies by endpoint
// (always carries as_of; calendar also carries market/from/to).
type MarketsEnvelope[T any] struct {
	Data T              `json:"data"`
	Meta map[string]any `json:"meta"`
}

// CalendarParams are query params for Calendar.
type CalendarParams struct {
	From string // YYYY-MM-DD, default today
	To   string // YYYY-MM-DD, default from+90d, max range 730d
}

// List returns all supported markets. Pass region to filter (or "").
func (s *MarketsService) List(ctx context.Context, region string) (*MarketsEnvelope[[]Market], error) {
	q := url.Values{}
	setStr(q, "region", region)
	var out MarketsEnvelope[[]Market]
	return &out, s.client.get(ctx, "/v1/fnd/markets", q, &out)
}

// StatusAll returns the open/closed snapshot for every market.
func (s *MarketsService) StatusAll(ctx context.Context, region string) (*MarketsEnvelope[[]MarketStatus], error) {
	q := url.Values{}
	setStr(q, "region", region)
	var out MarketsEnvelope[[]MarketStatus]
	return &out, s.client.get(ctx, "/v1/fnd/markets/status", q, &out)
}

// Status returns the open/closed snapshot for one market.
func (s *MarketsService) Status(ctx context.Context, market string) (*MarketsEnvelope[MarketStatus], error) {
	var out MarketsEnvelope[MarketStatus]
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/markets/%s/status", url.PathEscape(market)), nil, &out)
}

// Hours returns the weekly trading-hours schedule for a market.
func (s *MarketsService) Hours(ctx context.Context, market string) (*MarketsEnvelope[MarketHours], error) {
	var out MarketsEnvelope[MarketHours]
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/markets/%s/hours", url.PathEscape(market)), nil, &out)
}

// Calendar returns the holiday/half-day calendar for a date range.
func (s *MarketsService) Calendar(ctx context.Context, market string, params *CalendarParams) (*MarketsEnvelope[[]CalendarDay], error) {
	q := url.Values{}
	if params != nil {
		setStr(q, "from", params.From)
		setStr(q, "to", params.To)
	}
	var out MarketsEnvelope[[]CalendarDay]
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/markets/%s/calendar", url.PathEscape(market)), q, &out)
}
