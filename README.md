# Albion-Optimizer

A one-stop webapp for your Albion Online optimization needs.

## Status

The React + Vite client is gone. The web app is **Go + htmx**: server-rendered
HTML with no client-side framework. It prices a full crafting plan — materials,
station fee, output price, profit and trade demand — from live market data.

## Layout

```
web/
├── cmd/server/            # entrypoint, graceful shutdown
├── internal/crafting/     # items, recipes, item names, form state
│   └── data/              # embedded JSON + data/gen (regenerator)
├── internal/market/       # Albion Online Data Project API client
└── internal/ui/           # handlers, plan table, price/demand caches, templates
```

## Run the web app

Requires Go 1.22+.

```bash
cd web
go run ./cmd/server
```

Open http://localhost:8080 (override with `ADDR`, e.g. `ADDR=:3000`).

For live reload of Go, template and CSS edits, install
[air](https://github.com/air-verse/air) and run `air` from `web/`.

More details in [web/README.md](web/README.md).

## Test

```bash
cd web
go test ./...
```

Tests that talk to the real Albion Online Data Project API are skipped unless
`ALBION_API_LIVE=1` (or `ALBION_NATS_LIVE=1` for the live NATS feed).

## Development notes

- Item, recipe and name data is preprocessed from the Albion Online game files
  into `web/internal/crafting/data/` and embedded into the binary at build
  time. After a game patch, regenerate with `go generate ./internal/crafting`
  (see `data/gen` for the required dump files).
- Prices come from the Albion Online Data Project HTTP API and are cached
  in-process for 10 minutes; the demand columns come from its daily history
  endpoint.
- UI state (selected item, quality, fees, per-material city and trade type,
  manual price overrides, …) is stored in an HttpOnly cookie.
- All interactive updates are htmx partial swaps against `/crafting`.
