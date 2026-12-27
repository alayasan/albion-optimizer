# Albion Optimizer — Web

Server-rendered web app built with **Go** and **htmx**.

## Requirements

- Go 1.22+

## Run

```bash
cd web
go run ./cmd/server
```

Then open http://localhost:8080

Set `ADDR` to change the listen address (default `:8080`).

For live reload, install [air](https://github.com/air-verse/air) and run `air`
from this directory instead; it rebuilds on Go, template and CSS changes.

## Test

```bash
go test ./...
```

Two tests hit the real Albion Online Data Project endpoints and are skipped by
default: set `ALBION_API_LIVE=1` for the HTTP API and `ALBION_NATS_LIVE=1` for
the NATS feed.

## Structure

```
web/
├── cmd/server/main.go            # entrypoint, graceful shutdown
├── .air.toml                     # live-reload config (air)
├── internal/crafting/            # domain: items, recipes, names, form state
│   ├── data/items.json           # curated craftable gear, highest tier only
│   ├── data/recipes.json         # base -> tier -> enchant -> ingredients
│   ├── data/names.json           # item id -> EN-US label
│   └── data/gen/                 # regenerates recipes/names from ao-bin-dumps
├── internal/market/              # Albion Online Data Project API client
│   ├── market.go                 #   prices, view and history endpoints
│   └── nats.go                   #   live order/history feed (not yet wired in)
└── internal/ui/                  # HTTP layer
    ├── server.go                 # handlers, cookie state, template wiring
    ├── plan.go                   # crafting plan rows and economics
    ├── prices.go                 # in-process price cache
    ├── demand.go                 # in-process trade-history cache
    ├── templates/                # html/template partials
    └── static/app.css            # Albion dark theme
```

## How it works

- The full page is a `layout.html` shell.
- Every control lives in one `<form>` that posts to `/crafting` via htmx
  (`hx-trigger="change delay:150ms"`), and the `#app` fragment is swapped
  in place — no client-side state library.
- Crafting state is persisted in an HttpOnly cookie so it survives reloads.
- Item, recipe and name data are embedded into the Go binary at build time.
- The plan table prices every tier/enchant variant of the selected item:
  materials and station cost on one side, output price and demand on the other,
  with profit and gain derived from both. Any cell can be overridden by hand
  with a `price[ITEM_ID]` field, and each material chooses its own trade city
  and buy mode (instant vs. buy order).

## Market data

- Prices and trade history come from the
  [Albion Online Data Project](https://east.albion-online-data.com/api-docs)
  HTTP API, region `asia`.
- Both are cached in process: prices for 10 minutes (failed fetches back off
  for a minute), and 30 days of daily trade history so switching the demand
  window (1/7/14/30 days) never costs another request.
- The eight hubs are selectable; the default sell city is Bridgewatch.
- `internal/market/nats.go` implements the live order/history feed but is not
  connected to the app yet — prices currently refresh only through the cache.

## Regenerating data

After a game patch, point the generator at both ao-bin-dumps exports and run:

```bash
AODP_FULL=~/ao-bin-dumps/items.json \
AODP_FORMATTED=~/ao-bin-dumps/formatted/items.json \
go generate ./internal/crafting
```

This rewrites `recipes.json` and `names.json`. `items.json` is the hand-picked
gear list and is never written by the generator.

**Adding a craftable item** (e.g. a new armour set) is a two-step process —
regenerating alone changes nothing for items the generator has never seen,
because it walks the curated `items.json` list rather than the dump:

1. Add one entry per piece to `data/items.json` (sorted by `label`), taking
   `uniqueName`/`baseUniqueName` from the ao-bin-dumps `items.json` and the
   `label` from `formatted/items.json`:

   ```json
   {
     "uniqueName": "T8_ARMOR_LEATHER_DRAGON",
     "baseUniqueName": "ARMOR_LEATHER_DRAGON",
     "label": "Dragonslayer Jacket"
   }
   ```

   Only the highest tier goes in; tiers 4–8 and enchants 0–4 are expanded by
   the generator.

2. Run `go generate ./internal/crafting` and confirm the new base appears in
   `recipes.json` (all 25 tier/enchant variants) and its ingredient names in
   `names.json`.

Note that artefact crafting itself (e.g. `50× Fire Dragon Scales → Dragonhide
Padding`) is *not* modelled: artefacts are ingredients, not curated entries,
so that whole chain sits outside the recipe book by design.

## Notes

- Item art is loaded from `render.albiononline.com`.
- htmx is currently loaded from the unpkg CDN; swap it for a vendored copy
  under `static/` if you need fully offline builds.
- The `Refresh Data` and `Use Focus` controls are stored but not yet part of
  the profit calculation.
