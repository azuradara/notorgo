-- +goose Up
CREATE TABLE object_types (
  name text PRIMARY KEY,
  label text NOT NULL,
  icon text NOT NULL DEFAULT 'box',
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE objects (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  type text NOT NULL REFERENCES object_types (name),
  external_id text NOT NULL,
  attributes jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (type, external_id)
);
CREATE INDEX objects_type ON objects (type, id);
CREATE INDEX objects_external_id ON objects USING spgist (external_id);
CREATE INDEX objects_name ON objects USING spgist (lower(attributes ->> 'name'));

CREATE TABLE relationships (
  object_id bigint NOT NULL REFERENCES objects (id) ON DELETE CASCADE,
  contact_id bigint NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
  attributes jsonb NOT NULL DEFAULT '{}',
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (object_id, contact_id)
);
CREATE INDEX relationships_contact ON relationships (contact_id, object_id);

ALTER TABLE events ADD COLUMN object_id bigint REFERENCES objects (id) ON DELETE SET NULL;
CREATE INDEX events_object ON events (object_id, name, occurred_at) WHERE object_id IS NOT NULL;
