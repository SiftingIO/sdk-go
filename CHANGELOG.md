# Changelog

All notable changes to the SiftingIO Go SDK are documented here. Format follows
[Keep a Changelog](https://keepachangelog.com); the project adheres to SemVer.

## [0.2.0] — 2026-06-22

### Added
- `Commodities` service: `Commodities.Bars` for historical OHLC bars on
  commodities/metals.
- `BarsParams.Order` to control ascending/descending bar ordering.

## [0.1.1] — 2026-05-24

### Changed
- Examples now use USD-quoted symbols.

## [0.1.0] — 2026-05-24

Initial release.

### Added
- `Client` covering the full data plane: `Last`, `Stocks`, `Filers`, `Markets`,
  `Forex`, `Crypto`, `Dex`, `EconomicCalendar`. Every method takes a
  `context.Context`; configuration via functional `Option`s.
- Auto-reconnecting `Socket` WebSocket client (cex/dex/fx/us/tvl) with typed
  handlers and subscription replay on reconnect.
- Generic cursor pagination via Go 1.23 iterators: `AutoPaginate` / `CollectAll`.
- Automatic retries (429/5xx with `Retry-After`), transparent gzip, per-request
  timeouts via context, and typed errors (`APIError`, `ConnectionError`).
- Go 1.23+; one dependency (`github.com/coder/websocket`).
