CREATE TABLE free_ratings (
  id          bigserial PRIMARY KEY,
  slug        text UNIQUE NOT NULL,
  domain      text NOT NULL,
  email       text NOT NULL,
  ip_hash     text NOT NULL,
  status      text NOT NULL DEFAULT 'pending', -- pending|done|failed
  result      jsonb,
  error       text,
  cost_usd    numeric(8,4) NOT NULL DEFAULT 0,
  created_at  timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz
);
CREATE INDEX free_ratings_domain_idx ON free_ratings (domain, created_at DESC);
CREATE INDEX free_ratings_email_idx  ON free_ratings (email, created_at DESC);
CREATE INDEX free_ratings_ip_idx     ON free_ratings (ip_hash, created_at DESC);
CREATE INDEX free_ratings_created_idx ON free_ratings (created_at DESC);

CREATE TABLE jobs (
  id         bigserial PRIMARY KEY,
  kind       text NOT NULL,
  payload    jsonb NOT NULL,
  run_after  timestamptz NOT NULL DEFAULT now(),
  attempts   int NOT NULL DEFAULT 0,
  locked_at  timestamptz,
  done_at    timestamptz,
  last_error text
);
CREATE INDEX jobs_pending_idx ON jobs (run_after) WHERE done_at IS NULL;
