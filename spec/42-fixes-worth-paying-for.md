# Spec 42: Fixes worth paying for (proposed 2026-11-22)

## 0. The problem, from a real run

0byte.tech, run 95: 50 answers, named in 2. Its fixes:

| Fix | Claimed |
|---|---|
| Get mentioned on ssl.com | +24 pts, changes 12 answers |
| Get mentioned on github.com | +23 pts, changes 11 answers |
| Get mentioned on spec.c2pa.org | +23 pts, changes 11 answers |
| Add question headings | +1 pt |

The founder's verdict: "I would not pay for them." Three reasons, each
visible in the table.

1. **The targets cannot be acted on.** ssl.com is a rival. github.com
   is a platform, not a page. spec.c2pa.org is a standards document
   that lists no vendors. Spec 41 fixed this for the page list, but the
   fixes still pick hosts their own way (`fixCandidates`, the presence
   block). That code runs before the model labels hosts, so it cannot
   see that ssl.com is a rival.
2. **The points are not believable.** The three claims add up to 70
   points from three outreach emails. Each assumes every answer citing
   the host flips to "named, first, accurate". Nobody believes one
   mention moves a score by 24.
3. **The text contradicts the title.** Under "Get mentioned on ssl.com"
   the writer wrote "Publish a product page that mirrors the claims
   SSL.com wins with". It saw that the title was impossible and wrote a
   different fix.

## 1. One earn fix, from the ranking

The per-host presence fixes (`presence:<host>`) are removed from
`fixCandidates`.

In their place is one fix, `Key: "presence"` (bucket earn, effort L, as
in `fixKinds`). It is built after `opportunities()` in `Run`, so it sees
the model's rival labels (CLAUDE.md: derived lists run after the step
that labels their inputs). Its inputs are the spec 41 "Missing from you"
pages: `WithUs == 0` and a kind with actions.

- `Converts`: the answers that cite at least one of those pages and do
  not mention us. An answer is counted once, however many such pages it
  cites.
- `Queries`: those answers' queries.
- `Sources`: the top 3 pages' hosts, in ranking order.
- Title (Go): "Get onto the pages engines read for your questions".
- Detail (Go only, never from the writer): "Engines read {P} pages that
  do not name you on {Converts} of {N} answers. The most read is
  {host} ({Answers} answers). Most-cited pages lists every one with a
  draft pitch." When the top page has an advertising link (spec 41
  §3), add: "{host} has an advertising page."
- The card links to the Most-cited pages section.
- No pages, no fix.

`EstGain` is still computed (`flip` on those answers), because sorting
and the zero-gain filter use it. It is never shown (§2).

The writer never sees this fix. It is appended after the analysis call,
so there is no copy to contradict it. The analysis prompt therefore no
longer receives presence candidates.

Stored ratings keep their old `presence:<host>` fixes. `fixes_done` rows
keyed on them keep working, because nothing reads them by shape.

## 2. Counts, not points

Points are removed everywhere a customer reads a fix:

- `FixCard.tsx` and `Overview.tsx`: the "+N pts" badge.
- `FullReport.tsx` and `ResultView.tsx`: `totalGain` and the per-fix
  `Gain`.
- `report/report.go`: "+N points expected".
- `report/lead.go`: "(+N points)".

The count that replaces them is a fact, not an estimate. "Changes N of M
answers" claimed an outcome. The fact is that engines read this on N
answers that left you out. The label becomes:

- "Reaches {Converts} of {N} answers" for a fix with `Converts > 0`.
- Nothing, for a signal-only fix. The "Readable to AI" group heading
  already says what those are.

`lead.go` names the first fix by title and count: "The fix that reaches
the most answers: {Title} ({Converts} of {N})." When the first fix has
no count, it uses the title alone.

The score itself is unchanged. `EstGain` stays in the JSON and in the
analysis input (`est_gain_points`), because the writer uses it to order
its copy. Removing it from the prompt is a separate change with a
separate live check.

## 3. The writer's text must match the fix

`applyAnalysis` keeps the Go fallback Detail when the writer's Detail
names a domain that is neither ours nor in the fix's `Sources`.

- A domain is a token matching
  `(?i)\b[a-z0-9-]+(\.[a-z0-9-]+)*\.[a-z]{2,}\b`.
- The check compares registrable forms, so `www.` and subdomains of an
  allowed host pass.
- A rejected Detail logs one line with the fix key and the domain.

This catches the run 95 case ("mirrors the claims SSL.com wins with" on
a fix about a different host) without any judgement about meaning.
Prose that names no domain is untouched.

## 4. Tests, written first

`rating`:
- No fix on the shared fixture has a key starting with `presence:`.
- The earn fix exists when "Missing from you" pages exist, and is absent
  when every cited page is ours, a rival's, a homepage or a reference.
- Its `Converts` counts an answer citing two missing pages once. It
  does not count an answer that mentions us.
- In `Run` with a fake model that labels a host `competitor`, answers
  citing only that host do not count towards the earn fix.
- The analysis input carries no presence candidate.
- Detail guard: "Mirror the claims SSL.com wins with" on a fix whose
  Sources are `[g2.com]` keeps the fallback. "List yourself on g2.com"
  is kept. "Answer the question in your own words" is kept. A Detail
  naming our own domain is kept.

`report`:
- Neither the weekly report nor the lead email contains "points" for a
  rating with fixes. The lead line carries the count.

Frontend: `npm run build`. Then a browser check of the Fixes page,
Overview, Full report and the free result on the fixture: no "pts"
anywhere, and the earn card shows its count and links to Most-cited
pages. The fixture's sample fix `presence:yelp.com` becomes the new
`presence` fix.

## 5. PRs

One PR, three commits:

1. §1, the earn fix.
2. §2, counts instead of points.
3. §3, the Detail guard.

It builds on PR #165 (spec 41): the earn fix reads `WithUs`, the kinds
and the advertising link.

## 6. Not in this spec

- Removing `est_gain_points` from the analysis prompt (§2).
- Giving the writer the rank of fixes. Go already ranks them (spec 30).
- New fix kinds the run 95 writer invented, such as "publish a public
  SDK repo". They are good advice, but each needs a Go candidate and a
  measured trigger, so each gets its own spec.
