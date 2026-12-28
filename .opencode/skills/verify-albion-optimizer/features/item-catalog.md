# Item catalog

The Item select offers every curated craftable entry, label-sorted, with the
gear art previewed beside it. The Dragonslayer set is part of the catalog, and
entries without a recipe stay selectable and say so.

## Sub-features

- `catalog-count` lists the full curated set in the picker.
- `catalog-dragonslayer` includes the three Dragonslayer pieces with plans.
- `catalog-sorted` orders options by label.
- `catalog-preview` shows the selected item's art.

## How to get to it (user POV)

- Open the Item select on any page load.
- Pick a Dragonslayer piece: its plan renders like any other gear.

## Driving it with curl

Preconditions:

- `bash $VERIFY/scripts/doctor.sh` passes.
- `mkdir -p $VERIFY/artifacts/item-catalog`.
- Baseline page: `bash $VERIFY/scripts/post.sh > $VERIFY/artifacts/item-catalog/baseline.html`.

- **Full picker.** Run `python -c "import re,sys; h=open(sys.argv[1],encoding='utf-8').read(); opts=re.findall(r'<option value=\"([^\"]+)\"',h.split('name=\"item\"')[1].split('</select>')[0]); print(len(opts),'options'); assert len(opts)==268, len(opts); assert opts[:3]" $VERIFY/artifacts/item-catalog/baseline.html`. It prints `268 options`.
- **Label order.** Run `python -c "import re,sys; h=open(sys.argv[1],encoding='utf-8').read(); labels=[m for m in re.findall(r'<option value=\"[^\"]+\"[^>]*>([^<]+)</option>',h.split('name=\"item\"')[1].split('</select>')[0])]; assert labels==sorted(labels), [ (a,b) for a,b in zip(labels,sorted(labels)) if a!=b ][:3]" $VERIFY/artifacts/item-catalog/baseline.html`. The options are in ascending label order.
- **Dragonslayer present.** Run `python -c "import sys; h=open(sys.argv[1],encoding='utf-8').read(); block=h.split('name=\"item\"')[1].split('</select>')[0]; [(_ for _ in ()).throw(AssertionError(l)) for l in ['Dragonslayer Hood','Dragonslayer Jacket','Dragonslayer Shoes'] if ('>'+l+'<') not in block]" $VERIFY/artifacts/item-catalog/baseline.html`. All three pieces are selectable.
- **Dragonslayer plan.** Run `bash $VERIFY/scripts/post.sh item=T8_SHOES_LEATHER_DRAGON > $VERIFY/artifacts/item-catalog/dragon-shoes.html` and `python -c "import re,sys; h=open(sys.argv[1],encoding='utf-8').read(); out=re.findall(r'aria-label=\"Dragonslayer Shoes T(\d)(?:\.(\d))? price\"',h); print(len(out),'rows'); assert len(out)==25, len(out)" $VERIFY/artifacts/item-catalog/dragon-shoes.html`. It prints `25 rows`; the ingredient columns are Leather and the Dragonhide Trim artefact.
- **Preview art.** Run `python -c "import sys; h=open(sys.argv[1],encoding='utf-8').read(); assert 'https://render.albiononline.com/v1/item/T8_SHOES_LEATHER_DRAGON' in h; assert 'alt=\"Dragonslayer Shoes\"' in h" $VERIFY/artifacts/item-catalog/dragon-shoes.html`. The preview image points at the item's render URL with the label as its alt text.
- **Proof.** `baseline.html` (count, order, three Dragonslayer entries),
  `dragon-shoes.html` (25 rows + preview), plus the assertion output.

## Gotchas

- The count assertion is against the **item** select only; other selects have
  their own option sets.
- The option count is a property of the curated `items.json`: a regenerated
  data set may legitimately change it — report the new number rather than
  forcing 268 if the app was deliberately updated.
- Preview art loads from `render.albiononline.com`; offline runs still show
  the `img` tag (assert the tag, not the pixels).
- Labels are display text: assert `Dragonslayer Jacket`, not the id, inside
  option text; ids live in `value=`.
- Reset with `bash $VERIFY/scripts/post.sh` (no arguments) after driving.
