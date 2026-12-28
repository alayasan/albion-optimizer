# Crafting plan

Choosing an item renders its crafting plan: one row per tier 4–8 and enchant
0–4 the recipe book defines, ingredient columns named after material
families, and a priced output cell per row.

## Sub-features

- `plan-default` renders a plan for the default item on a first visit.
- `plan-select` switches the plan when another item is chosen in the picker.
- `plan-rows` fills all 25 tier/enchant rows for a full recipe.
- `plan-rowspans` keeps ingredient columns that do not change with enchant
  merged across a tier's five rows.
- `plan-empty` shows the empty state for a picker entry with no recipe.

## How to get to it (user POV)

- Open `http://127.0.0.1:8091/` — the Item select already shows a plan for
  the default item (Arcane Staff).
- Choose another Item; the form posts itself ~150 ms after the change and the
  table swaps in place.

## Driving it with curl

Preconditions:

- `bash $VERIFY/scripts/doctor.sh` passes.
- `mkdir -p $VERIFY/artifacts/crafting-plan`.

- **Default plan.** Read the first page. Run `curl -s -b $VERIFY/.run/cookies.jar -c $VERIFY/.run/cookies.jar http://127.0.0.1:8091/ -o $VERIFY/artifacts/crafting-plan/default.html`. The artifact contains `<title>Albion Optimizer</title>`, `<h2>Crafting Plan</h2>`, and the Item select has `<option value="T8_MAIN_ARCANESTAFF" selected>`.
- **Switch item (the user path).** Choose the Dragonslayer Jacket. Run `bash $VERIFY/scripts/post.sh item=T8_ARMOR_LEATHER_DRAGON > $VERIFY/artifacts/crafting-plan/dragon.html`. The response is the `#app` fragment (it starts with `<div id="app"`), names `Dragonslayer Jacket` in the results head, and its Item select shows `T8_ARMOR_LEATHER_DRAGON` selected.
- **All 25 rows.** Run `python -c "import re,sys; h=open(sys.argv[1],encoding='utf-8').read(); rows=re.findall(r'<td class=\"enchant\">(\d)</td>',h); out=re.findall(r'aria-label=\"Dragonslayer Jacket T(\d)(?:\.(\d))? price\"',h); print('enchant cells',len(rows),'outputs',len(out)); assert len(out)==25 and len(rows)==25, (rows,out)" $VERIFY/artifacts/crafting-plan/dragon.html`. It prints `enchant cells 25 outputs 25`: tiers 4–8 each with enchants 0–4.
- **Rowspan merging.** The Dragonslayer Jacket needs Leather every enchant but a Dragonhide artefact only once per tier. Run `python -c "import sys; h=open(sys.argv[1],encoding='utf-8').read(); assert 'rowspan=\"5\"' in h, 'expected merged artefact cell'; assert h.count('Leather price')>=25, h.count('Leather price')" $VERIFY/artifacts/crafting-plan/dragon.html`. The artefact price cell appears once per tier with `rowspan="5"`, while the Leather input appears on every row.
- **Empty state.** Choose the Royal Sigil, a picker entry with no recipe. Run `bash $VERIFY/scripts/post.sh item=QUESTITEM_TOKEN_ROYAL_T4 > $VERIFY/artifacts/crafting-plan/empty.html` and `python -c "import sys; h=open(sys.argv[1],encoding='utf-8').read(); assert 'No recipe data for this item.' in h; assert 'Royal Sigil' in h" $VERIFY/artifacts/crafting-plan/empty.html`. The heading still renders and the table shows the empty-state row instead of rows.
- **Proof.** The five artifacts above are the proof: `default.html` (identity + default plan), `dragon.html` (25 rows + merged cells), `empty.html` (empty state), plus the printed assertion output.

## Gotchas

- Counting `<tr>` elements is unreliable: merged ingredient cells remove
  cells from a tier's later enchant rows, so rows do not all have the same
  cell count. Count `<td class="enchant">` or the output `aria-label`s.
- `Leather price` counts material inputs across rows; ingredient labels come
  from the material family (`Leather`, `Metal Bar`), not the item id.
- A partial `post.sh` call resets every omitted field to baseline — selecting
  an item after changing `quantity` without repeating `quantity=…` silently
  returns quantity to 1.
- The Item select carries all entries, including ones with no recipe; picking
  one must show the empty state, not an error page.
- Restoring the baseline after this feature: `bash $VERIFY/scripts/post.sh`
  with no arguments.
