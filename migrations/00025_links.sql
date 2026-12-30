-- +goose Up
CREATE TABLE links (
  code text PRIMARY KEY,
  message_id uuid REFERENCES messages (id) ON DELETE CASCADE,
  url text NOT NULL
);

CREATE INDEX links_message ON links (message_id);

ALTER TABLE whatsapp_templates ADD COLUMN links jsonb NOT NULL DEFAULT '[]';
