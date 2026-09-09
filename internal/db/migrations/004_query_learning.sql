-- A query no engine answers with a recommendation twice running is retired:
-- kept with its reason so the customer can see and restore it, excluded
-- from runs, replaced by the next top-up. See spec/09-query-learning.md.
ALTER TABLE queries
  ADD COLUMN dead_runs     int NOT NULL DEFAULT 0,
  ADD COLUMN retired_at    timestamptz,
  ADD COLUMN retire_reason text;
