-- Outbound and inbound free ratings need telling apart in the funnel, and the
-- owner's outreach runs carry the owner's email, so they must get no lead mail.
ALTER TABLE free_ratings ADD COLUMN source text NOT NULL DEFAULT 'organic', ADD COLUMN referrer text;
