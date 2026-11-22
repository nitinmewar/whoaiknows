# Spec 44: A way in from every page (proposed 2026-11-22)

## 0. The problem

A stranger who reaches whoaiknows.com has two choices: pay, or read a
report about another company (Usersnap). There is nothing to do with
their own site. The landing's second heading says "Your website in.
Every AI answer out, in a minute", and the page has no place to put a
website.

The site is also one page. It can be found for one idea. CrowdReply has
a page per feature (`/features/ai-competitor-analysis`,
`/features/ai-citation-analysis`, `/features/prompt-research`), each
titled with the phrase a buyer searches, and each ending in the same
"Get free report" action.

Spec 40 §5 closed the free rating: "There is no freemium." The reason
was cost and value. A free run was a whole report (24 answers, about
$0.60) and it gave away what the plan sells. That reason still holds.
This spec does not reopen it. It adds a much smaller thing (decided
2026-11-22: a peek that builds curiosity, not a report).

Three parts: the peek (§1, §2), the box (§3), the pages (§4). §5 is the
landing copy.

## 1. The crawler check: free, instant, no model

`POST /api/check {domain}` runs `crawl.BotAudit` on the homepage and
returns, per crawler (GPTBot, ClaudeBot, PerplexityBot, Google-Extended
and the rest of `crawl.Bots`): allowed or blocked by robots.txt, the
status it got, and whether the page had readable text or was a
JavaScript shell.

- No model call. Cost is a handful of HTTP fetches through the existing
  client (SSRF dial, body cap, timeout).
- No email. The result shows on the page in a few seconds.
- Rate limit: 10 per IP per hour, checked before any fetch. One result
  per domain is cached for 24 hours, so a popular domain is fetched
  once a day.
- The domain is validated by shape in Go, as `/api/rate` does.

It gets its own page, `/tools/ai-crawler-check`, because "can ChatGPT
read my site" is a question people search and a result people link to.

## 2. The peek: three questions, two assistants

Under the crawler result: "See who AI names for your questions. We'll
email you a link." The visitor adds an email. The spec 38 confirm flow
runs unchanged: the run starts when the link is opened.

The run is a `Lite` run made smaller:

- 3 questions (`Queries: 3`), 2 assistants (`engine.PeekNames`, env
  `GEO_PEEK_ENGINES`, default `chatgpt,perplexity`). 6 answers.
- No fixes, no most-cited pages, no rivals writer, no artifacts.
  `Options.Peek` skips those steps, so nothing hidden is paid for
  (CLAUDE.md: hiding a field is not the same as not paying for it).

What the peek page (`/r/{slug}`, same route, peek layout) shows:

- Per assistant: "Named you in 1 of 3 answers."
- The brands named instead of you, by count. Names only.
- The three questions, each with named or not named.
- No score. Six answers cannot carry a score out of 100: the spec 43
  noise rule would call any score from them noise.
- Locked rows with real counts from the plan table: "40 questions, five
  assistants, the pages they read, and a written fix for each loss.
  From $29 a month." One button: the plan.

What it never shows: answer text, cited pages, fixes.

Cost, worked out. A free run was about $0.60 for 24 answers. That is
$0.60 / 24 = $0.025 an answer. Six answers are 6 × $0.025 = $0.15. The
profile, question and judge calls do not shrink with the answer count,
so the real figure is somewhere above $0.15. It is measured on a live
run before launch and written here.

Guards, all checked before anything is spent:

- The existing mail and IP limiters on `/api/rate`.
- One peek per registrable domain per 30 days. A second request gets
  the first one's link.
- A daily budget, `GEO_PEEK_DAILY_USD` (default 5). When today's peeks
  have spent it, the email step is replaced by the plan button. The
  crawler check keeps working.
- `GEO_FREE_RATING` stays as it is. The peek has its own switch,
  `GEO_PEEK=1`, so it can be turned off without a deploy of code.

Every confirmed peek is a lead: the address goes where `/api/rate`
addresses went, with the unsubscribe handling already built.

## 3. The box

One component, `CheckBox`: a domain field and a button, "Check my
site". It appears in:

- the landing hero, in place of "See plans" as the first button ("See
  plans" becomes the second, "See a real report" moves to the report
  section);
- the landing's closing block;
- every feature page and the tool page;
- the end of every blog article.

Submitting it goes to `/tools/ai-crawler-check?domain=…`, which runs §1.
So every page has the same first step and it costs nothing.

