# Spec 09: Queries that learn from each run (proposed 2026-09-09)

Spec 08 makes the first ten queries good. This makes the tracked list get
better every week, from evidence the runs already produce, with no extra
LLM calls and nothing the customer cannot see and undo.

## The signal
After a run, each query has a verdict per engine from the judge: which
brands the answer named. That gives three kinds of query:
- **Dead**: no engine named any brand at all. "How do I get past ATS
  filters" gets a how-to answer; nobody is recommended, so nothing can be
  won or lost on it. It measures nothing, like a branded query does.
- **Lost**: brands were named, we were not. The most valuable kind: a real
  buying moment we are losing, and the fixes exist to win it.
- **Won**: we were named. Kept for tracking; a drop is the alert.

## Decisions
- **Dead twice is retired.** A query with no brand named across every
  engine in two consecutive runs is retired: kept on the row with a reason
  and a date, excluded from the next run, replaced by a fresh one. Two runs,
  not one, so a single bad engine day does not throw a query away.
- **Replacements are conditioned on what worked.** The top-up prompt gets
  the site's five highest-signal queries (most brands named) as "write more
  in this spirit, different intents" and the retired texts as "not these
  or paraphrases of these". The generator learns the shape of a buying
  question for this audience from this audience's own results.
- **Near-duplicates never come from the generator.** Deterministic, in Go:
  two queries whose intent words overlap 0.6 or more are one intent, and a
  generated one that matches the customer's list, a retired query or an
  earlier generated one is dropped. The customer's own list is stored as
  typed: their paraphrase is their call. No LLM involved.
- **The customer sees and overrides everything.** The Queries page shows
  retired queries in their own section with the reason ("no engine
  recommended anyone, 2 runs") and a Restore. Adding a retired text back
  restores it. Auto-added queries stay marked `auto`, as today.
- **Free ratings do not learn.** One run has no history; they get spec 08
  plus the duplicate filter.

## Data
`queries` gains `dead_runs int default 0`, `retired_at timestamptz`,
`retire_reason text`. The worker, after `FinishRun`, walks the run's
results per query: no brand named by any engine → `dead_runs + 1`, else
`0`; `dead_runs >= 2` → retire. `Queries(ctx, siteID)` returns active rows;
`RetiredQueries` the rest. The run uses active rows and asks the generator
for `target - len(active)` more with the conditioning lists.

## Endpoints and UI
- `GET /api/site/queries` adds `"retired": [{"id","text","reason","retired_at"}]`.
- `PUT /api/site/queries` restores any text that matches a retired row
  (case-insensitive, via the existing unique index).
- Queries page: a "Retired" section below the list, collapsed by default,
  each row with reason and Restore.

## Tests, written first
- `rating`: near-duplicate filter drops paraphrases and keeps distinct
  intents; a customer's own rows are never dropped in favour of generated ones.
- `db`: dead counting resets on a brand-named run; retire at two; restore
  on re-add; active/retired listing.
- `llm`: the top-up prompt carries the good examples and the avoid list.
- `api`: GET returns retired rows; PUT of a retired text restores it.
- Worker: a run result with one dead query twice retires it and the next
  run's target count is unchanged.

About 300 lines across two PRs: the data and worker step, then the API and
page.
