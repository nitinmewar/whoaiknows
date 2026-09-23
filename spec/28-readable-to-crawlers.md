# 28 · Readable to crawlers

## Why

Every page on whoaiknows.com is served as `<div id="root"></div>` plus a 1.1 MB
bundle. GPTBot, OAI-SearchBot, ClaudeBot and PerplexityBot do not run
JavaScript, so they read the title and the meta description and nothing else.
By this product's own rule (`rating/pages.go`: a page with a title and no
readable text is a JavaScript shell, unread) our own landing page fails the
"can AI read your site" part of our own score. The `/r/{slug}` pages — the
only pages that carry a fact nobody else has — are the same shell, and every
one of them declares `<link rel="canonical" href="https://whoaiknows.com/">`,
which tells Google they are all the homepage.

## What ships (one PR)

### 1. Marketing pages are prerendered at build time

`npm run build` renders `/`, `/privacy` and `/terms` with `react-dom/server`
(`src/prerender.tsx` + `scripts/prerender.mjs`) and writes
`dist/pre/{index,privacy,terms}.html`: the shell with `#root` filled, and the
page's own `<title>` and canonical. `spa()` serves the prerendered file for
those three paths and the empty shell for everything else. `main.tsx` keeps
`createRoot`: React replaces the static children on mount, so there is no
hydration contract to keep and nothing on the client changes. Three modules
gain a "no window" guard (`title.ts`, `Consent.tsx`, `Landing.tsx`); the app
is otherwise untouched.

### 2. Rating pages are rendered by Go

`GET /r/{slug}` for a finished rating gets the shell with `#root` filled by
`html/template`: "{domain} scores {N}/100", the headline, per-engine
mentioned/asked, the top rivals, the run date; plus its own `<title>`, meta
description and canonical. Pending and failed ratings get a one-line body and
`noindex`. Unknown slugs get the shell as today. Every string is engine or
customer text and goes through the template's escaping; nothing the public
JSON strips (`rating.Public`) is rendered.

### 3. Schema and llms.txt

The prerender injects, from the same source the page renders from:
`SoftwareApplication` with `offers` built from `plan.ts` (the one price
source), `FAQPage` built from the rendered `<dl class="faq">` so it matches the
visible text by construction, and `sameAs` on `Organization` once the profile
URLs exist (a list in `index.html`; empty until the author fills it).
`/llms.txt` is a handler beside `robots` (Google ignores it; other crawlers
may not).

## Not in this PR (author's work, see the analysis)

Off-domain presence (Reddit, YouTube, LinkedIn), an original-data page, and a
crawlable index of rated sites, which `seo.go` records as the author's decision.

## Tests

- `TestMarketingPagesCarryTheirText`: `/`, `/privacy`, `/terms` bodies contain
  their h1 and their own canonical; `/login` is still the empty shell.
- `TestARatingPageIsReadableWithoutJavaScript`: a done rating's `/r/{slug}`
  carries domain, score and an engine name in the body, its own canonical,
  and none of the stripped fields (answer text); a pending one is `noindex`.
- `TestLlmsTxtIsAFile`: text/plain, names the site.
- `scripts/prerender.mjs` fails the build when a rendered page is under 300
  words or lacks its h1 — the shell must never ship as a marketing page again.
