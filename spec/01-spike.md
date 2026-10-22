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

**Amended 2026-09-30: the free rating is a lite run.** The code had drifted
and the free rating asked all five engines and paid every writer. Measured
per free rating, ten queries each: ChatGPT $0.34, Claude $0.68, Gemini
$0.32, Perplexity $0.06, AI Overviews $0.01, so $1.41 in answers, plus
about $0.25 for the judge and three writers, about $1.60 a rating. The
public page (`rating.Public`) hides the artifacts, the fix detail and the
per-rival notes, so two of the three writers were paid for output nobody
saw. A free rating now asks `engine.FreeNames` (everything but Claude,
`GEO_FREE_ENGINES` overrides) and runs with `Options.Lite`, which skips the
artifacts and rivals writers. The analysis stays: the headline and each
diagnosis's why are on the page. Answers $0.73 plus judge and analysis
about $0.12, about $0.85 a rating, and a day at the default cap of 100 is
$85 rather than $160. Tracked runs are unchanged.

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

## Re-measured (2026-09-11): the cost is the search, not the tokens

Rule adopted: each engine measures the model and the search a signed-out or
free user gets, never the best model. Most buyers are free users; a paid-tier
model scores how a minority sees the customer. Cheaper and truer at once.

Decomposed with OpenRouter's `cost_details`, one answer, native search:

| call | prompt tokens | token cost | total | the rest is |
|---|---|---|---|---|
| gpt-5.6-luna, native | 27,962 | $0.006 | $0.036 | three searches at $0.01 |
| gpt-5.6-luna, no search | 26 | $0.001 | $0.001 | |
| claude-sonnet-5, native | 19,501 | $0.048 | $0.068 | two searches; results billed as Sonnet input |
| claude-sonnet-5, native, one search | 13,023 | $0.036 | $0.046 | |

Ten real queries per engine, today's setting against the candidate, judged:

| engine | today | candidate | per answer | of today | mention agreement |
|---|---|---|---|---|---|
| chatgpt | gpt-5.4, 1500 tokens | gpt-5.6-luna (free tier since Aug 2026), 700 | $0.023 | 68% | 10/10 |
| claude | sonnet-5, 1500 | sonnet-5, one search, 700 | $0.043 | 67% | 10/10 |
| gemini | flash-lite, 1500 | flash-lite, low context, 700 | $0.029 | 91% | 10/10 |
| perplexity | sonar, 1500 | sonar, 700 | $0.006 | 100% | 10/10 |

Per ten-query run: answers $1.02 plus judge and writer $0.19, about $1.21,
down from $1.62. First-brand agreement between any two live runs of the same
engine is 3 to 6 of 10 on open-ended queries, so it does not discriminate
settings; it does say a single run is noisy, which is why alerts wait for a
second run.

What does not work: OpenAI ignores `search_context_size` and the search cap
(73% with it, 68% without: noise). Gemini stopped searching under a search
cap in one sample, so it gets none. The Exa route is $0.008 an answer but the
sources are Exa's, not the engine's, which is not what the product measures;
rejected. DataForSEO's LLM Responses API is the same token and search fees
plus a base fee, so no vendor change. The floor with native search is the
provider's per-search fee, and Claude's is the results billed as input.

### The quality check that reversed three of the four (same day)

A full tracked run on the candidates cost $1.10 against $1.62, same score.
Then the answers themselves were read:

| engine | brands per answer, 1500 tokens | at 700 tokens | answers cut mid-sentence at 700 |
|---|---|---|---|
| chatgpt | 3.2 | 2.8 | 7 of 10 |
| claude (one search) | 6.8 | 3.1 | 7 of 10 |
| gemini (low context) | 8.4 | 7.0 | 8 of 10 |
| perplexity | 7.3 | 5.9 | 0 of 10 |

A customer listed sixth in a Claude answer would have read as not mentioned.
Mention agreement in the spike was 10 of 10 only because this customer is
never named; brands per answer is the check that discriminates, and the
spike prints it now. Output tokens are a tenth of a cent an answer, so the
cap saved about ten cents a run and cost recommendations. One search on
Claude halved the pages it reads, which is not what a free Claude user gets,
for thirty cents a run. Low context on Gemini narrowed its reading for three
cents. All three reverted.

What ships: `openai/gpt-5.6-luna` for ChatGPT, because it is cheaper and it
is what a free user gets, and nothing else. The search fee is the price of a
faithful measurement. Every knob stays available in env for a measured
change later. Re-run `GEO_LIVE=1 go test ./internal/rating -run LiveEngineCost -v`
before changing any default; the test prints cost, brands per answer and
answers cut, per engine.

Findings that changed the code:
- Perplexity Sonar rejects the explicit native web plugin (404); it searches on its own.
- Gemini grounding bills per search and runs about two searches per prompt; the
  flash-lite model halves the per-call cost. Its citations are Google redirect
  URLs with the real host only in the annotation title.
- ChatGPT appends utm_source=openai to cited URLs; Claude repeats citations.

### The free rating, faster and smaller (2026-10-20)

Free ratings took 124 to 157 seconds alone (production logs, 2026-10-19).
Two cuts, measured on stored scytale.ai and deskpro.com ratings:

| analyst setting | seconds | diagnoses kept | cost |
|---|---|---|---|
| Opus 5.5, with fix copy (before) | 51, 53 | 10, 10 | $0.16 |
| Sonnet 5, with fix copy | 30, 31 | 8, 7 | $0.05 |
| Opus 5.5, no fix copy (shipped) | 34, 35 | 10, 10 | $0.12 |

Sonnet dropped the diagnoses for questions some engines won, which are the
whys the free page shows, and proposed a listing on a competitor's site.
Fix copy is behind the lock (`Public`), so a lite run no longer asks for it.

The free rating asks 6 questions instead of 10 (`freeOptions`). Engine fees
per question across the four free engines are about $0.023 + $0.029 +
$0.006 + $0.001 = $0.06, so 6 questions cost about $0.36 against $0.60.
