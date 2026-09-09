# GEO Engine: Spec v1

## Goal
Show a business whether AI engines (ChatGPT, Perplexity, Gemini, Google AI Overviews) recommend them for the queries their customers ask, and give them the exact fixes to change that. Free public rating as the hook, one paid plan at $129/month. Target 100 paying customers, one operator.

## Non-goals
- No content writing service, no agency work, no outreach
- No keyword rank tracking for classic Google organic (we cover technical SEO basics only where they affect AI visibility)
- No teams, roles, or white-label in v1

## Product parts

### Part 1: Free GEO Rating (v1, ship first)
Flow: user enters a domain and email. Job runs, result page appears in about 2 minutes.
1. Crawl homepage + up to 10 internal pages. LLM extracts: what the business does, category, location, 3 named competitors if visible.
2. LLM generates 10 buyer-intent queries ("best X in Y", "X vs Z", "is X worth it", "X for small teams").
3. Run all 10 queries on all 4 engines once (40 calls). Record: is the brand mentioned, position among mentioned brands, sentiment, which URLs the engine cited.
4. Score 0 to 100 = weighted mix of mention rate (50%), average position (20%), accuracy of description (15%), presence of AI-readable signals: schema, llms.txt, clear entity page (15%).
5. Public shareable result page: score, per-engine breakdown, top 3 competitors that got mentioned instead, top 3 fixes described in one line each (locked details). OG image with the score for sharing.
6. CTA: "Track this weekly and get the full fix list" to the paid plan.
Limits: 1 free rating per domain per 30 days, 3 per email, rate limit per IP. Cost per rating about $0.40 to $0.60.

### Part 2: Paid Engine, $129/month, one plan
Included limits: 1 domain, 100 tracked queries, 5 competitors, 4 engines per run chosen from every engine we support, weekly runs, 3 seats. Weekly, not daily: a search-enabled engine call costs about three cents (spec/01), so 100 queries on four engines is about $7 a run, $30 a month at weekly and $210 at daily. Daily deltas are mostly noise anyway (acceptance criterion 6).

Features (each maps to "measure" or "fix"):

Measure
1. Query tracking: 100 queries, auto-suggested from the free rating, user can edit. Weekly run on all engines. Per query: mentioned yes/no, position, sentiment, the exact answer text stored.
2. Visibility score trend: weekly score, per engine, with a diff against last week.
3. Competitor board: same queries, same engines, for 5 competitors. Shows share of voice per engine.
4. Accuracy check: what each engine says about the business vs the facts on the site. Flags wrong prices, old features, wrong location, dead products.
5. Source map: every URL the engines cited when answering tracked queries, ranked by how often. This is the list of places to get listed or mentioned. Marks which ones already mention the user.
6. Alerts: email when score drops 10+ points, a competitor overtakes, or an engine starts stating something wrong.

Fix
7. Fix list: prioritized, each fix tied to the queries it affects and the estimated score gain. Categories: technical signals, entity clarity, missing content, missing third-party presence.
8. Generated artifacts, ready to paste: JSON-LD (Organization, Product/Service, FAQPage) validated against schema.org; llms.txt; entity page draft ("Who is [brand]") in third-person declarative voice; FAQ page draft answering the tracked queries; comparison page outline for "X vs competitor" queries.
9. Technical crawl: robots.txt blocking AI crawlers (GPTBot, PerplexityBot, Google-Extended, ClaudeBot), sitemap, schema validity, title/description quality, page speed basics. Re-checked weekly.
10. Weekly report email: score, movers, top 3 fixes done/undone, one-click link to dashboard. Exportable PDF for sharing with a boss or client.

## Engine adapters
- ChatGPT: OpenAI Responses API with web search tool.
- Perplexity: Sonar API (returns citations natively).
- Gemini: Gemini API with Google Search grounding.
- Google AI Overviews: SERP API (Serper or SerpApi) parsing the AI Overview block.
Each adapter returns the same struct: answer_text, cited_urls[], engine, ran_at. Adapter failures are logged per query and retried once; a missing engine result never blocks the run.

