# Spec 03: AI-readable signals (approved 2026-09-08)

The signals are 15% of the score. They were four equal booleans; they are now
eight weighted checks, all computed in Go from the crawl, no LLM cost.

## Weights (sum 15, the signal share of the score)
| signal | weight | check |
|---|---|---|
| AI crawlers allowed | 3 | robots.txt does not disallow GPTBot, OAI-SearchBot, PerplexityBot, Google-Extended, ClaudeBot |
| Content readable without JavaScript | 3 | homepage text extracted without running JS has 150+ words |
| Definition sentence up front | 2 | a brand alias followed by "is", "are" or "'s" within the first 60 words |
| Entity page | 2 | an about, company, team or story page linked from the homepage |
| Organization JSON-LD | 2 | a JSON-LD block on the homepage with an Organization-family type |
| Question-shaped heading | 1.5 | an H1 to H3 ending in "?" or opening with a question phrase ("how to", "what is", "why", ...) and at least 3 words |
| Citable answer block | 1.5 | a paragraph of 100 to 170 words on any crawled page |
| llms.txt | 0 | reported, not scored |

## Why these, and why llms.txt is zero
- AI crawlers do not execute JavaScript. A client-rendered site is invisible to
  them regardless of anything else, so it carries the same weight as being blocked.
- Google's AI optimization guide (Search Central, May 2026, updated June 2026)
  states Search ignores llms.txt and AI-text files; Mueller and Illyes say no AI
  system uses it; a 300k-domain study found one llms.txt among the 50 most cited
  domains; server logs show 0.1% of AI bot traffic requests it. It stays in the
  report as optional for non-Google systems and developer-tool agents.
- Passage studies put the most-cited answer blocks at roughly 130 to 170 words,
  with the definition and direct answer in the first 40 to 60 words. The
  definition and citable-block checks are the cheap deterministic proxies.
- Question headings match how buyers phrase queries to assistants.
- Organization structured data stays for entity clarity, but Google warns
  against over-investing in structured data for AI, hence a modest weight.

## Effects
- Fix candidates exist for every missing weighted signal, each with a computed
  gain; the llms.txt fix is gone. The entity page and FAQ artifacts are written
  to satisfy the definition, block-length and question-heading checks.
- Existing scores shift only where a site's new signals differ; the total
  weight of the section is unchanged.

## Sources
- developers.google.com/search/docs/fundamentals/ai-optimization-guide
- claude-seo plugin references (MIT): llmstxt-evidence.md, google-ai-optimization-guide.md
