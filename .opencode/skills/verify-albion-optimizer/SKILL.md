---
name: verify-albion-optimizer
description: Verify the Albion Optimizer web app (Go + htmx crafting cost planner, single-page HTTP UI) by launching it locally and driving its real form-post surface with curl. Reach for this before claiming any user-facing change to the crafting plan, pricing, controls, or state handling works.
---

# Verify Albion Optimizer

The app is a server-rendered page: `GET /` returns the full layout, and every
control change causes htmx to POST the whole form to `POST /crafting`, which
answers with the `#app` fragment and sets an HttpOnly state cookie. There is no
client-side state library and no API besides this one page — so driving it
faithfully means replaying exactly those form posts.

## Conventions

- Run every command from the repository root.
- `VERIFY=.opencode/skills/verify-albion-optimizer` — prefix every helper call
  with `bash $VERIFY/scripts/…` (scripts locate the repo themselves, so they
  work from any cwd once the path resolves).
- One instance per checkout. Its state lives in `$VERIFY/.run/` (pid, port,
  cookie jar, server log). Never drive a server you started some other way —
  `doctor.sh` only vouches for the recorded pid.
- `python` must be on PATH; HTML assertions in the feature files use it.
- Treat the commands in the feature files as literal: keep `key=value` pairs,
  quoted aria-labels, and paths unchanged.

## Launch

```bash
bash $VERIFY/scripts/launch.sh          # default port 8091
bash $VERIFY/scripts/launch.sh 8123     # or pick a port
```

It builds `./cmd/server` into `$VERIFY/.run/server.exe`, starts it with
`ADDR=:<port>`, and waits until the instance is **usable**: `/healthz` answers
`ok` *and* `GET /` renders `<title>Albion Optimizer</title>`. Success prints
`launch: ready http://127.0.0.1:<port> (pid …)`. On failure it prints the tail
of `$VERIFY/.run/server.log` and removes the stale state.

The app needs no database, migrations, or seed data: item and recipe data are
compiled into the binary. External market data arrives lazily from the Albion
Online Data Project API on first render (see Evidence).

