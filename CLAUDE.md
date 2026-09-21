# GEO Engine

Read `PRD.md` and the step spec in `spec/` before changing anything.

## Layout
- `cmd/geo` one binary: `query`, `crawl`, `rate` (CLI), `serve` (JSON API + embedded React app + in-process worker)
- `internal/engine` AI engine adapters; all LLM engines are one OpenRouter adapter with native web search
- `internal/llm` OpenRouter client and the three prompts (profile, queries, judge)
- `internal/rating` the pipeline (`rating.go`), fix candidates, diagnoses, share of voice (`insights.go`), artifacts (`artifacts.go`); `internal/score` the formula; `internal/match` deterministic mention matcher
- `internal/db` pgx, embedded migrations, job queue; `internal/api` JSON handlers, CSRF, SPA serving
- `frontend/` React 19 + TypeScript + Material UI 9 + Motion, built by Vite into `internal/api/dist` (embedded)

## Rules
- `make test` before claiming anything works. DB tests need `docker compose up -d`.
- DB-touching packages share one database and truncate the same tables, so tests must run with `go test -p 1 ./...` (what `make test` does); plain `go test ./...` fails intermittently.
- Frontend is React + MUI + Motion by explicit decision (2026-09-07); no templ/htmx. `make frontend` before `go build`/`go test`.
- MUI 9 has no system props: put `fontWeight`, `alignItems`, `color` etc. in `sx`, never as direct props.
- TypeScript runs with `erasableSyntaxOnly`: no parameter properties in constructors.
- Every LLM output is validated and capped before use; page text and engine answers are untrusted.
- Engine models and lists are env config, never hardcoded in callers.

