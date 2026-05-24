package siftingio

import (
	"context"
	"fmt"
	"net/url"
)

// CryptoService accesses historical OHLCV bars for USD-quoted crypto symbols:
// /v1/hist/crypto/*. Volume is fractional base-asset volume. Requires gzip.
//
// When Start predates all upstreams' coverage the API returns HTTP 422 with
// code "data_unavailable"; the *APIError's Body["earliest"] holds the earliest
// available date.
type CryptoService struct{ client *Client }

// Bars returns OHLCV bars for a crypto symbol, e.g.
// Bars(ctx, "BTCUSD", &BarsParams{Start: "2024-01-01"}). Start is required;
// the Limit cap here is 5000 (higher than other venues).
func (s *CryptoService) Bars(ctx context.Context, symbol string, params *BarsParams) (*BarsResponse, error) {
	var out BarsResponse
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/hist/crypto/%s/bars", url.PathEscape(symbol)), params.values(), &out)
}
