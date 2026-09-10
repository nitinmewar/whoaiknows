# Spec 13: The competitor board (proposed 2026-09-10)

The Competitors page is five editable names and a Save button. It is the page a
paying customer opens to find out who is beating them and why, and it answers
neither. This spec makes it the densest true page in the product.

Measured on a real run for verifiedconnections.ai: the customer is named in 7 of
30 answers, AngelList in 12 at an average rank of 2.67, taking 6 of the 10
prompts outright, and the two of them never appear in the same answer. That last
fact is the finding: the engines do not treat them as alternatives at all, and
nothing in the product says so today.

## Decisions
- **Every number is measured, never estimated.** One model call writes prose
  about evidence the page also shows raw, and the page stands without it.
- **The board is computed in Go.** The head to head needs both matchers at once:
  our own rank comes from `Result.Position` via `match.Matcher` with its alias
  and one-edit tolerance, a rival's from `brandKey` plus the `canonicalBrand`
  fold. Split across languages they disagree on exactly the brands with name
  variants, and the table would contradict the cards.
- **`Rivals` is its own slice, not fields on `Competitor`.** `pinCompetitors`
  rebuilds that struct for every tracked name, so any field added there is
  dropped for exactly the rivals the customer chose. `Rivals == nil` also marks
  a rating from before this shipped, which the page degrades on.
- **Built from `ShareOfVoice`,** so `Mentions` and `ByEngine` agree with that
  table by construction rather than by a second count that can drift.
- **Who earns a place:** the tracked names, plus anyone the engines name more
  often than the customer. A tracked rival stays on the board at zero, because a
  rival the customer chose must not vanish in a quiet week.

## The counting, per answer rather than per query
"Who was listed first" exists only inside a single answer, so:

- `Prompts`: queries at least one engine named them on.
- `Steals`: of those, queries no engine named us on. The same test
  `fixCandidates` uses for `unnamedIdx`, so the board and the FAQ fix agree on
  what absence means.
- `Head`: queries where one answer named both of us. `HeadWins`: of those, where
  they were listed before us.
- `AvgRank`: mean position in the brand list; 1 is first.
- `ByPrompt`: engines naming them per query, the battleground row.
- `Sources`: hosts cited in answers naming them where we are absent, top 3, each
  with one page actually cited. The rival's own site stays: that the engines read
  it is the evidence, unlike a presence fix, where you cannot get listed.

`Position` is zero when no engine named us, so it is read only on answers that
did. Reading it anyway credits a rival with first place on every answer we are
absent from, which is the one bug in this arithmetic worth a named test.

## Tests
The head to head from the shared fixture, including a rival named in the same
answer and one never named with us; the `Position`-is-zero guard; qualification
by tracked or by outranking; sources drawn only from answers that skip us, our
own host impossible; and `Mentions` asserted equal to the matching `SOVRow.Total`
rather than to a literal.

## Why they win
Its own writer-model call, like `writeFAQ`, so its budget is never traded
against another document and a bad reply cannot take the run down: the board is
all measurement and stands without the copy. Three fields per rival, each
banned from restating the score.

- `credited`: what the assistants credit the rival with and not this business,
  in the assistant's own specifics with the source named. "More popular",
  "better known" and "stronger brand" are restatements, never answers.
- `edge`: how this business stands where an assistant named them both, which
  came first and on what grounds, or, where none did, plainly that.
- `move`: the one thing to publish or the one place to be listed to take a slot
  this rival holds. Advice that would fit any business is worthless.

Evidence per rival: the counts, the prompts they take, the prompts naming both,
the hosts cited, and up to three passages from answers that chose them over us,
one per prompt. Tracked rivals are explained first, then the most-named, to a
cap of six. A field carrying a bracketed placeholder or commentary about the
evidence is blanked and its siblings kept: two good lines beat none.

The prompt must not open with the analysis prompt's words. The fake routers in
`rating_test.go` match on that phrase, so a prompt starting the same way is
answered with analysis JSON and the suite passes while checking nothing. The
tag is `competitor board`, and both routers learn it or every rating test fails
on the erroring default.

Measured on the real run, at two cents: AngelList is credited with the
strongest brand and network effect per Wikipedia and a Meridian sub-product
matching on stated preferences, and the move is to get into the seedforge.com
roundup that assistants cite when ranking it.

## Movement
`GET /api/site/share` returns share of voice per brand per run, oldest first,
built the way the score trend is built and from data every stored run already
carries, so the history works from the first week this ships. Percentages, not
counts: a week with more prompts would otherwise look like a better one, and
the case that matters is a brand named more often that still lost ground.
`entered` names the brands in the newest run that were absent from the one
before, which is how a customer hears about a rival they never thought to
track. A run whose rating carries no share of voice is left out rather than
plotted as a zero.

## The page
Top to bottom: a verdict line naming who is ahead and what has just changed;
share of voice over time, once there are two runs; the board; the prompt-by-
prompt grid; a card per rival with the write-up; and the tracked list at the
bottom, outside the rating gate so a customer with no run yet can still choose
who to measure against.

The grid is the densest true thing on the page: a row per prompt, a column per
brand, each cell the number of engines that named that brand there, tinted by
strength. A row where the customer is blank and a rival is not is a prompt
being lost outright, and it needs no prose to say so.

`Rival.Tracked` is the list as it stood when the run happened, so it decides
nothing on screen: the live list decides both the tag and whether Track is
offered, or a rival untracked since the run would never offer it again. Track
reads the list before writing it, and the server's 422 is the real cap.

Degraded states: a rating from before the board falls back to share of voice
with a line saying the rest arrives next run; no rivals invites adding one;
copy that did not come back leaves the numbers untouched and says so.
