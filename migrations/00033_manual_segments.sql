-- +goose Up
ALTER TABLE segments ALTER COLUMN conditions DROP NOT NULL;

CREATE TABLE segment_contacts (
  segment_id bigint NOT NULL REFERENCES segments (id) ON DELETE CASCADE,
  contact_id bigint NOT NULL REFERENCES contacts (id) ON DELETE CASCADE,
  PRIMARY KEY (segment_id, contact_id)
);

CREATE INDEX segment_contacts_contact ON segment_contacts (contact_id);
