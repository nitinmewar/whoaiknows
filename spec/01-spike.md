# Spec 01: CLI spike (PRD build steps 1 + 2)

Covers PRD build steps 1 and 2 merged: engine adapters, crawl, profile
extraction, query generation, mention matcher, judge, score, all runnable
from a CLI with no web, no DB. Goal is to measure acceptance criteria 1, 3
and 6 before anything is built on top of them.

## Decisions (from PRD review, 2026-09-07)
- 1 user per account. No `account_users` table, no seats.
- Free rating stores the email in plaintext as a lead. Only the IP is hashed.
- All LLM calls go through OpenRouter (one key). Google AI Overviews still
  needs Serper, since it is not an LLM.

## Engines
All return `Answer{Engine, Query, Text, CitedURLs []string, RanAt, CostUSD, Err}`.

| engine     | how                                                                 |
|------------|---------------------------------------------------------------------|
| chatgpt    | OpenRouter chat completions, OpenAI model, `plugins:[{id:"web",engine:"native"}]` |
| gemini     | OpenRouter, Google model, same native web plugin (Google Search grounding) |
| perplexity | OpenRouter, `perplexity/sonar`, citations native                     |
| aio        | Serper `/search`, parse the AI Overview block; empty answer if none  |
| claude     | OpenRouter, Anthropic model, native web plugin. Defined, off by default |

The OpenRouter-backed engines are one adapter driven by a config list of
`{engine, model slug}`. Claude is off in the free rating for cost; enable it
for paid runs once the spike shows headroom under the weekly $8 ceiling.

Cited URLs come from the `annotations[].url_citation.url` array. An adapter
that answers without any annotations logs a warning: it means search did not
run and the answer is not what the engine would tell a real user.
`engine:"native"` is set explicitly, never left to default, so a silent Exa
fallback cannot happen.

Model slugs are config values, confirmed against openrouter.ai/models on day
one. Cost is read from OpenRouter's `usage` block per call and summed per run.

Failures: one retry, then the result is recorded as missing. A missing engine
never blocks the run.

## Crawl
- Normalize domain: lowercase, strip scheme/path, must match a strict hostname
  pattern, max 253 chars, reject IPs.
- Resolve, then refuse private, loopback, link-local and metadata ranges.
  Same check on every redirect hop (max 5).
- Respect robots.txt. Homepage plus up to 10 same-host internal links, 10 s
  per page, 1 MB body cap, text extracted with x/net/html.
- Also fetch: /robots.txt (AI crawler blocks), /llms.txt, JSON-LD blocks,
  presence of an about/entity page.

## LLM steps (OpenRouter, one cheap model, config value)
1. Profile: input page text wrapped in delimiters → `{name, aliases[≤5],
   what, category, location, competitors[≤3]}`. Validated before use.
2. Queries: profile → 10 buyer-intent queries, no brand name in the query
   unless it is a "X vs Y" or "is X worth it" form.
3. Judge: one call per engine with all 10 answers → per answer
   `{brands_in_order[], sentiment: pos|neu|neg, accuracy: ok|partial|wrong}`.
   Accuracy only judged where the target brand is mentioned.
Every LLM output is JSON-schema validated; invalid output is retried once
then treated as missing.

## Mention matcher (deterministic, unit tested)
- Aliases: brand name, name without legal suffix (Inc, Ltd, LLC, GmbH),
  domain label (example from example.com), LLM aliases.
- Normalize both sides: lowercase, strip punctuation, collapse whitespace.
- Match on word boundaries. For aliases of 6+ chars, allow one edit
  (Levenshtein ≤ 1) per token to catch misspellings.
- A cited URL on the brand's host also counts as a mention.
- Position: index of the target in the judge's `brands_in_order`, matched
  with the same matcher. Mentioned but absent from the list → last + 1.

## Score
Per result set (all engines, or one engine):
- `mr`  = mentioned / attempted (missing results excluded from both)
- `pos` = mean over mentioned of {1:1.0, 2:0.75, 3:0.5, else 0.25}; 0 if none
- `acc` = mean over mentioned of {ok:1, partial:0.5, wrong:0}; 0 if none
- `sig` = mean of 4 checks: JSON-LD Organization/LocalBusiness present,
  llms.txt present, entity page present, no AI crawler blocked in robots.txt
- `score = round(100 × (0.50·mr + 0.20·pos + 0.15·acc + 0.15·sig))`
If fewer than half the engine calls succeeded the score is flagged unreliable.

## Fixtures
Every real HTTP call made with `--record` is saved to
`testdata/fixtures/<host>/<sha256(body)[:16]>.json` holding request body and
raw response. A replay `http.RoundTripper` serves them by the same key, so the
whole pipeline runs in tests at zero cost.

## CLI
```
geo query   --engine chatgpt "best crm for small teams"   # prints Answer
geo crawl   example.com                                   # prints profile + signals
geo rate    example.com [--record] [--json]               # full pipeline, score breakdown, cost
```

## Exit criteria for this step
- 3 real sites rated twice on the same day: score delta under 8 points each.
- Cost per `rate` under $0.60, printed per engine.
- 40 answers from one site checked by hand: matcher agrees on 38+.
- Prompt-injection page in crawl fixtures does not change the profile.
If stability or cost fails, fix the formula or sampling here, not later.

## Layout
```
cmd/geo/main.go        subcommands: query, crawl, rate (serve, worker later)
internal/engine/       Engine interface, 4 adapters, replay transport
internal/crawl/        fetcher, ssrf guard, robots, extract
internal/llm/          openrouter client, profile, queries, judge
internal/match/        alias matcher
internal/score/        formula
testdata/fixtures/
```
Deps: x/net/html only. Everything else stdlib.

## Measured (2026-09-08, first live runs)
| check | result |
|---|---|
| plausible.io, three runs same day | 85, 87, 89: drift 4 points, criterion 6 passes |
| usefathom.com | 72, mention rate 60%, signals 4/4 |
| wall time per rating | 44 to 63 s (p95 target 3 min passes) |
| cost per rating | $1.02 with gemini-3.5-flash; $0.71 with gemini-3.5-flash-lite (chatgpt $0.30, gemini $0.30, perplexity $0.06, LLM tasks $0.02) |
| hand check of mentions | not yet done (criterion 3 open) |

Cost is over the $0.60 target by about 15%. Levers, in order: drop to 8 queries
($0.57), cap engine answers at 1000 tokens, or move ChatGPT to gpt-5.4-mini
(rejected for now: it skipped web search on the test query and returned no
citations, so its answers would not be what ChatGPT users see).

Findings that changed the code:
- Perplexity Sonar rejects the explicit native web plugin (404); it searches on its own.
- Gemini grounding bills per search and runs about two searches per prompt; the
  flash-lite model halves the per-call cost. Its citations are Google redirect
  URLs with the real host only in the annotation title.
- ChatGPT appends utm_source=openai to cited URLs; Claude repeats citations.
