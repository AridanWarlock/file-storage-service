-- +goose Up
ALTER TABLE file_metadata
    DROP CONSTRAINT file_metadata_stored_file_name_check,
    ALTER COLUMN stored_file_name TYPE uuid USING stored_file_name::uuid;
