-- +goose Up
ALTER TABLE whatsapp_numbers
  ADD COLUMN quality text NOT NULL DEFAULT '',
  ADD COLUMN messaging_limit text NOT NULL DEFAULT '';

CREATE TABLE whatsapp_reach (
  phone text PRIMARY KEY,
  reached_at timestamptz NOT NULL
);

CREATE INDEX whatsapp_reach_time ON whatsapp_reach (reached_at);
