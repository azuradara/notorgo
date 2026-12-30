-- +goose Up
CREATE TABLE push_apps (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  project_id text NOT NULL UNIQUE,
  credentials bytea NOT NULL,
  data jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE push_templates (
  name text PRIMARY KEY,
  locales jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE devices (
  token text PRIMARY KEY,
  contact_id bigint NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
  app_id bigint NOT NULL REFERENCES push_apps (id) ON DELETE CASCADE,
  platform text NOT NULL,
  app_version text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  seen_at timestamptz NOT NULL
);

CREATE INDEX devices_contact ON devices (contact_id);
CREATE INDEX devices_app ON devices (app_id);

ALTER TABLE settings
  ADD COLUMN transactional_push bigint REFERENCES push_apps (id),
  ADD COLUMN marketing_push bigint REFERENCES push_apps (id);
