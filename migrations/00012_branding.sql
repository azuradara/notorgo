-- +goose Up
ALTER TABLE settings
  ADD COLUMN logo_url text NOT NULL DEFAULT '',
  ADD COLUMN dark_logo_url text NOT NULL DEFAULT '',
  ADD COLUMN brand_color text NOT NULL DEFAULT '';
