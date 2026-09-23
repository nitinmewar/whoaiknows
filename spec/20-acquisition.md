# Spec 20: Run rules, then the funnel (proposed 2026-09-13)

The engine is better than the car around it. The free rating is the hook and
a share of it renders as a bare link; the lead it collects is never mailed;
a customer who pays waits until Monday for the first run; nothing counts who
converts. This spec fixes the run rules first, because the copy on every
page depends on them, then the four cheapest things that move acquisition
and conversion. Plans are spec 19 §4; onboarding is spec 21 §5.

## 1. Run rules

A plan is four weekly runs a billing month, every Monday, on their own. On
top of that the customer may start runs from the dashboard: **at most three
a week, and at most one a day**, because a second run on the same day
samples the same answers. Runs start from the dashboard only: the API token
is GET-only already, so this is already true and stays true.

- **One run per site per UTC day, enforced in `CreateRun`.** The insert
  refuses when the site has a run created today: `ErrRanToday`. Both
  callers, `postRun` and `geo enqueue`, go through `CreateRun`, so the
  scheduled Monday run is skipped for a site that already ran on Monday
  before 06:00 UTC, which is the right outcome. One rule, one place.
- **Three a week stays `runsPerWeek` in `postRun`,** counting dashboard
  runs only (`kind = 'manual'`), so the Monday run no longer eats one of
  the three. `runs.kind` today is always `weekly`; the dashboard run is
  written as `manual`. The Runs page shows the kind.
- 429 copy: "One run a day. Start the next one tomorrow." and "Three runs a
  week from the dashboard. The next scheduled one is Monday."
- Two more kinds arrive with spec 21: `first` (the run onboarding starts;
  counts for the day rule, not for the three) and `confirm` (a scoped
  re-ask of one fix's questions; exempt from both, excluded from the
  trend). Verification is a job flag, not a run, and writes no row.

**Cost at the ceiling, which needs a decision.** Fifty queries on five
engines is about $8 a run. Monday plus three manual is 16 runs a month,
about $128, against $129: zero margin for a customer who uses every run at
the cap. At ten queries it is $25 a month, fine. Three options:
(a) accept it, since the cap and the full three are both rare;
(b) count the Monday run among the three, as today;
(c) three manual a week but `MaxQueries` back to 40.
Decided: (a), 2026-09-13.

## 2. First run on subscribe

The Billing page says "the first run goes out on Monday". A customer who
just paid gets nothing for up to six days. When the webhook applies a
transition to `active` and the account has a site **that has finished
onboarding** (`sites.onboarded_at`, spec 21 §5), `CreateRun` is called in
the same handler with kind `first` (`ErrRanToday` and `ErrDuplicate` are
ignored: the run already exists). A site still in onboarding gets its
first run when onboarding finishes instead; a run on unapproved,
generated questions is the disengagement spec 19 §3.2 warns about.
Billing and Runs copy change to "the first run starts as soon as you
approve your questions, then one every Monday, plus up to three a week
you start yourself, one a day".

## 3. Share image for the result page

The result page's whole distribution is "share your score", and a share
today has no preview. Two parts, no browser, no new vendor:

- `GET /r/{slug}` is served by Go, not the SPA fallback: `index.html` with
  `og:title` ("{domain} scores {score} on Who AI Knows"), `og:description`
  (the headline), `og:image`, `og:url`, `twitter:card=summary_large_image`
  inserted before `</head>`. A pending or failed rating gets the generic
  description and no image. Values are HTML-escaped; the domain has already
  passed `crawl.Normalize`.
- `GET /r/{slug}/og.png`: 1200×630, drawn in Go with `image/draw` and
  `golang.org/x/image/font/opentype` (one more `x/` package, the same family
  as `x/net` and `x/crypto`; Geist TTF, OFL, embedded). Content: the score
  large, the domain, "named in x of y answers", the product name. Nothing
  else; a share image is read at thumbnail size. Only `done` ratings render;
  otherwise 404. `Cache-Control: public, max-age=86400`. The frontend
  gets a "Copy link" and "Share on X / LinkedIn" pair on the result page.

## 4. Mail the lead

`free_ratings.email` is stored as a lead by decision (spec 01) and nothing
uses it. Three mails, all through the existing `Mailer`, all carrying the
score and the link:

| when | subject | body |
|---|---|---|
| on finish | "{domain} scores {score}: who AI recommends instead" | the headline, the top rival with its count, the link |
| +3 days | "The {n} questions {domain} is losing" | the lost queries and who takes them, the top fix title with its gain, link to the plan |
| +30 days | "Rate {domain} again" | the per-domain limit has lapsed; one link |

- Scheduled with the `jobs` table already there: kind `lead_mail`, payload
  `{slug, step}`, `run_after` set at finish. No new queue.
- **Suppressed** when the address has since become a user with a site (the
  lead converted), when the rating was claimed, or when the address opted
  out. Checked when the job runs, not when it is queued.
- **Opt-out** is required for the two follow-ups: table `mail_optouts
  (email primary key, created_at)`; every mail ends with an unsubscribe
  link `/unsubscribe?e={email}&t={hmac}` where `t` is HMAC-SHA256 of the
  email under `GEO_HASH_SALT`, compared in constant time; the page confirms
  in one sentence. The weekly report for paying customers is transactional
  and does not carry it.
- No mail is sent when `RESEND_API_KEY` is unset (today's behaviour for the
  weekly report).

## 5. Count the funnel

The admin page gets one row of counters from tables that already exist, no
new writes: free ratings (30 days) → distinct emails → signed up (a `users`
row with that email) → paid → claimed a site → marked a fix done → second
fix done. Paid comes before claimed since 2026-09-20: the claim card is an
app screen and the app is behind the plan, so a self-serve account reaches it
after checkout. The claim endpoint itself stays open to an account with no
plan, so the two can still happen in either order. Each as a count and as a percentage of the step before. Spec 19
names these as the metrics to track from day one; this is the day.

## Not in this spec
- Plans (spec 19 §4); onboarding, verification and confirmation runs (spec 21).
- Tracking free-rating referrers or UTM. Add when there is a channel.

## Tests, written first
- `db`: `CreateRun` refuses a second run the same UTC day with `ErrRanToday`
  and allows one the next day; a `manual` run is counted by `RunsSince`
  only when asked for manual; `enqueue` skips a site that ran today.
- `api`: fourth manual run in a week is 429 with the week copy; second in a
  day is 429 with the day copy; a webhook `subscription.active` for a user
  with a site creates a run, and a repeat of the event creates none.
- `api`: `GET /r/{slug}` carries the five meta tags with escaped values for
  a done rating and the generic ones for pending; `og.png` is a 1200×630
  PNG for done and 404 for pending.
- `mail`: the three bodies name the domain, score and link; follow-ups carry
  the unsubscribe link; the finish mail does not need one but has one.
- worker: `lead_mail` is skipped for a converted, claimed or opted-out
  address; the +3 and +30 jobs are queued at finish with the right
  `run_after`; the unsubscribe token is rejected when wrong.
- `db`: the funnel query on a seeded set returns the expected counts.

## PRs, in order, each under 400 lines
1. `run-rules`: `ErrRanToday`, `manual` kind, `runsPerWeek` on manual only,
   copy. Decision (a)/(b)/(c) above settles `MaxQueries`.
2. `first-run`: the webhook enqueues; copy.
3. `og-image`: meta injection, PNG, share buttons.
4. `lead-mail`: three mails, jobs, opt-out, unsubscribe page.
5. `funnel`: the admin row.
