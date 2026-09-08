# Spec 02: The full report (approved 2026-09-08)

What turns the raw rating into something worth $129 a month: judgments and
paste-ready deliverables, all derived from the same run. No new engine calls;
two extra LLM calls on the judge model (about $0.06 per run).

## Data added to a rating
- `Headline`: one generated sentence stating the pattern (who wins which query
  types, who takes the rest, what the engines rely on). Go fallback if the call fails.
- `Diagnoses[]`: every query at least one engine did not name us for: named/attempted,
  winners (brands in the answers that omit us, ranked by count then first
  appearance), cited hosts, and a generated "why". Go fallback sentence.
- `Fixes[]`: built in Go from evidence, copy written by the LLM, fallback copy in Go.
  Each has category, affected queries, target sources, displaced competitor, an
  artifact kind, and `EstGain` = score recomputed with the fix applied minus the
  current score. Sorted by gain; zero-gain fixes are dropped unless nothing else exists.
  Candidates: missing signal (one per signal), presence (one per non-own,
  non-competitor host cited in 2+ answers that omit us, max 3), FAQ (queries no
  engine names us for), comparison ("vs" queries where a competitor is first),
  accuracy (answers with contradicting claims).
- `Artifacts[]`: Organization JSON-LD (Go, validated), llms.txt, entity page,
  FAQ page + FAQPage JSON-LD (Go from the FAQ), comparison outline. Text parts
  from one LLM call fed only crawl facts; placeholders for unknown facts.
- `Claims[]`: statements about the brand that contradict the site. The judge
  labels each claim contradiction|unverified; only contradictions are kept, and a
  regex drops corrections that admit the facts do not cover the point.
- `ShareOfVoice[]`: answers per engine naming each brand, own row first, brand
  name variants merged (prefix rule, "Plausible" absorbs "Plausible Analytics").
- `Sources[].Type/Action`: LLM classification (review_site|forum|listicle|
  competitor|docs|news|directory|other) and a one-sentence move.

## Pages
- Public result: score ring, headline, engine strip, grid, top 3 fixes with gains
  (details locked), competitors, sources, "Get full access".
- Full report (`/r/{slug}/full`, no gate yet): sticky section nav; verdict with
  ring, headline, four stats; where you lose (diagnosis cards + grid); fixes with
  gain, evidence chips and a jump to the matching artifact; artifacts as tabs with
  copy; accuracy; share of voice matrix; typed sources; raw answers.

## Measured
- usefathom.com: 61 s, $0.74 to $0.80, claims 28 before the contradiction rule,
  2 after. Fix copy and artifacts read as specific to the site.

## Not done
- Gating the full report behind an account (PRD step 4).
- Hand check of mention accuracy (criterion 3) still open.
