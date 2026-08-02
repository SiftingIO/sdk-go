package siftingio

import "net/url"

// ListMeta is the meta block on paginated list endpoints.
type ListMeta struct {
	// NextCursor is the cursor for the next page; empty when there is none.
	NextCursor string `json:"next_cursor,omitempty"`
	// AsOf is the RFC3339 timestamp of when the data was assembled.
	AsOf string `json:"as_of"`
	// Total is the count across all pages, when the endpoint computes it.
	Total *int `json:"total,omitempty"`
}

// ListResponse is the envelope for paginated list endpoints: {data, meta}.
type ListResponse[T any] struct {
	Data []T      `json:"data"`
	Meta ListMeta `json:"meta"`
}

// Bar is one OHLCV bar. Time is the bar's open time in Unix epoch milliseconds.
type Bar struct {
	Time   int64   `json:"t"`
	Open   float64 `json:"o"`
	High   float64 `json:"h"`
	Low    float64 `json:"l"`
	Close  float64 `json:"c"`
	Volume float64 `json:"v"`
}

// BarsMeta is the meta block on /v1/hist/* bar responses.
type BarsMeta struct {
	AsOf       string `json:"as_of"`
	NextCursor string `json:"next_cursor,omitempty"`
	Symbol     string `json:"symbol"`
	// Interval is the observed interval (may differ from requested for some venues).
	Interval string `json:"interval"`
}

// BarsResponse is the OHLCV bars envelope.
type BarsResponse struct {
	Data []Bar    `json:"data"`
	Meta BarsMeta `json:"meta"`
}

// BarsParams are the shared query params for historical bar endpoints.
type BarsParams struct {
	// Start is the inclusive lower bound: YYYY-MM-DD or RFC3339. Required for
	// forex and crypto; optional for stocks.
	Start string
	// End is the inclusive upper bound. Defaults to now.
	End string
	// Interval is one of 1m, 5m, 15m, 30m, 1h, 1d, 1w, 1mo. Default 1m.
	// Every /v1/hist/* route accepts the same set; 1d/1w/1mo are aggregated
	// from 1-minute history (1w Monday-aligned, 1mo a calendar month).
	Interval string
	// Limit is bars per page. Each venue documents its own default and max.
	Limit int
	// Cursor is an opaque pagination cursor.
	Cursor string
	// Order is the time sort direction: "asc" (default, oldest→newest) or
	// "desc" (newest→oldest, first page anchored at the latest bar).
	// Honored on Forex and Commodities only; ignored elsewhere.
	Order string
}

func (p *BarsParams) values() url.Values {
	q := url.Values{}
	if p == nil {
		return q
	}
	setStr(q, "start", p.Start)
	setStr(q, "end", p.End)
	setStr(q, "interval", p.Interval)
	setInt(q, "limit", p.Limit)
	setStr(q, "cursor", p.Cursor)
	setStr(q, "order", p.Order)
	return q
}
