# Spec 10: Billing through Polar (proposed 2026-09-09)

Stripe stopped onboarding Indian businesses, and the merchant-of-record
services built on Stripe inherit the rule. Polar is a true merchant of
record: it is the seller, collects worldwide, handles tax, and pays out to
India. Spec 06's decisions stand; only the provider changes.

## What stays from spec 06
- Polar hosts every payment page: its checkout to subscribe, its customer
  portal to change the card or cancel. We never render a card field.
- The webhook is the only writer of plan state. Returning from checkout
  activates nothing; the subscription events do.
- Events are idempotent by id, recorded in the same transaction as the
  change they carry.
- Raw HTTP, no SDK: two JSON POSTs and one HMAC.

## What changes
- **The customer is ours by id, not by metadata.** Checkout takes
  `external_customer_id`, our user id, and every later event carries it as
  `customer.external_id`. The metadata trick is gone.
- **Event id comes from the `webhook-id` header** (Standard Webhooks); the
  body has no id. Retries reuse the id, which is what makes it the key.
- **Signature is Standard Webhooks:** `webhook-id`, `webhook-timestamp`,
  `webhook-signature` (`v1,` plus base64 HMAC-SHA256 over
  `id.timestamp.body`), timestamp within five minutes. Secrets made before
  2026-09-08 sign with the bytes of the whole `whsec_` string, later ones
  with the base64 it carries; verification accepts either, as Polar's SDKs do.
- **Columns and table drop the Stripe name.** `billing_customer_id`,
  `billing_sub_id`, `billing_events`; a rename migration, no data change.
- **Incomplete subscriptions apply nothing.** `subscription.created` can
  arrive with status `incomplete` while payment is pending; it is
  acknowledged and the plan stays where it was until `subscription.active`.

## Endpoints
| method | path | who | does |
|---|---|---|---|
| POST | `/api/billing/checkout` | `authed` | `POST /v1/checkouts/` with the product, our user id as `external_customer_id`, the email, success and return URLs; returns `{"url"}` |
| POST | `/api/billing/portal` | `authed` | `POST /v1/customer-sessions/` by `external_customer_id`; returns `{"url"}`; 409 before the first subscription event |
| POST | `/api/billing/webhook` | Polar | verifies the signature (403 if bad), records the event id, applies subscription state; 500 on a database error so Polar retries |

Status map: `active`, `trialing` → active; `past_due` → past_due;
`incomplete`, `incomplete_expired` → nothing; anything else (`canceled`,
`unpaid`, `paused`) → canceled. `cancel_at_period_end` and
`current_period_end` are stored as they arrive.

## Configuration
`POLAR_ACCESS_TOKEN` (organization token with `checkouts:write` and
`customer_sessions:write`), `POLAR_WEBHOOK_SECRET`, `POLAR_PRODUCT_ID`,
and `POLAR_SERVER`, `production` unless set to `sandbox`, which points the
client at sandbox-api.polar.sh.

One product per plan, since 19 §4.1's amendment of 2026-09-20: each tier in
`billing.Plans` reads `POLAR_PRODUCT_ID_<KEY>`, and a plan sold annually
reads `POLAR_PRODUCT_ID_<KEY>_YEAR` as well, because Polar carries the
recurring interval on the product. `POLAR_PRODUCT_ID` stays what it was, the
Default plan's product, so an existing deploy is untouched. A plan with no
product is not on sale: checkout answers 503 naming it rather than charging
another plan's product. The list of variables and which exist is in the
README. Without a token the billing endpoints answer
503 and the page says so. Discount codes are allowed at checkout: a 100%
code is how a live checkout is tested without a charge.

## Tests, written first
- Signature: both key schemes verify; a wrong secret, an old timestamp, a
  missing id and a malformed header fail; a header with several signatures
  passes when one matches.
- Checkout and portal: the JSON the fake Polar receives carries the product,
  the external customer id, the email and the URLs; the URL comes back;
  Polar's error message surfaces without the token.
- Events: a subscription event parses to the id, status, period end,
  cancel flag, customer id and our user id; other events parse to a type.
- Webhook: `subscription.active` sets active with ids and period end; the
  same `webhook-id` again changes nothing; `subscription.revoked` sets
  canceled; `incomplete` is acknowledged and applies nothing; an unknown
  customer is recorded; a bad signature is 403 and writes nothing.
- Sandbox, by hand: subscribe with 4242 4242 4242 4242, cancel in the
  portal, see the plan follow through a tunnelled webhook.
