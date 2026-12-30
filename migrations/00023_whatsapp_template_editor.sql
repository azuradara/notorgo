-- +goose Up
ALTER TABLE whatsapp_numbers ADD COLUMN app_id text NOT NULL DEFAULT '';
ALTER TABLE whatsapp_templates
  ADD COLUMN id text NOT NULL DEFAULT '',
  ADD COLUMN reason text NOT NULL DEFAULT '';
