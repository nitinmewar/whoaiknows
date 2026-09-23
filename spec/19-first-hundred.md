# Spec 19: Worth paying for — the first 100 (proposed 2026-09-13, revised 2026-09-14)

This is a product-direction spec, not an engineering task list. It asks
one question: what makes GEO Engine worth paying for, for any business
that already spends on marketing, at the first 100 customers?

It supersedes nothing that works. Spec 12 named the loop — know why,
be handed the move, see it worked — and this is the product shape that
delivers that loop reliably to a small business with a marketing budget,
not a large enterprise with an SEO team.

## 0. The thesis

Every business that buys Google Ads, pays an SEO consultant, or spends a
weekday on content already believes one thing: **buyers look for it, and
where they look decides who wins.** That belief now has a new location:
inside the answer a chatbot reads out. A business does not need a data
team to know that matters. It needs to know:

1. **Where it stands** in the answers its buyers already get.
2. **Why it loses** the specific questions it should win.
3. **What to change** this month, in its own words.
4. **Whether the change worked.**

A business that buys a $300 Google Ads experiment on faith will pay $129 a
month for a tool that tells it which buyer questions it is invisible on,
names the competitors who take those slots, and shows the page the engine
cited — as long as the report reads like it was written for them, and as
long as the next report shows movement.

**The score is not the product.** The score is the headline that earns the
first click; the loop is the product. A business renews because the last
report told it to publish one page, it published the page, and the next
report says: four of the six engines now name you on that question. That
is the only retention mechanism that does not depend on novelty.

## 1. Who the first 100 are

**A startup or small company with a live marketing spend and someone who
can publish.** Software, D2C, B2B services, food: the vertical does not
matter, the shape does.

Concretely, the buyer is one of:

- A founder or marketing lead at a 5–50 person company running paid
  acquisition and some content.
