-- +goose Up
ALTER TABLE settings
  ADD COLUMN bucket jsonb,
  ADD COLUMN bucket_secret bytea;
