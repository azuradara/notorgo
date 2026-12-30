-- +goose Up
CREATE TABLE api_keys (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name text NOT NULL,
  hash bytea NOT NULL UNIQUE,
  scopes text[] NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  last_used_at timestamptz
);

CREATE TABLE contacts (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  external_id text NOT NULL UNIQUE,
  email text,
  phone text,
  locale text,
  attributes jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE events (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  contact_id bigint NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
  name text NOT NULL,
  data jsonb NOT NULL DEFAULT '{}',
  occurred_at timestamptz NOT NULL,
  received_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX events_contact ON events (contact_id, name, occurred_at);
CREATE INDEX events_name ON events (name, occurred_at, contact_id);

CREATE TABLE event_ids (
  id text PRIMARY KEY,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX event_ids_created ON event_ids (created_at);

CREATE TABLE templates (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name text NOT NULL UNIQUE,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE template_locales (
  template_id bigint NOT NULL REFERENCES templates (id) ON DELETE CASCADE,
  locale text NOT NULL,
  subject text NOT NULL,
  html text NOT NULL,
  text text NOT NULL,
  PRIMARY KEY (template_id, locale)
);

CREATE TABLE messages (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  key text UNIQUE,
  request bytea NOT NULL,
  contact_id bigint REFERENCES contacts (id) ON DELETE SET NULL,
  channel text NOT NULL,
  type text NOT NULL,
  sender text NOT NULL,
  recipient text NOT NULL,
  reply_to text,
  subject text NOT NULL,
  status text NOT NULL DEFAULT 'queued',
  error text,
  provider_id text,
  created_at timestamptz NOT NULL DEFAULT now(),
  sent_at timestamptz,
  delivered_at timestamptz,
  opened_at timestamptz,
  clicked_at timestamptz
);
CREATE INDEX messages_recipient ON messages (recipient, id);
CREATE INDEX messages_type ON messages (type, id);
CREATE INDEX messages_failed ON messages (status, id) WHERE status IN ('failed', 'bounced', 'complained', 'suppressed');
CREATE INDEX messages_created ON messages (created_at);

CREATE TABLE message_bodies (
  message_id uuid PRIMARY KEY REFERENCES messages (id) ON DELETE CASCADE,
  html text NOT NULL,
  text text NOT NULL,
  keep boolean NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX message_bodies_created ON message_bodies (created_at);

CREATE TABLE message_events (
  message_id uuid NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
  type text NOT NULL,
  detail text NOT NULL DEFAULT '',
  bot boolean NOT NULL,
  occurred_at timestamptz NOT NULL,
  PRIMARY KEY (message_id, occurred_at, type, detail)
);

CREATE TABLE suppressions (
  channel text NOT NULL,
  recipient text NOT NULL,
  reason text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (channel, recipient)
);
