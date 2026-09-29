# Spec 34: A rating is unlisted, and yours (proposed 2026-09-30)

## 0. The problem

A finished rating page is served indexable under the title
"acme.com: 12/100 AI visibility rating". Anyone can rate any domain, so a
stranger can put a low score under a brand's name where a search engine
finds it. And the domain is the dedupe key: whoever rates a domain first
owns its only rating for 30 days, and everyone after sees that page with
no sign of who ran it or how old it is.

## 1. Unlisted unless the owner opted in

Every `/r/{slug}` page is `noindex` unless the slug is in `Featured`
(the owner's opt-in, spec 31's `GEO_FEATURED_RATINGS`). Pending and
failed pages stay noindex as today. The page's canonical, title and body
are unchanged: the link still works for whoever has it.

Test, written first: a done rating page carries
`<meta name="robots" content="noindex" />`; the same page with its slug in
`s.Featured` carries `index, follow` (whatever the shell's indexable
value is); `TestTheBareShellIsNeverIndexed` still passes.

## 2. Your rating is yours

`db.CreateRating` dedupes on domain **and email** within 30 days: the
same person asking for the same domain gets their existing rating back
(`existing: true`); a different person gets a fresh one. The per-email,
per-IP and daily caps are unchanged and still bound the spend.

A per-domain cap bounds a pile-on: at most 3 fresh ratings per domain per
30 days. Past the cap, the newest done rating for that domain is returned
with `existing: true` and a new field `shared: true`, so the page can say
so. Failed rows never count and are never returned.

Tests, written first, in `db`: same domain and email inside 30 days
reuses; same domain, different email creates; the fourth different email
in 30 days gets the newest done one back with `shared` true; a failed row
neither blocks nor is returned.

## 3. The date where a reader cannot miss it

On the public rating page (Go-rendered `ratingTmpl` and the React
`ResultView`), the run date sits in the head row next to the score, as
"Rated 17 days ago" (under 1 day: "Rated today"; 1 day: "Rated
yesterday"; 30 days and over: the date). When the API answered `shared`,
the free-rating flow lands on the page with one line under the head row:
"Someone rated this site N days ago; this is that rating." followed by the
existing sign-up call to action, whose wording becomes "Rate it fresh and
track it every Monday". Nothing else on the page changes.

The `rate` handler passes `shared` through in its JSON; api.ts mirrors it.

## 4. Not in this spec

Attaching a free rating at signup is unchanged. No verification of domain
ownership. No change to the paid run schedule.
