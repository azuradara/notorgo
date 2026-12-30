-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY suppressions_newest ON suppressions (channel, created_at, recipient);
