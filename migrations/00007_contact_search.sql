-- +goose Up
CREATE INDEX contacts_email ON contacts USING spgist (email);
CREATE INDEX contacts_external_id ON contacts USING spgist (external_id);
