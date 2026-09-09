# Spec 05: Tracking lists and weekly runs (proposed 2026-09-08)

The dashboard renders a claimed site's free rating (PR 1). This spec covers
what turns that into the paid product, in three PRs: the lists a site tracks,
the pages that show a run's detail, and the weekly run that produces new data.

## Decisions
- **Lists are editable before paying; runs are not.** Editing queries and
  competitors is how a customer sets up, so `authed` is enough. Anything that
  spends money (a run) or exposes paid detail (the full report) stays behind
  `active`, checked on the server.
- **Replace, do not patch.** The editor sends the whole list and the server
  stores exactly that, through the existing `SetQueries` and `SetCompetitors`.
  No per-item endpoints, no ids in the write API.
- **Caps are the plan limits** (`db.MaxQueries` 100, `db.MaxCompetitors` 5) and
  text is capped at 200 characters per query, 80 per competitor. Items are
  trimmed, blanks dropped, and case-insensitive duplicates collapsed by the
  unique indexes already on both tables.
- **One run at a time per site.** `runs_one_pending_idx` already enforces it.

## PR 2: the lists
All four endpoints are `authed`. An account with no site gets
`404 {"error": "no site yet"}`. Ownership comes from the session's user, never
from the request.

| method | path | body | response |
|---|---|---|---|
| GET | `/api/site/queries` | | `{"queries": [{"id", "text", "source"}]}` |
| PUT | `/api/site/queries` | `{"queries": ["..."]}` | 200 same shape; 422 `field: "queries"` when over 100 or an item over 200 chars |
| GET | `/api/site/competitors` | | `{"competitors": ["..."]}` |
| PUT | `/api/site/competitors` | `{"competitors": ["..."]}` | 200 same shape; 422 `field: "competitors"` when over 5 or an item over 80 chars |

A PUT stores the list with source `user`; a later run appends what it
generates with `AddQueries` as `auto`, without disturbing the customer's rows.

Pages `/app/queries` and `/app/competitors`: the list, an input with an add
button, a remove control per row, a counter ("12 of 100"), and a save button
that is enabled only when the list differs from what was loaded. Saving PUTs
the whole list and replaces local state with the response. Both sidebar items
become links.

Tests, written first: the seeded lists are readable after a claim; PUT replaces
and returns the new list; over the cap and over the text limit both 422 and
leave the stored list unchanged; blanks are dropped; no site is 404; anonymous
is 401.

## PR 3: run detail pages
- Sources and Fixes pages render from the site's rating, the same
  `GET /api/r/{slug}` the Overview uses. Frontend only.
- Runs page lists `GET /api/site/runs`:
  `{"runs": [{"id", "kind", "slug", "status", "created_at", "finished_at",
  "score"}]}`, newest first. `kind` is `free` or `weekly`; the free rating the
  site was claimed from is included with its public `slug`, so the history
  starts at run 1 rather than at the first paid run. The score is the overall
  from the stored result and is null until a run is done.
- Three more sidebar items become links.

## PR 4: weekly runs
- Job kind `weekly_run`, payload `{"site_id"}`. The worker loads the site, its
  queries and competitors, re-checks `plan_status = 'active'` before spending
  anything, and runs the pipeline exactly as for a free rating but on the
  site's lists. It stores `runs.result` and appends generated queries with
  `AddQueries`. The `scores` table stays empty: the trend reads per-engine
  scores out of the stored result, which is cheap at one run a week, and rows
  nothing reads are not worth writing.
- Cost cap per run from `GEO_RUN_MAX_USD`, default 15, the PRD acceptance
  number for 100 queries on five engines. The run stops enqueuing engine calls once the cap is reached and is
  marked `failed` with the reason.
- `geo enqueue-weekly` inserts one job per active site; Cloud Scheduler calls
  it weekly. `POST /api/site/runs` (`active`) enqueues a manual run and returns
  409 if one is pending.
- `GET /api/site/trend` returns per-engine score series across finished runs.
  The Overview switches from per-engine bars to the line chart once there are
  two points, and the rank badges and deltas become real.

## Security
- Every list item is length-capped; the whole body is capped by `decode` (8KB).
- The worker re-reads plan status; a cancelled account never gets a paid run.
- Run results are LLM output: validated and capped exactly as free ratings are.

## Verification
- API tests for every endpoint, happy and sad paths.
- Manual: claim a rating, edit both lists, reload, see them; enqueue a run on a
  local active account and watch the trend appear.