## Tech plan
Go, templ + htmx + Tailwind, PostgreSQL, Docker Compose locally, Cloud Run in prod with min instances 1 for the worker. Postgres-backed job queue (FOR UPDATE SKIP LOCKED). Cloud Scheduler triggers the weekly run enqueue. Stripe Checkout + Customer Portal, single price. Resend for email. Chromedp for the OG image only if a pure Go image render is not enough.

### Tables
- users(id, email, created_at)
- accounts(id, owner_user_id, stripe_customer_id, stripe_sub_id, status, period_end)
- account_users(account_id, user_id)
- sites(id, account_id, domain, profile_json, created_at)
- queries(id, site_id, text, source[auto|user], active)
- competitors(id, site_id, domain, name)
- runs(id, site_id, kind[free|weekly|manual], status, started_at, finished_at, cost_usd)
- results(id, run_id, query_id, engine, mentioned, position, sentiment, answer_text, cited_urls_json, brand_facts_json)
- scores(id, site_id, run_id, engine, score, computed_at)
- fixes(id, site_id, category, title, detail, affected_query_ids, est_gain, status[open|done|dismissed])
- artifacts(id, site_id, kind, content, generated_at)
- crawl_checks(id, site_id, run_id, check_key, passed, detail)
- free_ratings(id, domain, email_hash, ip_hash, score, public_slug, created_at)
- jobs(id, kind, payload_json, run_after, attempts, locked_at)

## Security
- Parameterized queries only (pgx). All inputs length-capped and validated; domain input normalized and checked against a strict hostname pattern. Crawler refuses private/loopback IPs (SSRF) and follows robots.txt.
- Crawled page text and engine answers are untrusted: wrapped in delimiters when sent to the LLM, never rendered raw, escaped by templ. Prompt-injection test case in the suite.
- LLM outputs validated against JSON schemas before DB writes.
- Stripe webhooks signature-verified and idempotent by event id. Plan gating checked server-side on every paid route.
- Public rating pages show only the domain and score, never the email. Emails and IPs stored hashed for rate limiting.
- Secrets from Secret Manager. No API keys, emails, or answer bodies in logs. CSRF on all htmx POSTs. CSP, HSTS, no-sniff headers.

## Acceptance criteria
1. Free rating completes in under 3 minutes at p95 and costs under $0.60.
2. Weekly paid run for 100 queries x 4 engines completes in under 30 minutes and costs under $10.
3. Mention detection agrees with a human on 95%+ of 100 sampled answers (brand aliases and misspellings handled).
4. Every generated JSON-LD artifact passes schema.org validation.
5. Source map lists at least 20 distinct cited URLs for a site with 100 queries.
6. Score is stable: two runs of the same site on the same day differ by under 8 points.
7. Free rating rate limits enforced; sharing a result page works with correct OG image on X and LinkedIn.
8. Cancelling in Stripe stops weekly runs after period_end and locks the dashboard to read-only.

## Verification plan
- Unit: score formula, mention/alias matcher, schema validator wrapper, domain normalizer, SSRF guard.
- Integration: adapters run against recorded fixtures; full pipeline test on fixtures with zero API cost.
- Manual: run the free rating on 10 real sites (2 you know well), check the 40 engine answers by hand for mention and sentiment accuracy.
- Stability: run 3 sites twice in one day, compare scores (criterion 6).
- Cost: log per-run cost, review after the first 20 free ratings and first 5 weekly runs.
- Security: OWASP Top 10 checklist, SSRF attempts with internal IPs and redirects, prompt-injection page in the crawl fixtures.

## Build order
1. Adapters for 4 engines with a CLI that runs one query and prints the struct. Verify costs.
2. Crawl + profile extraction + query generation, CLI-runnable.
3. Free rating pipeline, job queue, public result page, OG image, rate limits. Deploy. Launch the hook.
4. Auth, accounts, Stripe, dashboard shell.
5. Weekly runs, score trend, competitor board, alerts.
6. Fix list, artifacts, technical crawl, weekly email, PDF export.