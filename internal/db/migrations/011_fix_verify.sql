-- The loop's columns (spec/21), added once so the schema moves once:
-- a fix marked done is verified by re-crawl (verified_at, or verify_note
-- saying what is still missing); a confirmation run belongs to one fix;
-- a site records when onboarding finished and the newest run it viewed.
ALTER TABLE fixes_done
  ADD COLUMN verified_at timestamptz,
  ADD COLUMN verify_note text NOT NULL DEFAULT '';
ALTER TABLE runs ADD COLUMN fix_key text NOT NULL DEFAULT '';
ALTER TABLE sites
  ADD COLUMN onboarded_at timestamptz,
  ADD COLUMN last_viewed_run_id bigint;
