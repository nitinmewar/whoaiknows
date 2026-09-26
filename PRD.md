# GEO Engine: Product Requirements (v2, as shipped 2026-09-12)

This describes the product as it runs today: what it measures, what each
page shows, and the states each page can be in. It says nothing about how
pages should look. Per-topic detail lives in `spec/`; the API contract is
separate.

## 1. What it is

GEO Engine tells a business whether AI assistants (ChatGPT, Gemini,
Perplexity, Claude, Google AI Overviews) recommend it when a buyer asks the
questions that lead to a purchase, why it loses the questions it loses, and
what to change. A free public rating is the hook; paid plans from $29 to
$129 a month track the questions weekly and hand over the fixes. Target: 100
paying customers, run by one operator.

The score is the headline. The product is the loop: see where you stand,
see why you lose a question, get one move, publish it, see next run whether
it worked.

## 2. Who uses it

A business that already spends to be found (ads, SEO, content) and has
someone who can edit its website. Typically a founder or marketing lead at a
5 to 50 person software or services company, a small consultancy or local
services business, or a one-person marketing team at a niche B2B product.
They have no analyst; the report has to be the analyst. They care about 10
to 50 buying questions, not a thousand keywords. One user per account.

## 3. Non-goals
- No content writing service, agency work or outreach.
- No classic Google rank tracking.
- No teams, seats, roles, white-label, multi-domain.
- No PDF export, no daily runs. Nothing is promised that the code lacks.

## 4. Vocabulary

Every page uses these words and only these.

- **engine**: one AI assistant asked a question: ChatGPT, Gemini, Perplexity, Claude, Google AI Overviews. Five, and `engine.Names` is the list (Grok was a sixth from 2026-09-19 to 2026-09-21; withdrawn)
- **query / prompt**: one buying question, written the way a person types it into an assistant: first person, 12 to 30 words, never containing a brand name
- **answer**: what one engine said to one query, with the URLs it cited
- **run**: every tracked query asked on every engine once. Kinds: `free` (the public rating) and `weekly` (a tracked run, scheduled or started by hand)
- **named**: the brand appears in the answer text
- **cited**: the brand's own site is among the answer's cited URLs
- **mentioned**: named or cited; the number the score uses
- **position**: where the brand sits in the ordered list of brands an answer offers as options; 1 is first
- **sentiment**: positive, neutral or negative, judged only where named
- **accuracy**: ok, partial or wrong: whether the engine's description matches the site
- **searched**: the answer carried citations, so the engine actually searched rather than answering from memory
- **score**: 0 to 100, one number per run and one per engine (section 6)
- **signals**: eight AI-readability checks on the site itself, computed from the crawl
- **share of voice**: answers naming each brand, per engine; the customer's row first
- **competitor / rival**: a brand the customer tracks (up to 5) or one the engines name more often than the customer
- **steal**: a query where a rival is named and the customer is not, on every engine
- **head to head**: queries where one answer named both the customer and a rival
- **diagnosis**: one lost query: who took it, the passage of the answer around the winner, what was cited, and why
- **fix**: one change to make, with a category, the queries it targets, the sources and rival involved, an artifact, and a computed gain
- **gain**: the score recomputed with the fix applied, minus the current score; never estimated by a model
- **artifact**: a paste-ready deliverable attached to a fix: Organization JSON-LD, llms.txt, entity page, FAQ page with FAQPage JSON-LD, comparison draft
- **claim**: a statement an engine made about the brand that contradicts the site, with a correction
- **source**: a host the engines cited, typed as review site, forum, listicle, competitor, docs, news, directory or other, with a one-line move
- **page note**: one cited page that was read: what it is, why engines cite it, which brands it recommends, where the customer appears, the move (beat, join, pitch, listing)
- **market**: one country and one language (ISO codes) a tracked site is measured in; default US English
- **retired query**: a query no engine named any brand on for two runs in a row, taken out of rotation and replaced; restorable
- **fix done**: a fix the customer marked done; the state of its target queries at that moment is frozen as the baseline

## 5. The pipeline, in one paragraph

