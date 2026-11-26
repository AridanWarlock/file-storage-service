-- +goose Up
CREATE TABLE file_metadata (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    original_file_name text NOT NULL CHECK (
        octet_length(original_file_name) BETWEEN 1 AND 255
        AND original_file_name !~ '^[[:space:]]|[[:space:]]$'
    ),
    stored_file_name uuid NOT NULL UNIQUE,
    file_size bigint NOT NULL CHECK (file_size >= 0),
    mime_type text NOT NULL CHECK (mime_type <> ''),
    upload_date timestamptz NOT NULL,
    ready boolean NOT NULL DEFAULT false
);

CREATE TABLE file_jobs (
    storage_id uuid PRIMARY KEY,
    operation text NOT NULL CHECK (operation IN ('staging', 'publish', 'delete')),
    available_at timestamptz NOT NULL,
    token uuid
);

CREATE INDEX file_jobs_available_idx ON file_jobs (available_at, storage_id);
CREATE INDEX file_metadata_ready_uploaded_idx ON file_metadata (upload_date DESC, id DESC) WHERE ready;
