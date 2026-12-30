-- +goose Up
ALTER TABLE journeys ADD COLUMN activated_at timestamptz;

ALTER TABLE journey_runs
  ALTER COLUMN event_id DROP NOT NULL,
  ADD COLUMN goal_open boolean NOT NULL DEFAULT true;
CREATE INDEX journey_runs_active ON journey_runs (journey_id, version) WHERE status = 'active';

ALTER TABLE journey_run_steps ADD COLUMN outcome text;

CREATE TABLE journey_matches (
  journey_id uuid NOT NULL REFERENCES journeys (id) ON DELETE CASCADE,
  contact_id bigint NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
  day date,
  PRIMARY KEY (journey_id, contact_id)
);
CREATE INDEX journey_matches_contact ON journey_matches (contact_id);

CREATE INDEX messages_contact ON messages (contact_id, type) WHERE contact_id IS NOT NULL;
