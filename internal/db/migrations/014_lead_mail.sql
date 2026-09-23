-- A free rating's address is a lead (spec/20 §4): three mails, each a job
-- in the queue that already exists, and one row per address that asked for
-- no more. Suppression is decided when a job runs, so nothing else is stored.
CREATE TABLE mail_optouts (
  email      text PRIMARY KEY,
  created_at timestamptz NOT NULL DEFAULT now()
);
