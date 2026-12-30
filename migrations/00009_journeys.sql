-- +goose Up
CREATE TABLE journeys (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  name text NOT NULL,
  status text NOT NULL DEFAULT 'draft',
  definition jsonb NOT NULL,
  version int,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  published_at timestamptz
);

CREATE TABLE journey_versions (
  journey_id uuid NOT NULL REFERENCES journeys (id) ON DELETE CASCADE,
  version int NOT NULL,
  definition jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (journey_id, version)
);

CREATE TABLE journey_runs (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  journey_id uuid NOT NULL,
  version int NOT NULL,
  contact_id bigint NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
  event_id bigint NOT NULL REFERENCES events (id) ON DELETE CASCADE,
  status text NOT NULL DEFAULT 'active',
  step text,
  wake_at timestamptz,
  entered_at timestamptz NOT NULL DEFAULT now(),
  last_sent_at timestamptz,
  converted_at timestamptz,
  finished_at timestamptz,
  FOREIGN KEY (journey_id, version) REFERENCES journey_versions (journey_id, version),
  UNIQUE (event_id, journey_id)
);
CREATE INDEX journey_runs_journey ON journey_runs (journey_id, id);
CREATE INDEX journey_runs_contact ON journey_runs (contact_id, journey_id, entered_at);

CREATE TABLE journey_run_steps (
  run_id uuid NOT NULL REFERENCES journey_runs (id) ON DELETE CASCADE,
  step text NOT NULL,
  journey_id uuid NOT NULL,
  entered_at timestamptz NOT NULL DEFAULT now(),
  left_at timestamptz,
  error text,
  PRIMARY KEY (run_id, step)
);
CREATE INDEX journey_run_steps_journey ON journey_run_steps (journey_id, step);

ALTER TABLE messages
  ADD COLUMN journey_id uuid REFERENCES journeys (id),
  ADD COLUMN journey_run_id uuid REFERENCES journey_runs (id) ON DELETE SET NULL,
  ADD COLUMN journey_step text;
CREATE INDEX messages_journey ON messages (journey_id, id) WHERE journey_id IS NOT NULL;
CREATE INDEX messages_journey_run ON messages (journey_run_id) WHERE journey_run_id IS NOT NULL;
