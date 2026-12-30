-- +goose Up
ALTER TABLE template_locales ADD COLUMN design jsonb;

CREATE TABLE images (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  key text NOT NULL UNIQUE,
  filename text NOT NULL,
  content_type text NOT NULL,
  size bigint NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
