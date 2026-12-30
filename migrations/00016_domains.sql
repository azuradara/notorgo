-- +goose Up
ALTER TABLE settings ADD COLUMN domains text[] NOT NULL DEFAULT '{}';
