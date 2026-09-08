# GEO Engine

Read `PRD.md` and the step spec in `spec/` before changing anything.

## Layout
- `cmd/geo` one binary: `query`, `crawl`, `rate` (CLI), `serve` (JSON API + embedded React app + in-process worker)
- `internal/engine` AI engine adapters; all LLM engines are one OpenRouter adapter with native web search
- `internal/llm` OpenRouter client and the three prompts (profile, queries, judge)
- `internal/rating` the pipeline (`rating.go`), fix candidates, diagnoses, share of voice (`insights.go`), artifacts (`artifacts.go`); `internal/score` the formula; `internal/match` deterministic mention matcher
- `internal/db` pgx, embedded migrations, job queue; `internal/api` JSON handlers, CSRF, SPA serving
- `frontend/` React 19 + TypeScript + Material UI 9 + Motion, built by Vite into `internal/api/dist` (embedded)

## Rules
- `make test` before claiming anything works. DB tests need `docker compose up -d`.
- DB-touching packages share one database and truncate the same tables, so tests must run with `go test -p 1 ./...` (what `make test` does); plain `go test ./...` fails intermittently.
- Frontend is React + MUI + Motion by explicit decision (2026-09-07); no templ/htmx. `make frontend` before `go build`/`go test`.
- MUI 9 has no system props: put `fontWeight`, `alignItems`, `color` etc. in `sx`, never as direct props.
- TypeScript runs with `erasableSyntaxOnly`: no parameter properties in constructors.
- Every LLM output is validated and capped before use; page text and engine answers are untrusted.
- Engine models and lists are env config, never hardcoded in callers.

## Patterns (lessons from things tests caught)
- Go's `json.Marshal` escapes `<`/`>` as `<`; tests that inspect request bodies must decode or use an encoder with `SetEscapeHTML(false)`.
- CSS grid children need `minWidth: 0` (or `minmax(0, 1fr)` columns) or wide tables blow out the mobile viewport; measure `scrollWidth` vs `clientWidth` after layout changes.
- Alias rules live in `internal/match.Aliases`; the first word of a multi-word brand is deliberately not an alias ("Best Buy" → "best").
- Go structs with json tags (llm.Profile, engine.Answer) serialize lowercase; structs without tags (rating.Rating, score.Breakdown) serialize with Go field names. Mirror that exactly in `frontend/src/api.ts`.
- Perplexity models must not get the OpenRouter web plugin; Gemini citations are redirect URLs, use the annotation title as host (see `llm.NormalizeCitation`).
- Engine model defaults are cost decisions backed by measurements in `spec/01-spike.md`; re-measure before changing them.
- Fix gains are computed, never estimated by the LLM: mutate a copy of the score inputs and recompute (`rating.gain`). The LLM only writes copy for Go-built candidates and every LLM field has a Go fallback.
- The judge model lists unverifiable statements as wrong claims no matter how the prompt is worded; the structural fix is a per-claim kind label plus `llm.unverifiedRe`. Prefer enumerated labels over negative instructions.
- Motion `whileInView` reveals leave sections invisible in full-page screenshots and add nothing here; keep motion to the score ring.