## Patterns (lessons from things tests caught)
- Go's `json.Marshal` escapes `<`/`>` as `<`; tests that inspect request bodies must decode or use an encoder with `SetEscapeHTML(false)`.
- CSS grid children need `minWidth: 0` (or `minmax(0, 1fr)` columns) or wide tables blow out the mobile viewport; measure `scrollWidth` vs `clientWidth` after layout changes.
- Alias rules live in `internal/match.Aliases`; the first word of a multi-word brand is deliberately not an alias ("Best Buy" → "best").
- Go structs with json tags (llm.Profile, engine.Answer) serialize lowercase; structs without tags (rating.Rating, score.Breakdown) serialize with Go field names. Mirror that exactly in `frontend/src/api.ts`.
- Perplexity models must not get the OpenRouter web plugin; Gemini citations are redirect URLs, use the annotation title as host (see `llm.NormalizeCitation`).
- Engine model defaults are cost decisions backed by measurements in `spec/01-spike.md`; re-measure before changing them.
- Fix gains are computed, never estimated by the LLM: mutate a copy of the score inputs and recompute (`rating.gain`). The LLM only writes copy for Go-built candidates and every LLM field has a Go fallback.
- The judge model lists unverifiable statements as wrong claims no matter how the prompt is worded; the structural fix is a per-claim kind label plus `llm.unverifiedRe`. Prefer enumerated labels over negative instructions.
- Motion `whileInView` reveals leave sections invisible in full-page screenshots and add nothing here; keep motion to the score ring.
- Never gate content on an animation: a block that starts at `opacity: 0` and waits for JS stays invisible whenever a frame does not land (throttled tab, screenshot, thumbnail). Content is readable at rest; motion is additive.
- A `motion.*` element wrapped in a MUI component (`Stack component={motion.span}`) loses its animation props and is invisible to `AnimatePresence`, which then never unmounts exited children. Animated children are bare motion elements.
- MUI `sx` multiplies unitless `borderRadius` by the 8px shape unit, so `borderRadius: 3` is 24px. Radii are written as pixel strings.
- Never chain a commit after a piped test run: `go test ... | grep` exits with grep's status, so a red suite still commits. Run the tests as their own command, or `set -o pipefail`, before any `git commit`.
- Tests truncate every table they touch, so they run against `geo_test` (`make test` creates it; the test helpers default to it). Never set `DATABASE_URL` to the dev database when running tests: that wiped the dev accounts and a paid-for rating twice before the databases were split.
- The dev backend is a compiled binary. After a Go change, `go build` and restart `geo serve`, or the browser keeps talking to the old code while tests pass against the new.
- `aria-label` on a MUI `TextField` lands on the wrapper div, not the input; put it in `slotProps.htmlInput` or screen readers and `input[aria-label]` selectors both miss it.
- The browser pane throttles CSS transitions as well as animation frames, so a transitioned width or layout reads mid-flight for seconds. To verify layout at rest, set `transition: none` on the element in the page, measure, then restore.
- A prompt that lists template forms ("is X worth it", "X for small teams") gets those forms back verbatim, whatever the market. Describe the audience and the buying moments instead, and enforce the hard rule (no brand names in queries) in Go, not in the prompt (`llm.Queries`, spec/08).
- Run a dropping filter before a cap, never after: capping first starves the filter of the extras requested to replace what it drops.
- React Router links do not perform the native anchor jump: `/#pricing` changes the URL and scrolls nowhere. `ScrollOnNavigate` in App.tsx handles hashes and scroll-to-top; a browser check of a nav link must assert `scrollY`, not the URL.
- A reasoning model can spend the entire `max_tokens` budget on hidden thinking and return empty content, which surfaces as "invalid json after retry". JSON tasks send `reasoning:{enabled:false}` so the budget means the reply; models that refuse ("Reasoning is mandatory") are retried with headroom (`llm.chat`).
- When a live run fails, read the logs: filtering timestamped lines out of `go test` output hid the "reply hit the token cap" line that named the cause.
- A counted fact that is not a score input gets a test that flips it on every result and asserts the score is unchanged (`TestCitedIsCountedBesideTheScoreNotInsideIt`), so nobody can slip it into the weights without a red suite.
- `gofmt -w internal/` reformats files you did not touch when an earlier edit left struct fields misaligned; run `gofmt -l` before staging and read the diff stat for files you do not recognise.
- Merging a stack of PRs: retarget the dependent PR to `main` BEFORE merging its base, and never pass `--delete-branch` while a PR still points at that branch. Deleting the base auto-closes the dependent, and a closed PR whose base is gone cannot be reopened or retargeted. Recovery: push the old tip back (`git push origin <sha>:refs/heads/<base>`, the sha being the merge commit's `^2`), reopen, retarget to main, then delete the branch. This cost a rebuild of five PRs once and a recovery twice.
- A shared column list beats three copies: `SiteByUser`, `SiteByID` and `ActiveSites` each spelled out the same `SELECT`, so a new column could reach the dashboard and not the scheduler. One `siteCols` const plus a `scanSite` helper, and a test that reads a new field back through every one of them.
- Any value a customer types that ends up inside a model prompt is validated by shape in Go (`countryRe`, `langRe`), never trusted: a wrong ISO code is not a cosmetic bug, it silently asks a whole run in the wrong country.
- A CSV built from model or customer text must escape leading `=` `+` `-` `@` tab CR (`api.csvSafe`), or a spreadsheet runs the cell as a formula whatever the file extension says.
- A cookie-less POST is refused by the CSRF gate (403) before authentication runs, so a test that means to prove an auth rule must send a matching CSRF token or it proves nothing.
- A fetched page with a title and no readable text is a JavaScript shell. Treat it as unread (`pageNotes`), never send it to a writer: given an empty excerpt and a citation count, the model invented a reason the page wins.
- A prompt handed a count as evidence restates the count as the reason unless told the count is the question ("cited in 9 answers"). Say so in the prompt and assert a page fact in the live check.
- Fetching several cited pages on one host must fetch that host's robots.txt once (`crawl.Pages`); a per-page fetch asked the same host three times and the test counted it.
- A cost change to an engine call is judged on the answers, not the bill: brands per answer and answers cut mid-sentence (`TestLiveEngineCost` prints both). A 700-token cap saved ten cents a run and dropped Claude's brands per answer from 6.8 to 3.1; mention agreement looked perfect only because that customer is never named.
- The cost of an engine answer is the provider's per-search fee, not the tokens; decompose with OpenRouter's `cost_details` before choosing a lever. A twelve-times-cheaper model cut a third.
- `zsh` arrays start at 1: `chain=(a b c); ${chain[0]}` is empty. A merge loop written that way skipped its first PR and never reached its last.
- `fixCandidates` drops every fix whose `EstGain` is 0 and then caps the list at eight, so a measured finding that is not a score input (the bot audit) has to be exempted from the filter and sorted ahead of the cap (`fromAudit`), or the most important technical fix never reaches the customer.
- `make test` runs Go only. TypeScript is checked by `npm run build` (`tsc -b && vite build`), which is what the Docker build runs, so add a field to a type in `api.ts` and run the frontend build before pushing or the deploy fails while the suite is green.
- A job's lock must be honoured for longer than the job itself runs, or a rolling deploy (two containers overlap) re-claims a run in flight and pays the engines twice. The worker heartbeats `locked_at` every minute (`keepLocked`, `db.TouchJob`) so `db.LockTTL` stays short for a dead container, and `TestTheLockWindowOutlivesSeveralHeartbeats` pins beats-per-window so a longer job cannot silently reopen the race.
- Adding `DISTINCT` to an `INSERT ... SELECT $1, ...` loses Postgres' parameter type inference and fails with "column is of type bigint but expression is of type text". Cast every placeholder in a `SELECT DISTINCT` list (`$1::bigint`). The dedupe itself is needed: one `ON CONFLICT DO UPDATE` may not touch the same row twice.
- A job whose failure the customer can see must write that failure to the row the customer polls (`FinishDraft` with a nil body and a sentence), or the draft page waits forever on a body that will never come; and a paid model call is never re-run by the queue, the failure is the answer (`draftJob`). Three queue attempts on top of `llm.jsonTaskOn`'s own retry billed one click six times.
- A key that identifies a page carries its host, not just its path (`RewriteKey`): `crawl.SameSite` accepts subdomains, so a path-only key verified `blog.acme.com/pricing` against `acme.com/pricing` forever and collided two pages into one fix. Changing a key's shape needs the old shape to keep working — a remainder starting with `/` is the site's own domain.
- A fixture row must carry every field real rows always carry (`Named: false`, not absent), or an optional-field fallback written for older data (`Named ?? Mentioned`) quietly changes what the check measures: a cited-only answer counted as named until the row said `Named: false`.
- A ban on words in generated text matches whole words, never substrings: a substring check for "tutor" failed a correct query on the buyer's own word "tutorials" (`TestLiveBuyerFanout`), which would have kept a right answer red forever.
- Adding a model call inside an existing step (the labeller inside `Queries`) shifts every fake router's call indices and counts, so tests reading `calls[1]` or asserting `len(calls) == 2` go red with nothing broken. Route by prompt text or index from the end, never by position.
- MUI and Tailwind both ship, by decision, so cascade layers decide every conflict between them: Tailwind's output sits in a layer and emotion's does not, and an unlayered rule beats a layered one at any specificity. That asymmetry is load-bearing in both directions. It is why a Tailwind utility structurally cannot reach `.wk-landing` (the landing's CSS is unlayered, so preflight is never imported and no utility can override it), and it is why `[&_svg]:size-[15px]` silently lost to `.MuiSvgIcon-root { font-size: 1.5rem; width: 1em }` and rendered a 24px icon inside a 28px button. A Tailwind class that must win over an MUI style needs `!`, which is an important declaration beating a normal one across layers, not decoration.
- A change to a shared leaf is a change to every page that renders it: the icon-size regression above was measured as 0 by an overflow sweep that had run before the leaf was converted, and only axe was re-run after. Re-run the whole measurement after touching anything shared, not the subset that looks related.
- `build.emptyOutDir` is false because `outDir` is outside the Vite root and `.gitkeep` must survive for `go:embed all:dist`, so the build clears `dist/assets` itself. Without that, dist accumulates every bundle ever built (68 files for one live entry), all embedded in the binary and all served 200 by the static handler — old application code, and for a while the dev fixture, reachable by anyone who knew a filename.
- An `<img>` draws any response body that decodes, whatever the status: icons.duckduckgo.com answers a host with no icon `404` plus a grey placeholder PNG, so `onError` never fired and the monogram fallback never ran (mem0.ai's "logo" was a grey arrow). No CORS header comes back, so a page cannot read the status or the pixels, and real icons are often 48x48 too, so size cannot tell them apart. The status has to be ours to state: favicons go through `GET /api/icon/{host}` (`icon.go`), a miss is a bodiless 404, and img-src is back to `'self'`. Verify a fallback by asking for a host that has no icon, not only ones that do.
