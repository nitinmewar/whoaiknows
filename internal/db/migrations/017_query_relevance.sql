-- Weekly runs re-profile the site, so the tracked list re-checks itself
-- against that profile: off_runs counts "off market" labels. See spec/29.
ALTER TABLE queries
  ADD COLUMN off_runs int NOT NULL DEFAULT 0,
  ADD COLUMN note     text;
