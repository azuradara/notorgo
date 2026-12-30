-- +goose NO TRANSACTION
-- +goose Up
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE OR REPLACE FUNCTION contact_text(email text, external_id text, phone text, attributes jsonb) RETURNS text
LANGUAGE sql IMMUTABLE PARALLEL SAFE
RETURN concat_ws(' ', email, external_id, phone, attributes ->> 'name', attributes ->> 'first_name', attributes ->> 'last_name');

CREATE INDEX CONCURRENTLY contacts_text ON contacts USING gin (contact_text(email, external_id, phone, attributes) gin_trgm_ops);
DROP INDEX CONCURRENTLY contacts_external_id;
ANALYZE contacts;
