-- What a pending rating has learned so far, rewritten by the worker as it goes
-- and cleared when the rating finishes. Read by the public result poll.
ALTER TABLE free_ratings ADD COLUMN progress jsonb;
