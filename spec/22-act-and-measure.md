# Spec 22: Prioritise, act, measure (proposed 2026-09-17)

Spec 19 is the promise, spec 21 builds the loop (recommended, rank,
verify, confirm, onboarding, brief, plans). This spec is the next layer:
the product stops at "here is the fix" today; it must carry the customer
through doing the fix and show, per fix, what it bought. Four stages, one
sentence each:

- **Track** (built): where do I stand, engine by engine, question by question.
- **Prioritise** (§2): four buckets the customer already thinks in: earn an
  external mention, create a page, refresh a page, fix something technical.
- **Act** (§3–§5): rewrite a page into the blocks engines cite; surface every
  external page the engines cite for competitors and draft the outreach;
  visit the site as each AI crawler and report what it got.
- **Measure** (§6): every fix at day 14 and day 28, citation share on its
  questions from our runs, AI referral sessions and key events from GA4.

Depends on spec 21 PRs 2–6 (`rankFixes`, `rating.Verify`, the `confirm`
run). Nothing here changes the score or the counting rules of spec 15.

## 0. Rules this spec keeps

- We never publish to the customer's site and never post anywhere. "One
  click" means copy, download, or a verified re-crawl; never a push.
- Every number shown is counted by Go from our own data or read from the
  customer's analytics. The landing page may quote an industry figure only
  with its source; the product shows the customer's own (§4.1).
- Every model output is validated and capped in Go before storage; page
  text and engine answers stay untrusted (`llm.untrusted` preamble).
