-- The country and language a site's buyers are in, applied to tracked runs.
-- Both empty means US English, which is what every run did before and what
-- the free rating still does. ISO 3166-1 alpha-2 and ISO 639-1; the API
-- validates the shape, the database only stores it. See spec/14.
ALTER TABLE sites
  ADD COLUMN country  text NOT NULL DEFAULT '',
  ADD COLUMN language text NOT NULL DEFAULT '';
