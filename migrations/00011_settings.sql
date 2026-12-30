-- +goose Up
CREATE TABLE mailers (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name text NOT NULL UNIQUE,
  config jsonb NOT NULL,
  secret bytea,
  per_second int,
  daily int,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE settings (
  id boolean PRIMARY KEY DEFAULT true CHECK (id),
  transactional_mailer bigint REFERENCES mailers (id),
  transactional_from text NOT NULL DEFAULT '',
  marketing_mailer bigint REFERENCES mailers (id),
  marketing_from text NOT NULL DEFAULT '',
  broadcast_share int NOT NULL DEFAULT 80,
  body_days int NOT NULL DEFAULT 30,
  message_days int NOT NULL DEFAULT 365
);
INSERT INTO settings DEFAULT VALUES;

ALTER TABLE messages ADD COLUMN mailer_id bigint;
CREATE INDEX messages_mailer ON messages (mailer_id, sent_at) WHERE mailer_id IS NOT NULL;
