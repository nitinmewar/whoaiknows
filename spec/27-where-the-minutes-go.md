# Spec 27: Where the minutes go (proposed 2026-09-21)

## Why

A dev run of 10 queries on 5 engines takes 145 to 197 s (`runs` 85–90). It
scales with queries, so a Starter run is about seven minutes and a Company
run about fifteen. Spec/01 measured 44 to 63 s for the same shape. No stage
carries a duration, so nothing says which of them grew. The rule from the
cost work applies to time: measure, then cut, then measure again.

Three things are serial that need not be:
- The judge: `rating.go` walks engines one at a time and `llm.Judge` walks
  batches of ten one at a time. A Company run is 25 model calls in a row.
- Engine dispatch: one semaphore of 8 shared by five engines whose calls
  take 10 to 30 s each. One slow engine holds the slots of the fast ones.
- Scouts wait for the tracked answers to be judged; they are engine calls
  and have nothing to do with the judge.

## Decisions

- **Every stage is timed.** `Rating.Stages []Stage{Name string; Seconds
  float64; Calls int}` in stage order: crawl, profile, queries, engines
  (plus one entry per engine, `engines/chatgpt`), judge, scouts, analyze,
  pages. Stored with the rating, printed as one log line per run
  (`rating acme.com: crawl 4s · profile 6s · … · total 190s`), and carried on
  `Progress.Stages` so the live page can show elapsed per finished stage.
  The line is the before-and-after evidence for the rest of this spec.
- **Judge batches run in parallel**, four at a time, across engines and
  batches alike; each result lands at its own index, so nothing is
  reordered. A failed batch still leaves its slots empty and all-failed is
  still an error. Cost is summed under a lock.
- **Concurrency is per engine.** `Deps.Concurrency` becomes the cap per
  engine (default 4, `GEO_CONCURRENCY`), so five engines run twenty calls in
  flight and a slow one cannot starve the others. The dollar cap stays
  global and still bounds the overshoot to one call per worker.
- **Scouts run beside the judge**, not after it: they start the moment the
  tracked answers are in, on what is left of the budget after those. Nothing
  about what they return changes (spec/25 §2 stands).
- **Measured, not promised.** The spec is amended with the log line from a
  live run of the same domain before and after, and no number is claimed
  in copy or README until it is in that table.

## Tests, written first

- `rating`: a run against fakes records every stage once, in order, with a
  positive duration and a call count; `Progress` carries the finished
  stages; the log line names each stage and the total.
- `llm`: `Judge` over three batches on a router that sleeps runs in less
  than the sum of the sleeps; results are in order; one failed batch leaves
  its slots zero and the rest filled; three failed batches is an error.
- `engine`: `RunBudget` with two engines that block until N calls are in
  flight: each reaches N with `Concurrency = N`; a global cap of half the
  spend stops dispatch for both.
- `rating`: with two engines and a fake LLM keyed on answer text, every
  judgment lands on the answer it was made for.
- Live (`GEO_LIVE=1`): the stage line for one domain, pasted into this spec
  under *Measured*.

## Measured

| run | before | after |
|---|---|---|
| goresume.io, 10 queries, 5 engines (no aio key), CLI, 2026-09-21 | crawl 1s · profile 2s · queries 14s · engines 51s/50 calls (chatgpt 50s, gemini 40s, perplexity 37s, claude 51s) · judge 11s/4 calls · analyze 45s/3 calls · total 125s, $1.34 | crawl 1s · profile 3s · queries 18s · engines 54s/50 calls (chatgpt 30s, gemini 18s, perplexity 13s, claude 54s) · judge 4s/4 calls · analyze 45s/3 calls · total 125s |

The first line says where the second and third cuts land: at ten queries the
engines are already parallel, the writer stage is as large as the engines,
and the judge is small. At fifty queries the engine pool of 8 becomes the
wall and the judge grows to 25 serial calls; the writer stage does not grow
with queries. So per-engine concurrency is the cut that pays at plan size,
and the parallel judge second.

After: at ten queries the total did not move. The judge fell from 11s to 4s
and three engines finished in half the time, but the wall is the slowest
engine (Claude with search, 54s for ten calls at four in flight, so about
20s a call) plus the writer stage (45s) plus the query writer (18s). The
per-engine pool pays only where the pool was the wall, which is plan size
(25 to 50 queries), not ten; the next measurement is a real tracked run.
The two levers this line points at next are Claude's per-call time (its
search and token settings, spec/01) and the writer stage, which is a fixed
45s whatever the plan.

Both live runs also lost the artifacts call to malformed JSON from the
writer (a raw newline in a string, then a reply starting with `<`). Two of
two is not a fluke: the paste-ready deliverables are failing in production
and the Go fallbacks hide it. That is its own fix (repair control
characters and strip a non-JSON preamble before parsing in `jsonTaskOn`),
filed beside this spec.

## Amendment 2026-10-20: ten per engine

At 4 per engine, ChatGPT's ten answers ran in three rounds and set the
engines stage at 56 to 64 seconds on every free rating (logs, 2026-10-19:
scytale 58s, deskpro 61s, trengo 56s, usersnap 64s; Gemini 18 to 27s).
The default is now 10, so a ten-question run is one round per engine.
Cost is unchanged: the same calls, earlier. The dollar cap's overshoot is
still one call per slot in flight, now up to ten per engine on a tracked
run, about $1.50 at most against its $15 cap.
