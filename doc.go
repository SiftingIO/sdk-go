// Package siftingio is the official Go SDK for the SiftingIO market data API
// (https://sifting.io/docs) — REST plus a live WebSocket client.
//
// Create a client with an API key and call resource methods, each of which
// takes a context.Context:
//
//	client := siftingio.New(siftingio.WithAPIKey(os.Getenv("SIFTING_API_KEY")))
//
//	trade, err := client.Last.Trade(ctx, "crypto", "BTCUSDT")
//	profile, err := client.Stocks.Profile(ctx, "AAPL")
//
// Resources mirror the API URL structure, so the docs map 1:1 onto methods:
// Last (live), Stocks, Filers, Markets, Forex, Crypto, Dex, and
// EconomicCalendar. Paginated list endpoints pair with AutoPaginate/CollectAll.
//
// The client wraps the data-plane (API-key) endpoints only; account/billing
// (the /ops/v1 control plane) is intentionally out of scope.
package siftingio
