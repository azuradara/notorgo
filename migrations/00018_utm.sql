-- +goose Up
ALTER TABLE settings
  ADD COLUMN utm_enabled boolean NOT NULL DEFAULT false,
  ADD COLUMN utm_source text NOT NULL DEFAULT 'newsletter',
  ADD COLUMN utm_medium text NOT NULL DEFAULT 'email';
ALTER TABLE broadcasts ADD COLUMN utm jsonb NOT NULL DEFAULT '{}';
