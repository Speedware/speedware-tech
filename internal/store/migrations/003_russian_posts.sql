ALTER TABLE posts
  ALTER COLUMN excerpt DROP DEFAULT,
  ALTER COLUMN body DROP DEFAULT;

ALTER TABLE posts
  ALTER COLUMN title TYPE text USING coalesce(title->>'ru', ''),
  ALTER COLUMN excerpt TYPE text USING coalesce(excerpt->>'ru', ''),
  ALTER COLUMN body TYPE text USING coalesce(body->>'ru', '');

ALTER TABLE posts
  ALTER COLUMN excerpt SET DEFAULT '',
  ALTER COLUMN body SET DEFAULT '';
