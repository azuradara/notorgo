-- +goose Up
CREATE TABLE imports (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  filename text NOT NULL,
  key text,
  status text NOT NULL DEFAULT 'uploaded',
  columns jsonb NOT NULL,
  segment text,
  create_contacts boolean NOT NULL DEFAULT false,
  total int NOT NULL,
  done int NOT NULL DEFAULT 0,
  created int NOT NULL DEFAULT 0,
  updated int NOT NULL DEFAULT 0,
  refused int NOT NULL DEFAULT 0,
  error text,
  created_at timestamptz NOT NULL DEFAULT now(),
  finished_at timestamptz
);

CREATE TABLE import_refusals (
  import_id uuid NOT NULL REFERENCES imports (id) ON DELETE CASCADE,
  row int NOT NULL,
  reason text NOT NULL,
  PRIMARY KEY (import_id, row)
);
