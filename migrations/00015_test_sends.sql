-- +goose Up
ALTER TABLE messages ADD COLUMN test_stream text CHECK (test_stream IN ('transactional', 'marketing'));
CREATE INDEX messages_test ON messages (id) WHERE test_stream IS NOT NULL;
