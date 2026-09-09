-- A fix the customer says they have done, with what the numbers looked like
-- when they said it. Later runs compare against that baseline, which is how
-- the product shows the work paid off. See spec/12.
CREATE TABLE fixes_done (
  site_id   bigint NOT NULL REFERENCES sites ON DELETE CASCADE,
  fix_key   text NOT NULL,
  marked_at timestamptz NOT NULL DEFAULT now(),
  baseline  jsonb NOT NULL,
  PRIMARY KEY (site_id, fix_key)
);
