# Spec 31: Say what the engines read, and why (proposed 2026-09-30)

## 0. The problem, from our own run

The Fixes page opened with: "No assistant read your site in any of the 50
answers. They answered from semrush.com, llmpulse.ai and blog.hubspot.com.
Getting on those pages is the only change that reaches these answers."
Semrush is a rival. Nobody gets listed on a rival's site. The sentence took
the three most-cited hosts and did not ask what kind of host each was,
although the rating already knows: `Source.Type` is `competitor` for a
rival's own site and `competitorHost` matches a host to the run's rivals.

The sentence also never says why those pages win: they rank for the
question. An engine searches the web and reads the top results, and the
top results are established, well-linked domains. That is the mechanism
the customer is up against and the page should say so.

Two smaller things on the same page: "5 fixes, 195 points available" adds
modelled gains that are not additive (the score is out of 100), and every
fix on a rating stored before spec 30 landed under "Readable to AI",
because the API decodes the stored rating into `rating.Rating` and encodes
it again, so a missing `Converts` comes out as `0`, which the UI reads as
measured hygiene.

## 1. Rival, in Go

`Source.Rival bool`, set where sources are built from the run's competitors:
`Type == "competitor" || competitorHost(Host, r.Competitors)`. Own hosts are
never rival. Test: a source on `semrush.com` with a competitor named
"Semrush" is rival; `blog.hubspot.com` is not; the own host is neither.

## 2. Converts survives a round trip

`Converts int` gets `json:",omitempty"` (the field name stays `Converts`,
the zero is omitted). A measured 0 is only ever on a fix with no queries,
so the UI's fallback (`Queries?.length ? 1 : 0`) reads it the same way, and
an old rating decoded and re-encoded by the API carries no `Converts`, so
the UI shows no count for it. Test in `api`: a stored rating JSON without
`Converts` served through the runs endpoint has no `Converts` key on any
fix; a fix built with `Converts: 4` keeps it.

## 3. The sentence, by case

Built in the frontend from `Overall` and `Sources` (`unreadLine`), with
`open` = non-own, non-rival hosts by count (top three) and `rivals` =
rival hosts by count (top two). Plain sentences, no hedging. `N` is
`Overall.Attempted`.

- **Read your site, never named you** (`Cited > 0`, `Named == 0`):
  "Assistants read your site on {Cited} of {N} answers and never named you.
  What they read did not answer the question. The fixes below change that
  text."
- **Never read, open pages exist** (`Cited == 0`, open non-empty):
  "No assistant read your site in any of the {N} answers. They read the
  pages that rank for these questions: {open}. Those domains are
  established and well linked, which is why they rank.{rival clause} A
  mention on {open[0]} is the change that reaches these answers."
  Rival clause, when rivals is non-empty: " Your rivals' own sites
  ({rivals}) were read too; nobody gets listed there."
- **Never read, only rivals' pages** (`Cited == 0`, open empty, rivals
  non-empty): "No assistant read your site in any of the {N} answers. Every
  page they read was a rival's own site: {rivals}. Those rank because the
  domains are established and well linked, and nobody gets listed there.
  The way in is a third-party page that ranks for these questions, a
  review site, a roundup or a directory. The Sources page lists what each
  answer read."
- **Answered from memory** (`Cited == 0`, `Searched == 0`): "No assistant
  searched the web for these answers; they answered from memory. No page
  change reaches a memory answer. The Monday runs watch for the day they
  start searching."
- Any other case: no sentence.

The Overview's "what do I change" block shows the same sentence in the
same cases. The lead "N fixes, M points available" becomes "N fixes".

## 4. Tests, written first

- `rating`: §1.
- `api`: §2.
- Frontend: `unreadLine` is a pure function; add `frontend/src/overview.test.ts`
  only if a test runner exists in package.json, otherwise cover the four
  cases in the fixture (`?state=uncited`, `?state=rivals`, `?state=memory`,
  `?state=read`) and screenshot each.
