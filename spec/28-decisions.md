# Spec 28: Labels come from a decider, prose from a writer (proposed 2026-09-21)

## Why

The judge asks one text model to *extract* brands and claims and to *decide*
what they are, in one prompt defined by what is excluded ("not tools
mentioned in passing, not the sites it cites"). The extraction is fine; the
deciding is not. The latest dev run holds 150 "competitors" for one site,
among them Companies House, SEC's EDGAR, ASIC and Sales Navigator, and a
customer's "earn a mention" list named coursera.org as somewhere to get
listed, beside "Stanford" and a textbook as rivals. Every prompt rewrite so
far moved the failure rather than removing it (CLAUDE.md: enumerated labels
over negative instructions).

Jev (TypeSafe's System One model) does one thing: given state and a typed
question, it returns a probability per option in about 300 ms for a few
hundredths of a cent, and never writes a sentence. It is on OpenRouter under
the key we already hold (`POST /api/v1/systemone`, model `typesafe/jev-1.13`),
so the one-vendor rule stands. Verified 2026-09-21 on a resume-builder
answer: Zety → competitor 1.0, Stanford → content 1.0, "recommends the
business" 0.03, $0.00002.

## Decisions

**Revised 2026-09-21, after a live check on goresume.io.** The first cut of
this spec labelled a brand's *object type*
(`competitor|marketplace|regulator|tool|content|other`) and dropped it from
that single answer's `Brands` the moment one call said not-`competitor`. Both
choices broke on a software business: "tool" ("software mentioned in
passing") and "competitor" ("a rival product or service") are the same
sentence for a resume builder, so direct rivals (Zety, Novoresume, Resume.io)
came back `other` at 0.76–0.81 and genuine helpers (Jobscan, Teal, Rezi,
Resume Worded) came back `tool` at 0.5–0.9 — worse than the problem this spec
set out to fix. Worse still, the same brand read differently answer to
answer, so a per-answer drop meant one noisy call could erase a real rival
from the whole run. The two decisions below replace the second and third
bullets of the original spec; the rest stands. The per-claim
`choice{contradiction, unverified}` question described in the first cut is
dropped: nothing ever consumed its answer, `Judgment.Decisions` was always
documented as keeping only brand probabilities and `recommends`, and
CLAUDE.md already names the Go-side `Claim.Kind` + `unverifiedRe` filter as
the structural fix for that problem.

- **One decider call in `llm`.** `Client.Decide(ctx, state, questions)`
  posts `{model, state, questions}` to `BaseURL + "/systemone"` and returns
  the answers with their probabilities and confidence, plus cost. The model
  is `GEO_DECIDER_MODEL`, default `typesafe/jev-1.13`; empty means no
  decider, and every caller keeps the behaviour it has today. Body capped,
  15 s timeout, one retry on 429/5xx with backoff. No SDK.
- **The text judge extracts; the decider labels the relationship, not the
  object type.** `judgeOne` keeps producing brand names and claim quotes.
  Then, per answer, one `Decide` call asks: for each brand,
  `choice{alternative, helper, source, not_a_product}`, where alternative is
  "a product or service the answer offers as something the buyer could use
  INSTEAD of the business for the same need, including other software of the
  same kind"; helper is "something used alongside, not instead: a word
  processor, a chatbot, LinkedIn, a spreadsheet"; source is "a guide,
  article, course, book, university, government body or registry the answer
  cites or points to"; not_a_product is "a concept, technique, format,
  section name or category, not something a buyer can pick". The state
  carries the answer text, the business name, what it does, its category,
  and the sentence "The question is which of the named things a buyer could
  pick instead of `<name>`." `sentiment` (`choice{positive, neutral,
  negative}`) and `recommends` (`noul`) are unchanged. Answers are decided
  concurrently, four at a time.
- **Only competitors are competitors, decided once per run.** The decider no
  longer filters `Judgment.Brands`: `judgeOne`'s extraction stands exactly as
  given, so `Position` and every per-answer count are untouched.
  `Judgment.Decisions.Brands` (and `Result.Decisions.Brands`) keeps every
  brand's probabilities from every answer it was asked about.
  `rating.competitors()` decides the board once, at the run level: a brand
  stays on it when the *mean* `P(alternative)` over every answer naming it is
  ≥ 0.5, and is dropped below that, with one log line per run listing every
  dropped brand and its mean (not one line per answer). A brand no answer
  carried a decision for (decider off, or every call for it failed) is kept
  — the board is exactly what it was before the decider existed. The target
  is never on the board anyway, by the existing `m.Mentioned` check. The
  board is capped at 20 after `pinCompetitors`.
- **A rival's own site is not an opportunity, and a rival is a board
  brand.** `opportunities()` skips hosts `competitorHost` recognises, as the
  presence fixes already do, and only counts a brand named in a losing
  answer as a rival — for the "names X, Y" line and for triggering an
  opportunity at all — when that brand is on the (post-decider) competitor
  board. A brand the decider called a helper or a source, or one whose mean
  fell under 0.5, no longer gets named as a reason to act on a page.
- **A decider failure changes nothing.** If `Decide` errors or the model is
  unset, the judgment stands as the text model gave it, and the run logs
  one line. No label from the decider ever spends money or writes to a
  customer's page; that is why its lack of injection resistance is
  acceptable, and why it stays that way.
- **Probabilities are stored, not shown.** `Result.Decisions` keeps the
  per-brand and per-answer probabilities on the rating so a later spec can
  measure them against what Monday finds. Nothing in the UI renders a
  probability until that measurement exists.

## Tests, written first

- `llm`: `Decide` posts the documented body and parses choice, noul and
  score answers; a 429 is retried once then fails; an unset model returns
  `ErrNoDecider`; cost is read from `usage.cost`.
- `llm`: `Judge` with a fake router and a fake decider never filters
  `Judgment.Brands` — every brand the text judge extracted survives, target
  included, whatever the decider calls it — while recording every brand's
  probabilities on `Judgment.Decisions`; sets sentiment from the decider; and
  keeps the text judge's answer, and records no decisions, when the decider
  fails.
- `rating`: `competitors()` keeps a brand whose mean `P(alternative)` is at
  or above 0.5 (a fake decider giving 0.9 on one answer and 0.3 on another
  keeps it, mean 0.6); drops one below it (0.2 and 0.4, mean 0.3), logging
  one line that names the dropped brand and its mean; and keeps a brand with
  no decisions at all, unchanged from before the decider existed.
  `opportunities()` names only board brands: a brand extracted on a losing
  answer but absent from the board never appears in an opportunity's
  competitor list.
- Live (`GEO_LIVE=1`): the resume-builder profile (`free_ratings` 330) gets
  no institution, guide or non-rival software on its board, direct software
  rivals stay, and the dropped list, with means, is printed.

## Measured

goresume.io, live, 2026-09-21, run-level rule: dropped `Copilot (0.16)` and
`combination resume (0.02)`; no guide, institution, registry or section name
on the board; every direct rival kept (Jobscan 19, Resume Worded 12, Teal
12, Rezi 9, Enhancv 8, Kickresume, Novoresume, Resume.io). Google Docs (6),
Canva (6), ChatGPT (4), Claude (4) and Fiverr (3) stayed with means above
0.5: the engines offer them to the buyer *instead* of a resume builder, so
by the rule they are alternatives. That is honest counting (spec/15), and
whether the board should show them is a product question, not a label one.
Decider cost for the run: about 50 calls, under a cent. Seen on the way:
`Novoresume` and `Novorésumé` sit on the board as two brands, so
`mergeBrands` needs to fold diacritics; a separate fix.
