-- +goose Up
ALTER TABLE broadcasts ADD COLUMN channel text NOT NULL DEFAULT 'email';
