# Spec 25: Query shape, and scouts (proposed 2026-09-19)

Spec 24 fixes what the generator is told. This spec fixes what it is
allowed to return, and how the tracked list learns which questions matter
without the ruler moving.

On the fanout.sh run, three of ten queries were advice questions: "how do
I structure self-study to understand LLM internals". Engines answer those
with a plan. There is no vendor slot in a plan, so nobody can win it, and
the score counts it as a loss anyway. Two more were off the customer's
market. The generator cannot be told "write only good ones" into being
reliable; it can be over-asked and filtered, with the filter in Go.

Same questions every run is what makes the score a measurement. Two runs
on one day already differ by about four points; changing the questions too
would make "did the fix work" unanswerable. But the list is written before
any engine has been asked, so it cannot know which questions matter. Scouts
are fresh questions asked beside the ruler, never inside it, so the
customer sees what the engines do with them and promotes the ones rivals
are winning.

## 0. Rules this spec keeps

- Nothing here changes the score or the counting rules (spec 15). Scouts
  are a separate slice, never in `Results`, pinned by a test.
- No brand names in queries (spec 08). The customer's tracked list is
  theirs: scouts join it only when the customer says so.
- Filters run before caps. Every model output is validated and capped in
  Go; labels are enumerated.
- Free ratings get the shape filter and no scouts.

## 1. The shape filter

`llm.Queries` asks for `3n` candidates (today `n+3`). A second, independent
call labels them: `llm.LabelQueries(ctx, p, qs) ([]QueryLabel, error)`:

```go
type QueryLabel struct {
    Shape string `json:"shape"` // vendors | advice
    Fit   string `json:"fit"`   // core | adjacent | off
}
```

`vendors`: the natural answer names products or services the buyer could
choose. `advice`: the natural answer is a plan, a syllabus, a definition or
a how-to. `core`: about the offer and the buyer of spec 24; `adjacent`: a
neighbouring purchase the same buyer might make; `off`: another market.
The labeller is independent of the generator on purpose: a model asked to
grade its own list grades it kindly.

Go keeps `vendors` + `core` first; if fewer than `n` survive it adds
`vendors` + `adjacent` in the model's order; never `advice`, never `off`.
Then the unbranded filter, then the cap at `n`. A label outside the
enumeration counts as `advice`/`off` (dropped). Fewer than `n/2` survivors
is an error, as today. A labeller failure is logged and the list falls
through unlabelled, so a run never fails on the filter.

Applies to every generation: free ratings, onboarding, top-ups, scouts.
Cost: one small JSON call per generation.

## 2. Scouts

On weekly runs only, `rating.Options.Scouts` (default 5, env
`GEO_SCOUTS`) fresh questions are generated with the top-up, in the same
call, conditioned on the same `good`/`avoid` lists plus the previous run's
scouts, so scouts never repeat a tracked, retired or recently scouted
question. They are asked on every engine after the tracked queries and the
probes (spec 23), so a cost cap drops scouts first.

```go
type Scout struct {
    Query    string
    Named    int      // engines naming the customer
    Brands   []string // rivals named, most engines first, capped at 5
    Rivals   int      // engines whose answer named a rival: the crowd
    Engines  int      // engines that answered
    Searched int
}
```

`Rating.Scouts []Scout` rides in the run JSON. `Results`, `Overall`,
`PerEngine`, share of voice, diagnoses and fixes never see a scout;
`Answers` in the full report include them flagged `Scout: true`. No
migration.

**Queries page.** A "Worth tracking" section under the list, from the
latest finished run: each scout with the engines that named anyone, the
top two rivals, "you were named on N" when N > 0, and a Track button that
adds it through the existing `PUT /api/site/queries` (which enforces the
cap of 50). Ordered by rivals named on the most engines. Empty state:
"No scouts yet; they arrive with the next weekly run."

**Weekly mail.** One line when scouts ran: "5 new questions scouted; on 2
of them rivals were named on 3 or more engines." Linking the Queries page.

No automatic promotion. The list is the customer's; the product shows the
evidence and a button.

## 3. Checks

Go, written first:

- `llm`: given fixture labels, the filter keeps vendors/core, fills with
  vendors/adjacent in order, drops advice and off whatever the fit, treats
  an unknown label as dropped, and caps after filtering; the labelling
  request carries the offer and buyer and every candidate; a labeller
  error returns the unlabelled list and no error.
- `rating`: `TestScoutsAreCountedBesideTheScoreNotInsideIt`: a rating with
  scouts flipped between named-everywhere and named-nowhere has identical
  `Overall`, `PerEngine`, share of voice and fixes. Scouts are absent from
  a free run. Scouts are asked after queries and probes and skipped first
  at the cap. `Brands` capped at 5.
- `llm`: the top-up request lists previous scouts in the avoid block.
- `report`: the weekly line appears only when scouts ran, with the right
  counts.
- Live (`GEO_LIVE=1`): the fanout profile from spec 24 yields `n` queries
  after the filter, none containing robot, tutor or mentor; the test logs
  how many candidates each label dropped.

Frontend: `Scout` type in `api.ts` mirroring Go field names; the section
renders with the fixture rating and its empty state; Track adds the row
and the counter moves.

## 4. Not in this spec

- Automatic promotion or retirement driven by scouts.
- Scouts on more than the run's engines, or more than one phrasing.
- Query volume or "difficulty" numbers; the crowd is shown, not scored.

## 5. PRs

2. The shape filter: `LabelQueries`, the filter in `Queries`, tests, the
   live check. ~250 lines.
3. Scouts: options, pipeline step, `Rating.Scouts`, the flip test, the
   Queries page section and Track, the mail line. ~350 lines.
