# Spec 30: Fixes a human would give (proposed 2026-09-29)

## 0. The problem, from our own run

whoaiknows.com, first rating 2026-09-24: 50 answers, named in 0, cited in 0.
The verdict line says the truth: the engines answered from six hosts
(blog.hubspot.com, dageno.ai, g2.com, ...) and never opened our site. The
Fixes page then led with "Publish an FAQ" at +82 points and "Publish a Who
is page" at +3, and two fixes pasted the same entity-page text under
different titles, one of which promised SoftwareApplication schema and
Justdial profiles that no candidate contained.

A human expert reads the same run and says one sentence: no engine read
your site, get on the pages they read. The product has that data (Sources,
Opportunities, outreach drafts) and ranks it below on-site fixes, because
one number lies.

## 1. The gain rule

`rating.gain` recomputes the score after a mutation (CLAUDE.md: gains are
computed, never estimated). The FAQ candidate mutates every answer that does
not mention us into "named, position 2, accurate". That assumes text on our
domain is read on every question. An engine quotes a page it opened, and
`Result.Cited` records whether it opened ours.

**Rule.** Own-site content converts only answers where the engine read our
site and still did not name us: `Cited && !Named`. Every other answer is an
earn problem (presence fixes, spec/22 §4), which already flip only the
answers that cited the target host.

Consequences on the whoaiknows run: the FAQ fix converts 0 answers and is
worth at most its structure signals (3 points); the presence fixes lead.
On a site the engines already cite, the FAQ fix keeps a real, smaller gain.

`comparison`, `accuracy` and the presence fixes are unchanged: the "vs"
query names us so search returns our page; accuracy only touches answers
that already mention us; presence flips only answers that read the host.

## 2. Converts: what a fix changes, counted

`Fix.Converts int`: the number of answers the fix's mutation flips
(`len(idx)`), 0 for a fix that only sets signals. It is what separates a
fix that changes answers from hygiene, and the UI groups on it (§4).
Serialized like every other Fix field (Go field name, `api.ts` mirrors).

## 3. One artifact per fix, titles from Go

- An artifact kind appears on at most one fix. `entity_page` stays on the
  `entity_page` fix; `definition` and `accuracy` lose their `Artifact`
  (the Detail says what to write; nothing to paste). A test asserts no two
  fixes on the fixture share an artifact.
- The writer no longer writes titles. `FixCopy.Title` is removed from the
  schema and the prompt; `r.Fixes[i].Title` is never overwritten. Go titles
  are plain and name only what the candidate contains. Detail keeps the
  LLM copy with the Go fallback. Tests that route by prompt text or index
  from the end (CLAUDE.md) may need the title expectation removed.

## 4. The Fixes page: two groups, not four

Grouping by the four buckets (spec/22 §2) spread eight cards over four
headings. The Fixes page becomes two groups:

1. **Changes answers**: `Converts > 0`, sorted by `EstGain`. Each card:
   title, points, the answers it converts ("8 of 50 answers"), the queries
   (collapsed past three), the one action (paste, draft outreach, or rewrite),
   and Mark done.
2. **Readable to AI**: `Converts == 0`, sorted by `EstGain`. Labelled as
   hygiene in one line ("These make your site easier for assistants to
   read. They are worth their points and nothing more."). Cards are
   one-line rows that expand.

`Bucket` and `Effort` stay in the data (verification, spec/21 §4) and show
as small labels, not as sections.

When `Overall.Cited == 0` the page opens with the human sentence: "No
assistant read your site in any of the N answers. They answered from
{top three hosts}. Getting on those pages is the only change that reaches
these answers." with a link to Sources. The Overview's "what do I change"
block carries the same sentence in that case.

## 5. Not in this spec

The comparison rule (§1) is left as is and re-measured on the next
customer run. No new LLM call. No change to the score formula.

## 6. Tests, written first

- `rating`: a fixture where no answer cites us gives the FAQ fix
  `Converts == 0` and `EstGain <= 3`, and the presence fix sorts first; a
  fixture with one `Cited && !Named` answer gives `Converts == 1`.
- `rating`: no two fixes share an `Artifact`; the writer's copy cannot
  change a title.
- `api.ts` mirrors `Converts`; `npm run build` green.
