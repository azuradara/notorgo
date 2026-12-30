-- +goose Up
ALTER TABLE push_apps ADD COLUMN sound text NOT NULL DEFAULT '';
