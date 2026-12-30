-- +goose Up
CREATE TABLE whatsapp_numbers (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name text NOT NULL UNIQUE,
  phone text NOT NULL,
  phone_number_id text NOT NULL UNIQUE,
  account_id text NOT NULL,
  token bytea NOT NULL,
  app_secret bytea NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE whatsapp_templates (
  account_id text NOT NULL,
  name text NOT NULL,
  language text NOT NULL,
  category text NOT NULL,
  status text NOT NULL,
  components jsonb NOT NULL,
  PRIMARY KEY (account_id, name, language)
);

CREATE TABLE whatsapp_users (
  user_id text PRIMARY KEY,
  phone text NOT NULL
);

ALTER TABLE settings
  ADD COLUMN transactional_whatsapp bigint REFERENCES whatsapp_numbers (id),
  ADD COLUMN marketing_whatsapp bigint REFERENCES whatsapp_numbers (id);

ALTER TABLE message_bodies ADD COLUMN template jsonb;

CREATE INDEX contacts_phone ON contacts (phone);
