# GEO Engine

Shows a business whether AI engines (ChatGPT, Gemini, Perplexity, Google AI
Overviews) recommend it for the questions its customers ask, and what to fix.
Spec: `PRD.md`, per-step specs in `spec/`.

## Run locally

```sh
docker compose up -d                      # Postgres on :5433
(cd frontend && npm install)              # once
export OPENROUTER_API_KEY=...             # all LLM and engine calls
export SERPER_API_KEY=...                 # optional; Google AI Overviews
make run                                  # builds the React app, then http://localhost:8080
```

Frontend dev loop: `make dev` starts Vite on :5173 and proxies `/api` to the Go server on :8090
(`PORT=8090 make run` in another shell). The Go binary embeds `internal/api/dist`, so
`make frontend` must run before `go build` or `go test`.

CLI (no database needed):

```sh
go build -o geo ./cmd/geo
./geo crawl example.com                   # profile + AI-readiness signals
./geo query -engine chatgpt "best crm for small teams"
./geo rate example.com                    # full free rating, prints score, cost, fixes
```

Record real API calls once, replay them for free: `GEO_FIXTURES=testdata/fixtures GEO_RECORD=1 ./geo rate example.com`,
then drop `GEO_RECORD` (and the key) to replay.

## Env

| var | default | purpose |
|---|---|---|
| `OPENROUTER_API_KEY` | | required for ratings |
| `SERPER_API_KEY` | | Google AI Overviews; missing = engine reported as n/a |
| `GEO_JUDGE_MODEL` | `openai/gpt-5.4-mini` | profile extraction and judging: hundreds of calls a run |
| `GEO_WRITER_MODEL` | `anthropic/claude-sonnet-5` | prompts, analysis, fixes, artifacts: what the customer reads |
| `GEO_DECIDER_MODEL` | `typesafe/jev-1.13` | labels brands, sentiment and recommendation after the judge extracts them; empty disables the decider |
| `GEO_MODEL_CHATGPT` etc. | see `internal/engine` | per-engine model slugs: the model a free user gets, measured in `spec/01` |
| `GEO_ANSWER_TOKENS`, `GEO_SEARCH_CONTEXT`, `GEO_MAX_SEARCHES_CLAUDE` | 1500, unset, 0 | answer and search size per engine call; every cap tried narrowed the answers, see `spec/01` |
| `GEO_RUN_MAX_USD`, `GEO_TRACKED_DAILY_USD` | 15, 25 | cost cap per tracked run, and across all tracked runs per UTC day |
| `GEO_OWNER_EMAIL` | | mailed when a tracked run fails for good or the daily cap refuses one |
| `GEO_ADMIN_EMAILS` | | comma-separated accounts that may open `/app/admin`; everyone else gets 404 |
| `GEO_ENGINES` | `chatgpt,gemini,perplexity,aio,claude` | add `grok` to enable it |
| `GEO_CONCURRENCY` | 4 | engine call concurrency, per engine: five engines run up to twenty calls together |
| `DATABASE_URL` | | Postgres DSN for `serve` |
| `GEO_LIMIT_EMAIL`, `GEO_LIMIT_IP`, `GEO_DAILY_CAP` | 3, 5, 100 | free-rating limits |
| `GEO_HASH_SALT` | | salt for IP hashing (set in prod) |
| `GEO_BEHIND_CLOUDFLARE` | off | `1` when Cloudflare proxies the origin: `CF-Connecting-IP` is the client and the hop count is ignored |
| `GEO_TRUSTED_PROXIES` | `0` | how many proxies sit in front; decides which `X-Forwarded-For` entry is the client. `GEO_TRUST_PROXY=1` still means one |
| `GEO_SECURE` | | `1` behind a TLS-terminating proxy |
| `POLAR_ACCESS_TOKEN`, `POLAR_WEBHOOK_SECRET`, `POLAR_PRODUCT_ID` | | billing; unset = billing endpoints answer 503 |
| `POLAR_PRODUCT_ID_INDIE`, `POLAR_PRODUCT_ID_STARTER`, `POLAR_PRODUCT_ID_COMPANY`, `POLAR_PRODUCT_ID_COMPANY_YEAR` | | one Polar product per plan; a plan with none is refused by name, never sold at another plan's price (see Polar above) |
| `POLAR_SERVER` | `production` | `sandbox` to run against sandbox.polar.sh |

## What a rating produces

Score and per-engine breakdown, a one-sentence verdict, per-query diagnoses, fixes
ranked by computed score gain, paste-ready artifacts (Organization JSON-LD,
llms.txt, entity page, FAQ page with FAQPage JSON-LD, comparison outline), wrong
claims with corrections, share of voice per engine, and typed cited sources with a
suggested move. See `spec/02-report.md`.

## Stack

Go API + worker in one binary, PostgreSQL job queue, React 19 + Material UI + Motion (Vite) served from the same binary.

## Deploy

