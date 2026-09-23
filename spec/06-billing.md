# Spec 06: Billing (proposed 2026-09-09; provider replaced by spec 10)

One plan, $129 a month, through Stripe Checkout and the Customer Portal. The
server owns the truth about who is paying; the browser only ever redirects.

## Decisions
- **Stripe hosts every payment page.** We never render a card field. Checkout
  creates the subscription, the Portal changes or cancels it. Both are
  sessions we create server-side and redirect to.
- **The webhook is the only writer of plan state.** Returning from Checkout
  does not activate anything; the `customer.subscription.*` events do. That
  way a closed tab, a failed card or a cancellation from Stripe's own UI all
  land in the same code path.
- **Events are idempotent by id.** `stripe_events` records each id once;
  a redelivery is acknowledged and ignored.
- **The user is found by metadata, not by ordering.** Checkout is created with
  `subscription_data[metadata][user_id]`, so every subscription event carries
  the account it belongs to, whichever event arrives first.
- **Raw HTTP, no SDK.** Three form-encoded POSTs and one HMAC. The SDK would
  add a large dependency for a hundred lines.

## Endpoints
| method | path | who | does |
|---|---|---|---|
| POST | `/api/billing/checkout` | `authed` | creates a Checkout Session for the price in `STRIPE_PRICE_ID`, returns `{"url"}` |
| POST | `/api/billing/portal` | `authed` | creates a Portal session for the account's customer, returns `{"url"}`; 409 if the account has never paid |
| POST | `/api/stripe/webhook` | Stripe | verifies `Stripe-Signature`, records the event id, applies subscription state |

The webhook is exempt from the CSRF check: the signature is its
authentication. Every other rule stays: body capped, timeouts, no secrets in
logs.

## Webhook handling
- `checkout.session.completed`: store `stripe_customer_id` and
  `stripe_sub_id` on the user named by `client_reference_id`.
- `customer.subscription.created`, `updated`, `deleted`: find the user by
  `metadata.user_id`, fall back to `stripe_customer_id`; store the sub id,
  `current_period_end` and `cancel_at_period_end`; map the Stripe status:
  `active` and `trialing` to `active`, `past_due` to `past_due`, anything
  else (`canceled`, `unpaid`, `incomplete_expired`) to `canceled`.
- Anything else: acknowledged, ignored.
- Signature: `t` within five minutes, `v1` equal to HMAC-SHA256 of
  `t + "." + body` with `STRIPE_WEBHOOK_SECRET`, compared in constant time.

## Configuration
`STRIPE_SECRET_KEY`, `STRIPE_WEBHOOK_SECRET`, `STRIPE_PRICE_ID`. Without a
key, the checkout and portal endpoints answer 503 with a plain message and
the Billing page says billing is not set up, so a dev environment still runs.

## Frontend
Billing page: current plan status, period end and whether it cancels at the
end of it; one primary button, "Start the plan" (checkout) or "Manage
billing" (portal). The billing prompt an account with no plan gets in place
of every app screen sends them here, and so does "See the plan" on Runs for a
plan that has ended. The sidebar item becomes a link. Billing is one of the
three app routes the prompt never covers — with Profile and Admin — because a
paywall that keeps an account away from checkout cannot be paid through.

## Tests, written first
- Signature: a correctly signed body passes; a bad `v1` fails; a `t` older
  than five minutes fails.
- Checkout: the request to the fake Stripe carries the price, the user id in
  subscription metadata and the return URLs; the returned url comes back.
- Webhook: `subscription.updated` for a known user sets active, period end
  and ids; the same event id a second time changes nothing; `deleted` sets
  canceled; a bad signature is 400 and writes nothing.
- Portal: 409 without a customer id.
