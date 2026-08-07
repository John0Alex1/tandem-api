CREATE TABLE IF NOT EXISTS users (
  id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  firebase_uid TEXT UNIQUE NOT NULL,
  email        TEXT NOT NULL,
  name         TEXT,
  photo_url    TEXT,
  currency     TEXT NOT NULL DEFAULT 'COP',
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
