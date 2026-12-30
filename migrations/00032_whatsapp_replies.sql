-- +goose Up
CREATE TABLE whatsapp_windows (
  phone text PRIMARY KEY,
  number_id bigint NOT NULL REFERENCES whatsapp_numbers (id) ON DELETE CASCADE,
  opened_at timestamptz NOT NULL
);

CREATE INDEX whatsapp_windows_number ON whatsapp_windows (number_id);
