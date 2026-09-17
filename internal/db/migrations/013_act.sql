-- Everything spec/22 stores, in one migration so the schema moves once
-- (spec/22 §8). This PR reads only drafts; the opportunities table, the bot
-- audit columns and the GA4 columns are filled by the PRs that follow.

-- A draft is one piece of copy written for a customer to publish or send:
-- a page rewrite (§3) or an outreach note (§4.3). body is null while the job
-- runs, and stays null when the page could not be read; error carries the
-- sentence the card shows instead.
CREATE TABLE drafts (
  id         bigserial PRIMARY KEY,
  site_id    bigint NOT NULL REFERENCES sites ON DELETE CASCADE,
  run_id     bigint REFERENCES runs ON DELETE SET NULL,
  kind       text NOT NULL CHECK (kind IN ('rewrite', 'outreach')),
  target     text NOT NULL DEFAULT '',
  fix_key    text NOT NULL DEFAULT '',
  body       jsonb,
  cost_usd   numeric(8,4) NOT NULL DEFAULT 0,
  error      text,
  created_at timestamptz NOT NULL DEFAULT now()
);
-- The list reads newest first and the weekly limit counts this window.
CREATE INDEX drafts_site_idx ON drafts (site_id, created_at DESC);

-- An external page cited beside a competitor and not us. Status survives runs;
-- 'won' is set by the run-end sweep, never by the customer (§4.2).
CREATE TABLE opportunities (
  site_id    bigint NOT NULL REFERENCES sites ON DELETE CASCADE,
  url        text NOT NULL,
  status     text NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'contacted', 'won', 'skip')),
  won_run_id bigint REFERENCES runs ON DELETE SET NULL,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (site_id, url)
);

-- The bot audit (§5) and the customer's GA4 connection (§6.2). ga4_token is
-- the refresh token encrypted at rest, never a readable string.
ALTER TABLE sites
  ADD COLUMN bot_audit    jsonb,
  ADD COLUMN bot_audit_at timestamptz,
  ADD COLUMN ga4_property text NOT NULL DEFAULT '',
  ADD COLUMN ga4_token    bytea;

-- Sessions and key events from AI sources for the 28 days before the run.
ALTER TABLE runs ADD COLUMN ai_traffic jsonb;
