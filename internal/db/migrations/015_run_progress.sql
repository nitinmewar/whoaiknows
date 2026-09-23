-- What a pending tracked run has learned so far, the same column a free
-- rating has had since 003 and read by the same page. Without it an
-- anonymous stranger watched a free rating live while the customer who paid
-- for a run watched nothing for ten minutes (spec/07 "not in this spec",
-- spec/26 §3 step 4).
ALTER TABLE runs ADD COLUMN progress jsonb;

-- Onboarding (migration 011's column, until now written by nothing). A site
-- that already has a tracked run has been set up in every sense the product
-- means by it, so it is marked onboarded at its first run rather than being
-- sent through a setup flow it finished months ago — and so the `active`
-- webhook starts a run for a customer who resubscribes.
UPDATE sites s
SET onboarded_at = r.first_run
FROM (SELECT site_id, min(created_at) AS first_run FROM runs GROUP BY site_id) r
WHERE r.site_id = s.id AND s.onboarded_at IS NULL;