One image: the React app is built and embedded into the Go binary, so production
is a single static binary plus Postgres.

```sh
docker build -t geo .
docker run -p 8080:8080 -e DATABASE_URL=... -e OPENROUTER_API_KEY=... geo
```

**Railway.** Create a project, add the Postgres plugin, and add two services
from this repo. The web service reads `railway.json` (Dockerfile build,
`/healthz` healthcheck, one replica: the in-process worker must not be
doubled). The scheduler service reads `railway.cron.json` (set its config
path in the service settings): the same image, run as `geo enqueue` every
Monday at 06:00 UTC, which queues one tracked run per active site. Set
the variables below on both, and add `whoaiknows.com` and `www` as custom
domains on the web service.

**Cloudflare DNS.** Add the CNAME records Railway shows for the apex and `www`.
The apex is **Proxied** (orange cloud) today, so Cloudflare is a second hop in
front of Railway; set `GEO_BEHIND_CLOUDFLARE=1` and the client IP comes from
`CF-Connecting-IP` rather than from counting `X-Forwarded-For` entries. For Resend, add its DKIM `TXT`, the `send` `MX` and `TXT`
SPF records, and a `_dmarc` `TXT` record, all DNS-only.

**Polar.** One product per plan (spec/19 §4.1, amended 2026-09-20 to three
paid plans), an organization access token with `checkouts:write` and
`customer_sessions:write`, and a webhook to
`https://whoaiknows.com/api/billing/webhook` for every `subscription.*`
event, raw format. See `spec/10-polar.md`.

| Polar product | env var | state |
|---|---|---|
| Company, $129/month | `POLAR_PRODUCT_ID` | **exists** — the original single product; still the fallback for the Default plan |
| Company, $129/month | `POLAR_PRODUCT_ID_COMPANY` | optional — overrides the line above; unset is fine |
| Indie, $29/month | `POLAR_PRODUCT_ID_INDIE` | **to create** |
| Starter, $79/month | `POLAR_PRODUCT_ID_STARTER` | **to create** |
| Company, $1,290/year | `POLAR_PRODUCT_ID_COMPANY_YEAR` | **to create** — Polar carries the interval on the product, so a year is a second product. The webhook already maps it back to Company; nothing sells it yet |

A tier whose variable is unset is simply not on sale: `/api/billing/checkout`
answers **503 naming the plan** and never falls back to another product's
price. That fallback is the bug PR #111 fixed — one product id in one env
var, posted whatever the customer picked, so "Start at $79" charged $129.

### Production environment

| var | value |
|---|---|
| `DATABASE_URL` | `${{Postgres.DATABASE_URL}}` on Railway |
| `OPENROUTER_API_KEY` | required |
| `GEO_HASH_SALT` | a long random string; salts the hashed IPs |
| `GEO_SECURE` | `1` so cookies are Secure and HSTS is sent |
| `GEO_BEHIND_CLOUDFLARE` | `1`: the apex is Proxied, so `CF-Connecting-IP` is the client. Cloudflare sets it and strips what the caller sent, so it cannot be forged and the hop count stops mattering. Unset it the day the record goes grey-cloud |
| `GEO_TRUSTED_PROXIES` | the fallback when `GEO_BEHIND_CLOUDFLARE` is unset: how many proxies sit in front, so the client is that many `X-Forwarded-For` entries from the right. **`2` with Cloudflare proxying, `1` without.** Wrong either way and every per-IP limit counts the wrong address |
| `GEO_BASE_URL` | `https://whoaiknows.com` |
| `GEO_ENGINES` | `chatgpt,gemini,perplexity` until a Serper key exists |
| `SERPER_API_KEY` | optional; enables Google AI Overviews |
| `GEO_DAILY_CAP` | global free-rating cap; bounds a bad day's spend |
| `PORT` | injected by Railway |

## API

One read-only token per account, created on the Billing page. It authenticates
`GET` and `HEAD` only, so a leaked token cannot start runs, edit lists or touch
the plan. The token is a credential and not access: every endpoint it reaches
is gated the same way the app is, so it opens nothing on an account that has
never paid, keeps reading the dashboard on a plan that has ended, and needs a
live plan for the full report and the CSVs. It does not expire.

```sh
curl -H "Authorization: Bearer wak_..." https://whoaiknows.com/api/site/latest
```

| endpoint | what it returns |
|---|---|
| `/api/site/latest` | the newest finished rating, without the raw answers |
| `/api/site/runs` | every run, newest first |
| `/api/site/runs/{id}/full` | one run's full rating |
| `/api/site/runs/{id}/results.csv` | one run, one row per answer |
| `/api/site/history.csv` | one row per run per engine, oldest first |
| `/api/site/trend` | score per run per engine |
| `/api/site/share` | share of voice per run |
| `/api/site/queries`, `/api/site/competitors` | the tracked lists |

## Tests

`make test`. Database tests run against a separate `geo_test` database that
`make test` creates, and skip when Postgres is not reachable.
