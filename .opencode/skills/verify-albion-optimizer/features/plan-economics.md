# Plan economics

The plan's Cost, Profit, and Gain columns price the selected recipe: material
quantities times their unit prices, plus the station fee, set against the
output price. Manual price overrides make the whole calculation deterministic
without touching the market.

## Sub-features

- `econ-overrides` replaces fetched quotes with typed unit prices.
- `econ-cost` sums material counts × prices plus the station fee.
- `econ-profit` sets revenue against cost and renders Profit and Gain.
- `econ-incomplete` leaves the margin blank when a material has no price.
- `econ-stored-controls` keeps quantity, focus, and refresh flags in state.

## How to get to it (user POV)

- Type a unit price into any `price` input in the plan table; the table
  re-posts on change and the row recomputes.
- Change Station Fee in the controls; Cost and Profit move immediately.

## Driving it with curl

Preconditions:

- `bash $VERIFY/scripts/doctor.sh` passes.
- `mkdir -p $VERIFY/artifacts/plan-economics`.
- Baseline form: `bash $VERIFY/scripts/post.sh item=T8_MAIN_SWORD` (the
  Broadsword; its T4 recipe is `16× Metal Bar` + `8× Leather`).

- **Override all four T4 prices.** Run `bash $VERIFY/scripts/post.sh item=T8_MAIN_SWORD price[T4_METALBAR]=100 price[T4_LEATHER]=50 price[T4_MAIN_SWORD]=3000 > $VERIFY/artifacts/plan-economics/overrides.html`. Each override renders back as `value="100"`, `value="50"`, `value="3000"` in its input.
- **Cost and Profit recompute.** Run `python -c "import re,sys; h=open(sys.argv[1],encoding='utf-8').read(); row=[r for r in re.findall(r'<tr>.*?</tr>',h,re.S) if 'price[T4_MAIN_SWORD]' in r][0]; cells=[re.sub(r'<[^>]+>','',c).strip() for c in re.findall(r'<td[^>]*>.*?</td>',row,re.S)]; print(cells); assert '2000' in cells, 'Cost 16*100+8*50'; assert '1000' in cells, 'Profit 3000-2000'; assert '50.0%' in cells, 'Gain'" $VERIFY/artifacts/plan-economics/overrides.html`. It prints the row cells containing `2000`, `1000`, `50.0%`.
- **Station fee lands in Cost.** Run `bash $VERIFY/scripts/post.sh item=T8_MAIN_SWORD price[T4_METALBAR]=100 price[T4_LEATHER]=50 price[T4_MAIN_SWORD]=3000 stationFee=1000 > $VERIFY/artifacts/plan-economics/fee.html` and the same python assertion against `fee.html` expecting `3000`, `0`, `0.0%`. Cost = fee + materials, so Profit and Gain fall to zero.
- **Incomplete prices blank the margin.** Run `bash $VERIFY/scripts/post.sh item=T8_MAIN_SWORD price[T4_MAIN_SWORD]=3000 > $VERIFY/artifacts/plan-economics/incomplete.html` and `python -c "import re,sys; h=open(sys.argv[1],encoding='utf-8').read(); row=[r for r in re.findall(r'<tr>.*?</tr>',h,re.S) if 'price[T4_MAIN_SWORD]' in r][0]; assert '&mdash;' in row or '—' in row, 'expected blank margin'" $VERIFY/artifacts/plan-economics/incomplete.html`. With materials unpriced the row shows `—` instead of a quietly low cost.
- **Stored-but-inert controls.** Run `bash $VERIFY/scripts/post.sh item=T8_MAIN_SWORD quantity=25 useFocus=1 refreshData=1 > $VERIFY/artifacts/plan-economics/stored.html` and `python -c "import sys; h=open(sys.argv[1],encoding='utf-8').read(); assert 'value=\"25\"' in h; assert h.count('checked')>=2" $VERIFY/artifacts/plan-economics/stored.html`. Quantity, Use Focus, and Refresh Data are all kept.
- **Proof.** The five artifacts plus the assertion output: overridden prices
  rendering back, Cost/Profit/Gain values in `overrides.html` and `fee.html`,
  the blank margin in `incomplete.html`.

## Gotchas

- `quantity` is stored but does not scale the per-craft Cost column — do not
  assert Cost × quantity.
- `useFocus` and `refreshData` are stored but not yet part of the calculation
  or the cache: their proof is persistence, never a changed profit.
- Overrides beat fetched quotes per item id and are tier-specific
  (`price[T4_…]` does not touch T5 rows).
- Other rows in the same table still show live or blank prices; assert only
  inside the row containing the input you overrode.
- Overrides live in the cookie: they persist across steps until you post a
  form without them. Reset with `bash $VERIFY/scripts/post.sh` (no arguments).
