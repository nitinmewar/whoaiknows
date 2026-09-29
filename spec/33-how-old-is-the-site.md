# Spec 33: How old is the site (proposed 2026-09-30)

## 0. The problem

whoaiknows.com scored 9 six days after its domain was registered. The
dashboard said "Mostly invisible" and nothing else, so the owner read a
verdict where there was a starting line. A three-day-old site scoring low
is the normal case, and the product should say so with the site's own
number, not with more prose.

## 1. The fact, in Go

`crawl.SignalDetail.Registered string`: the domain's registration date as
`YYYY-MM-DD`, from RDAP, the registry protocol WHOIS was replaced by. One
request per crawl: `GET https://rdap.org/domain/{registrable domain}`
(rdap.org redirects to the registry's server; follow at most 3 redirects),
5-second timeout, body capped at 64 KB, `Accept: application/rdap+json`.
Parse `events[]` for `eventAction == "registration"` and take its
`eventDate`. Any failure, a subdomain whose registrable domain cannot be
worked out, or a registry with no registration event leaves the field
empty; nothing else in the crawl waits on it or fails because of it. The
registrable domain is the last two labels for now (`ponytail:` a public
suffix list when a `.co.uk` customer shows up).

Test with a fake server: a body with a registration event yields the date;
a 404 and a timeout yield ""; a body over the cap is not read to the end.
`SignalDetail` is stored in the rating (`Detail`), so no migration.

## 2. Where it shows

One chip, in the Overview header next to "First rating · Sep 24": "Domain
since Sep 2026" when the domain is under two years old, otherwise nothing
(an old domain is not news). Under one year old, the chip's title
attribute carries the day count. No new text block.

The sentence from spec 31 uses the fact when it has it and the domain is
under 180 days old. In the two "never read" cases, the clause "Those
domains are established and well linked, which is why they rank" becomes
"Your domain is {N} days old; the pages they read have ranked for years."
This is the same sentence with a number in it, not another sentence.

The band under the score ("Mostly invisible") gains nothing. The verdict
headline gains nothing.

## 3. Tests, written first

- `crawl`: §1.
- Frontend: the fixture gets `Detail.Registered` set six days before the
  run in `?state=uncited`; the chip renders and the sentence carries "6
  days old". A fixture with no `Registered` shows no chip and the generic
  clause.
