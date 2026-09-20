# Spec 14: Daily runs, export, markets (proposed 2026-09-10)

Measured against the three products a buyer compares us with (peec.ai,
tryprofound.com, llmrefs.com), the core is the same: tracked prompts rerun on a
schedule, share of voice, position when named, cited sources, competitors, a
trend, and export. Three gaps are real.

| gap | them | us today |
|---|---|---|
| cadence | daily (Peec, Profound), weekly (LLMrefs) | weekly |
| export | CSV everywhere, API on the top tier | nothing leaves the app |
| markets | 50+ countries (LLMrefs), 150+ regions (Profound) | US English only |

A fourth, prompt volume, is deferred: see the last section.

A tracked run costs $0.76 to $0.84 for 40 to 50 answers, measured on the three
newest rows in `runs`. Daily is about $25 a month per site against a $129
price, so it ships for every paying site with no tier and no setting.

## 1. Daily runs

The pipeline already does everything. Only the clock, the mail rule and the
copy change.

- `railway.cron.json` runs `/geo enqueue` at `0 6 * * *`.
- `geo enqueue-weekly` becomes `geo enqueue`. Its body is unchanged:
  `ActiveSites`, then `CreateRun` per site, `ErrDuplicate` skipped. The
  partial unique index `runs_one_pending_idx` is what makes a repeated call
  safe, not the caller.
- The `weekly_run` job kind stays. It is a value stored in the `jobs` table
  and renaming it would be a migration for nothing.
- Mail: a daily email is spam. `report.Due(now, prev, at)` is true on a Monday
  (the summary) and on any day an alert fires (a drop of 3 or more, a
  competitor overtaking, prompts that used to be won going quiet). `Weekly`
  is unchanged: its subject already leads with the first alert.
- The trend chart draws at most eight x labels, first and last always, or a
  month of runs collides.

## 2. Export

Two CSVs and a read-only API token, all behind a live plan.

- `GET /api/site/runs/{id}/results.csv`: one row per answer, with engine,
  query, whether we were named, position, sentiment, accuracy, the brands
  named and the URLs cited.
- `GET /api/site/history.csv`: one row per finished run per engine, oldest
  first, the same points the trend chart draws.
- A cell that starts with `=`, `+`, `-`, `@`, tab or CR is prefixed with an
  apostrophe. Query text and brand names come from models and from customers,
  and a spreadsheet executes formulas from a CSV.
- ~~One API token per account, `wak_` prefixed, sha256 stored, shown once.~~ Withdrawn 2026-09-21: the product does not sell an API to businesses or to the public. Shipped, then removed with its table (migration 016); the CSV exports stay, on the session cookie.
  It authenticates GET and HEAD only: a bearer POST is anonymous and gets 401,
  so a leaked token cannot start runs or edit lists. CSRF is untouched,
  because it never applied to GET.

## 3. Markets

One country and one language per site, both ISO codes, both empty by default,
which is today's behaviour. The free rating stays US English; the market
applies to tracked runs.

- `engine.Market{Country, Language}` reaches every engine through `Ask`.
- An OpenRouter engine gets one extra system message naming the ISO codes.
  No country-name tables: the models read ISO codes.
- Serper sends `gl` and `hl` from the market, defaulting to `us` and `en`.
- Perplexity documents `web_search_options.user_location.country`, so it is
  sent for `perplexity/` models. Whether OpenRouter forwards it is
  unverified; the system message is the lever that works everywhere.
- `llm.Profile` carries the market, so it is stored on the rating and reaches
  the query writer, which writes the queries in that language.

Known limit: the matcher looks for the brand's Latin-script name and aliases.
An answer in another script that transliterates the brand reads as not
mentioned. The fix is customer-editable aliases, not this spec.

## 4. Prompt volume: deferred

Only Profound has real volumes, from its own panel; no public source has
volumes for conversational prompts. The nearest real data is Google keyword
volume for a short head term per prompt, via DataForSEO: the query writer
would emit a 3 to 6 word head term beside each query, one batch lookup per
run, stored on `queries`, shown as a Demand column. It adds a vendor and a
$50 minimum deposit. Build it when a customer asks for it.
