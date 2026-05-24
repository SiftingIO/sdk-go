package siftingio

import (
	"context"
	"fmt"
	"net/url"
)

// ForexService accesses historical OHLC bars for FX pairs: /v1/hist/forex/*.
// Volume is always 0 for OTC spot forex. Requires gzip (handled automatically).
type ForexService struct{ client *Client }

// Bars returns OHLC bars for a 6-char FX pair, e.g.
// Bars(ctx, "EURUSD", &BarsParams{Start: "2024-01-01"}). Start is required.
func (s *ForexService) Bars(ctx context.Context, pair string, params *BarsParams) (*BarsResponse, error) {
	var out BarsResponse
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/hist/forex/%s/bars", url.PathEscape(pair)), params.values(), &out)
}
