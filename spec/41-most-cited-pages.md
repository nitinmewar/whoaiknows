# Spec 41: The most-cited pages, and which ones sell placement (proposed 2026-11-22)

## 0. The problem, from a real run

0byte.tech, run 95: 50 answers, named in 2. The Earn list had 25 pages.
Of the top 12, five were a rival's own site (ssl.com three times,
digicert.com), four were C2PA specification pages, two were bare
homepages (amazon.com/, c2pa.org/), and one, an aibuzz.blog comparison,
was a page a person could get onto. One in twelve.

Two causes:

1. `competitorHost` misses rivals. "SSL.com" folds to the key `ssl.com`
   and the host label is `ssl`, so they never match. "DigiCert Content
   Trust Manager" joins to `digicertcontenttrustmanager`, which the label
   `digicert` is not a prefix of. SSL.com is on that run's own competitor
   list.
2. Every cited page is treated as somewhere to earn a mention. A spec, a
   docs page or a homepage is cited because it is authoritative, and
   nobody adds a vendor to it.

The list also answers only half the question. It shows pages cited when
a rival was named and we were not. A customer wants the whole ranking:
which pages do the engines read most for my questions, and am I on them.
And for the pages that sell placement, they want to know they can buy
one. CrowdReply sells that placement. We show it and let the customer
buy directly (decided 2026-11-22: we do not sell placements).

## 1. One rival rule

`competitorHost(h, comps)` also returns true when:

- the brand key contains a dot and the host is that domain or a
  subdomain of it ("SSL.com" matches `ssl.com` and `www.ssl.com`);
There is no first-word rule. "DigiCert Content Trust Manager" and
"Simple Analytics" look the same to Go, and `simple.com` must not be a
rival (`TestCompetitorHost`). On run 95 the model already labelled
`digicert.com` and `ssl.com` as `competitor`; the list ignored the label
only because `opportunities()` ran before `applyAnalysis` set it. The
real fix is the order.

`opportunities()` runs after `MarkRivals` and drops a URL whose host,
or any parent domain of it, is flagged `Rival` on `r.Sources` (spec/31
§1). So `docs.digicert.com` and `dev.digicert.com` go with
`digicert.com`, and the list and the Sources page never disagree.

`MarkRivals` also drops rival-host rows from `Opportunities`. The API
runs it on every stored rating it serves: the dashboard summary, the
latest rating behind the opportunities, fixes and outreach endpoints,
and the public rating page. Stored opportunity rows with a status are
merged back only when their host is not a rival. Old ratings lose the
ssl.com rows without a re-run.

## 2. The ranking

`Opportunity` changes meaning from "a page cited where a rival beat us"
to "a page the engines cited". The list becomes the ranking.

- Every non-missing answer counts, whoever it names. Own pages and rival
  pages are still excluded.
- `Answers`: answers citing the page. This is the rank.
- `WithUs int` (`json:",omitempty"`): of those, answers that named us.
  An old rating has no `WithUs`, which reads as 0, and that was true
  under the old definition, so the old rows stay correct.
- `Competitors`: rivals named in the answers citing it, by count, as
  today.
- `maxOpportunities` goes from 25 to 40.

Kinds gain two values, both found by Go from the URL alone:

- `homepage`: the path is empty or `/`.
- `reference`: the path matches docs, documentation, spec,
  specification(s), wiki, api, reference, or ends in `.pdf`; or the host
  is `wikipedia.org` or a subdomain of it.

These two are ranked like every other page. They get no Draft outreach
button, and the "Missing from you" view leaves them out.

## 3. Which pages sell placement

`crawl.Page` gains `Advertise string`: the first link on the page whose
href path or anchor text matches
`(?i)\b(advertise|advertising|sponsored|sponsorship|write for us|guest post|media kit)\b`,
resolved to an absolute http(s) URL on the same site (`SameSite`).
Empty when none is found. `extract` already walks every link, so this
is one regex and no extra fetch for the page itself.

