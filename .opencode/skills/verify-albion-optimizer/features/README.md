# Albion Optimizer verification map

This directory is the maintained source for verifying the user-facing behavior
of the Albion Optimizer web app. Read this index before driving the app, then
use the matching feature file as the recipe.

## Baseline preconditions

- Launch from the repository root: `bash $VERIFY/scripts/launch.sh` (default
  port 8091). The app embeds its item and recipe data, so an empty checkout is
  enough; no database or seed step exists.
- Run `bash $VERIFY/scripts/doctor.sh` and require every check `ok` before
  driving. Never drive an instance that this run did not start.
- Start every recipe from the baseline state: `bash $VERIFY/scripts/post.sh`
  with no arguments submits the default form (Arcane Staff, quality Good,
  quantity 1, Bridgewatch sell order, bonus city, demand 7 days).
- Create the feature's artifact directory first:
  `mkdir -p $VERIFY/artifacts/<feature>`.

## Driving conventions

- All commands run from the repository root; `VERIFY` is
  `.opencode/skills/verify-albion-optimizer`.
- Every user interaction is `bash $VERIFY/scripts/post.sh key=value …`; the
  server rebuilds state from the POST alone, so carry forward any field a
  previous step changed or it resets to baseline.
- Use `curl -s -b $VERIFY/.run/cookies.jar -c $VERIFY/.run/cookies.jar <url>`
  for page reads that must see the session cookie.
- Assert HTML with literal `python -c` one-liners against saved artifacts; a
  non-zero exit fails the proof.
- Treat commands as literal: keep quoted aria-labels, `key=value` pairs, and
  paths unchanged.
- Prices and demand are live market data (10-minute in-process cache). Steps
  that depend on them report `blocked: <reason>` when the API is unreachable
  instead of being rewritten; manual `price[…]` overrides are the deterministic
  path for economics.

## Proof and skip reporting

- Capture the user action and the resulting state, not only the final screen:
  save each step's response body, and copy `.run/last-headers.txt` into the
  artifact directory when a header (e.g. `Set-Cookie`) is the evidence.
- Prove side effects in a second view: a re-rendered `value=`/`selected`
  attribute or a fresh `GET /` replaying the cookie.
- Record the feature id in each artifact file name.
- Report an unreachable path with the attempted command and the unmet
  precondition. Do not report a skipped entry point as verified through a
  different path.
- After `bash $VERIFY/scripts/cleanup.sh`, confirm the printed artifact listing
  still contains this run's files.

## Feature entry contract

Each feature file starts with an H1 title and one paragraph describing the
user-visible behavior. It then uses exactly four H2 sections in this order:

1. `Sub-features` lists short IDs with one line for each behavior.
2. `How to get to it (user POV)` lists every user entry point.
3. `Driving it with curl` starts with `Preconditions:` and uses labeled
   bullets that pair each user action with an exact command and observable
   result.
4. `Gotchas` lists traps that can waste or invalidate a verification run.

Keep implementation details out of the map. Name only user paths, stable
handles, required state, commands, and observable proof.

## Features

- [Crafting plan](./crafting-plan.md) covers the default plan, switching
  items, the 25 tier/enchant rows, and the no-recipe empty state.
- [Plan economics](./plan-economics.md) covers station fee, manual price
  overrides, and the profit/gain/cost columns recomputing.
- [Market pricing](./market-pricing.md) covers sell city/mode, per-material
  buy city/mode, the demand window, and live quotes.
- [State persistence](./state-persistence.md) covers the state cookie being
  set, replayed on later requests, and rejected when corrupt.
- [Item catalog](./item-catalog.md) covers the picker contents, including the
  Dragonslayer set, and label sorting.
