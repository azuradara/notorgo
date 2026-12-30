-- +goose Up
ALTER TABLE journey_runs
  ADD COLUMN object_id bigint REFERENCES objects (id) ON DELETE SET NULL,
  ADD COLUMN exit_reason text;
CREATE INDEX journey_runs_object ON journey_runs (object_id, id) WHERE object_id IS NOT NULL;

ALTER TABLE journey_matches
  DROP CONSTRAINT journey_matches_pkey,
  ADD COLUMN object_id bigint REFERENCES objects (id) ON DELETE CASCADE,
  ADD UNIQUE NULLS NOT DISTINCT (journey_id, contact_id, object_id);
CREATE INDEX journey_matches_object ON journey_matches (object_id) WHERE object_id IS NOT NULL;
