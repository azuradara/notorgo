-- +goose Up
CREATE TABLE topics (
  name text PRIMARY KEY,
  subscribed boolean NOT NULL,
  locales jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE subscriptions (
  contact_id bigint NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
  channel text NOT NULL,
  topic text NOT NULL REFERENCES topics (name),
  subscribed boolean NOT NULL,
  source text NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (contact_id, channel, topic)
);

ALTER TABLE contacts
  ADD COLUMN token text NOT NULL UNIQUE DEFAULT replace(gen_random_uuid()::text, '-', ''),
  ADD COLUMN unsubscribed_at timestamptz,
  ADD COLUMN unsubscribed_source text;

ALTER TABLE messages ADD COLUMN topic text REFERENCES topics (name);