Crawl the homepage and up to ten internal pages. Extract a profile (name,
aliases, what it does, category, audience, location, up to three
competitors). Write the queries, or load the tracked ones. Ask every engine
every query once. Match mentions deterministically, judge position, sentiment
and accuracy per answer. Score. Then build the report: headline, diagnoses,
fixes with gains, artifacts, claims, share of voice, typed sources, the
competitor board, and, on tracked runs only, read the ten most-cited pages.
A free rating takes about a minute; a tracked run at fifty queries a few
minutes. Each stage reports progress, so a running job can be watched live.

## 6. The score

`score = round(100 × (0.50·mention rate + 0.20·position + 0.15·accuracy + 0.15·signals))`

Mention rate is mentioned over attempted (failed engine calls excluded).
Position averages {1st: 1, 2nd: .75, 3rd: .5, later: .25} over mentioned
answers. Accuracy averages {ok: 1, partial: .5, wrong: 0}. Signals is the
weighted share of the eight checks present. A score is flagged unreliable
when fewer than half the engine calls succeeded. Cited and searched counts
are shown beside the score, never inside it. Two runs of the same site on
the same day differ by about four points, so a single-run change is noise;
alerts wait for a second run to confirm.

Signals and weights: AI crawlers allowed in robots.txt (3), content readable
without JavaScript (3), a definition sentence in the first 60 words (2), an
entity/about page (2), Organization JSON-LD (2), a question-shaped heading
(1.5), a citable paragraph of 100 to 170 words (1.5), llms.txt (reported,
weight 0).

## 7. The experience, page by page

### 7.1 Public

**Landing (`/`).** A domain and email form; "Rate my site" starts a free
rating and opens its result page. Explains the three things measured
(visibility, position, sources), how the score works, what the plan adds,
and the price. When a session exists the email is prefilled and the header
offers the dashboard.

**Result (`/r/{slug}`).** One free rating. Three states:
- *Pending*: the live run. Domain, the current stage in one sentence,
  elapsed time, a rail of five steps (read the site, understand the business,
  write the buyer questions, ask the engines, score and write fixes). Below,
  findings appear as they exist: pages read and the signal checks; who the
  business is (name, what it does); the query grid, one column per engine,
  each cell landing as named or not as the answer arrives; a running "named
  in x of y". A failed attempt with retries left says so and starts again.
- *Done*: score with its band, the domain, the one-sentence headline; four
  stats (score, answers naming you out of attempted, citations, points
  available from fixes); per-engine strip (score and named-in count per
  engine); the query-by-engine grid; top 3 fixes with their gains, details
  locked; the competitors named instead with share of voice; the cited
  sources by host; a call to the plan.
- *Failed*: a plain sentence (crawl or engines failed) and a way to try
  another domain.

Limits: one rating per domain per 30 days (a repeat opens the existing
result), three per email, per-IP and per-day caps.

**Full report (`/r/{slug}/full`, and `/app/runs/{id}/report` for tracked
runs).** Everything a run produced, in sections with a section nav:
1. Verdict: score, band, headline, the four stats.
2. Where you lose: one card per diagnosis (query, who was named in order,
   the passage around the winner, cited hosts and read pages, the why), plus
   the mention grid.
3. Fixes ranked by gain: category, gain, title, detail, the queries it
   targets, the sources and rival it involves, a jump to its artifact.
4. Ready to paste: the artifacts, one tab each, copyable.
5. What engines get wrong: each contradicting claim with the correction.
6. Share of voice: brands by engine, the customer first.
7. Where engines get their answers: hosts with type, citation count and the
   move.
8. AI-readable signals: the eight checks, pass or fail.
9. What each engine actually said: every answer verbatim, who was named,
   what was cited. Collapsed by default.
Empty states exist for every section (nothing to diagnose, no claims, no
sources, no artifacts).

**Auth (`/login`, `/signup`, `/auth/magic`).** Email and password, or a
magic link by email ("check your inbox"). Password can be set later from a
magic-link session.

### 7.2 App

Navigation: General (Overview, Queries, Competitors, Sources, Perception),
Optimize (Fixes, Runs), Account (Billing, and Admin for operator accounts).
The site's domain is shown at the top of the navigation.

