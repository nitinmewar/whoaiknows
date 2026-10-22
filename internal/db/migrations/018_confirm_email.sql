-- A free rating runs only after the link mailed to its address is opened
-- (spec/38). The stated market waits on the row until then. Rows from before
-- this migration all ran, so they count as confirmed when they were created.
ALTER TABLE free_ratings ADD COLUMN confirm_hash text, ADD COLUMN confirm_expires timestamptz,
  ADD COLUMN confirmed_at timestamptz, ADD COLUMN country text, ADD COLUMN language text;
UPDATE free_ratings SET confirmed_at = created_at;
CREATE UNIQUE INDEX free_ratings_confirm_hash_idx ON free_ratings (confirm_hash) WHERE confirm_hash IS NOT NULL;
CREATE INDEX free_ratings_confirmed_idx ON free_ratings (confirmed_at DESC);
