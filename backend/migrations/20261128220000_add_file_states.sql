-- +goose Up
ALTER TABLE file_metadata
    ADD COLUMN state text,
    ADD COLUMN expires_at timestamptz;

UPDATE file_metadata
SET state = CASE WHEN ready THEN 'loaded' ELSE 'uploading' END,
    expires_at = CASE WHEN ready THEN NULL ELSE GREATEST(now(), upload_date) END;

ALTER TABLE file_jobs DROP CONSTRAINT file_jobs_operation_check;

UPDATE file_jobs
SET operation = CASE WHEN operation = 'publish' THEN 'upload' ELSE 'delete' END,
    available_at = now(),
    token = NULL
WHERE operation IN ('staging', 'publish');

INSERT INTO file_jobs (storage_id, operation, available_at)
SELECT stored_file_name, 'upload', expires_at FROM file_metadata WHERE state = 'uploading'
ON CONFLICT (storage_id) DO NOTHING;

ALTER TABLE file_jobs ADD CONSTRAINT file_jobs_operation_valid CHECK (operation IN ('upload', 'delete'));

DROP INDEX file_metadata_ready_uploaded_idx;
ALTER TABLE file_metadata
    ALTER COLUMN state SET NOT NULL,
    ADD CONSTRAINT file_metadata_state_valid CHECK (state IN ('uploading', 'loaded', 'to_delete')),
    ADD CONSTRAINT file_metadata_expiration_valid CHECK (
        (state = 'uploading') = (expires_at IS NOT NULL)
        AND (expires_at IS NULL OR expires_at >= upload_date)
    ),
    DROP COLUMN ready;

CREATE INDEX file_metadata_loaded_uploaded_idx ON file_metadata (upload_date, id) WHERE state = 'loaded';
CREATE INDEX file_metadata_loaded_name_idx ON file_metadata (original_file_name, id) WHERE state = 'loaded';
CREATE INDEX file_metadata_loaded_size_idx ON file_metadata (file_size, id) WHERE state = 'loaded';
