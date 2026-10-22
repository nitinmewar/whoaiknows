# 38 · A free rating starts when its email is confirmed

## Why

Today the email on the free form is never checked. A made-up address spends
a rating like a real one, so the 3-per-email limit binds nobody, and one
person with made-up addresses and a VPN can spend all 20 of the day's free
ratings (about $0.60 each since spec/01's 2026-10-20 cut). The address is
also the lead: a rating whose address is fake brings no sale.

The fix is the magic link the sign-in already uses: the rating runs only
after the visitor opens a link mailed to the address. Nothing is spent on
an address nobody reads.

## Flow

1. `POST /api/rate` validates exactly as today, then:
   - The two reuse paths are unchanged and need no confirmation, because
     they spend nothing: the same email and domain within 30 days gets its
     slug back; a domain past `PerDomain` gets the newest shared rating.
     The shared path counts and returns confirmed rows only.
   - When the reused row is still unconfirmed, the link is sent again with
     a fresh token (the old one stops working).
   - Otherwise the email and IP limits run as today, counting unconfirmed
     rows too, so they also bound how much mail one address or network can
     trigger. A new row is stored with status `unconfirmed`, a token hash
     and an expiry one hour out. No job is queued.
   - The link `{BaseURL}/r/{slug}?confirm={token}` is mailed. The response
     is `{slug, confirm: true}`.
   - Mail sends go through the magic-link limiters (`magicIP`,
     `magicEmail`), so the form cannot be used to flood an inbox.
2. `POST /api/rate/confirm {token}` (CSRF-guarded like every POST):
   - In one serializable transaction: find the row by token hash. Unknown
     token, or an unconfirmed row past its expiry → 410 "That link has
     expired. Enter your website again for a new one."
   - A row that is already confirmed → 200 with its slug, no new job.
     Clicking twice is normal.
   - The daily cap is checked here, not at submit, counting confirmed
     organic rows in the last day (`confirmed_at`). Over the cap → 429 with
     today's copy; the row stays unconfirmed.
   - Otherwise set `status = 'pending'`, `confirmed_at = now()`, clear the
     token, queue the `free_rating` job. 200 `{slug}`.
3. `GET /api/r/{slug}` returns `status: "unconfirmed"` and nothing else for
   an unconfirmed row. The Go-rendered `/r/{slug}` already serves any
   non-done row as a noindex shell; unchanged.
4. Admin outreach ratings (spec/37) are stored confirmed at insert and
   queued at once. No mail.

## Schema (migration 018)

`free_ratings` gets `confirm_hash text`, `confirm_expires timestamptz`,
`confirmed_at timestamptz`. Existing rows: `confirmed_at = created_at`. A
unique partial index on `confirm_hash WHERE confirm_hash IS NOT NULL`.
Status values become `unconfirmed|pending|done|failed`.

Unconfirmed rows are left in place: they cost nothing and the per-email
and per-IP windows need them. Ponytail: no cleanup job.

## Frontend

- Landing form, on `confirm: true`: replace the form with "Check your inbox.
  We sent a link to {email}. Open it to start your rating of {domain}. The
  rating takes about a minute after that." No spinner.
- `/r/{slug}?confirm={token}`: POST the token once, remove the parameter
  from the URL (`history.replaceState`), then show the live run as today.
  On 410 or 429 show the server's sentence and a link to the homepage.
- `/r/{slug}` while unconfirmed (someone shares the bare link): "This rating
  starts when the email link is opened."

## Mail

Subject: `Start your AI rating for {domain}`

    Open this link to start your free rating of {domain}:

    {link}

    It works for one hour. The rating takes about a minute once it starts.
    If you did not ask for this, ignore this email and nothing will run.

## Tests, written first

- `db`: an organic `CreateRating` stores an unconfirmed row with no job;
  `ConfirmRating` with the token queues exactly one job and a second call
  queues none; a wrong token and an expired one are refused; 25 unconfirmed
  rows do not block a confirm under `DailyCap: 20`, and 20 confirmed ones
  do; the shared-domain path never returns an unconfirmed row; resubmitting
  an unconfirmed row rotates the token so the old one is refused; an
  outreach rating is queued at insert.
- `api`: `POST /api/rate` sends one mail whose link holds the slug and a
  token that confirms; `POST /api/rate/confirm` with a CSRF token answers
  200 and the slug, 410 for a bad token, 429 over the cap;
  `GET /api/r/{slug}` on an unconfirmed row carries no rating.
- `npm run build` passes; the landing and the confirm page are checked in a
  browser at phone width before the PR is pushed.
