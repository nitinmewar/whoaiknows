# Spec 18: Does AI know you by name? (proposed 2026-09-11)

## Context

The score measures the only thing worth optimising: whether an engine
names you when a buyer asks about the problem without knowing you exist.
Branded queries are banned from that list, and stay banned.

But the first question a new product asks is simpler: if someone types my
name, does the AI know what I am, and does it get it right? Cloudflare
passes on every engine. A product that launched last month may be unknown
to two engines, confused with something else on a third, and described
correctly only where its own site was found. That is a different fact
from the score, it is the one that says "you do not exist yet" versus "you
exist but lose", and the two call for different work: an entity page and
listings for the first, better pages for the second.

So: one branded question per engine, judged against the site's own facts,
shown as its own card, never counted in the score, share of voice, sources
or competitors.

## What is measured

Per engine, one question asked by name, built in Go, never by the model:
`What is {Name} ({domain}) and what does it do?` The domain disambiguates a
common name without steering the answer.

The judge reads each answer against the profile facts and the homepage
text it already receives, and returns one of:

| verdict | meaning |
|---|---|
| `known` | describes this business; what it says matches the facts |
| `partial` | describes this business; at least one contradiction |
| `confused` | describes something else with the same or a similar name |
| `unknown` | says it does not know, or answers with nothing specific to any business |

plus the existing `wrong_claims` for `partial` and `confused`, and two Go
facts: whether the engine searched (`Searched`) and whether it cited the
business's own site (`Cited`, via the matcher). Cited-and-unknown cannot
happen; searched-and-unknown means the site was not found or not readable,
which points at the crawl signals.

## Where it lands

- `Rating.Recognition []Recognition{Engine, Query, Missing, Searched,
  Cited, Verdict, Summary, Claims}`; `Summary` is the judge's one-line
  paraphrase of what the engine thinks the business is, max 30 words, so a
  confused answer shows what it was confused with.
- Runs in `Run` right after the unbranded answers, as a second `RunBudget`
  over the single branded query, under the same cost cap and progress
  callback. Five answers a run: about fifteen cents on the measured rates.
- `Progress` gains `recognition` cells so the live run shows the check
  landing, stage name `recognize` between `engines` and `judge`.
- Never in `Answers`, `Results`, `Queries` or any count the score, share of
  voice, sources, rivals or pages read. The branded answers live only under
  `Recognition`. `strip` keeps it; the CSV export does not carry it (a
  separate `recognition.csv` waits for someone to ask).
- The free rating runs it too: it is the most quotable line on the public
  result and costs fifteen cents.

## The judge

`llm.Recognize(ctx, p Profile, answers []string) ([]Recognized, float64,
error)`, one call for all engines, its own prompt with the unique tag
`asked about it by name` (both fixture routers learn it; the `GEO (generative`
trap from spec 13). Returns `{"answers":[{"verdict":..., "summary":...,
"wrong_claims":[...]}]}`. Validation: verdict from the enumerated four else
`unknown`, summary capped, claims through the existing `unverifiedRe` filter
so only contradictions survive, as the main judge does. Fails softly: a
failed call leaves every entry `Verdict: ""` and the card says the check
did not complete.

## The card

**"Known by name"** on the Overview, directly under the verdict line and
above the trend chart, and on the public result page under the engine
strip. One row per engine: the engine, a `Tag` for the verdict (green
known, orange partial, red confused, grey unknown), the summary in the
engine's words, and for partial or confused the first wrong claim with its
correction. A headline sentence built in Go for the mail and in TypeScript
for the page: "3 of 5 engines know Verified Connections by name. Gemini
confuses it with a LinkedIn feature. Perplexity has never heard of it."

The weekly mail gets the same sentence under the score, and an alert when
an engine that knew you last run does not this run, confirmed the way the
other alerts are.

Fixes: a new Go-built candidate `entity` with key `recognition` when any
engine is `unknown` or `confused`, gain computed as today on the signals it
would flip (entity page, definition, JSON-LD), copy from the writer as for
every fix. A confused verdict names what it was confused with in the
detail.

## Tests, written first

- `internal/llm`: `Recognize` maps each verdict, caps the summary, drops
  unverified claims, tolerates a short reply, and the tag routes in the
  writer-model test.
- `internal/rating`: the branded query is built from name and domain and
  never enters `Queries`; recognition answers are not in `Answers` or any
  count (assert `Overall.Attempted`, `ShareOfVoice`, `Sources` unchanged
  with recognition on and off); `Cited` and `Searched` set from the answer;
  a failed judge leaves verdicts empty and the run green; the headline
  sentence for 5/5, 3/5 with one confused and one unknown, 0/5, and a run
  with recognition missing.
- `internal/report`: the sentence appears under the score; an engine going
  from known to unknown is an alert after confirmation.
- `internal/api`: `latest` and the public result carry `Recognition`;
  the CSV does not.
- Browser: Overview and public result on a real run, one h1, no overflow
  at 375 px; the live run shows the `recognize` stage.

## Cost

Five answers plus one small judge call: about fifteen cents a run, on top
of $1.55. Weekly at ten queries a customer is still about $7.50 a month.

## Verification

```bash
make test
(cd frontend && npm run build)
```

Then one real tracked run locally and read `Recognition` for
verifiedconnections.ai on all five engines, and the free rating on a
well-known domain (cloudflare.com) for the 5/5 case.

## PR split

1. `recognition-judge`: `llm.Recognize`, both routers, tests. About 180
   lines.
2. `recognition-run`: the query, the second `RunBudget`, `Rating.Recognition`,
   progress cells, the headline, `strip`, api.ts, tests. About 250 lines.
3. `recognition-card`: Overview and public result card, live-run cell,
   the mail line and alert, the fix candidate, browser check. About 300
   lines.

Merged top-down with the retarget-first procedure.
