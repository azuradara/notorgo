-- +goose Up
ALTER TABLE settings
  ADD COLUMN organization_name text NOT NULL DEFAULT '',
  ADD COLUMN organization_address text NOT NULL DEFAULT '',
  ADD COLUMN timezone text NOT NULL DEFAULT 'UTC';
