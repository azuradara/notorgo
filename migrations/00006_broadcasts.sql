-- +goose Up
CREATE TABLE broadcasts (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  name text NOT NULL,
  segment text NOT NULL,
  topic text NOT NULL REFERENCES topics (name),
  template text NOT NULL,
  data jsonb NOT NULL,
  sender text NOT NULL,
  reply_to text[] NOT NULL,
  status text NOT NULL DEFAULT 'draft',
  error text,
  recipients int,
  job_id bigint,
  last_contact_id bigint NOT NULL DEFAULT 0,
  created_at timestamptz NOT NULL DEFAULT now(),
  send_at timestamptz,
  started_at timestamptz,
  finished_at timestamptz
);

CREATE TABLE broadcast_locales (
  broadcast_id uuid NOT NULL REFERENCES broadcasts (id) ON DELETE CASCADE,
  locale text NOT NULL,
  subject text NOT NULL,
  html text NOT NULL,
  text text NOT NULL,
  PRIMARY KEY (broadcast_id, locale)
);

CREATE TABLE broadcast_contacts (
  broadcast_id uuid NOT NULL REFERENCES broadcasts (id) ON DELETE CASCADE,
  contact_id bigint NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
  PRIMARY KEY (broadcast_id, contact_id)
);
CREATE INDEX broadcast_contacts_contact ON broadcast_contacts (contact_id);

ALTER TABLE messages ADD COLUMN broadcast_id uuid REFERENCES broadcasts (id);
CREATE INDEX messages_broadcast ON messages (broadcast_id, id) WHERE broadcast_id IS NOT NULL;
CREATE INDEX messages_broadcast_queued ON messages (broadcast_id) WHERE status = 'queued' AND broadcast_id IS NOT NULL;
