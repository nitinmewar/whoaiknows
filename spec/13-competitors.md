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

## Still to come, in this order
The model's read of why each rival wins (its own call, failing softly), share of
voice across runs with movers and new entrants, and the page itself.