Every screen below is behind the plan (§8). An account that has never paid
gets the billing prompt in place of all of them except Billing, Profile and
Admin — it names the domain the account is about to track and offers one
action, the plan. An account whose plan has ended sees every screen and its
whole history, with the actions that spend — Run now, Mark done, a rewrite,
an outreach draft, the audit, the full report, the exports — replaced by the
offer to start again. Checkout, the portal, the password, signing out and
attaching a finished free rating to the account are never behind either.

**Overview (`/app`).** The dashboard for the newest finished run (a tracked
run when one exists, else the free rating the site was claimed from). States
before that, all of them after checkout:
- No site and a free rating is waiting for this email: a claim card (attach
  this rating to the account).
- No site and that rating is still running: the live run, in the app.
- No site and nothing waiting: a domain field; rating from here runs the
  same free rating, shows the live run, then reveals the score before
  attaching the site and offering the dashboard.
- Site exists but its run is missing or pending: the live run.
With a run: a verdict line with score and share-of-voice rank; score over
time per engine, once there are two runs (before that, per-engine bars and a
note that a trend appears after the second run), with a note for any run
where an engine's model changed; a metric switch between score and
visibility; share of voice table; sources by host and by type; the top
three fixes with gains, each linking into the full report; named, cited and
searched counts; links to the public page and full report.

**Queries (`/app/queries`).** The tracked list, up to 50, with a counter
("12 of 50"), add, remove, save (enabled only when changed; saving replaces
the whole list). Each row shows whether it was written by the customer or
generated. A collapsed "Retired by the runs" section lists queries taken out
of rotation with the reason and date, each with Restore. Market: country and
language selectors, default US English, applied to tracked runs. Without a
site the page says to attach a rating on the Overview first.

**Competitors (`/app/competitors`).** Top to bottom: a verdict line naming
who is ahead and what changed; share of voice over time per brand, once
there are two runs, with rivals that entered since the last run; the board,
one row per rival: prompts they are named on, steals, head-to-head record,
average place, answers naming them, tracked or not, with a Track control
where the list has room; the prompt-by-prompt grid, a row per query and a
column per brand, each cell the number of engines naming that brand there;
a card per rival: what engines credit them with, how the customer stands
against them where both were named, the one move to take a slot, and the
pages engines read about them. At the bottom, the tracked list (up to 5,
editable, save on change), available even with no run yet. Degraded states:
a run from before the board shows share of voice only; missing write-ups
leave the numbers and say so.

**Sources (`/app/sources`).** Every host the run cited, most cited first,
with type, citation count and the move. Under a host, on tracked runs, one
block per page that was read: title as a link, the move label (beat it,
join it, pitch it, fix your listing), which brands it recommends and where
the customer appears ("you: #2" or "not named"), fact chips (comparison
table, prices, newest year, question headings), then what the page is, why
engines cite it, what to do. A page that could not be read (robots, 403,
timeout) shows its counts and "could not be read". On a free rating this
page says how many pages drive the answers and that a plan reads each one.

**Perception (`/app/perception`).** How each engine talks about the brand:
tone by engine from every answer that named it, then the contradicting
claims with corrections, then the diagnoses (where you lose). Empty states:
no engine named you yet; nothing contradicted the site.

**Fixes (`/app/fixes`).** The full ranked fix list with gain, targets,
evidence and the paste-ready artifact per fix. Each fix has Mark done and
Undo. A fix marked done shows when, and on later runs the before and after
on its target queries against the frozen baseline (named in x of y then, y
now). Without a run: rate the site first.

**Runs (`/app/runs`).** History, newest first: kind (free or weekly), status
(pending, done, failed), started and finished times, score. Done runs open
their full report; the free rating opens its public page. "Run now" starts a
tracked run (live plan only), refused while one is pending or after three
runs in seven days. A plan that has ended keeps the whole history here and
replaces "Run now" and the exports with the offer to start again. Exports:
this run's answers as CSV, the score history as CSV.

