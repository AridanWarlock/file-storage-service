-- +goose Up
ALTER TABLE file_metadata DROP COLUMN expires_at;
