-- Accounts, sessions and tracked sites. One user per account for now: billing
-- columns live on users, so there is no accounts table to join on every route.
CREATE TABLE users (
  id                   bigserial PRIMARY KEY,
  email                text UNIQUE NOT NULL,
  password_hash        text,                          -- NULL: magic link only
  stripe_customer_id   text UNIQUE,
  stripe_sub_id        text UNIQUE,
  plan_status          text NOT NULL DEFAULT 'none',  -- none|active|past_due|canceled
  period_end           timestamptz,
  cancel_at_period_end boolean NOT NULL DEFAULT false,
  created_at           timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
  token_hash text PRIMARY KEY,                        -- sha256 of the cookie value
  user_id    bigint NOT NULL REFERENCES users ON DELETE CASCADE,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_idx ON sessions (user_id);
CREATE INDEX sessions_expiry_idx ON sessions (expires_at);

CREATE TABLE magic_links (
  token_hash text PRIMARY KEY,
  email      text NOT NULL,
  next       text NOT NULL DEFAULT '/app',
  expires_at timestamptz NOT NULL,
  used_at    timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX magic_links_email_idx ON magic_links (email, created_at DESC);

CREATE TABLE sites (
  id             bigserial PRIMARY KEY,
  user_id        bigint UNIQUE NOT NULL REFERENCES users ON DELETE CASCADE,
  domain         text NOT NULL,
  free_rating_id bigint REFERENCES free_ratings,
  created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE queries (
  id         bigserial PRIMARY KEY,
  site_id    bigint NOT NULL REFERENCES sites ON DELETE CASCADE,
  text       text NOT NULL,
  source     text NOT NULL DEFAULT 'user',            -- auto|user
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX queries_site_text_idx ON queries (site_id, lower(text));

CREATE TABLE competitors (
  id      bigserial PRIMARY KEY,
  site_id bigint NOT NULL REFERENCES sites ON DELETE CASCADE,
  name    text NOT NULL
);
CREATE UNIQUE INDEX competitors_site_name_idx ON competitors (site_id, lower(name));

CREATE TABLE runs (
  id          bigserial PRIMARY KEY,
  site_id     bigint NOT NULL REFERENCES sites ON DELETE CASCADE,
  status      text NOT NULL DEFAULT 'pending',        -- pending|done|failed
  result      jsonb,
  error       text,
  cost_usd    numeric(8,4) NOT NULL DEFAULT 0,
  created_at  timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz
);
CREATE INDEX runs_site_idx ON runs (site_id, created_at DESC);
-- One pending run per site, enforced by the database rather than by the caller.
CREATE UNIQUE INDEX runs_one_pending_idx ON runs (site_id) WHERE status = 'pending';

-- Trend rows, written with the run in one transaction: 'all' plus one per engine.
CREATE TABLE scores (
  run_id    bigint NOT NULL REFERENCES runs ON DELETE CASCADE,
  engine    text NOT NULL,
  score     int NOT NULL,
  mentioned int NOT NULL,
  attempted int NOT NULL,
  PRIMARY KEY (run_id, engine)
);

-- Stripe delivers webhooks at least once; this makes handling idempotent.
CREATE TABLE stripe_events (
  id          text PRIMARY KEY,
  type        text NOT NULL,
  received_at timestamptz NOT NULL DEFAULT now()
);