**Billing (`/app/billing`).** Plan status (none, active, past due,
cancelled), period end and whether it cancels then; one action: start the
plan (hosted checkout) or manage billing (hosted portal, cards and
cancellation). When billing is not configured the page says so. No API:
the product sells reports, not a data feed (2026-09-21).

**Admin (`/app/admin`, operator accounts only, 404 to everyone else).**
Counts: users, paying, became a site, free ratings today and over seven
days, jobs waiting, failed runs in 24 h. Spend this month by our sum beside
the provider's own meter and a warning when they disagree; spend by engine
and per answer. Recent runs and billing events.

### 7.3 Email

- Magic link.
- Weekly summary every Monday for each active site: score and movers, the
  top fixes, a link to the dashboard.
- Alerts, only when confirmed by two consecutive runs: a score drop of three
  or more, a competitor overtaking on share of voice, prompts that used to
  be won going quiet. The subject leads with the first alert.
- Operator mail when a tracked run fails or the daily spend cap refuses one.

## 8. The plan

Three plans, each priced per tracked website (decided 2026-09-26): Indie
$29/month (10 tracked queries, 3 competitors), Starter $79/month (25
queries, 3 competitors), Company $129/month (50 queries, 5 competitors; or
$1,290 a year, two months free, sold by email until checkout carries it).
The tiers differ by depth only. Every plan covers 1 domain, every supported
engine, a weekly run every Monday plus up to three runs per site in any
seven days, one market, CSV export, the full report for every run, and the
winning pages read. A second website is a second subscription at any tier,
never an add-on SKU; multi-domain accounts stay a non-goal until paying
customers ask (at 50 queries a domain costs ~$32/month in engine spend, so
a 3-domain $129 plan would run a 26% margin). The API token is gone
(2026-09-21): the product sells reports, not a data feed.

The app is the plan. An account that has never paid sees a billing prompt in
place of every app screen and nothing behind it; the free rating and its
public page are what a visitor gets for nothing. An account whose plan has
ended keeps reading everything it built — runs, lists, fixes, drafts,
history — and the edits that spend nothing, because a record of what the
engines said week by week cannot be backfilled and is the reason to come
back. It gets no new runs, drafts, exports or full reports. Anything that
spends money or shows paid detail needs a live plan, checked on the server
and re-checked by the worker before spending, and every refusal is 402.

This replaced "lists are editable before paying" (amended 2026-09-20): the
setup screens were in front of the paywall and the dashboard reads behind
them were not gated at all, so a signed-in account with no plan read the
whole product. spec/05 §Decisions carries the detail.

Payment pages are hosted by the billing provider; the app never shows a card
field.

## 9. Trust rules the pages must keep

- Every number on a page is measured. Model-written prose sits beside raw
  evidence the page also shows, and the page stands when the prose is
  missing.
- Nothing moves on a page that did not happen: the live run renders what
  the worker recorded, never a timer.
- Coverage is stated: answers completed out of attempted, which engine model
  ran, which pages could not be read.
- Named, cited and mentioned are never conflated in copy. A citation while a
  rival is recommended is not a win.
- A modelled gain is a scenario; observed movement after a fix is a fact;
  causation is never claimed.
- Model output never reaches a page with a bracketed placeholder or a
  remark about the evidence; it is dropped, and the facts remain.

## 10. Open, and direction under discussion

- The hand check of mention detection against a human on 100 answers (95%
  target) has not been done.
- No social preview image for the shared result page.
- Spec 19 (proposed, not approved) argues for: a four-question experience
  (where do I stand, why do I lose, what do I change, did it work) as the
  organising principle of the dashboard, with evidence beside the lost
  question rather than in a Sources tab and artifacts attached to the fix
  that needs them; an onboarding flow that confirms the profile, the
  queries (15 to 25 the customer agrees matter) and the competitors before
  an immediate first run; a targeted re-run of a fix's queries within a day
  of marking it done; re-crawling to verify a fix went live; recommended,
  named and cited shown as three separate numbers; a $79 Starter plan (25
  queries, 3 competitors, 4 engines). None of it is built. It is the
  direction the pages above are expected to grow toward.
