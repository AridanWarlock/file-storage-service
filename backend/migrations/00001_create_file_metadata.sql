-- +goose Up
CREATE TABLE file_metadata (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    original_file_name text NOT NULL CHECK (octet_length(original_file_name) BETWEEN 1 AND 255),
    stored_file_name text NOT NULL UNIQUE CHECK (stored_file_name ~ '^[a-f0-9]{32}$'),
    file_size bigint NOT NULL CHECK (file_size >= 0),
    mime_type text NOT NULL CHECK (mime_type <> ''),
    upload_date timestamptz NOT NULL
);
