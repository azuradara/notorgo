-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY contacts_created ON contacts (created_at);
