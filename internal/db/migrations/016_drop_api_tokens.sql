-- The read-only API token is withdrawn. The product does not sell an API to
-- businesses or to the public (author's decision, 2026-09-21), so the token's
-- UI, its two handlers and the bearer branch in `user()` are gone; what is
-- left here is a table of live credential digests for a door that no longer
-- exists, which is the worst of both.
--
-- Nothing is lost that removing the code had not already taken: only digests
-- were ever stored, the raw value was shown once and never kept, and with the
-- bearer path deleted every one of these rows already authenticates nothing.
DROP TABLE IF EXISTS api_tokens;
