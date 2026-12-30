-- +goose Up
ALTER TABLE journeys ADD COLUMN changed boolean NOT NULL DEFAULT false;
UPDATE journeys j SET changed = true FROM journey_versions v
WHERE v.journey_id = j.id AND v.version = j.version AND v.definition <> j.definition;