During the run, for the top 15 ranked hosts of kind `listicle` or
`other`, fetch each host's homepage once through `crawl.Pages` (robots
once per host, the SSRF dial, the body cap, the timeout). Footers carry
the advertise link, so the homepage is the page to read. A host whose
cited page was already fetched for `r.Pages` uses that page first, and
fetches the homepage only when the cited page has no link.

`Opportunity.Advertise string` (`json:",omitempty"`) carries the link.

Not flagged: `community`, `video`, `review`, `homepage`, `reference`.
Reddit and YouTube sell ads, not a place in a thread or a video. A
review site's paid profile is a listing product, not placement on the
cited page.

What the flag means, stated on the row: "This site has an advertising
page", with the link. It never says "sells placement on this page" or
gives a price. We read a link, so that is all we claim. When no link is
found the row says nothing, because "not found" is not "does not sell".

Cost: at most 15 extra HTTP fetches per run, no model call.

## 4. The page

The Earn section (`components/Earn.tsx`) becomes "Most-cited pages".

- Two views, as a toggle. "Missing from you" (default): `WithUs == 0`,
  kind not `homepage` or `reference`. "All": the whole ranking.
- Each row: rank, page, kind, "cited in N answers on M questions", the
  rivals named beside it, the engines, a "You're on it" tag when
  `WithUs > 0`, and the advertise line when present.
- Actions stay as they are (Draft outreach, contacted, skip), except
  that `homepage` and `reference` rows have none.
- The free rating still shows 3 rows (`publicOpportunities`), taken from
  the "Missing from you" view.
- `api.ts` mirrors `WithUs?: number` and `Advertise?: string`, and the
  `Kind` union gains `homepage` and `reference`, with labels in
  `kindLabel`.

## 5. Tests, written first

`rating`:
- `ssl.com` and `www.ssl.com` are rival hosts for "SSL.com".
  `simple.com` is still not a rival host for "Simple Analytics".
- With `digicert.com` labelled `competitor`, `docs.digicert.com` is
  dropped from the list too.
- An answer citing a rival host contributes no opportunity, including
  when the host is rival only through the model's `competitor` type.
- `MarkRivals` on a stored rating removes rival-host opportunities.
- An answer that names us adds to `Answers` and `WithUs`. One that does
  not adds to `Answers` only.
- Kinds: `https://c2pa.org/` is `homepage`,
  `https://spec.c2pa.org/specifications/x.html` is `reference`,
  `https://aibuzz.blog/ai-watermarking-vs-metadata/` is `listicle`.
- The ranking is capped at 40 and ordered by `Answers`, then questions,
  then URL.

`crawl`:
- A page with a footer link "Advertise with us" to `/advertise` gives
  the absolute URL. A link to another site's `/advertise` is ignored.
  A page without one gives "".

`rating` (fake crawler):
- Only `listicle` and `other` hosts are fetched, at most 15, one
  homepage per host. A `community` host gets no flag even when its page
  has an advertise link.

`api`:
- A stored rating whose run listed an `ssl.com` page, with "SSL.com" as
  a competitor, serves no ssl.com row from the opportunities endpoint or
  the public page, including a row the customer marked contacted.
- A stored rating JSON without `WithUs` or `Advertise` is served with
  neither key on any opportunity.
- The free rating's 3 rows exclude `homepage`, `reference`, and pages
  with `WithUs > 0`.

Frontend: `npm run build`, then a browser check of both views on the
fixture, including a row with an advertise link and a `reference` row
without actions.

## 6. PRs

1. §1, Go only.
2. §2 and §4, the ranking and the page.
3. §3, the advertise flag.

## 7. Not in this spec

- Removing the host-level "Get mentioned on X" fixes and showing answers
  changed instead of points. That is spec 42.
- Filters by engine or by question. Add them when a customer's list is
  long enough to need them.
- Prices for placements. A price would have to be read from free text,
  and a wrong price is worse than none.
- A ranking across customers, which is the parked leaderboard.
- Selling placements ourselves (decided against, 2026-11-22).
