# Spec 43: Competitor analysis, refined (proposed 2026-11-22)

## 0. Where we are

The Competitors page (spec 13, spec 32) already measures most of what
CrowdReply's "AI Competitor Analysis" sells:

- **The board:** mentions, average rank, per-engine counts, Takes, and
  Together.
- **Share of voice over time,** with new entrants named.
- **Prompt by prompt:** a grid of engines per brand per prompt.
- **Why they win:** Credited, Edge and Move, from one writer call.
- **Each rival's** wins, absences, engines and the pages cited for them.

Three things are missing, and each is what a customer asks first.

1. **Which prompts am I losing, and to whom?** The grid holds the
   answer, but the reader has to scan 10 to 50 rows by eye to find it.
2. **Everything about one rival in one place.** Today one rival's facts
   are spread over five sections.
3. **Did anything change since last week?** The board shows one run.
   The trend line shows share but never says whether a move is real.

Decided against, with reasons:

- **Daily runs on seven models.** Engine choice and cadence are cost
  decisions measured in spec/01. Daily runs would cost about 7 times as
  much per site.
- **A 0–100 sentiment score per rival.** It needs a judge pass on every
  answer for every rival, and it claims precision a 50-answer sample
  does not have. A quote is cheaper and truer.
- **The market-map bubble chart.** Nobody acts on it.
- **PDF export.** Wait until a customer asks.

Everything here is computed in Go from data every stored rating already
holds: `Results`, `Rivals`, `Answers[].Text`, and the share trend. Old
ratings get every new view without a re-run. There are no new model
calls.

## 1. Prompts you are losing, and prompts you win

`rating.Races(r) []Race`, one row per prompt that at least one engine
answered:

```
type Race struct {
	Query   string
	You     int    // engines naming us on this prompt
	Leader  string // the rival named by the most engines; ties go to board order
	Them    int    // engines naming the leader
	Engines int    // engines that answered this prompt
}
```

- **Losing:** `Them > You`. Sorted by `Them - You` (the lead), then
  `Them`, then the query.
- **Winning:** `You > 0` and `You >= Them`. Sorted by `You`, then the
  query.
- A prompt nobody is named on appears in neither list.

`You` uses the same named test as the board's `oursOn`, so the two never
disagree. `Them` reads `Rival.ByPrompt`.

On the page, a new first card, "Prompts you are losing", sits above the
board:

- One row per losing prompt: the prompt, then "{Leader} on {Them} of
  {Engines} engines, you on {You}".
- Under each row, up to 2 pages from the most-cited ranking (spec 41)
  whose `Queries` contain the prompt, with `WithUs == 0` and a kind that
  has actions, linking to that ranking. The pages answer "where would I
  get onto to take this prompt".
- "Prompts you win" is a collapsed list under the losing one, in the
  same row shape.

The free page does not show this card. The Competitors page is paid
already.

## 2. One page per rival

Route: `/app/competitors/:name`, where `name` is URL-encoded
`Rival.Name`. Every rival name on the board and in the grid header links
to it. A name not on the latest run's board shows "Not named in your
latest run" and a link back.

Sections, in order:

1. **Head.** Name, the Track/Untrack button (existing), "Named in
   {Mentions} of {N} answers", average rank, and the engine marks.
2. **You against them, prompt by prompt.** The §1 races, filtered to
   prompts where either of you is named. Three columns: prompt, you,
   them.
3. **What the engines say about them.** `Rival.Quotes`, see below.
4. **Pages cited when they are named.** Rows from the most-cited
   ranking whose `Competitors` contain the rival, in ranking order, at
   most 10, with the same row component as the Earn section. The rival's
   own site is not in that ranking (spec 41). `Rival.Sources` adds it
   back as one line: "Their own site was cited in N answers".
5. **Why they win.** Credited, Edge and Move, as today. Hidden when
   empty.
6. **Trend.** Their share of voice against yours over runs, from
   `/api/site/share`, using the existing chart with two lines.

