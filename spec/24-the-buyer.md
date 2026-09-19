# Spec 24: The buyer (proposed 2026-09-19)

The queries are the product, and the queries come from the profile. The
fanout.sh rating (`/r/fanout-sh-039110a4`) shows the chain failing at the
first link: the site's own meta description is a topic list ("AI research,
systems, ML math, inference, and open robotics, with practical labs, daily
papers, and roadmaps"), the profile step paraphrased it, and the generator
covered every topic once. Three of ten queries were buying questions in
the customer's category; three were advice questions engines answer with a
plan, not vendors; two were the wrong market (robotics tooling, tutoring).

The profile prompt asks the model to "extract business facts". A site that
never says who it is for yields an extractor nothing to extract. The fix is
to ask the question a person reading the site would answer: who pays, and
for what change. That is ours to get right from the crawl; a free rating
has no customer to correct it.

## 0. Rules this spec keeps

- Every model output is validated and capped in Go; enumerated labels over
  free text wherever a label will do. Page text stays untrusted.
- The customer's tracked query list is theirs; nothing here rewrites it.
  The generator changes for new lists and for replacements (spec 09).
- No brand names in queries (spec 08); the filter in `llm.Queries` stays.
- Nothing here touches the score.

## 1. The profile infers the buyer

`llm.Profile` returns, in addition to today's fields:

```go
Offer       string   `json:"offer"`        // the one thing a buyer pays for, one sentence, never a list
Buyer       string   `json:"buyer"`        // the person and their situation
Moment      string   `json:"moment"`       // the change they want: from X to Y
Core        []string `json:"core"`         // at most 3 topics, by prominence
Peripheral  []string `json:"peripheral"`   // mentioned but not central; never reaches the generator
BuyerStated string   `json:"buyer_stated"` // stated | inferred
```

After the call, Go sets `What = Offer` and `Audience = Buyer` when they are
non-empty, so the judge, analysis, rivals, pages, artifacts, outreach,
rewrite and progress prompts all read the buyer without being edited.
Stored ratings keep their old `what`/`audience`; the new fields are absent
there and every reader treats them as optional.

**The prompt** frames the task as inference, not extraction: read the site
the way a buyer-savvy person would and answer who pays and for what change.
`offer` is one sentence and is not the catalog; the catalog goes in `core`
(at most three, most prominent first) and `peripheral`. `buyer_stated` is
`stated` only when a page says who it is for in so many words, else
`inferred`.

**The input is ordered by prominence**, not crawl order: homepage title,
meta description, the first 600 characters of homepage text (the hero),
then the text of any page whose path matches pricing or plans, then entity
pages (about, company, team: `crawl.isEntityPath`), then the rest, each
page capped as today and the whole capped at 30,000 characters. The model
is told this order is by prominence and to weigh accordingly.

**Go after the call:** `Offer` capped at 300, `Buyer` 150, `Moment` 200;
`Core` capped at 3 entries of 60, `Peripheral` at 10 of 60; `BuyerStated`
outside the enumeration becomes `inferred`. Empty `Offer` or `Buyer` is not
an error: `What`/`Audience` stay whatever the model gave, as today.

## 2. The generator anchors on the moment

`llm.Queries` reads `Offer`, `Buyer`, `Moment`, `Core` and `Peripheral`
when present (falling back to `What`/`Audience`/`Category` for old
profiles). The prompt's user block names the offer, the buyer, the moment
and the core topics, and lists the peripheral topics as ones no query is
about. The rules block gains one line: every query is a question whose
natural answer names products or services the buyer could choose, not a
plan or a syllabus. Spec 25 adds the labelled shape filter; this spec only
changes the anchor.

## 3. The report says when it guessed

When `BuyerStated == inferred`, one line under the verdict on the Overview
and on the public rating page: "Your site never says who this is for. We
read it as {buyer}. Engines are guessing the same way." When `stated`,
nothing. A fix candidate `buyer` (bucket `refresh`, category `content`)
with the title "Say who this is for, in one sentence, on the homepage" and
the buyer as its detail; it is measured by no score input, so it is exempt
from the zero-gain drop the way the bot audit is (`fromAudit`), sorted
after fixes with a gain. If this card pushes PR 1 past 400 lines it ships
as PR 1b.

## 4. Checks

Go, written first, against a fake OpenRouter (`httptest`, as the llm tests
do; decode bodies before asserting, `json.Marshal` escapes `<`):

- The profile request body carries the homepage title, meta description
  and hero before any catalog page, and the pricing page before a course
  page given a crawl fixture with both.
- `Offer`/`Buyer` map onto `What`/`Audience`; empty ones leave the old
  values; caps hold; `Core` is at most 3; `BuyerStated` "maybe" becomes
  `inferred`.
- The queries request names the offer, buyer, moment and core, and no
  peripheral topic appears anywhere in it except in the "no query about
  these" list; an old profile without the fields still produces the same
  request as today.
- A stored rating without the new fields decodes, and the frontend type
  marks them optional.
- Live (`GEO_LIVE=1`, `TestLiveBuyerFanout`): crawl fanout.sh, profile it,
  assert "robotics" is in no `Core` entry, `Buyer` contains one of
  engineer/developer/practitioner/researcher, `BuyerStated == inferred`;
  generate ten queries and assert none contains robot, tutor or mentor;
  log the ten so a reader can judge them.

## 5. Not in this spec

- The shape filter on generated queries (vendors vs advice): spec 25.
- Scouts, fresh questions outside the score each run: spec 25.
- Letting the customer edit the profile. The crawl is ours to read right.

## 6. PRs

1. Profile inference, prominence ordering, generator anchor, the report
   line, the fixture-free tests and the live check. Frontend: the optional
   fields in `api.ts` and the one line. Under 400 lines; the fix card
   splits off as 1b if needed.
