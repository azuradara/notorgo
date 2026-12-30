-- +goose Up
CREATE INDEX journey_runs_entered ON journey_runs (entered_at);
