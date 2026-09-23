# Spec 23: Know, then act (proposed 2026-09-19)

A business opening the dashboard wants five things before anything else:
who the engines think it is, whether they know it at all, how they talk
about it, which of its questions actually cite its site, and where it wins
and loses. Then competitors and their place. Then the fix. Today the
Overview leads with the trend chart and sources; who-you-are exists only as
contradictions, and only when a buying answer happened to name you.

This spec adds one new kind of engine question, the **probe**, and
reorders the Overview around the five answers. It supersedes the ordering
in spec 21 §6 (never built); §6's verdict strip, coverage line and
"did it work" block keep their place in the order below.

## 0. Rules this spec keeps

- The score is unchanged. Probes are counted beside it, never inside it,
  the way cited and searched are (spec 15), pinned by the same kind of
  test.
- Queries never carry a brand name (spec 08, `llm.Queries`). A probe is not
  a query: it is built in Go from the profile, never generated, never
  tracked, never retired, never counted in the 50.
- Every number on the Overview is counted by Go or derived in the browser
  from stored results; the only model outputs are enumerated labels and
  wrong claims, validated and capped as everywhere else. "Who AI thinks you
  are" is the engine's own words, excerpted in Go, never a summary.
- Engine answers stay untrusted (`llm.untrusted`).

## 1. The gap

| First-screen answer | Built today | Missing | Section |
|---|---|---|---|
| Who AI thinks you are | `Profile` (our crawl), `Claims` and `Accuracy` on buying answers that named us | The engine asked about the brand directly; its own description | §2 |
| Do they know you | nothing | A per-engine knows/does-not-know fact | §2 |
| How they talk about you | tone by engine, named buying answers only | Tone and pros/cons with the brand as the subject, even when buying answers never name it | §2 |
| Questions that cite you | `Result.Cited`, `OwnCitations`; hosts on Sources | The list of our queries where our site was a source, and the page | §3.5, §2.3 |
| Where you win / lose | grid on Competitors, "where you lose" on Perception, steals on the board | Ranked, capped at ten each, on the Overview | §3.4 |
| Competitors and place | share of voice card | nothing | — |

## 2. The probe

### 2.1 One question per engine

Every run (free and weekly) asks each engine one probe, built in Go:

> What is {profile.name} ({domain})? Is it worth using, and what are its
> pros and cons?

in the site's market like every other call. Five answers a run at the
engines' per-search price (about $0.16, spec 17); they run inside the run's
cost cap (`engine.RunBudget`) after the queries, so a cap that bites drops
probes before it drops questions. A probe that fails or is skipped is
recorded with its error, like an answer.

### 2.2 What is read from the answer

```go
type Probe struct {
    Engine    string
    Text      string   // the answer, capped at 4000 runes; untrusted
    Excerpt   string   // Go: the passage around the first alias, else the first 240 runes
    Knows     string   // known | unknown
    Sentiment string   // positive | neutral | negative
    Accuracy  string   // ok | partial | wrong; "" when unknown
    Claims    []llm.Claim // wrong statements, with corrections
    Err       string
}
```

`Excerpt` reuses the excerpt-around-the-brand code the diagnoses already
use (`analysis.go` "answer_excerpt"). One model call per run,
`llm.Probe(ctx, profile, answers)`, returns per answer the three
enumerated labels and the claims. `Knows` is `unknown` when the judge says
the assistant disclaimed knowledge of the brand ("I don't have
information about…", "could not find", a different company of the same
name); Go forces `unknown` when no alias appears in the text
(`match.Aliases`), whatever the judge said. Labels outside the enumeration
fall back: `Knows` to `known` if an alias appears else `unknown`,
`Sentiment` to `neutral`, `Accuracy` to `partial`. Claims are capped at
five per probe, each field at 300 runes, and dropped when they match
`llm.unverifiedRe`, as the judge's are.

`Rating.Probes []Probe` rides in the run's JSON like everything else. No
migration.

### 2.3 One small addition to results

`Result.OwnURLs []string`: the cited URLs on our host, capped at three, so
the Overview can name the page a question cited without the full report's
`Answers`. Filled where `OwnCitations` is counted today.

### 2.4 Checks (Go, written first)