- A one-person marketing team at a niche B2B or vertical SaaS where the
  buyer journey is research-heavy ("best X for Y", "X vs Z", "is X
  legit").

Three other groups will show up. Two are not who the 100 are for; one
gets its own plan (decided 2026-09-14):

- **Local businesses** (a dentist, a pressure washer). Our market
  targeting is country-level: the country goes in a system message and
  only Perplexity takes a location, so "best X near me" is answered from
  wherever the provider sits, not from the customer's town. Many have no
  site, so there is no crawl, no signals and no fix loop. Their price
  ceiling is $29–49 against the same $1.51 a run. Not until city-level
  measurement is honest.
- **Indie hackers.** Most likely to sign up and to share the score, least
  likely to stay past month two: their products die and $129 is a real
  number to them. They are the distribution channel, and the free rating
  with its share image (spec 20) is their hook; the Indie plan at $29
  (§4.1) is what the hook converts into. Self-serve only.
- **Agencies.** They want white-label, client access and seats, which is
  a different product. They can still buy: an agency with eight clients
  is eight domains at the per-domain price, needing no agency feature.

What the buyers share:

- They already spend money to be found, so the budget category exists.
- They can make a site change without a six-week procurement cycle.
- They do not have a dedicated SEO/AI-search person; the report must be
  the analyst, not require one.
- They care about a small set of buying questions, not a thousand
  keywords.

What they do **not** need, and what we will not build for the 100:

- Multi-seat teams, roles, approvals, white-label, agency dashboards.
- A content writing service or done-for-you outreach.
- Classic keyword rank tracking. We are not Ahrefs and should not try.
- API-first data pipelines. The dashboard is the product.

## 2. What "worth paying for" means

A customer can answer four questions without help from us after each
report. If they cannot, we have not earned the month.

### Q1. Where do I stand?

A one-screen verdict, not a wall of charts. In plain language:

> "Across 15 buying questions on 4 AI engines, your brand is named in 3
> of 60 answers. Your competitors appear in 41. Two engines describe you
> correctly by name; one has never heard of you."

The score stays as the shareable headline and the trend anchor, but the
verdict line is what a small business reads first. It must answer:
am I named, am I described right, who takes the slot, and is that getting
better or worse.

**Honesty over flattery.** A business named fourth behind three
competitors is not winning that answer, and today it counts the same as
being named first: `MentionRate` counts named at any position, and only
the 20%-weight position term tells them apart. The verdict line uses
**recommended** as its number, defined so a Go function can compute it
from what every answer already records: **named, with no other brand
named before it** (`Result.Named && Result.Position == 1`; spec 21 §2).
`Named` and `Cited` stay beside it as the secondary facts. Citations are
already outside the score (`TestCitedIsCountedBesideTheScoreNotInsideIt`)
and stay there.

### Q2. Why do I lose?

For every buying question the business lost, one block:

- The question.
- Which competitors were named, in order.
- The passage of the engine's answer around the winner — the actual
  sentence, not a paraphrase.
- The URLs the engine cited, and what kind of page each is.
- One specific reason the winner was picked, resting on a fact we can
  see (a comparison table, a pricing line, a direct answer in the first
  lines, a freshness date), not "authoritative" or "well written".

Spec 12 banned "the brand is not mentioned" as an answer; spec 16 reads
the winning page. This spec says where that evidence lives in the
experience: **beside the question the business lost**, not buried in a
Sources tab. A small business owner will not click into a page that does
not answer "why did I lose *this one*".

**"We could not see why" is a valid answer.** Half the winning pages are
Reddit, G2 and review sites that refuse our crawler (§5.2), and a model
handed an empty excerpt invents a reason (CLAUDE.md). When no cited page
was read, the block says so ("the engines cited two pages we could not
read") and shows the winners and the passage without a reason. Q4 allows
"no meaningful change yet"; Q2 gets the same honesty.

### Q3. What do I change?

One prioritized list, ranked by **business relevance first, then
evidence, then effort, then modelled gain**. Not by computed score gain
alone: a fix with a high modelled gain on a question nobody asks is below
a fix with a modest gain on the three questions that matter.

Each fix states:

- **What to change**, in the customer's vocabulary ("add a line that says
  Salesforce is supported on your integrations page"), not ours ("emit
  FAQPage JSON-LD").
- **Where**, with the page or listing named when we know it.
- **Which questions it targets**, by their text.
- **The evidence** — the answers and cited pages that motivated it.
- **Effort**: a S/M/L the customer can use to plan a week.
- **How we will check**: re-crawl the page on the next run and re-ask the
  targeted questions.

Two of those are computed, never asked of a model, by the same rule that
makes gains computed (CLAUDE.md, `rating.gain`): **business relevance**
is "targets a question the customer kept or added in onboarding" (§3.2),
a boolean from the stored list; **effort** is a lookup by fix key in Go
(paste JSON-LD is S, write a page is M, claim a listing and wait is L;
table in spec 21 §3). The writer model gets neither field and cannot
change either.

Artifacts stay, but they are **attached to the fix that needs them**, not
a separate "artifacts" page a small business has to map back. The
JSON-LD, the entity page draft, the FAQ answers — each appears under the
fix it serves, ready to paste, with the rule from spec 11: no
placeholders, no padding to a word count, no invented facts.

### Q4. Did it work?

This is the renewal question. After a customer marks a fix done, the next
run shows, per targeted question:

> "Before: 0 of 5 engines named you. After: 3 of 5. The change was
> verified live on your integrations page on [date]."

Two kinds of "worked":

- **Implementation verified**: we re-crawled the page and the change is
  live. This is in our control and we should always do it. A checkbox is
  not proof.
- **Outcome observed**: the targeted questions moved. This is not in our
  control, and we say so plainly: "visibility increased after this
  change" — not "this fix caused an 11-point gain". Modelled gain is a
  scenario, observed movement is a fact, and we never let the wording
  blur them (spec 12's lesson, restated for the customer).

The two run on different clocks and the product says so. Verification
is a re-crawl, ours to do within a day. Movement is the engines re-reading
the web, and nobody has measured how long that takes for a small site; the
report states the horizon ("engines usually reflect a page change in two
to six weeks; we re-ask these questions every Monday") instead of
implying the next run will show it. §7 tracks the actual number.

If nothing moved, we say so. "No meaningful change yet" is an honest and
useful result; manufacturing movement destroys trust.

## 3. The experience, end to end

### 3.1 The free rating is the hook, and it must be honest

The free rating answers "do I have a problem?" in under three minutes.
It shows: the score, the verdict line, the recognition card ("do the
engines know you by name?"), the top competitors who took the slots, and
the single most valuable fix — locked to one line. That is enough to
share and enough to worry.

It must not overpromise. The public page says what the plan adds in one
sentence: "Track these questions weekly, see why you lose each one, and
get the full fix list with paste-ready pages." No feature list. No "PDF
export" we do not have (spec 12).

### 3.2 Onboarding sets a baseline the customer trusts

The single biggest risk to the first 100: the customer looks at the
auto-generated queries, thinks "these are not what my buyers ask", and
disengages before the first fix.

Onboarding is a four-step setup, not a dashboard to figure out:

1. **Confirm the business.** We show the crawled profile (category,
   location, competitors, what it does) and the customer corrects it.
   This is the `Profile` we already extract, shown editable.
2. **Pick the buying questions.** We suggest 10–15 from the crawl and
   from the competitor analysis; the customer keeps, edits, or adds.
   The target is **15–25 questions the customer agrees matter**, not
   filling the quota: the Company plan's 50 is sold as "up to 50" and
   the Indie plan's 10 is its cap (§4.1). A customer who adds a question
   from a real sales call has given us trust no auto-generation can.
3. **Confirm competitors.** We show the three we found; the customer
   adjusts.
4. **First run.** Runs immediately after setup, not "next Monday". The
   customer just paid; the first value should land in minutes, not a
   week. The Billing page copy that says "the first run goes out on
   Monday" is a conversion killer and must change.

Activation is defined as: **the customer approved a baseline set of
questions and opened the first report.** Not "viewed a score".

### 3.3 The weekly report is a decision brief, not a data dump

One email, readable in ninety seconds, structured as:

1. **What changed.** Score, recommended-rate, recognition — each with a
   direction and a one-line cause when we have one.
2. **Did last week's work pay off.** Each accepted fix, implementation
   status, and the before/after on its targeted questions.
3. **This week's move.** The single highest-priority fix, with the
   evidence and the paste-ready artifact if it has one.
4. **What to watch.** One or two things that moved but have not
   confirmed, or a competitor that gained. No more.

The dashboard is the same brief, expanded. The first screen is the
verdict and the move; the detail is one click down, organized by
question, not by feature.

### 3.4 The cadence is weekly, with targeted confirmation

Weekly is right for the headline (spec 01, criterion 6: daily is noise).
But "did the fix work" cannot wait a week to confirm, and a confirmed
alert (spec 15) on a weekly cadence is two weeks behind.

Two things happen after a customer marks a fix done, on two clocks:

- **Verify, within a day.** A re-crawl of the site checks that the fix's
  signal is now true (the JSON-LD is there, the FAQ page exists, robots
  no longer blocks). Cents, ours to control, repeated on every weekly run
  until it passes. The fix card says "verified live on [date]" or "not
  found yet: the homepage still has no Organization JSON-LD".
- **Observe, on the weekly runs, from the day it is verified.** A
  **targeted confirmation run** re-asks only the fix's questions (a
  handful of calls) the day the fix is verified live, to set the
  after-baseline on a page the engines can actually see, and the Monday
  runs carry it from there. Not the day the box is ticked: engines do not
  re-read a page overnight, and a "no change" the morning after a fix
  teaches the customer that fixes do not work.

The full weekly run still anchors the trend. Neither adds a daily full
scan, which would wreck the margin and the score stability.

## 4. Pricing for the first 100

### 4.1 Two plans, four times apart — amended 2026-09-20 to three

**Amendment, 2026-09-20 (author).** Three paid plans, not two. The $79
Starter that this section deletes by name — *"The first draft had a $79
Starter for local services. That segment is out (§1)"* — is back, by the
author's decision, on terms the author set: **25 buyer questions and 3
rivals**. That sentence, the count in the heading, and every "two plans" and
"both plans" below it are superseded. The reasoning they carry is not, and is
kept as written so a reader can see what was argued on 2026-09-14 and what
changed on 2026-09-20.

| | **Indie** | **Starter** | **Company** |
|---|---|---|---|
| Price | $29/month, per domain | $79/month | $129/month, or $1,290/year |
| Questions | 10 | 25 | up to 50 |
| Competitors | 3 | 3 | 5 |
| Engines | all 6 | all 6 | all 6 |
| Cadence | weekly, plus targeted confirmation | weekly, plus targeted confirmation | weekly, plus targeted confirmation |
| Fixes with artifacts, verify and before/after | yes | yes | yes |
| Winning-page analysis, competitor board, API read token, CSV | no | **open, see below** | yes |
| Support | self-serve | self-serve | design-partner calls for the first 15 |

The engine count is five, as written below. Grok was on from 2026-09-19 and
was withdrawn on 2026-09-21, so the original basis of this table stands and
the caveat further down is moot. Starter is sold per account and monthly only —
the author's table names "per website" on $29 and an annual price on $129,
and neither on $79 — and it is the plan the landing highlights (PRODUCT.md,
2026-09-20). Support is self-serve because the design-partner arrangement
below is named as a Company one.

**Cadence is settled by this section's own fence,** not by a new decision:
"the fence is scale and depth, never the loop" means every paid plan gets the
weekly run and the targeted confirmation. Starter is weekly. PRODUCT.md open
question 8 closes on that.

**Three things this amendment does not settle. Nobody should invent them.**
1. **The feature row.** Winning-page analysis, the competitor board, the API
   read token and CSV are Company-only above, and Starter has no answer.
   Nothing in code enforces that row — `billing.Plans` carries questions and
   competitors and no feature flags — while the landing's FAQ states the
   Company version of it ("the pages assistants cite read for you and every
   answer exported as a spreadsheet"). So *"does $79 include the
   spreadsheet?"* has no answer anywhere. It needs one from the author before
   spec 21 §8's Company-only gating is built.
2. **Spec 22 §7's limits.** `Limits(plan)` grows `Rewrites`, `Outreach` and
   `Analytics` there, given as Indie 3 / 5 / false and Company 10 / 25 /
   true. There is no Starter row and this amendment does not write one.
3. **Who Starter is for.** §1 rules out the segment the original $79 was
   priced for, and the author's brief did not name a replacement. The landing
   answers it as *"a product with more than one kind of buyer, and more of
   their questions"*, derived from the fence sentence below — "Ten questions
   is right for one small product with one buyer type and useless for a
   company". That is the page's reading of this section, not the author's
   words. If the buyer is someone else, that card's one line is where it
   changes.

**What the amendment costs, and it is real.** The decision below turns on a
gap "wide enough that nobody picks the wrong one". On the three cards the
page now ships, Indie and Starter differ on exactly **one** of the three rows
a reader sees: 10 questions against 25. Rivals reads "Up to 3, you choose" on
both, and assistants reads "All six" on all three. Fifty dollars a month for
fifteen more questions is the entire argument for the middle tier, and it is
the narrowest gap this section has ever carried — narrower than the
"found for you" / "you choose" non-difference that took the landing eighteen
revise rounds to notice. Recorded rather than designed around: closing it
means moving a number or giving Starter a row of its own, and both are the
author's to decide.

---

*Below is the 2026-09-14 decision, kept as written.*

The first draft had a $79 Starter for local services. That segment is out
(§1). The second draft had one plan at $129, which walks away from indie
hackers, and they are the share loop: an indie hacker tweets a score, ten
more take the free rating, and with one plan none of them has anything to
buy. So two plans, priced for who each is for, with a gap wide enough
that nobody picks the wrong one (decided 2026-09-14).

| | **Indie** | **Company** |
|---|---|---|
| Price | $29/month, per domain | $129/month, or $1,290/year |
| Questions | 10 | up to 50 |
| Competitors | 3 | 5 |
| Engines | all 5 | all 5 |
| Cadence | weekly, plus targeted confirmation | weekly, plus targeted confirmation |
| Fixes with artifacts, verify and before/after | yes | yes |
| Winning-page analysis, competitor board, API read token, CSV | no | yes |
| Support | self-serve | design-partner calls for the first 15 |

**The fence is scale and depth, never the loop.** Both plans get the
fixes, the verification and the before/after, because that is what
retains anyone. Indie does not get 50 questions or the competitor board,
which a B2B SaaS with forty buying questions needs, so a startup
marketing lead does not downgrade to save $100. Ten questions is right
for one small product with one buyer type and useless for a company.

**Why $29 and $129, not $79 or $99 alone.** A price pays for the runs,
signals what the product is, and selects who buys. An indie hacker's
budget is the $9–29 band where Plausible and a domain live; $49 is
already "one of my products has to pay for this". To a startup marketing
lead $79 and $129 both go on the card, but $129 puts the product next to
Peec and Profound at three times the price and $79 puts it next to a
browser extension. A single price in between serves neither. And
lowering a public price is free while raising one is not.

**Indie is per domain** because that is how an indie hacker thinks: is
this product worth $29? Three products are three subscriptions, three
accounts today, one account with a switcher when extra domains are built
(below). An indie hacker who has become a company (live marketing spend,
one product that matters) is a Company customer; the plan names do the
sorting.

**Indie is self-serve or it loses money.** Indie hackers ask more
questions per dollar than anyone. No calls; the product and the docs
carry it. Churn on Indie will be high, and that is fine as long as
acquisition stays organic: the day it takes paid ads to get a $29
customer, stop.

**Design partners:** the first 15 Company customers get $99/month locked
for as long as they stay, in exchange for one call a month (§7.1). That
buys the learning a lower list price would, without spending it.

One domain per subscription, one operator. No seats, no teams, no
white-label — those stay non-goals until the 100 is real and asking.

**Extra domains, deferred.** Domain count is the one axis that unifies
the startup with two products, the indie hacker with three and the
agency with ten, so when it is built it is an add-on, not a plan:
+$49/month per extra domain, up to 5. One site per user is baked into
`SiteByUser`, billing and every page, so this is two or three PRs; it is
built when three paying customers have asked for a second domain, not
before. Until then a second domain is a second account.

The free rating is unchanged: the hook.

### 4.2 The economics must work at the ceiling

The lesson from spec 14: do not extrapolate a ten-query sample to a
full plan. Before opening either plan, measure the actual cost of a
**ceiling run** — all questions, all engines, plus recognition, page
reads, and the writer-model calls — and set the price so the gross
margin at the ceiling is at least 60%.

First data point (2026-09-14, job 10): a free rating of 10 questions × 5
engines, with profile, judge, fixes and artifacts, cost $1.51, so $0.03
an answer, as the estimate assumed. That run *is* an Indie-sized run.
The Company ceiling is an estimate until a full one is run:

- Indie (10 questions): $1.51/run, weekly ≈ $6.50, plus rivals and a
  confirmation or two ≈ $2. Cost ≈ $8.50.
- Company ceiling (50): 50 × 5 × $0.03 ≈ $7.50/run, weekly ≈ $32.50,
  plus writer, pages, recognition ≈ $8, confirmations ≈ $2. Cost ≈ $42.
- Company typical (25): ≈ $26.

| plan and price | margin |
|---|---|
| Indie $29 | 71% |
| **Starter $79 at its ceiling (25 questions)** | **67%** |
| Company $129 at the ceiling | 67% |
| Company $129 typical | 80% |
| (Company at $99, ceiling) | 58%, fails the gate |
| (Company at $79, ceiling) | 47%, fails |

All three plans clear 60% at their ceiling, with headroom for payment fees
and infrastructure. **The acceptance gate below replaces the Company
ceiling estimate with a measurement.**

**Starter's row, added 2026-09-20 with the §4.1 amendment.** Its ceiling is
25 questions, which is the "Company typical (25) ≈ $26" line above, so
($79 − $26) / $79 = 67%. Note that the $79 row in the table — "47%, fails" —
is $79 priced against the *fifty*-question ceiling, which is a different
plan; it is not a rejection of this one, and it stays as written because it
is why Company is not $79.

**The caveat that was here is spent.** It read: five engines, and Grok makes
six, 20% more answers per run — re-derived at six, Indie ≈ $9.80 → 66%,
Starter ≈ $30 → 62%, Company at the ceiling ≈ $49 → 62%, all three clearing
the gate with Starter the tightest. Grok was withdrawn on 2026-09-21, so the
run is five engines again and those are the margins the table already shows.
Kept because it is the arithmetic for adding any sixth engine. The rows above
are left on their original basis
because the gate below replaces the estimate with a real measurement, and a
silent re-baseline would hide which numbers were measured and which were not.

### 4.3 What is not in the price

- No PDF export. Stop promising it (spec 12). CSV exports and a
  shareable public result page are enough for the first 100.
- No daily full scans. Weekly plus targeted confirmation is the cadence.
- No alerts until they are confirmed across runs and worth the
  interruption (spec 15). The weekly brief is the alert.
- No multi-domain yet. A second domain is a second account until the
  add-on in §4.1 is asked for.

## 5. Trust is part of the product

A small business has no analyst to sanity-check us. If the report looks
wrong once, the product is dead for that customer. Trust is not a QA
detail; it is a feature with an acceptance criterion.

### 5.1 Separate the numbers a customer can mistake

The Overview must not present `mentioned` (named-or-cited) as
`recommended`. Show three numbers, clearly labelled:

- **Recommended**: named and not beaten by a competitor in the answer.
- **Named**: brand appears, including neutrally or negatively.
- **Cited**: the site was used as a source, even if a competitor was
  recommended.

The score formula keeps its definition for trend continuity; the
customer-facing numbers use the clearer separation. When the score and
the recommended rate disagree, the trend line carries a note: "the score
counts every answer that names you; the recommended rate counts only the
ones that name you first."

### 5.2 Show the coverage and the uncertainty

Every report states:

- How many of the requested answers completed ("47 of 50 answers; 3
  engine calls failed and were excluded").
- Which engine models were used this run, and when a model changed since
  last run (spec 15).
- Which cited pages we could not read (Reddit, G2, review sites that
  refuse our crawler) — said plainly, not hidden (spec 16).

A small business that sees "3 of 60" and "47 of 50 completed" trusts the
3. One that sees only "3 of 60" assumes we are wrong.

### 5.3 Complete the mention-validation exercise

PRD acceptance criterion 3 — mention detection agrees with a human on
95% of 100 sampled answers — is still open (spec 01). For the first 100
customers, this is not optional. A false "you were mentioned" or a
missed competitor name is the kind of error that loses a customer
permanently. Run the 100-answer validation before opening paid
onboarding, and re-run it whenever the matcher or the alias rules
change.

### 5.4 Label what is observed and what is interpreted

- "The cited page contains a pricing table dated 2026" — observed.
- "The engine likely cites it because of the comparison table" —
  interpretation, labelled as such.
- "Visibility increased after you published the page" — observed.
- "Your fix caused the increase" — never claimed.

The winning-page `OurPlace` (first appearance in page text) is an
observation; calling it the engine's recommendation order is an
interpretation. Show it as "where you appear on the page", not "where
the engine ranks you" (spec 16).

## 6. What we build, and what we stop building

### Build (in value order)

1. **The four-question experience.** Verdict, per-question evidence,
   prioritized fix with attached artifact, before/after with
   implementation verification. This is the product; everything else
   serves it.
2. **Onboarding setup flow.** Profile confirm → question pick →
   competitor confirm → immediate first run. Activation gate.
3. **Targeted confirmation runs.** A fix marked done triggers a
   scoped re-run of its questions within a day.
4. **Implementation verification.** Re-crawl the page the fix targeted
   and confirm the change is live before claiming the fix is done.
5. **Recommended/Named/Cited separation** on the Overview and in the
   verdict line.
6. **The weekly decision-brief email**, structured as in 3.3.
7. **The Indie plan** at $29, with the entitlements in 4.1, and annual
   billing for Company.

Each of these is specified as a PR with its tests in spec 21. This
section is the order, not the spec.

### Stop building (for the first 100)

- PDF export.
- Daily full scans.
- More engines beyond the supported set. Grok was tried and withdrawn (2026-09-21); a sixth costs 20% more per run, and §8 has the arithmetic.
- Teams, seats, roles, white-label, agency mode.
- A third plan, or a discount code. Two prices, one design-partner rate.
- Extra domains, until three paying customers ask (§4.1).
- A public API beyond the read token.
- Multilingual alias editing, headless fetching, market targeting beyond
  country/language. All valuable; none needed for the 100.

### Stop promising (immediately)

- Alerts that do not confirm across runs.
- PDF export.
- "100 queries" on a plan that now has 50 (PRD vs. Billing page vs.
  spec 14 conflict — reconcile into one plan definition).
- Any feature the code does not have. The pricing and marketing pages
  must match the shipped product, or trust fails before the report does.

## 7. The loop, and the metric that says it works

The product is a loop:

```
baseline → lose a question → see why → pick a fix → publish it
        → verify it live → observe movement → pick the next fix
```

The metric that says the loop works is **not** the average score. A
score can rise because a competitor's page went down. The metric is:

> **Paid accounts that marked a fix done, had it verified live, and
> opened the next report.**

That is a customer who experienced the loop complete once. If they do it
twice, they renew. If they do not do it once, they cancel — usually in
week four, exactly where spec 12 predicted.

Track, from day one:

- Free rating → paid conversion (target: enough to reach 100 paid within
  the acquisition channel's economics).
- Activation: approved baseline + opened first report.
- First fix marked done (time from activation).
- First fix verified live (implementation, not outcome).
- First fix with observed movement (outcome).
- Second fix marked done (the strongest leading indicator of renewal).
- **Time from verified-live to observed movement**, per fix category.
  This is the number the renewal story rests on and nobody has measured;
  if it is longer than month two, the weekly brief has to carry value on
  the weeks nothing moves, and §3.3's "what to watch" is that value.
- Renewal at month two and month three.
- Reason for cancellation, in the customer's words.
- Cost per paid account at the ceiling run (the 60% margin gate).

### 7.1 How the numbers get collected

The list above is worthless without a mechanism, so:

- The funnel counters are spec 20 §5; "opened the next report" is a
  dashboard view of a run newer than the last viewed one, recorded on
  the site row, not email open tracking.
- **Design-partner calls** ask the same five questions every month, and
  the answers go in a dated file under `notes/partners/`: which fix did
  you do; how long did it take; what did you expect to happen; would you
  pay $129 list for this; who else should have it.
- **Cancellation** goes through the billing portal today, which tells us
  nothing. The cancel link on the Billing page opens a one-line "why?"
  box before the portal; the text is stored on the user row and shown on
  the admin page. Optional, never blocking.

## 8. Acceptance gates (before opening paid onboarding)

These are the gates that say the product is ready for the first 100.
Not all features; all trust and economics.

1. **Mention validation.** 100 sampled answers, 95% agreement with a
   human. Re-run on matcher changes.
2. **Ceiling-cost measurement.** One real ceiling run (50 questions, 5
   engines, 5 competitors, pages read, writer calls), costed end to end.
   The plan clears 60% gross margin at $129.
3. **Delivery under load.** A batch of 20 tracked runs completes within
   the weekly window without a free rating being delayed past its
   promise. The promise is **"under three minutes"** everywhere it is
   written (the hero says two, the cofounder's draft says one, the
   measured run is 2m15s). This is the first capacity check; 100 is the
   second.
4. **Onboarding to first report.** A new paid account can go from signup
   to a first report in under ten minutes, including question approval.
5. **The loop completes once.** On a real account: a fix is marked done,
   implementation is verified live by re-crawl, and the next run shows
   before/after on the targeted questions. End to end, in the product,
   not in a test.
6. **Pricing pages match the product.** No promised feature is missing.
   The plan definition in code, in the Billing page, and in the PRD
   agree.

## 9. The 90-day plan

| Days | Goal | Done looks like |
|---|---|---|
| 1–30 | Ship the minimum a design partner will pay for: onboarding with question approval and an immediate first run (spec 21 §5, spec 20 §2), recommended/named/cited (21 §2), and fix verification (21 §4). Recruit **five** design partners at $99. | Onboarding to first report under 10 min; each partner has marked one fix done and seen it verified. |
| 31–60 | Ship the confirmation run, the four-question Overview, the weekly brief, the Indie plan and annual billing (21 §6–§9), the share image and lead mail (20 §3–§4). Recruit to 15 partners. Measure the Company ceiling cost. | The loop completes once on most partners; 60% margin confirmed; first renewals; first time-to-movement numbers. |
| 61–90 | Open both plans to reach 100. Tune the free-rating funnel from the counters. Decide on extra domains and any price change from requests and cancellation reasons, not guesses. | 100 paid accounts; activation > 70%; month-two renewal > 60%; the loop metric trending up. |

## 10. What "worth paying for" comes down to

A business that spends on marketing will pay $29 or $129 a month for GEO
Engine if, and only if, every report:

- Tells it where it stands in answers its buyers already get, honestly.
- Names the specific questions it loses and shows why, with the
  engine's own words and the page it cited.
- Hands it one move it can make this month, in its own vocabulary, with
  the page to paste.
- Shows, next time, that the move went live and what moved because of
  it.

Everything else — the score, the trend, the competitor board, the
artifacts, the API — serves those four. If any one of them is missing,
weak, or dishonest, the product is not worth paying for yet. If all four
land, the first 100 renew, and the 500–1,000 question answers itself.
