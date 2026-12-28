# State persistence

Every form post writes the complete crafting configuration into an HttpOnly
cookie, so a reload or a new tab comes back to the same item, controls, and
manual prices. A corrupt cookie falls back to defaults instead of breaking
the page.

## Sub-features

- `persist-cookie` sets the state cookie on every form post.
- `persist-replay` restores the state on a later page read.
- `persist-prices` keeps manual price overrides across requests.
- `persist-corrupt` recovers to defaults from an unreadable cookie.

## How to get to it (user POV)

- Change any control; the change posts itself and the cookie is set behind
  the scenes.
- Reload the page: the same item, quantity, and prices come back.

## Driving it with curl

Preconditions:

- `bash $VERIFY/scripts/doctor.sh` passes.
- `mkdir -p $VERIFY/artifacts/state-persistence`.
- A cookie jar exists: it is created by the first `post.sh`.

- **Set state.** Run `bash $VERIFY/scripts/post.sh item=T8_ARMOR_LEATHER_DRAGON quantity=5 stationFee=1000 price[T8_ARMOR_LEATHER_DRAGON]=424242 > $VERIFY/artifacts/state-persistence/set.html` and `cp $VERIFY/.run/last-headers.txt $VERIFY/artifacts/state-persistence/set-headers.txt`. The headers contain `Set-Cookie: albion_state=` with `HttpOnly`.
- **Replay it.** Read the page with the jar. Run `curl -s -b $VERIFY/.run/cookies.jar -c $VERIFY/.run/cookies.jar http://127.0.0.1:8091/ -o $VERIFY/artifacts/state-persistence/replay.html` and `python -c "import sys; h=open(sys.argv[1],encoding='utf-8').read(); assert '<option value=\"T8_ARMOR_LEATHER_DRAGON\" selected>' in h, 'item not restored'; qty=h.split('name=\"quantity\"')[1].split('</input>')[0] if False else h; assert 'value=\"5\"' in h, 'quantity not restored'; assert 'value=\"1000\"' in h, 'stationFee not restored'; assert 'value=\"424242\"' in h, 'override not restored'" $VERIFY/artifacts/state-persistence/replay.html`. A fresh `GET /` renders Dragonhide Jacket selected, quantity 5, fee 1000, and the manual price typed back into its input.
- **Fragment replay.** Run `curl -s -H 'HX-Request: true' -b $VERIFY/.run/cookies.jar http://127.0.0.1:8091/ -o $VERIFY/artifacts/state-persistence/fragment.html` and assert it starts with `<div id="app"` while still showing `value="5"`. The htmx path sees the same state.
- **Corrupt cookie recovers.** Run `curl -s -H 'Cookie: albion_state=%%%not-base64' http://127.0.0.1:8091/ -o $VERIFY/artifacts/state-persistence/corrupt.html` and `python -c "import sys; h=open(sys.argv[1],encoding='utf-8').read(); assert '<title>Albion Optimizer</title>' in h; assert '<option value=\"T8_MAIN_ARCANESTAFF\" selected>' in h" $VERIFY/artifacts/state-persistence/corrupt.html`. The page renders with defaults instead of a 500.
- **Proof.** `set-headers.txt` (the cookie being set), `replay.html` (state
  restored in a second view), `fragment.html` (htmx path), `corrupt.html`
  (recovery), plus the assertion output.

## Gotchas

- The server never merges the cookie into a post: a `post.sh` that omits a
  field resets it, and the *new* cookie then holds the reset. Always carry
  changed fields forward inside the same call.
- Assert `selected`/`value=` in a **second** request; the response of the post
  that set the value only proves it was accepted, not persisted.
- The cookie is HttpOnly — it never appears in page HTML, only in
  `Set-Cookie` headers (`last-headers.txt`).
- `curl` without `-c` does not store cookies: a replay with a fresh jar looks
  like state was lost.
- The corrupt-cookie step sends its own header and must not touch the jar.
- Restore the baseline afterwards with `bash $VERIFY/scripts/post.sh`
  (no arguments), or leave it and let `cleanup.sh` drop the jar.
