# Spec 26: The journey, screen by screen (proposed 2026-09-19)

Spec 19 says the product answers four questions. Spec 21 builds the data
for them; spec 23 orders the Overview around knowing. This spec is the
product manager's pass over the whole journey: at each moment, what the
customer sees, in what order, in what words, and the one thing we want
them to do next. Nothing here adds a measurement. Everything shown is
already counted by Go or is a spec 21 PR still open (7, 8, 9, 10).

## 0. Rules every screen keeps

- **One question per screen, one action per screen.** The first screen
  after any wait answers "where do I stand" and points at one move. Charts,
  grids and full answer lists live one click deeper, never above the move.
- **Three words, never mixed.** *Recommended* is named first. *Named* is in
  the text. *Cited* is your site as a source. "Mentioned" appears nowhere a
  customer reads.
- **Observed above interpreted.** A count or an excerpt is stated plainly.
  A reason is prefixed "Likely:" and only appears when we read the page.
  "Caused" is banned in copy; "after" is the word.
- **Coverage on every report.** "47 of 50 answers, 3 engine calls failed"
  and the models that ran, under the verdict, not in a methodology page.
- **Empty states say what is missing**, never a blank card.

## 1. The moments

| # | Moment | Time | The screen answers | The one action |
|---|---|---|---|---|
| 1 | Free rating result | minute 3 | Do I have a problem? | Track this site |
| 2 | Onboarding | minute 5 to 12 | Are these my buyers' questions? | Start the first run |
| 3 | First report | minute 15 | The four questions | Do this week's move |
| 4 | Doing the fix | day 1 to 3 | What exactly do I change, and how will you know? | Mark done |
| 5 | Verification | within a day | Is it live? | Nothing; wait |
| 6 | Monday brief | weekly | Did it work, and what is next? | Open the report |

## 2. Moment 1: the free rating result (`/r/{slug}`)

Above the fold, in order:

1. **Verdict line.** `report.Verdict` as today: "acme.com scores 31 of 100.
   Named in 3 of 60 answers; competitors appear in 41."
2. **Three counts**, side by side, each with a one-line definition under
   the number: Recommended 1 · Named 3 · Cited 0. Under them, one sentence
   when they disagree: "Engines mention you but never read your site."
3. **The rival who wins.** "Rivalco is recommended in 24 of 60 answers."
   The share-of-voice table follows, five rows, you highlighted.
4. **One question you lose**, in full: the question, the winner, the
   excerpt with the winner's name marked, the page it cited. This is the
   moment the visitor recognises a real sales question.
5. **The move, locked.** The top fix's title and effort chip ("Publish a
   pricing page · S") and one line of why, then the lock: "The full fix,
   the page to change and the text to paste come with the plan."
6. **The offer**, one paragraph, outcome-led: "Track the questions your
   buyers actually ask, see why rivals win them, get every fix with the
   text to paste, then see whether it moved." Button: "Track acme.com".
   Under it the price and "the first run starts as soon as you approve
   your questions."

Below the fold, as today: who AI thinks you are (spec 23 §2), sources,
answers. Footer: "Public page. Shows the domain and the score, never your
email." plus Copy link. The share card and social buttons (spec 20 §3)
wait until the free-rating count in admin says people arrive by link.

**What leaves the page:** the "points available from fixes" figure. A
visitor cannot act on it and it reads as a promise.

## 3. Moment 2: onboarding (spec 21 §5, PRs 7 and 8)

> **Amended 2026-09-20: the order is pay, then onboard, then run.** This
> section said "nothing runs and nothing is billed until step 4", which
> puts onboarding in front of checkout; §2's own offer button contradicts
> it, and the paywall (PRD §8, spec/05) settles it — `/app` is walled for
> an account that has never paid, so these four screens are unreachable
> before checkout and the first reading was never buildable. The moment
> the customer pays is §2's button. What step 4 starts is the first
> **run**, not the billing: nothing is asked of an engine, and no cent of
> engine spend is committed, until the questions are approved. spec/21 §5
> and spec/20 §2 already assumed this order — an `active` webhook on a
> site without `onboarded_at` creates no run — and they are unchanged.

Four steps on one page, a progress rail on the left, each step a card
that collapses to a summary line when done. The plan is already paid for;
the questions are not yet approved, so nothing runs until step 4.

1. **This is what we read.** The profile: name, category, one sentence of
   what you sell, who buys it, in which country and language. Country and
   language editable; the rest is labelled "read from your site, refreshed
   every run". Action: "That's us".
2. **Your buyers' questions.** Prefilled with the free rating's questions,
   losses first, each with a small tag: "you lose this" / "you win this" /
   "new". Keep, edit, delete, add. A counter: "14 questions. 15 to 25 is
   plenty; the cap is 50." No brand names allowed; the field says so when
   one is typed. Action: "These are the questions".
3. **Who you are up against.** The rating's top three rivals prefilled,
   add up to five. Action: "These are the rivals".
4. **Start the first run.** A summary: "18 questions on 6 engines, 5
   rivals, United States, English. About 10 minutes. Runs every Monday
   after this, plus three a week you can start yourself." Button: "Run it
   now". Lands on the live progress page (spec 07), which a tracked run
   can only have because `runs.progress` now exists: spec 07 built the
   live feed for free ratings alone, so until this the paying customer
   watched nothing while a stranger watched everything.