**Quotes.** `Rival.Quotes []Quote` (`json:",omitempty"`), with
`Quote{Engine, Query, Text string}`, derived in Go.

- At most 3, one per prompt. Answers that name the rival and not us
  come first, then the rest, in result order.
- `Text` is `excerpt(answer.Text, []string{rival.Name}, 300)`. It must
  contain the rival's name, case-insensitive, or it is dropped.
- Engine text is untrusted. It is shown as plain text in quotation
  marks with the engine and prompt under it, never as HTML or Markdown.

`Races` and `Quotes` are derived at serve time, beside `MarkRivals` in
`api.unmarshalRating`, so stored ratings get them too. They are not
stored. Cost: one pass over at most 250 answers of capped text, per
request.

## 3. What changed since the last run, and whether it is real

`/api/site/share` points gain two fields:

- `answers int`: the answers attempted in that run.
- `mentions map[string]int`: the answers naming each brand, ours
  included.

The response gains `change map[string]Change`, comparing the newest
point with the one before it:

```
type Change struct {
	Before, Now int  // answers naming the brand
	Real        bool // the move is larger than two standard errors
}
```

`change` is empty when there are fewer than 2 points, or when the two
runs did not ask the same prompts on the same engines. In that case the
response sets `comparable: false` and the page says "Your questions or
engines changed, so this run is not compared with the last one".

**The noise rule.** With rates `p1 = Before / n1` and `p2 = Now / n2`,
a move is real when

`|p2 - p1| > 2 × √(p1(1 - p1) / n1 + p2(1 - p2) / n2)`

Worked example, at 50 answers a run:

1. A rival goes from 12 to 18 mentions. p1 = 0.24, p2 = 0.36.
2. Variance: 0.24 × 0.76 / 50 + 0.36 × 0.64 / 50 = 0.00365 + 0.00461
   = 0.00826.
3. Standard error: √0.00826 = 0.091. Two of them: 0.18.
4. The move: 0.36 − 0.24 = 0.12. That is less than 0.18, so it is not
   real.
5. From 12 to 24 instead: p2 = 0.48. Variance 0.00365 + 0.00499 =
   0.00864, standard error 0.093, two of them 0.186. The move is 0.24,
   so it is real.

So at 50 answers a run, a brand must move by about 10 answers before the
page calls it a change.

On the page:

- The board gains a "vs last run" column. A real move shows "+12" or
  "−7". A move inside the noise shows "no real change". A brand new
  this run shows "new".
- The verdict line names the largest real mover, when there is one:
  "{Name} was named in 12 more answers than last run."

## 4. Tests, written first

`rating`:
- Races on the shared fixture: a prompt a rival takes on 2 engines and
  we take on 1 is losing with lead 1. A prompt where we are named on 2
  and the best rival on 2 is winning. A prompt nobody is named on is in
  neither list. A tie for leader goes to the rival higher on the board.
- `You` equals the board's count for every prompt.
- Quotes: at most 3, one per prompt, answers without us first. Every
  quote contains the rival's name. A rival named in no answer text gets
  none.

`api`:
- An old stored rating, with no `Races` or `Quotes` in its JSON, is
  served with both derived.
- Share trend: `answers` and `mentions` per point. `change` for the
  12→18 case is `Real: false`, and for 12→24 is `Real: true`. Two
  runs with different prompt sets give `comparable: false` and no
  `change`.

Frontend: `npm run build`, then a browser check on the fixture of the
losing card, one rival page with quotes, and the "vs last run" column
in all three states (real, no real change, new). The fixture gains a
second run for the comparison.

## 5. PRs

One PR, three commits, in order:

1. §1, the races and the losing card.
2. §2, quotes and the rival page.
3. §3, change and the noise rule.

## 6. Not in this spec

- Daily runs, more engines, sentiment scores, the market map, PDF
  export (see §0).
- Alerts when a rival makes a real move. The weekly report could carry
  it later. It needs this spec's `Real` flag first.
- Raising rival caps per plan (3, 3, 5). This is a pricing decision, not
  analysis.
