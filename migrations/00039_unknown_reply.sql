-- +goose Up
ALTER TABLE whatsapp_numbers ADD COLUMN unknown_reply text NOT NULL DEFAULT '';
