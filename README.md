# SiftingIO Go SDK

Official Go SDK for the [SiftingIO Market Data API](https://sifting.io).

SiftingIO provides real-time and historical market data APIs for stocks, FX, crypto, commodities, DEX datasets, fundamentals, market news, and market hours through REST and WebSocket.

This SDK is built for Go developers integrating market data into financial applications, trading tools, dashboards, research platforms, backtesting workflows, and enterprise data systems.

## Highlights

* **Idiomatic Go client** with `context.Context` support, functional options, and typed response structs.
* **REST and WebSocket support** in one package.
* **Resource-mapped API design** with method names that mirror the [SiftingIO API documentation](https://sifting.io/docs).
* **Production-oriented defaults** including retry handling for `429` and `5xx`, transparent gzip support, cursor auto-pagination via Go 1.23 iterators, and an auto-reconnecting WebSocket client.
* **Minimal dependency footprint** with one external dependency: [`github.com/coder/websocket`](https://github.com/coder/websocket). REST uses the Go standard library.

## Resources

* [Website](https://sifting.io)
* [API Documentation](https://sifting.io/docs)
* [Symbol Catalog](https://sifting.io/symbols)
* [Market Hours](https://sifting.io/market-hours)
* [Integrations](https://sifting.io/integrations)
* [Postman Collection](https://www.postman.com/siftingio)
* [Pricing](https://sifting.io/pricing)
* [System Status](https://siftingio.instatus.com)


## Explore coverage

Before integrating, you can browse supported symbols, asset classes, and symbol-level REST/WebSocket examples in the public catalog:

* [Symbol Catalog](https://sifting.io/symbols)
* [Market Hours](https://sifting.io/market-hours)


## Install

```bash
go get github.com/siftingio/sdk-go@latest
```

Requires Go 1.23+ for range-over-function pagination.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	siftingio "github.com/siftingio/sdk-go"
)

func main() {
	client := siftingio.New(siftingio.WithAPIKey(os.Getenv("SIFTING_API_KEY")))
	ctx := context.Background()

	trade, err := client.Last.Trade(ctx, "crypto", "BTCUSD")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(trade.Price, trade.Time)

	profile, err := client.Stocks.Profile(ctx, "AAPL")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(profile.Name, profile.SICDescription)

	bars, err := client.Crypto.Bars(ctx, "BTCUSD", &siftingio.BarsParams{
		Start:    "2024-01-01",
		Interval: "1h",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d bars\n", len(bars.Data))
}
```

The import path is:

```go
github.com/siftingio/sdk-go
```

The package name is:

```go
siftingio
```

Use an explicit alias if your tooling expects it:

```go
siftingio "github.com/siftingio/sdk-go"
```

## Configuration

```go
client := siftingio.New(
	siftingio.WithAPIKey("sft_..."), // X-API-Key header

	siftingio.WithAPIKeyProvider(func(ctx context.Context) (string, error) {
		return fetchToken(ctx)
	}),

	siftingio.WithBaseURL("https://api.sifting.io"), // override for proxies or staging
	siftingio.WithWSURL("wss://stream.sifting.io/ws/v1"),
	siftingio.WithHTTPClient(myHTTPClient),
	siftingio.WithTimeout(30*time.Second),
	siftingio.WithMaxRetries(2),
	siftingio.WithHeader("X-Trace", "..."),
)
```

## API resources

| Field                     | Endpoints                               | Highlights                                                                                                 |
| ------------------------- | --------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `client.Last`             | `/v1/last/*`                            | `Trade`, `Quote`, `TVL` live snapshots                                                                     |
| `client.Stocks`           | `/v1/fnd/stocks/*`, `/v1/hist/stocks/*` | `Search`, `Profile`, `Filings`, `Financials`, `Ratios`, `Insiders`, `Events`, `Screener`, `Bars`, and more |
| `client.Filers`           | `/v1/fnd/filers/*`                      | `Holdings` for 13F positions                                                                               |
| `client.Markets`          | `/v1/fnd/markets/*`                     | `List`, `Status`, `Hours`, `Calendar`                                                                      |
| `client.Forex`            | `/v1/hist/forex/*`                      | Historical FX bars                                                                                         |
| `client.Crypto`           | `/v1/hist/crypto/*`                     | Historical crypto bars                                                                                     |
| `client.Dex`              | `/v1/fnd/dex/*`                         | Wallet and DEX-related data                                                                                |
| `client.EconomicCalendar` | `/v1/fnd/economic-calendar`             | Economic calendar events                                                                                   |

## Pagination

List endpoints return a `*ListResponse[T]` with `Meta.NextCursor`.

Use `AutoPaginate` to stream every page with Go 1.23+ iterators:

```go
for filing, err := range siftingio.AutoPaginate(ctx,
	func(ctx context.Context, cursor string) ([]siftingio.Filing, string, error) {
		page, err := client.Stocks.Filings(ctx, "AAPL", &siftingio.FilingsParams{
			Cursor: cursor,
			Form:   "10-K",
		})
		if err != nil {
			return nil, "", err
		}
		return page.Data, page.Meta.NextCursor, nil
	},
) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(filing.Accession, filing.FiledAt)
}
```

Use `siftingio.CollectAll(...)` to collect all pages into a slice.

## Live WebSocket

```go
sock := client.WS() // use siftingio.WithAutoReconnect(false) to disable reconnects

sock.OnTick(func(t *siftingio.Tick) {
	fmt.Println(t.Symbol, t.Price)
})

sock.OnTVL(func(v *siftingio.TVLUpdate) {
	fmt.Println(v.Symbol, v.USD)
})

sock.OnError(func(e *siftingio.WSError) {
	log.Println("server error:", e.Code, e.Message)
})

sock.OnReconnect(func(attempt int) {
	log.Println("reconnecting", attempt)
})

if err := sock.Connect(ctx); err != nil {
	log.Fatal(err)
}
defer sock.Close()

sock.Subscribe(ctx, siftingio.ProductCEX, "BTCUSD", "ETHUSD") // cex, dex, fx, us, tvl
sock.Subscribe(ctx, siftingio.ProductTVL, "eth:WETH-USDC")

<-ctx.Done()
```

Subscriptions are tracked and replayed automatically after reconnects.

Handlers run on the read goroutine. Keep handlers fast, or hand work to your own channels and goroutines.

## Error handling

```go
trade, err := client.Last.Trade(ctx, "crypto", "BTCUSD")
if err != nil {
	var apiErr *siftingio.APIError
	if errors.As(err, &apiErr) {
		// apiErr.Status
		// apiErr.Code
		// apiErr.RetryAfter
		// apiErr.RequestID
		// apiErr.Body
	}

	var connErr *siftingio.ConnectionError
	if errors.As(err, &connErr) {
		// connErr.Timeout
		// connErr.Err
	}
}
```

The client automatically retries `429` and `5xx` responses up to `WithMaxRetries`, honoring `Retry-After` when available.

## License

MIT