Teardown is [Cleanup](#cleanup); there is nothing else to install.

## Doctor

```bash
bash $VERIFY/scripts/doctor.sh
```

Read-only, run it first whenever anything looks off: recorded pid alive, the
recorded port answers `/healthz` with `ok`, `GET /` contains the app title and
`id="crafting-form"`. Exit `0` means the instance is worth driving; on failure
it prints the last log lines. If it fails after a machine reboot or a crash,
relaunch (the script reuses a live instance, replaces stale state, and refuses
a port someone else already owns).

## Drive

The harness is plain HTTP. Two request shapes cover the whole app:

- **Full page** (identity, first visit, cookie replay):

  ```bash
  curl -s -b $VERIFY/.run/cookies.jar -c $VERIFY/.run/cookies.jar \
    http://127.0.0.1:8091/ -o $VERIFY/artifacts/<feature>/page.html
  ```

- **Form post** (every user interaction — this is what htmx sends):

  ```bash
  bash $VERIFY/scripts/post.sh item=T8_ARMOR_LEATHER_DRAGON quantity=5 \
    > $VERIFY/artifacts/<feature>/step.html
  ```

`post.sh` sends the complete form with `HX-Request: true` (so the server
answers the `#app` fragment, not the layout) through the cookie jar, and saves
response headers to `$VERIFY/.run/last-headers.txt`.

**The server rebuilds state from the POST alone — it never merges the
cookie.** Fields you omit reset to the baseline in `post.sh` (`item`
Arcane Staff, `quality=2`, `quantity=1`, `stationFee=0`, `sellCity=Bridgewatch`,
`sellMode=order`, `location=bonus-city`, `zoneQuality=2`, `hideoutPower=1`,
`dailyBonus=none`, `demandDays=7`). When a recipe changes several things or
carries state across steps, pass them all in the same call.

Full form vocabulary (values the UI actually offers):

| field | values |
|---|---|
| `item` | any `<option value>` of the Item select, e.g. `T8_MAIN_SWORD` |
| `quality` | `1`–`5` (Normal … Masterpiece) |
| `demandDays` | `1`, `7`, `14`, `30` |
| `quantity`, `stationFee` | integers ≥ 0 |
| `sellCity`, `buyCity[<ITEM_ID>]` | `Black Market`, `Bridgewatch`, `Brecilien`, `Caerleon`, `Fort Sterling`, `Lymhurst`, `Martlock`, `Thetford` |
| `sellMode` | `order`, `instant` |
| `buyMode[<ITEM_ID>]` | `instant`, `order` |
| `location` | `bonus-city`, `hideout`, `island` |
| `zoneQuality` | `1`–`6` |
| `hideoutPower` | `1`–`9` |
| `dailyBonus` | `none`, `10`, `20` |
| `refreshData`, `useFocus` | `1` to check the box (absent = unchecked) |
| `price[<ITEM_ID>]` | positive number — a manual unit price that beats the market |

Stable handles to assert on: `<title>Albion Optimizer</title>`,
`id="crafting-form"`, `<h2>Crafting Plan</h2>`, `<select name="item">`,
`<td class="enchant">`, output price inputs whose `aria-label` is
`<Item label> T<tier>` or `<Item label> T<tier>.<enchant> price`, material
inputs/selects labelled `<material name> price|market|trade`, and the empty
state `No recipe data for this item.`

HTML assertions are literal `python -c` one-liners that read a saved artifact
and `assert` on it — a non-zero exit is a failed proof, not a warning.

## Evidence

Artifacts go to `$VERIFY/artifacts/<feature>/<step>.html|.txt` (created per
feature by the recipe). For every proof:

- **Exercise the real user path.** Post the form the way htmx does; `/healthz`
  is for `doctor.sh` only and never proves a feature.
- **Capture the action and the resulting state**, not just the final screen:
  save the response body of the step, and when the step's evidence is a
  header (e.g. `Set-Cookie`), copy `$VERIFY/.run/last-headers.txt` into the
  artifact directory before cleanup.
- **Verify side effects.** State changes must show in a *second* view: a
  re-rendered `value="…"` / `selected` attribute, or a fresh `GET /` replaying
  the cookie.
- **Be honest about live data.** Prices and demand come from the Albion Online
  Data Project API at render time, cached in-process for 10 minutes (failed
  fetches back off for a minute). Offline or rate-limited runs still prove
  structure and anything driven by manual `price[…]` overrides — report a
  live-quote step as blocked with the reason instead of weakening it, and
  never mock the boundary. The API allows 100 requests/min; keep one instance
  for the whole run so the cache, not your patience, absorbs re-renders.
- Record the feature id with every artifact file name.

## Cleanup

```bash
bash $VERIFY/scripts/cleanup.sh
```

Kills only the pid recorded in `$VERIFY/.run/` (escalating to `taskkill //F
//PID` if a plain kill is refused — never a process name, never the port's
occupant), then removes `$VERIFY/.run/` including the cookie jar and scratch
headers. **Artifacts survive**: the script prints the kept files, and a proof
run is incomplete until that listing shows the captured evidence.

## Helpers

All executable; invoke as shown from the repo root:

| helper | invocation | does |
|---|---|---|
| launch | `bash $VERIFY/scripts/launch.sh [port]` | build, start, wait until usable |
| doctor | `bash $VERIFY/scripts/doctor.sh` | read-only health of *our* instance |
| post | `bash $VERIFY/scripts/post.sh key=value …` | htmx-faithful form post |
| cleanup | `bash $VERIFY/scripts/cleanup.sh` | stop recorded pid, keep artifacts |

## Feature map

`$VERIFY/features/README.md` is the maintained verification source: baseline
preconditions, driving conventions, proof/skip reporting, and the feature
entry contract. Read the index, open the feature file for the behavior under
test, and follow it literally. A proof that drives one convenient entry point
is incomplete when the map lists others.
