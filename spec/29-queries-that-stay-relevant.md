# Spec 29: Queries that stay relevant (proposed 2026-09-24)

The weekly run re-crawls and re-profiles the site every Monday, but the
tracked list never re-reads itself against that profile. A question written
in June for the June business is asked every week for the September one.

## The mental model
A tracked question earns its weekly cost only while its answer can change
what the customer does. Spec 09 catches one way it stops doing that: nobody
gets recommended (dead). This spec catches the second: the question is no
longer about this business. Both are judged from evidence the run already
produces, and both are shown with a reason a person can argue with.

## The signal
`llm.LabelQueries` (spec 25) already grades a question against the profile:
`shape` (vendors | advice) and `fit` (core | adjacent | off). Today it runs
only on freshly generated candidates. This spec runs it once more per weekly
run, on the active list, with this week's profile. It gains one field:

```go
type QueryLabel struct {
    Shape string `json:"shape"` // vendors | advice
    Fit   string `json:"fit"`   // core | adjacent | off
    Why   string `json:"why"`   // one clause, e.g. "asks about payroll; the site sells time tracking"
}
```

`Why` is capped at 120 characters in Go and is copy only; the decision is
the enumeration. Missing or empty `why` falls back to a fixed sentence.

## Decisions
- **Off twice is retired, for generated rows.** `fit: off` in two
  consecutive runs retires a query the generator wrote (`source = auto`),
  reason: `off your market: <why>`. Two runs, as for dead, so one noisy
  label does not throw a query away. `adjacent` is not a strike.
- **The customer's own rows are flagged, never retired on an opinion.**
  Dead is a fact (no brand named); off is a model's reading of the
  customer's intent. A `source = user` row off twice keeps running and
  carries a note the Queries page shows next to it ("looks off your
  market: <why>"). Removing it is the customer's click, as today.
- **Dead reasons say what the engines answered instead.** When a dead
  query retires and its shape is `advice`, the reason reads `engines answer
  this with advice, not a shortlist (2 runs)` instead of the generic line.
  Same retirement, better sentence.
- **A row the run did not label is untouched.** A labeller failure is
  logged and no off count moves that week; a row the plan cap left out of
  the run keeps its count and note. A run never fails on the check.
- **Restore clears the count**, as it clears `dead_runs`.
- **Free ratings do not learn**, as in spec 09.

## Data
`queries` gains `off_runs int NOT NULL DEFAULT 0` and `note text`. The
worker, after `rating.Run`, labels the active texts with `r.Profile` and
calls `RecordQueryResults(ctx, siteID, dead, labels)`: off → `off_runs + 1`
else `0`; `off_runs >= 2` and `source = auto` → retire; `off_runs >= 2` and
`source = user` → `note` set; `off_runs` back to 0 → `note` cleared.
`Queries` returns `note`; `GET /api/site/queries` adds `"note"` per row
when set. `insertQueries` on restore zeroes `off_runs` and `note`.

Cost: one JSON call to the judge model per weekly run, about fifty short
strings in and fifty labels out. Cents, beside the engines' per-search fees.

## UI
Queries page: a row with a note shows it as a caption under the text, in
the disabled colour the retired list uses. The retired section is
unchanged; the new reasons land in the existing `reason` field.

## Tests, written first
- `llm`: `LabelQueries` parses and caps `why`; a missing `why` is empty.
- `db`: off counts reset on core/adjacent; an `auto` row retires at two
  with the why in the reason; a `user` row at two stays active with the
  note; core after off clears the note; restore zeroes `off_runs`.
- `db`: a dead `advice` query retires with the advice reason; a dead
  `vendors` query keeps the spec 09 reason.
- worker: a fake labeller that says `off` for one generated query on two
  runs retires it, and the third run's fixed list excludes it; a failing
  labeller leaves `off_runs` unchanged.
- `api`: GET returns `note` on the flagged row and omits it elsewhere.

## Not in this spec
- Asking a query less often when it is won on every engine for weeks: a
  cost lever, not a relevance one. Measure the bill first (spec 17).
- Merging two queries whose answers name the same brands every week: the
  duplicate filter at generation (spec 09) covers the text; an outcome
  filter needs two runs of data to compare and is a spec of its own.

About 150 lines of Go and 20 of TypeScript, one PR.
