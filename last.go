package siftingio

import (
	"context"
	"fmt"
	"net/url"
)

// LastService accesses live market data: /v1/last/*.
type LastService struct{ client *Client }

// LastTrade is the latest trade snapshot. Price/Size are decimal strings
// (preserved exactly as published); Time is Unix epoch milliseconds.
type LastTrade struct {
	Symbol string `json:"s"`
	Price  string `json:"p"`
	Size   string `json:"P"`
	Time   int64  `json:"t"`
}

// LastQuote is the top-of-book quote.
type LastQuote struct {
	Bid     string `json:"b"`
	BidSize string `json:"B"`
	Ask     string `json:"a"`
	AskSize string `json:"A"`
	Time    int64  `json:"t"`
}

// LastClose is the most recent previous close for one instrument. Close is a
// decimal string (preserved exactly); Date is the UTC close date (YYYY-MM-DD)
// and Time is the close-boundary Unix epoch milliseconds.
type LastClose struct {
	Symbol string `json:"s"`
	Close  string `json:"c"`
	Date   string `json:"d"`
	Time   int64  `json:"t"`
}

// LastTVL is aggregated DEX pool TVL for a chain/pair.
type LastTVL struct {
	Chain     string `json:"chain"`
	Pair      string `json:"pair"`
	USD       string `json:"usd"`
	Reserve0  string `json:"r0"`
	Reserve1  string `json:"r1"`
	PoolCount int    `json:"n"`
	Version   int    `json:"v"`
	Time      int64  `json:"t"`
}

// Trade returns the latest trade for a symbol on a venue (stocks, crypto, forex, dex).
func (s *LastService) Trade(ctx context.Context, venue, symbol string) (*LastTrade, error) {
	var out LastTrade
	path := fmt.Sprintf("/v1/last/trade/%s/%s", url.PathEscape(venue), url.PathEscape(symbol))
	return &out, s.client.get(ctx, path, nil, &out)
}

// Quote returns the top-of-book quote for a symbol on a venue.
func (s *LastService) Quote(ctx context.Context, venue, symbol string) (*LastQuote, error) {
	var out LastQuote
	path := fmt.Sprintf("/v1/last/quote/%s/%s", url.PathEscape(venue), url.PathEscape(symbol))
	return &out, s.client.get(ctx, path, nil, &out)
}

// Close returns the most recent previous close for a symbol on a venue
// (stocks, crypto, forex, commodities). DEX has no previous-close product.
func (s *LastService) Close(ctx context.Context, venue, symbol string) (*LastClose, error) {
	var out LastClose
	path := fmt.Sprintf("/v1/last/close/%s/%s", url.PathEscape(venue), url.PathEscape(symbol))
	return &out, s.client.get(ctx, path, nil, &out)
}

// TVL returns aggregated TVL for a DEX pair, e.g. TVL(ctx, "eth", "WETH-USDC").
func (s *LastService) TVL(ctx context.Context, chain, pair string) (*LastTVL, error) {
	var out LastTVL
	path := fmt.Sprintf("/v1/last/tvl/%s/%s", url.PathEscape(chain), url.PathEscape(pair))
	return &out, s.client.get(ctx, path, nil, &out)
}
