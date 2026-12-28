# Market pricing

Every price in the plan can be read from a chosen hub in a chosen order type:
the sell side decides where the crafted item is valued, and each material can
be bought elsewhere. Demand shows how much of the output traded in a selected
window.

## Sub-features

- `pricing-sell-city` re-prices the output in the selected hub.
- `pricing-sell-mode` switches between sell order and instant sell.
- `pricing-buy-city` overrides the hub a material is bought in.
- `pricing-buy-mode` switches a material between instant buy and buy order.
- `pricing-demand-window` changes the demand column window.
- `pricing-live-quotes` renders fetched prices with their age badge.

## How to get to it (user POV)

- Change **Sell at** or **Sell type** in the controls.
- Change the **market** select next to any material cell.
- Change **Demand Window** in the controls.

## Driving it with curl

Preconditions:

- `bash $VERIFY/scripts/doctor.sh` passes.
- `mkdir -p $VERIFY/artifacts/market-pricing`.
- Baseline: `bash $VERIFY/scripts/post.sh item=T8_MAIN_SWORD`.

- **Sell city.** Run `bash $VERIFY/scripts/post.sh item=T8_MAIN_SWORD sellCity=Caerleon > $VERIFY/artifacts/market-pricing/sell-city.html` and `python -c "import sys; h=open(sys.argv[1],encoding='utf-8').read(); sel=h.split('name=\"sellCity\"')[1].split('</select>')[0]; assert '<option value=\"Caerleon\" selected>' in sel, sel" $VERIFY/artifacts/market-pricing/sell-city.html`. The Sell at select renders Caerleon selected, and output quotes now come from that hub.
- **Sell mode.** Run `bash $VERIFY/scripts/post.sh item=T8_MAIN_SWORD sellMode=instant > $VERIFY/artifacts/market-pricing/sell-mode.html` and assert the `sellMode` select has `<option value="instant" selected>`. The output cell now prices against the other side of the book.
- **Per-material hub.** Run `bash $VERIFY/scripts/post.sh item=T8_MAIN_SWORD 'buyCity[T4_METALBAR]=Lymhurst' > $VERIFY/artifacts/market-pricing/buy-city.html` and `python -c "import sys; h=open(sys.argv[1],encoding='utf-8').read(); sel=h.split('aria-label=\"Metal Bar market\"')[1].split('</select>')[0]; assert '<option value=\"Lymhurst\" selected>' in sel, sel" $VERIFY/artifacts/market-pricing/buy-city.html`. Only that material's market select moves; the other cells keep their hubs.
- **Per-material trade.** Run `bash $VERIFY/scripts/post.sh item=T8_MAIN_SWORD 'buyMode[T4_METALBAR]=order' > $VERIFY/artifacts/market-pricing/buy-mode.html` and assert the `Metal Bar trade` select has `<option value="order" selected>`.
- **Demand window.** Run `bash $VERIFY/scripts/post.sh item=T8_MAIN_SWORD demandDays=1 > $VERIFY/artifacts/market-pricing/demand.html` and `python -c "import sys; h=open(sys.argv[1],encoding='utf-8').read(); assert 'Demand (1d)' in h; assert '<option value=\"1\" selected>' in h.split('name=\"demandDays\"')[1].split('</select>')[0]" $VERIFY/artifacts/market-pricing/demand.html`. The column header and the Demand Window select both move to 1 day.
- **Live quotes (network).** Inspect `sell-city.html`: run `python -c "import re,sys; h=open(sys.argv[1],encoding='utf-8').read(); ph=re.findall(r'placeholder=\"(\d+)\"',h); age=re.findall(r'class=\"age age-\d+\">(\d+h\+?)<',h); print('quoted inputs',len(ph),'age badges',len(age))" $VERIFY/artifacts/market-pricing/sell-city.html`. When the Albion Online Data Project API is reachable, quoted inputs and age badges are non-zero; print `blocked: market API unreachable` (and stop) when both are zero on a fresh instance.
- **Proof.** The five control artifacts with their assertions, plus the quote
  census from the last step (or the blocked report with its reason).

## Gotchas

- Prices are cached in-process for 10 minutes and failed fetches back off for
  a minute — an empty quote census on a long-running instance may be a stale
  or backed-off cache, not a broken UI. Relaunch only if the doctor is
  otherwise healthy and you need a cold cache; the API allows 100 requests
  per minute.
- The output cell has no city select of its own: the sell hub is proven
  through the Sell at control, not the table.
- `Black Market` is a valid hub for materials but rarely prices crafted
  output; pick `Caerleon` or `Bridgewatch` for sell-side quotes.
- Demand values need both trade history and an output price; `Bought / day`
  stays `—` until both exist.
- Per-material selections are stored per item id: switching items starts from
  the defaults again for that item's materials.
