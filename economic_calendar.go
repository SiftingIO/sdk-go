package siftingio

import (
	"context"
	"net/url"
)

// EconomicCalendarService accesses US macro events: /v1/fnd/economic-calendar.
type EconomicCalendarService struct{ client *Client }

// EconomicEvent is a scheduled or released economic event. Actual/Previous/
// Consensus are nil until known; ReleasedAt is nil while pending.
type EconomicEvent struct {
	EventID     string   `json:"event_id"`
	Name        string   `json:"name"`
	Country     string   `json:"country"`
	Currency    string   `json:"currency"`
	Agency      string   `json:"agency"`
	Impact      string   `json:"impact"`
	ScheduledAt string   `json:"scheduled_at"`
	Actual      *float64 `json:"actual"`
	Previous    *float64 `json:"previous"`
	Consensus   *float64 `json:"consensus"`
	ReleasedAt  *string  `json:"released_at"`
}

// EconomicCalendarResponse is the economic-calendar payload.
type EconomicCalendarResponse struct {
	Events []EconomicEvent `json:"events"`
	Count  int             `json:"count"`
	Filter map[string]any  `json:"filter"`
}

// EconomicCalendarParams are query params for List.
type EconomicCalendarParams struct {
	From    string // YYYY-MM-DD or RFC3339, default now
	To      string // default from+30d
	Country string // default US
	Impact  string // low | medium | high
	Agency  string // BLS | BEA | Census | Fed | DOL | EIA
	EventID string // e.g. us_cpi
	Limit   int    // 1–500, default 100
}

// List queries the economic calendar. GET /v1/fnd/economic-calendar.
func (s *EconomicCalendarService) List(ctx context.Context, params *EconomicCalendarParams) (*EconomicCalendarResponse, error) {
	q := url.Values{}
	if params != nil {
		setStr(q, "from", params.From)
		setStr(q, "to", params.To)
		setStr(q, "country", params.Country)
		setStr(q, "impact", params.Impact)
		setStr(q, "agency", params.Agency)
		setStr(q, "event_id", params.EventID)
		setInt(q, "limit", params.Limit)
	}
	var out EconomicCalendarResponse
	return &out, s.client.get(ctx, "/v1/fnd/economic-calendar", q, &out)
}
