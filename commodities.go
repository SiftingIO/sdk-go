package siftingio

import (
	"context"
	"fmt"
	"net/url"
)

// CommoditiesService accesses historical OHLC bars for commodities —
// precious metals (XAUUSD, XAGUSD, XPTUSD, XPDUSD), energy, and
// industrials (e.g. XCUUSD copper, USOUSD WTI, NATGAS): /v1/hist/commodities/*.
// Supports the full interval set (1m–1mo) and asc/desc ordering. Requires
// gzip (handled automatically).
type CommoditiesService struct{ client *Client }

// Bars returns OHLC bars for a commodity code, e.g.
// Bars(ctx, "XAUUSD", &BarsParams{Start: "2024-01-01", Interval: "1d", Order: "desc"}).
// Start is required.
func (s *CommoditiesService) Bars(ctx context.Context, symbol string, params *BarsParams) (*BarsResponse, error) {
	var out BarsResponse
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/hist/commodities/%s/bars", url.PathEscape(symbol)), params.values(), &out)
}