- Rewrites, outreach, bot audits and GA4 need a claimed site **and a live
  plan**: each spends on the first click, so the gate is `active` and not the
  claim (amended 2026-09-20 — "only a claimed site" was never the same thing
  as paid, and §7's own `Limits(plan)` already assumed a plan). The free
  rating shows the first three opportunities and the bucket headings; the
  rest is the plan's, and the whole opportunity list is `everPaid`.
- No Google rankings are measured, so no copy says "rankings follow".

## 1. The gap

| Stage | Built today | Missing | Section |
|---|---|---|---|
| Prioritise | `Fix.Category`, `Effort`, `rankFixes` (21 §3) | The four buckets as the shape of the Fixes page and the Overview's "what do I change" | §2 |
| Act: content | Artifacts built in Go from the profile (JSON-LD, llms.txt, FAQ page, comparison) | Rewriting the customer's *existing* page: citable passages, FAQ, comparison rows, from its own text | §3 |
| Act: earn | `presence:*` fixes with `Sources` hosts; per-answer citations with host | The list of external URLs cited beside competitors and not us, by kind, with a draft per URL and a status that persists | §4 |
| Act: technical | `robots`, `jsonld`, `server_rendered` from one crawl as ourselves | The same site fetched as GPTBot, ClaudeBot, PerplexityBot…: UA blocks, 403/404/500, sitemap gaps; a corrected robots.txt | §5 |
| Measure | Baseline, verify, confirm, `moved` (21 §4) | Day-14 and day-28 checkpoints per fix; AI referral sessions and key events | §6 |

## 2. Prioritise: four buckets

`Fix.Bucket string` in `earn|create|refresh|technical`, set in
`fixCandidates` from the same lookup that gives effort (21 §3), so a key
without a bucket fails the same test:

| bucket | keys |
|---|---|
| `technical` | `robots`, `jsonld`, `server_rendered`, `bot_blocked:*`, `broken:*`, `sitemap` (§5) |
| `refresh` | `definition`, `structure`, `faq`, `accuracy`, `rewrite:*` (§3) |
| `create` | `entity_page`, `comparison` |
| `earn` | `presence:*` |

Order inside a bucket is `rankFixes`, unchanged. The Fixes page becomes
four sections in the order technical, refresh, create, earn (cheapest to
own first; a section with nothing says "nothing to fix here"). The
Overview's "what do I change" (21 §6) shows the top fix overall and one
line per other bucket: "earn: 6 pages cite competitors on your questions".

**Tests, written first.** Every key from `fixCandidates` on the fixture
has a bucket; `presence:g2.com` is `earn`; `rewrite:/pricing` is
`refresh`; the API's fixes list groups by bucket in that order and omits
empty groups. ~60 lines, Go plus `api.ts`.

## 3. Act: rewrite a page

**What it is.** The customer picks one of their own pages, we fetch it and
return the blocks engines cite, built from that page's text and the
profile facts: self-contained passages that answer a buying question in
their first sentence, a FAQ, and comparison rows when the fix is a
comparison. Copy per block; the FAQ ships with its JSON-LD (existing
`faqJSONLD`). The page's own words are the source; the model rearranges
and tightens, it does not learn facts.

**Endpoint.** `POST /api/site/rewrite {"url": string, "fix_key": string}`
(`authed`, plan-gated §7). The URL must be on the site's domain or a
subdomain (`crawl.SameSite`), else 422; a fix key is optional and picks the
questions. Creates a job of kind `rewrite`; `GET /api/site/drafts` lists
results. At most `Limits(plan).Rewrites` per seven days (Indie 3, Company
10), 429 with the plan named.

**The job** (`rating.Rewrite`, worker):

1. Fetch the page with the existing crawler (SSRF-guarded, robots
   obeyed, body ≤ 512 KB, readable text ≤ 12,000 chars). A title with no
   text is a JavaScript shell: fail the draft with "we could not read this
   page" (CLAUDE.md pattern), never send an empty excerpt.
2. Build the brief in Go: the questions (the fix's `Queries`, else the
   site's list capped at 8), for each the top winner's excerpt from the
   last run's `Diagnosis` (≤ 300 chars), the profile facts, the claims the
   judge marked wrong about us (`ClaimRow`), the page text.
3. `llm.Rewrite(brief)` returns JSON, `reasoning` off, retried once:
   `{"passages":[{"question","heading","text"}],"faq":[{"q","a"}],"comparison":{"columns":[],"rows":[[]]},"notes":[]}`.
4. Validate and cap: ≤ 8 passages, each 40–120 words, the heading ≤ 80
   chars; ≤ 8 FAQ, answer ≤ 60 words; comparison ≤ 6 rows × 4 columns,
   first column is us or a competitor from the run; notes ≤ 5 × 30 words.
   **The number rule:** every digit run in a passage, answer or cell must
   occur in the page text or the profile (`llm.numbersIn`), or the block is
   dropped with a note "removed: a number the page does not state". A
   passage that names a competitor not in the run is dropped.
5. Store in `drafts` (§8) with `kind = 'rewrite'`, `target = url`,
   `fix_key`, `body` jsonb, `cost_usd`; `MaxUSD` 0.50 per draft.

**The fix it creates.** A draft adds a fix candidate `rewrite:<host><path>`
(bucket refresh, effort M, artifact the draft id) to the site's fix list
until the customer marks it done. The host is in the key because a rewrite
may be on any subdomain (`crawl.SameSite`); a key that is a bare path is
one stored before that and belongs to the site's own domain. Verification
(21 §4.1) for this key: the re-crawl fetches `https://<host><path>` and
passes when any FAQ question or passage heading from the draft appears in
the page text (case-insensitive substring). The confirm run (21 §4.2) then re-asks the draft's questions.

**Page.** `/app/drafts/{id}`: the original text on the left, the blocks on
the right, Copy on each, "Copy all as Markdown", "Copy FAQ JSON-LD", and
the notes (what was removed and why). No editor; the customer pastes into
their CMS.

**Tests, written first.**
- `llm`: a fixture reply with a passage stating "4,000 customers" when the
  page says "400" drops the passage and adds the note; nine passages cap
  at eight; a competitor not in the run is dropped; the request body
  carries the page text under the untrusted preamble (decode, CLAUDE.md).
- `crawl.SameSite`: `www.acme.com`, `blog.acme.com` pass; `acme.com.evil.io`
  and `evil.io/acme.com` fail.
- `api`: a URL off-site is 422; the fourth rewrite in a week on Indie is
  429 naming the plan; the draft lists back with its cost; a JS-shell
  fixture yields a failed draft with the message and spends nothing.
- `rating.Verify`: `rewrite:/pricing` verifies when the fixture page
  contains one FAQ question, not before.

PR 2 (`llm.Rewrite`, validation, ~250 lines), PR 3 (job, endpoint,
`drafts` migration, verify key, ~250 lines), PR 4 (page, ~300 lines).

## 4. Act: earn external citations

### 4.1 Opportunities, counted

An *opportunity* is a URL cited in an answer that names a competitor and
does not name us, on a host that is not ours. Go, no model:
`rating.opportunities(r, tracked) []Opportunity`:

```
type Opportunity struct {
    URL, Host, Kind string   // kind: community|video|review|listicle|other
    Answers         int      // answers citing it (the rank)
    Queries         []string // questions those answers were for
    Competitors     []string // brands named in those answers, by count
    Engines         []string
}
```

Kind is a host and path lookup in Go: `community` (reddit.com, quora.com,
news.ycombinator.com, *.stackexchange.com), `video` (youtube.com,
youtu.be, vimeo.com), `review` (g2.com, capterra.com, trustradius.com,
trustpilot.com, producthunt.com, gartner.com), `listicle` when the path or
a read page's title matches `best|top|alternatives|vs|compare|review`,
else `other`. No domain authority is claimed: the rank is `Answers`
descending, then queries, then URL, and the card says "cited in 9 answers
across 3 questions" (the count is the reason, spec 16's lesson).

`Rating.Opportunities`, capped at 25, replaces nothing: `presence:*` fixes
stay and link into it. **ExternalShare** `Overall.ExternalShare float64`
is cited URLs off our domain over all cited URLs, shown as "82% of the
pages engines cite on your questions are not yours"; that is the
customer's number, and the only one the product states.

### 4.2 Status that survives runs

`opportunities` table (§8): `(site_id, url) PK`, `status` in
`new|contacted|won|skip`, `updated_at`. `PUT /api/site/opportunities/{url}`
sets status. **Won is counted, not clicked:** at the end of every full
run, any opportunity URL that now appears in an answer naming us is set
to `won` with the run id; the customer can set `contacted` and `skip`
only. The list endpoint merges the run's opportunities with the table and
keeps `won` and `contacted` rows visible even when the URL was not cited
this week.

### 4.3 The draft

`POST /api/site/outreach {"url": string}`: the URL must be an
opportunity from the site's last full run (else 422; the model never
writes to an arbitrary target). `llm.Outreach` writes ≤ 150 words for the
kind: a reply for community (opens with the affiliation disclosure, adds
one fact the thread lacks), an inclusion request for a listicle (names the
page, the questions it answers, one line on what the list is missing), a
creator note for video, a profile-claim checklist for review sites (no
model call; Go text). Same untrusted preamble, the number rule of §3, cap
150 words, stored in `drafts` with `kind = 'outreach'`. Limit
`Limits(plan).Outreach` per seven days (Indie 5, Company 25).

**Tests, written first.**
- `rating`: fixture answers where g2.com/x is cited beside a rival on two
  questions and never beside us yields one opportunity with `Answers` 2,
  kind `review`; a URL cited beside us is not an opportunity; our own
  subdomain is never one; `ExternalShare` is 0.8 on the fixture.
- `db`: the run-end sweep sets `won` when the fixture's after-run cites
  the URL beside us; a customer PUT cannot set `won`.
- `llm`: the community draft starts with the disclosure sentence; a reply
  over 150 words is truncated at a sentence end; a fixture reply carrying
  a number absent from the facts is dropped.
- `api`: outreach on a URL not in the last run is 422; the free rating's
  public result shows three opportunities and a locked count.

PR 5 (`opportunities`, `ExternalShare`, sweep, table, ~300 lines), PR 6
(`llm.Outreach`, endpoint, ~200 lines), PR 7 (the Earn section of the
Fixes page: list, status, draft, ~300 lines).

## 5. Act: open the doors to AI crawlers

We cannot see the customer's server logs. We can do what the logs would
show: visit the site as each crawler and record what it got. That is
honest, costs cents, and catches the common failures: a robots.txt
disallow, a WAF or Cloudflare "block AI bots" rule (403 or 1010 to the
bot UA, 200 to a browser), a sitemap that lists 404s, a 500 on a cited
page.

**`crawl.BotAudit(ctx, site) BotAudit`.** Bots, one table in Go:
`GPTBot`, `OAI-SearchBot`, `ChatGPT-User`, `ClaudeBot`, `PerplexityBot`,
`Google-Extended`, `Bingbot`. URLs: the homepage, the pages cited in the
last run that are ours (≤ 10), and the first entries of `sitemap.xml` up
to 20 total. For each bot: the robots.txt verdict per URL (existing
parser), then a `GET` with that User-Agent, recording status, bytes and
milliseconds; then the same URL once as our default UA for the control.
Rate: one request per second per host, ≤ 160 requests, `HEAD` is not used
(WAF rules differ). Findings:

| key | when | effort | artifact |
|---|---|---|---|
| `bot_blocked:<bot>` | robots disallows, or the bot UA gets 403/429/503 and the control gets 200 on any URL | S | corrected `robots.txt` (Go: existing lines plus `User-agent: <bot>` / `Allow: /`), or the sentence naming the WAF setting when robots allows and the UA is refused ("Cloudflare → Security → Bots → allow verified AI bots") |
| `broken:<n>` | n URLs from the sitemap or citations return 404/410/500 to every UA | S | the URL list |
| `sitemap` | no sitemap at `/sitemap.xml` or robots `Sitemap:` | S | none |

Stored as `Rating.BotAudit` on full runs (it runs at the start of every
weekly run) and on demand by `POST /api/site/audit`, once per day per
site (`ErrRanToday` semantics, kind `audit`, no `runs` row: the result is
stored in `sites.bot_audit jsonb` with `bot_audit_at`). Findings are fix
candidates through `fixCandidates`, so ranking, verification (21 §4.1:
the next audit no longer reports the key) and the confirm run apply
without new code. **Only claimed sites on a live plan are audited**: we
fetch with a crawler's name only on a site whose owner asked and is paying.
Reading an audit already taken is `everPaid` like the rest of the dashboard.

**Page.** The Technical section of the Fixes page shows the matrix: bots
as rows, "allowed / blocked by robots / refused (403) / broken" as cells,
the audit time, "Audit again". Each finding is a fix card with Copy.

**Tests, written first.**
- `crawl`: a fixture server that returns 403 to `GPTBot` and 200 to the
  default UA yields `bot_blocked:GPTBot` with the WAF sentence, not a
  robots.txt; robots `Disallow: /` for `ClaudeBot` yields the corrected
  file that keeps every existing line and adds the allow; a sitemap with a
  404 yields `broken:1` with the URL; requests to one host are spaced ≥ 1 s
  (count and time them, spec 16's robots lesson); the total never exceeds
  160.
- `rating`: audit keys land in bucket `technical`, effort S, and verify
  when the next audit is clean.
- `api`: `POST /api/site/audit` twice in a day is 429; a free rating never
  triggers one; the audit writes no `runs` row.

PR 8 (`crawl.BotAudit`, the corrected robots builder, ~300 lines), PR 9
(the run hook, the endpoint, `sites` columns, fix keys, ~200 lines), PR
10 (the matrix and cards, ~250 lines).

## 6. Measure: day 14, day 28

### 6.1 From our runs

A checkpoint is computed on read, not stored: for a fix in `fixes_done`,
`t0 = verified_at` (or `done_at` when unverifiable), and the checkpoint
run is the last full run at or before `t0 + 14d` and `t0 + 28d`
(`db.RunAtOrBefore`). `rating.fixState` at baseline, D14 and D28 gives
`Named`, `Cited`, `Recommended` on the fix's questions and our share of
voice on them (`shareOfVoice` restricted to those queries). `moved` uses
21 §4.2's floor. A checkpoint whose run does not exist yet reads "day 14
on 1 Oct". Won opportunities (§4.2) whose first `won` run falls in the
window are listed under the fix when their queries overlap.

`GET /api/site/fixes` carries `checkpoints: [{day, run_id, at, named,
cited, recommended, sov, moved}]`. The fix card shows a three-column
strip: baseline → day 14 → day 28. The weekly brief's block 2 (21 §7)
reads it: "Pricing FAQ, live 3 Sep: named 1 → 3 of 5 at day 14."

### 6.2 From the customer's analytics

Company plan. GA4 read access through OAuth (`analytics.readonly`), the
refresh token encrypted at rest (`GEO_TOKEN_KEY`, AES-GCM, key from env,
never logged), property id chosen from the list the token can read.
`GET /api/site/analytics/connect` starts the flow, the callback stores
`sites.ga4_property`, `sites.ga4_token`; `DELETE` revokes and clears.

Each weekly run, one Data API query: sessions and key events by
`sessionSource` for the past 28 days, filtered to the AI sources table in
Go (`chatgpt.com`, `chat.openai.com`, `perplexity.ai`,
`gemini.google.com`, `copilot.microsoft.com`, `claude.ai`, `you.com`),
stored in `runs.ai_traffic jsonb` as `{source: {sessions, key_events}}`.
The Overview's "where do I stand" gains one line: "AI engines sent 41
visits and 3 key events in 28 days"; a fix's checkpoint strip adds the
28-day AI sessions at baseline and at D28 when the property is connected.
No "conversions" or "pipeline" copy beyond GA4's own key events; a CRM is
not in this spec (§9).

**Tests, written first.**
- `db.RunAtOrBefore` returns the last full run, never a `confirm` or the
  audit, and nothing for a date before the first run.
- `api`: a fix verified 20 days ago has a D14 checkpoint with a run id and
  a D28 checkpoint with `at` only; the moved flag follows the floor.
- `report`: block 2 prints the strip; "no meaningful change yet" when D14
  is not moved; the block is omitted when nothing is done.
- `analytics`: the fixture GA4 response is filtered to the AI sources and
  summed; a token store round-trips through the cipher and the ciphertext
  differs per call (nonce); a run on a site without a property writes
  nothing and calls nothing.

PR 11 (`RunAtOrBefore`, checkpoints on the API and card, brief block 2,
~300 lines), PR 12 (GA4 OAuth, token store, the weekly query, the two
lines of copy, ~400 lines, Company only).

## 7. Plan limits

`db.Limits(plan)` (21 §8) grows `Rewrites`, `Outreach` per seven days and
`Analytics bool`: Indie 3, 5, false; Company 10, 25, true. The bot audit
is on both plans. The same shared-caller test covers the new fields.

**Open since 2026-09-20: there is no Starter row here.** 19 §4.1 was amended
to three paid plans and this section was written for two. Nothing in it is
built yet, and its amendment marks this row open rather than guessing at it,
so do not build these three fields until the author gives Starter its values.

## 8. Schema (one migration, `013_act.sql`)

```
drafts        (id bigserial PK, site_id, run_id NULL, kind text CHECK (kind IN ('rewrite','outreach')),
               target text, fix_key text, body jsonb, cost_usd numeric, error text, created_at)
opportunities (site_id, url text, status text CHECK (status IN ('new','contacted','won','skip')),
               won_run_id bigint NULL, updated_at, PRIMARY KEY (site_id, url))
sites         + bot_audit jsonb, bot_audit_at timestamptz, ga4_property text, ga4_token bytea
runs          + ai_traffic jsonb
```

`drafts` has an index on `(site_id, created_at DESC)`; the seven-day
limits count it. `sites` reads go through `siteCols` (CLAUDE.md).

## 9. Not in this spec

- Publishing to a CMS (WordPress, Webflow, Shopify). Copy and verify is
  the v1 of "one click"; a push is its own spec once three customers ask.
- Reading real bot logs (Cloudflare Logpush, a log upload). The audit
  reproduces what the logs would show; log ingestion comes when the audit
  misses something a customer's logs caught.
- Domain authority for opportunities. The count of citing answers is the
  rank; a DR number would be someone else's and unexplained.
- CRM pipeline. GA4 key events are the measured conversion; HubSpot or
  Pipedrive attribution is a later spec.
- Auto-posting anywhere, ever.

## 10. PRs, in order, each under 400 lines

| PR | What | Section | Needs |
|---|---|---|---|
| 1 | `Fix.Bucket`, grouped Fixes page, Overview lines | §2 | 21 PR 2 |
| 2 | `llm.Rewrite`, validation, the number rule | §3 | — |
| 3 | `rewrite` job, endpoint, migration 013, `rewrite:*` verify | §3, §8 | 2, 21 PR 3 |
| 4 | Drafts page | §3 | 3 |
| 5 | Opportunities, `ExternalShare`, won sweep, table | §4.1–4.2 | 3 (migration) |
| 6 | `llm.Outreach`, endpoint | §4.3 | 5 |
| 7 | Earn section: list, status, drafts | §4 | 6 |
| 8 | `crawl.BotAudit`, corrected robots builder | §5 | — |
| 9 | Audit hook, endpoint, fix keys, `sites` columns | §5 | 8, 3 |
| 10 | Technical matrix and cards | §5 | 9 |
| 11 | Checkpoints, brief block 2 | §6.1 | 21 PR 6 |
| 12 | GA4 connect, token store, weekly query | §6.2 | 11 |

1, 2, 8 and 11 are independent and start in parallel; 3 lands the one
migration, so 5 and 9 wait for it.

**How it is built.** Each PR is one Opus 5 implementation agent
(`model: opus`, `isolation: worktree`) given this spec's section, spec
21's section it depends on, and the project CLAUDE.md; tests first, `make
test` and `npm run build` green before the PR opens; a Fable or Opus
review pass reads the diff against the tests listed here before merge.
Budget per PR is the spec's line estimate; an agent that needs more stops
and reports rather than growing the PR.
