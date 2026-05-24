# CLAUDE.md — SiftingIO Go SDK

Guidance for maintaining and extending the Go SDK. Module
`github.com/siftingio/sdk-go`, package `siftingio`. It wraps the **data plane
only** — the API-key `/v1/*` endpoints from `SiftingIO_API_V1/router/router.go`
— not the `/ops/v1` control plane (auth/billing). Mirrors the TypeScript and
Python SDKs endpoint-for-endpoint; keep all three in sync.

## Layout (single package, one file per concern)

```
doc.go               — package documentation
client.go            — Client, functional Options, New, service wiring
transport.go         — get(): auth, gzip, retries, error decode, query helpers
errors.go            — APIError, ConnectionError
types.go             — shared types: ListMeta, ListResponse[T], Bar, BarsParams
pagination.go        — AutoPaginate / CollectAll (Go 1.23 iter.Seq2)
last.go stocks.go …  — one file per resource: types + *Service with methods
ws.go                — Socket WebSocket client (coder/websocket)
*_test.go            — httptest for REST, a real coder/websocket server for WS
example_test.go      — godoc examples (compile-checked, not run)
```

## Conventions

- Every API method takes `ctx context.Context` first and returns `(*T, error)`.
- Response structs use descriptive Go field names with `json` tags matching the
  API's terse keys (`Symbol string \`json:"s"\``). Optional fields get
  `,omitempty`; nullable numerics are `*float64`.
- Optional query params are passed as a `*XParams` struct; zero values are
  omitted by `setStr`/`setInt`. The reserved `from` query key is the `From`
  field.
- List endpoints return `*ListResponse[T]`; pair with `AutoPaginate`.
- Resources never touch `net/http` — only `transport.go` does, via `c.get`.
- Errors: only `*APIError` (decoded centrally) and `*ConnectionError` (wraps
  transport failures). Detect with `errors.As`.

## Commands

```bash
go build ./...
go vet ./...
gofmt -l .          # should print nothing
go test ./...
go test -race ./... # the WS client is concurrent — run race before releasing
```

## Adding or changing an endpoint

Source of truth is the Go API: `router.go` for the route, `model/fundamentals.go`
(or the relevant `service/*`) for the response struct.

1. Add the response struct(s) to the matching `*.go` (or a new file) with
   `json` tags mirroring the API field-for-field.
2. Add the method on the resource's `*Service`, building the path with
   `url.PathEscape` on each dynamic segment and a `*Params` struct for query
   options.
3. If paginated, return `*ListResponse[T]`.
4. Add a test using `httptest.NewServer`.
5. `gofmt -w . && go vet ./... && go test ./...`. Mirror in TS + Python.

### Gzip-required endpoints

`Stocks.Screener`, `Stocks.Financials`, `Stocks.FinancialConcept`,
`Stocks.Bars`, `Forex.Bars`, `Crypto.Bars` return 406 without
`Accept-Encoding: gzip`. The transport always sends it and `readBody`
decompresses, so this works even behind a custom Transport — don't remove it.

## Releasing

Go modules publish via VCS tags (no registry). `go test -race ./...` →
update `CHANGELOG.md` and the `userAgent` version in `client.go` → tag the
commit `vX.Y.Z` (in this package's own repo, since the module path is
`github.com/siftingio/sdk-go`) and push the tag.
