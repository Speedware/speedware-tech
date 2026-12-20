CREATE TABLE messages (
  id serial PRIMARY KEY,
  topic text NOT NULL,
  name text NOT NULL,
  contact text NOT NULL,
  text text NOT NULL,
  seen boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now()
);
