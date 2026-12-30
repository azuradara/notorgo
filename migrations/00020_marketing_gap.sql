-- +goose Up
ALTER TABLE settings ADD COLUMN marketing_gap_hours int NOT NULL DEFAULT 0;
