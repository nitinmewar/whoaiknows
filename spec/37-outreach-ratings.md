# Spec 37: Outreach ratings and where a free rating came from (proposed 2026-10-09)

The first reply from a stranger came from a cold mail that named one number
about a peer company and offered a test of theirs. The test then took an
afternoon by hand: a local CLI run in the right market, a summary written
from JSON, and no link to send. The product already has the queue, the public
result page and the share image. This spec makes the outreach test a form on
the admin page, and records where every free rating came from so the funnel
can tell outbound from inbound. Depends on spec 14 §3 as amended 2026-10-09
(the free rating carries a market).

## 1. Source and referrer

Migration 017: `free_ratings` gains `source text NOT NULL DEFAULT 'organic'`
(`organic|outreach`) and `referrer text` (nullable). The landing form posts
`document.referrer`, capped at 300 characters in Go and stored as is; same
origin referrers are stored too, since the funnel wants to know which page
converted. Nothing else about the organic path changes.

## 2. Rate a domain, as the owner

`POST /api/admin/rate` `{domain, country, language}`, behind `s.admin`, CSRF
as every POST. It calls `CreateRating` with the admin's own email, the
market, `source = 'outreach'`, and **no limits**: the email, IP and daily
caps are for strangers, and the owner paying $1.50 to answer a lead is the
point. The per-domain reuse stays (a second ask for the same domain in 30
days returns the existing slug), so a lead's link does not change under
them. The reply is `{slug}` and the admin page shows the link.

Amended 2026-10-20: the public daily cap (`GEO_DAILY_CAP`, 20) and the
admin's `free_today` count organic rows only. Outreach is 20 a day by
plan, and counting it would leave strangers no free rating at all.

Outreach ratings get **no lead mails**: the address on the row is the
owner's. `ScheduleLeadMail` is skipped when `source = 'outreach'`, checked
by the worker from the row, not the payload.

The admin page gets one card, "Rate a domain", with the domain, the two
market selects from `Account.tsx` (country first, language disabled until a
country is picked, both optional: empty means inferred from the site per
spec 14 §3), a button, and the resulting `/r/{slug}` link.

## 3. The funnel, by source

`AdminFree` gains `Outreach int` (of Count) and the admin card reads
"Requested 12, of which 9 outreach". Referrers are listed in the same card
as the top five hosts for the period, organic only.

## Not in this spec
- Mailing the lead the link: the owner sends it, in their language, by hand.
- A fresh run of a domain already rated this month; wait for the reuse to lapse.

## Tests, written first
- `db`: `CreateRating` with source outreach and no limits succeeds on the
  fourth rating from one email and one IP in a day, and the row reads
  `source = 'outreach'`; an organic one still stops at the limit. Referrer
  is stored and capped. `AdminFree` counts outreach.
- `api`: `POST /api/admin/rate` is 404 for a non-admin, 403 without CSRF,
  422 for a bad market, 201 with a slug for the admin, and the row's email
  is the admin's; `POST /api/rate` stores a referrer and caps it at 300.
- worker: a finished outreach rating queues no `lead_mail` job; an organic
  one queues three (the existing test).
