-- Billing moved from Stripe to Polar. The columns hold the provider's ids
-- whichever provider it is, and their names should not say otherwise.
ALTER TABLE users RENAME COLUMN stripe_customer_id TO billing_customer_id;
ALTER TABLE users RENAME COLUMN stripe_sub_id TO billing_sub_id;
ALTER TABLE stripe_events RENAME TO billing_events;
