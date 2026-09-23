# Spec 07: The live run (proposed 2026-09-09)

> **Amended 2026-09-20 by the paywall change (PRD §8, spec/05 §Decisions).**
> The in-app half of this spec is behind the plan now. An account that has
> never paid gets the billing prompt on every `/app` route, so the domain
> field, the in-app live page and the in-app reveal are screens a customer
> reaches after checkout, not before. Nothing about the *rating* changed:
> `POST /api/rate` is still open, the public `/r/{slug}` page still runs the
> whole live page for anyone, the landing form still prefills a signed-in
> address, and a finished rating still arrives as `claimable` on `/api/me`
> and is still attachable by an account with no plan. What moved is where a
> signed-up visitor starts one — on the public page rather than inside the
> app — and the billing prompt links there when the account has no domain of
> its own yet.

A rating takes about two minutes. Today the page shows grey boxes for all of
it, and a signed-in account has to leave the app to start one. This spec makes
the wait the most convincing two minutes of the product, and keeps a signed-in
customer inside the app from typing a domain to opening the dashboard.

## Decisions
- **Every moving thing on the page is real.** The worker records what the
  pipeline has learned so far; the page renders that and nothing else. No
  timer-driven bars, no invented percentages: a slow run looks like a slow run.
- **Progress rides on the row it belongs to.** `free_ratings.progress jsonb`,
  rewritten on each stage change and each engine answer, read by the poll the
  page already makes. No new endpoint, no websocket, no second table.
- **Live mentions use the shipped matcher.** Each answer is matched as it
  arrives with the same `match.Matcher` the final score uses, so the ticks the
  buyer watches land are the ticks the result has.
- **The app rates with the account's email.** Same `POST /api/rate`, same
  limits; what differs is where you watch and what happens at the end: the
  finished rating is attached to the account and the dashboard is one click
  away.
- **The reveal comes before the dashboard.** When a run finishes in the app,
  the score counts up first. A dense dashboard as a jump-cut wastes the moment.

## Progress
`rating.Options.OnProgress func(Progress)` receives a snapshot at each stage
and, during `engines`, once per answer. It may be called from several
goroutines at once; the pipeline serialises its own state. Nothing in it is
paid detail: names, queries and booleans, never answer text.

```json
{"stage":"engines","attempt":1,"pages":11,
 "signals":{"JSONLD":false,"AICrawlersAllowed":true},
 "name":"Acme Widgets","what":"Makes widgets for teams",
 "queries":["best widgets"],"engines":["chatgpt","gemini","perplexity","aio"],
 "answers":[{"engine":"chatgpt","query":"best widgets","mentioned":true,"missing":false}]}
```

Stages, in order: `crawl`, `profile`, `queries`, `engines`, `judge`, `analyze`.
A failed attempt with retries left writes `retry`; the next attempt starts
again at `crawl`. `FinishRating` clears the column.

- `GET /api/r/{slug}` adds `progress` while status is `pending`.
- `/api/me` `claimable` now includes a pending rating for the address, with its
  `status`, so the app can show a run the customer started before signing up.
- `ClaimSite` attaches to an existing bare site of the same domain instead of
  refusing, so "Rate {domain}" on a site with no history has somewhere to land.

## The page
Header: the domain, the stage in one sentence, elapsed time. A five-step rail:
read the site, understand the business, write the buyer questions, ask the
engines, score and write fixes. Under it, findings appear as they exist: pages
read and the readability checks; who the business is; the question grid with
one column per engine, cells landing as a tick or a cross as answers arrive,
and a running "named in x of y" line. On `retry` one plain sentence says the
last attempt failed and another is starting.

In the app, for an account with a plan (see the note at the top): no site
and nothing claimable shows a domain field; a pending claimable shows the
live page; done shows the score ring, attaches the site in the background and
offers the dashboard. An account with no plan sees the billing prompt on all
three, and starts its first rating from the public page. The public shell
shows "Dashboard" when a session exists, and the landing form prefills the
email.

Not in this spec, and built since: progress for tracked runs. `runs`
gained the same `progress jsonb` column in migration 015 and `runTracked`
passes the same `OnProgress`, so a weekly, manual or `first` run is
watched on the same page with the same rail — amended 2026-09-20, because
onboarding (spec/26 §3) ends on it and because a live feed for the
anonymous visitor and silence for the paying customer was the wrong way
round.

## Tests, written first
- `engine`: the per-answer callback fires once for every answer, skipped ones
  included.
- `rating`: stages arrive in order; each stage knows what it should and not
  what it should not yet; the last `engines` snapshot has one cell per engine
  and query with mention flags equal to the final results; no answer text.
- `db`: `SetProgress` reads back through `Rating` and `FinishRating` clears
  it; `ClaimSite` attaches to a bare site of the same domain and still refuses
  another domain; `ClaimableRating` returns a pending rating with its status.
- `api`: `GET /api/r/{slug}` carries `progress` while pending and not after;
  `/api/me` reports a pending claimable with `status`.
