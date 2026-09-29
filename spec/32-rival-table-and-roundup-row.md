# Spec 32: The rival table, the roundup row, the comparison shape (proposed 2026-09-30)

Taken from the one useful element of tryprofound.com's "best GEO tools"
roundup: a table with columns Tool, Best for, Where it wins, Where it
falls short. Every cell there is prose. Every cell here is counted from
the run, or written by the writer from facts the run holds and checked
back against them.

## 1. Where each rival wins, and where it falls short

`rating.Competitor` gains three counted fields, set in `competitors()`
from `Results`:

- `Wins []string`: the queries where some answer names the rival and does
  not mention us, ordered by how many engines gave such an answer there,
  ties in query order, capped at 5. Finer than the board's "Takes" (queries
  no engine names us on): a rival wins a query it beats us on in one
  engine even when another engine names us.
- `Absent []string`: the queries no engine named the rival on, capped at 5.
- `Engines []string`: the engines that named the rival at least once, in
  the run's engine order.

Frontend: the Competitors page's per-rival card replaces its sentence
line with a three-column strip under the name: "Wins" (the queries, each a
short line), "Falls short" (the absent queries, or "Named on every
question" when empty), "Named by" (engine marks). No new section. The
board keeps its columns. api.ts mirrors the three fields as optional
(`Wins?: string[] | null` and so on) because stored ratings lack them; the
strip is hidden when `Wins` is undefined.

Tests, written first: on the fixture, Widgetron's Wins are the two
queries gemini names it on without us, its Absent is the query nobody
named it on, Engines lists chatgpt and gemini in order; a rival named
everywhere has Absent empty; a win under a name variant lands on the
merged brand.

## 2. A row for their table

A roundup's author pastes a row far more often than they rewrite a pitch.
When the outreach target's `Kind` is `listicle`, the writer also returns a
row in the roundup's own shape:

`OutreachOut.Row *OutreachRow` with `BestFor`, `Wins`, `FallsShort`, each
one sentence, at most 25 words, JSON keys `best_for`, `wins`,
`falls_short`. The brief carries what it may use: `Profile.What`,
`Profile.Buyer`, the questions, the facts. `FallsShort` must be honest and
must name a real limit of the plan or product (it comes from `Profile` or
the facts; the writer is told a row with an empty or flattering short side
is dropped). Validation in Go: word caps, the numbers rule
(`numbersIn` against `outreachSource`), and `FallsShort` non-empty; a row
failing any check is dropped with a note "removed: the row's short side
was not a fact", and the Go fallback row is `Profile.What` for BestFor,
the first question for Wins, and "" for FallsShort, in which case the row
is omitted, never invented.

The draft page shows the row above the message as a three-cell table with
one Copy button that copies it as a Markdown table row. api.ts:
`OutreachBody` gains `row?: { best_for: string; wins: string; falls_short: string } | null`.

Tests, written first, in `llm`: a fixture reply with a row whose
falls_short is empty drops the row and adds the note; a row with a number
the facts do not state is dropped; a good row is kept and each cell is
capped; a `community` target gets no row and the prompt does not ask for
one (decode the request body).

## 3. The comparison page takes the same shape

The comparison artifact (`Artifacts.ComparisonPage`, the analysis prompt
that writes it) is asked for one table with columns Best for, Where it
wins, Where it falls short, one row per brand: us first, then the rivals
the run names (capped at 5, only names from `Competitors`), and no other
brands. The short side of our own row must be a real limit. Validation:
every brand in the table is us or a run competitor (drop the table and
keep the Go fallback otherwise). The rest of the page stays as it is.

Tests, written first, in `llm`: a fixture comparison page naming a brand
outside the run is replaced by the fallback; one naming only run brands is
kept.

## 4. Not in this spec

No new model call anywhere: §2 rides the outreach call, §3 the artifacts
call. No change to the score. No new page.