- `TestProbesAreCountedBesideTheScoreNotInsideIt`: every probe flipped
  between known/unknown, positive/negative, ok/wrong; score, per-engine
  scores and breakdown unchanged.
- The probe text contains the brand name; `llm.Queries` still rejects a
  generated query that contains it (the two rules coexist).
- `Knows` is `unknown` for a fixture answer that names the brand while
  disclaiming knowledge, and for one that never names it whatever the
  judge returned; `known` for one that describes it.
- Labels outside the enumeration fall back as §2.2; a claim over the cap or
  matching `unverifiedRe` is dropped; `Text` is capped.
- `Excerpt` is a substring of `Text`, or the first 240 runes when no alias
  appears.
- Probes run after the queries and are skipped first at the cap; a run
  whose probes all failed still scores.
- `OwnURLs` holds only our host's URLs, at most three, and the existing
  `OwnCitations` count is unchanged.
- The live check (`TestLive*`) asks one engine one probe for a known brand
  and asserts `Knows == known` and a non-empty excerpt naming it.

## 3. The Overview, top to bottom

Sections render in this order for the newest finished run. Every section
has an empty state that says what is missing, and nothing is gated on an
animation.

1. **Verdict strip** — as today (score, share-of-voice rank, band,
   headline), plus one line naming the top fix with its gain, linking to
   the Fixes tab. Knowing and acting share the first screen.
2. **Who AI thinks you are** — one row per engine: engine, `Knows` as a
   tag ("knows you" / "has never heard of you"), `Accuracy` and
   `Sentiment` tags where known, the excerpt in the engine's words, and
   the wrong claims with corrections under it. Sorted: unknown first, then
   wrong, then partial, then ok; the customer sees the damage first. Row
   empty state (probe failed): "Gemini did not answer this run."
3. **Share of voice** — unchanged.
4. **Where you win, where you lose** — two lists of at most ten, derived
   in the browser from `Results`. *Win*: queries where you are named on at
   least one engine, ranked by engines naming you, then best position.
   Each row: query, "named on 4 of 5", best position. *Lose*: queries
   where no engine named you, ranked by the number of distinct rival
   brands named there (the crowd you are missing from), then by engines
   that searched. Each row: query, the top two rivals named, link to the
   diagnosis. Empty states: "Named on every question" / "Named on none,
   start with the fixes below."
5. **Questions that cite you** — queries with `Cited` on at least one
   engine: query, engines that cited you, the first `OwnURLs` page (runs
   before §2.3 show the query and engines only). Empty state counts the
   gap: "Engines named you N times and read your site 0 times", N from
   `Overall.Named`.
6. **Score over time / by engine** — the card as today, moved down.
7. **Where engines get their answers**, **Sources by type** — as today.
8. **What do I change** — as today.
9. Coverage line (spec 21 §6) at the bottom.

The public rating page and the full report get section 2 too; the full
report lists the five probe answers in full under it. The Perception tab
opens with section 2 above "Tone by engine".

Frontend derivations live in one small module (`overview.ts`: `wins`,
`losses`, `citedQueries`) so the ranking rules are one place, not JSX.
Types in `api.ts` mirror Go field names (`Probes`, `OwnURLs`), optional
because older runs lack them.

## 4. Not in this spec

- Probes over time, alerts on a probe flipping, probe lines in the weekly
  mail. When two runs disagree on `Knows` we will want the second-run
  confirmation rule; decide then.
- A per-query difficulty number. §3.4 shows the crowd; it does not score
  it.
- Asking the probe in more than one phrasing or more than once per engine.

## 5. PRs, in order, each under 400 lines

1. **Frontend, existing data**: `overview.ts` derivations; Overview
   reorder (§3 minus section 2); sections 4 and 5 with empty states; top
   fix line in the verdict strip. No Go. Checked in the browser against
   the fixture rating and a live run, at desktop and phone width, per
   spec 21 §6.
2. **Go, the probe**: §2 with its tests; `OwnURLs`; `llm.Probe`; the
   pipeline step; `make test` green and one live probe.
3. **Frontend, the probe**: section 2 on the Overview, public page, full
   report and Perception; `api.ts` types; `npm run build` before push.
