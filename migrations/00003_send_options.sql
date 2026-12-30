-- +goose Up
ALTER TABLE messages
  ADD COLUMN recipients text[] NOT NULL DEFAULT '{}',
  ADD COLUMN cc text[] NOT NULL DEFAULT '{}',
  ADD COLUMN bcc text[] NOT NULL DEFAULT '{}',
  ADD COLUMN addresses text[] NOT NULL DEFAULT '{}',
  ADD COLUMN metadata jsonb NOT NULL DEFAULT '{}',
  ADD COLUMN send_at timestamptz;
UPDATE messages SET recipients = ARRAY[recipient], addresses = ARRAY[recipient];
ALTER TABLE messages DROP COLUMN recipient;
ALTER TABLE messages ALTER COLUMN reply_to TYPE text[] USING array_remove(ARRAY[reply_to], NULL);
ALTER TABLE messages ALTER COLUMN reply_to SET NOT NULL;
CREATE INDEX messages_addresses ON messages USING gin (addresses);
CREATE INDEX messages_metadata ON messages USING gin (metadata jsonb_path_ops);
DROP INDEX messages_failed;
CREATE INDEX messages_status ON messages (status, id)
  WHERE status IN ('scheduled', 'cancelled', 'failed', 'bounced', 'complained', 'suppressed');

ALTER TABLE message_events ADD COLUMN recipient text NOT NULL DEFAULT '';
ALTER TABLE message_events DROP CONSTRAINT message_events_pkey;
ALTER TABLE message_events ADD PRIMARY KEY (message_id, occurred_at, type, recipient, detail);

ALTER TABLE message_bodies ADD COLUMN headers jsonb NOT NULL DEFAULT '{}';

CREATE TABLE message_attachments (
  message_id uuid NOT NULL REFERENCES message_bodies (message_id) ON DELETE CASCADE,
  position int NOT NULL,
  filename text NOT NULL,
  content_type text NOT NULL,
  content_id text NOT NULL,
  content bytea NOT NULL,
  PRIMARY KEY (message_id, position)
);