If the account has no free rating (bare signup), step 1 runs the crawl
inline and steps 2 and 3 prefill from the generator; copy changes to "we
suggest" instead of "you lose this".

**Billing copy changes with this**, everywhere it appears (Billing page,
landing FAQ, Runs): "the first run starts as soon as you approve your
questions, then every Monday". The Monday promise alone goes.

## 4. Moment 3: the first report, the Overview as a decision brief

The Overview becomes four titled blocks in this order. Spec 23's sections
keep their content and slot into the blocks; the tabs stay as the archive.

### 4.1 Where do I stand

- Verdict line, score ring, the three counts (as moment 1).
- **Who AI thinks you are** (spec 23 §3.2), compressed to one row per
  engine: engine · knows you / has never heard of you · accurate / partly
  wrong · the excerpt. Wrong claims expand.
- Share of voice, five rows.
- Coverage line: "58 of 60 answers; 2 Gemini calls failed and were
  excluded. Models: ...". First run: "Your baseline. Next run Monday."

### 4.2 Why am I losing

The lose list (spec 23 §3.4), five rows, each expandable to its evidence:
question · top two rivals · engines that answered. Expanded: the excerpt
around the winner, the page cited (type, host), and the reason, only when
the page was read: "Likely: Rivalco's pricing page answers this in the
first paragraph; yours has no pricing page." When not read: "The engines
cited 3 pages we could not read." Link: "All 18 questions".

Empty state: "Named on every question. The move below is about being
named first."

### 4.3 What should I change this week

**One fix, the full card** (moment 4's shape), not a title line. Under it,
collapsed: "Next two: ..." with titles and effort. Link: "All fixes, in
four buckets" (spec 22 §2).

### 4.4 Did my last change work

One row per fix marked done, newest first:

- Title · marked done 3 days ago · **Verified live** on /pricing 2 days
  ago (or "Not found yet: no pricing page at the URL we checked").
- The before/after line from the confirmation run, in counts, never in
  score: "On its 4 questions: named on 1 of 24 answers before, 5 of 24
  after." Under 14 days: "No visibility change yet. Engines take 2 to 6
  weeks to reflect a page change; we check every Monday."

Empty state when nothing is done: the block is omitted, and 4.3's card
says "When you mark this done we re-read the page within a day and re-ask
its questions."

Everything else on today's Overview (score over time, sources, sources by
type, questions that cite you) moves under a divider titled "The archive"
or to its tab. Nothing is deleted.

## 5. Moment 4: the fix card, as a work item

Every fix card, on the Overview and the Fixes page, carries the same
fields in the same order:

1. Title as an instruction: "Publish a pricing page at /pricing".
2. Chips: bucket (Create a page) · effort (S) · relevance ("3 of your
   questions") · gain ("+6 points expected" last, smallest).
3. **Why:** two lines of evidence: the question lost, who wins it, what
   their page has that yours does not.
4. **Change this:** the exact page (URL or "new page"), and the artifact
   inline behind a "Ready to paste" disclosure with Copy: JSON-LD, the
   FAQ, the comparison rows, the rewrite. Never a link to an artifacts
   area.
5. **How we'll verify:** one sentence per fix kind: "We re-read /pricing
   within a day and look for a price and a plan name; then we re-ask its
   3 questions."
6. Action: "Mark done" → the row moves to 4.4 with "Checking within a
   day".

## 6. Moment 6: the Monday brief (spec 21 §7, PR 10)

Plain text, four blocks, under 90 seconds to read:

1. **What changed:** the verdict; score, recommended, named each with a
   direction and a cause when known ("Gemini changed model").
2. **Did last week's work pay off:** 4.4's rows, one line each. Omitted
   when nothing was done.
3. **This week's move:** the top fix card in text, artifact inline under
   60 lines, else a link.
4. **What to watch:** at most two items.

Subject: "acme.com: 34 of 100, up 3 · one move this week".

## 7. Order of work

Each a PR under 400 lines, frontend unless marked.

| PR | What | Moment | Needs |
|---|---|---|---|
| 1 | Fix card as a work item, shared component; artifact inline; "how we'll verify" text table in Go | 4 | — |
| 2 | Overview as four blocks; archive divider; coverage under verdict | 3 | 1 |
| 3 | Free result page: locked move, offer paragraph, drop "points available" | 1 | 1 |
| 4 | Onboarding endpoint and webhook rule (spec 21 PR 7, Go) | 2 | — |
| 5 | Onboarding page; billing copy change everywhere | 2 | 4 |
| 6 | Monday brief in four blocks (spec 21 PR 10, Go) | 6 | — |

PRs 1 to 3 need no new data and ship first: the paying customer who
exists today sees the decision brief this week. Three plans (spec 19 §4.1
as amended 2026-09-20; spec 21 §8),
the share card and the lead emails (spec 20) are separate decisions and
are not in this spec.

## 8. Checks

- Browser, fixture rating: the four block titles render in order at
  phone width; the fix card shows all six fields; nothing gated on an
  animation.
- Fixture with zero losses: 4.2 shows the named-everywhere sentence.
- Fixture with no fixes done: 4.4 is absent, 4.3 carries the verify line.
- `grep -ri caused frontend/src internal/report` is empty.
- "Mentioned" does not appear in any customer-facing string.
- Free result page with a fix: the artifact is not in the response
  (server test, `api.result`), only the title, effort and why line.
