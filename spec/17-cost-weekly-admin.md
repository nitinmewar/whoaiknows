# Spec 17: Cost first, then weekly, then an admin view (approved 2026-09-11, merged in #58 to #63)

## Why

A tracked run cost $1.62 on ten queries and five engines. Daily at the old
hundred-query cap was $450 a month against a $129 plan. And nobody running
the service could see what any user or any model was doing.

## The rule adopted

Each engine measures the model and the search a signed-out or free user
gets, never the best model. Most buyers are free users; a paid-tier model
scores how a minority sees the customer. Cheaper and truer at once.

## What the spike found (details and tables in spec/01)

The cost of an engine answer is the provider's per-search fee, not the
tokens: a cent a search, three searches an answer on ChatGPT, and for
Claude the search results billed as Sonnet input. So a twelve-times cheaper
model only cut a third. Every cap tried on tokens or search narrowed the
answers: at 700 tokens seven of ten answers stopped mid-sentence and the
brands the judge found per answer halved. Reverted. What ships is the
free-tier ChatGPT model (`openai/gpt-5.6-luna`), which is both cheaper and
what a free user gets, and nothing else. A run is about $1.55.

## What ships

1. Engine defaults: Luna for ChatGPT, 1500 tokens, the provider's own
   search size. Every knob is env (`GEO_ANSWER_TOKENS`, `GEO_SEARCH_CONTEXT`,
   `GEO_MAX_SEARCHES_CLAUDE`) for a measured change later.
   `TestLiveEngineCost` prints cost, brands per answer and answers cut.
2. Weekly cadence: cron `0 6 * * 1`; `MaxQueries` 50; three runs per site in
   any seven days, the scheduled one among them (`runsPerWeek`, 429 past it).
   Frequency does not change what the engines say, only how often it is
   sampled; one run carries about four points of noise, so alerts wait for
   a second run; the signal moves over weeks, so weekly matches it.
3. Spend guard: `GEO_TRACKED_DAILY_USD` (25) read before a run spends;
   `GEO_OWNER_EMAIL` mailed on a failed run or a refused one.
4. Per-run engine stats: `engine_stats(result, cost)` in SQL fills
   `runs.engines` and `free_ratings.engines` at finish and backfilled
   history; one definition for both.
5. Admin: `GET /api/admin/overview` gated by `GEO_ADMIN_EMAILS`, 404 to
   everyone else; the page at `/app/admin` with OpenRouter's meter
   (`GET /api/v1/key`) beside our own sum, and a warning when they disagree.

## Margins at $129, weekly

| queries | our cost a month | margin |
|---|---|---|
| 10 | about $7 | 95% |
| 50 (the cap) | about $34 | 74% |
