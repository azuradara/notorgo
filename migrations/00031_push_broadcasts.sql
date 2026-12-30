-- +goose Up
ALTER TABLE broadcast_locales ADD COLUMN push jsonb;
