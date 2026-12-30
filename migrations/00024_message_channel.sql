-- +goose Up
CREATE INDEX messages_channel ON messages (channel, id);