When `GEO_PEEK` is off the box still works: it ends at the crawler
result and the plan button.

## 4. Feature pages

Four pages, one per thing the product does today. Each is prerendered
(`scripts/prerender.mjs`, word-count gate) and has its own title,
description and canonical.

| Path | Phrase it is for | Built in |
|---|---|---|
| `/features/ai-competitor-analysis` | ai competitor analysis | spec 43 |
| `/features/ai-citation-analysis` | which pages AI cites | spec 41 |
| `/features/ai-visibility-fixes` | how to get mentioned by ChatGPT | spec 42 |
| `/features/ai-visibility-tracking` | track brand in AI answers | weekly run |

Each page, in order: what the buyer wants to know, the real screen
that answers it (from the Usersnap report the landing already links
to), what you do with it, the box.

One layout component and one content file per page, as the blog does.
No page for a thing we do not do. No "prompt engineering" page.

The header gains a "Features" menu. The sitemap lists the five new
URLs.

## 5. Landing copy

Read against the copywriting and conversion skills (installed
2026-11-22 in `.claude/skills`: `copywriting`, `cro`, `free-tools`).
What they flag on today's page:

1. **The sample business is invented.** The page shows heronboard.com
   14 times. Spec 40 §1 named invented data as a cause of the page
   being called slop, and §3 called for the real Usersnap numbers. The
   skill's rule is the same: a claim must be one the reader could
   check. Every screen and number becomes Usersnap's.
2. **The headline passes the clarity test and fails the swap test.**
   "When buyers ask AI who to choose, be in the answer" could sit on
   Otterly's page unchanged. The sub-line under it should carry a fact
   only we have: "We asked five assistants 40 questions feedback-tool
   buyers ask. Productboard was named in 30. Usersnap in 2."
3. **The first button gets the visitor nothing.** "See plans" scrolls
   to prices. The skill wants the button to say what they get. §3
   replaces it with "Check my site".
4. **"In a minute" is a promise the page does not keep.** With §1 it
   becomes true for the crawler check, and the heading is rewritten to
   say that.
5. **No proof from anyone but us.** No customer words, no counts. We
   do not invent any. The page states what is true and countable (runs
   done, answers read), from the database, or says nothing.
6. **Points.** 14 mentions of points or "pts", and the FAQ "Are the
   points guaranteed?". Spec 42 removed points from the product. The
   landing follows: "reaches N of M answers".

Each line is rewritten one unit at a time and has to pass three
questions from the skill: can the reader picture it, can it be proven
false, could a rival write it.

The skills read `.claude/product-marketing.md` first. That file is
written once from PRD.md, spec 24 (the buyer) and the voice rules in
CLAUDE.md, so every later copy task starts from the same facts.

## 6. Tests, written first

`api`:
- `/api/check` with a blocked GPTBot in robots.txt reports it blocked.
  A JavaScript shell reports "no readable text".
- The 11th check from one IP in an hour is refused, and no fetch
  happens. A second check of one domain inside 24 hours makes no fetch.
- A private address, a bare IP and a malformed domain are refused.
- With `GEO_PEEK` unset, the peek request answers 410.
- A second peek for a domain inside 30 days returns the first slug and
  starts no run.
- With the daily budget spent, the peek request is refused before any
  mail is sent.

`rating`:
- A `Peek` run asks exactly the `PeekNames` engines and makes no fixes,
  rivals or artifacts call (count the calls, route by prompt text).
- The public JSON of a peek carries no answer text, no cited URLs and
  no score.

Frontend:
- `npm run build`. The prerender test fetches each feature page and the
  tool page with no browser and finds the title, the h1 and the box.
- Browser check at desktop and phone width: the box on the landing,
  a feature page and a blog article each land on the crawler result
  for the typed domain.

Live, once: one real peek, to record the cost in §2.

## 7. PRs

1. §1 and §3: the crawler check, its page, the box. Go and a small UI.
2. §2: the peek.
3. §4: the feature pages.
4. §5: the landing copy.

UI stays local until Nitin has seen it. PR 4 needs the Usersnap
screens re-captured.

## 8. Not in this spec

- Reopening the full free rating.
- More free tools. One is built and measured first: checks run, emails
  confirmed, plans bought.
- "Alternatives to X" comparison pages. They need a rating of each
  rival to say anything true.
- A/B tests. There is not enough traffic for a result.
