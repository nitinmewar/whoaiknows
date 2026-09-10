-- A read-only API token, so the data a customer pays for can leave the app on
-- their terms. One per account by primary key: creating another replaces it,
-- which is also how a token is rotated. Only the digest is stored, as with
-- sessions and magic links. See spec/14.
CREATE TABLE api_tokens (
  user_id      bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
  token_hash   text UNIQUE NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  last_used_at timestamptz
);
