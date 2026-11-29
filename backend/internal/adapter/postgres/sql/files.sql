-- name: CountFileMeta :one
SELECT count(*)
FROM file_metadata
WHERE state = sqlc.arg(state)
  AND (sqlc.arg(name_contains)::text = '' OR strpos(lower(original_file_name), lower(sqlc.arg(name_contains))) > 0)
  AND (sqlc.arg(mime_type)::text = '' OR split_part(mime_type, ';', 1) = sqlc.arg(mime_type))
  AND (sqlc.narg(uploaded_from)::timestamptz IS NULL OR upload_date >= sqlc.narg(uploaded_from))
  AND (sqlc.narg(uploaded_to)::timestamptz IS NULL OR upload_date < sqlc.narg(uploaded_to));

-- name: ListFileMeta :many
SELECT id, original_file_name, stored_file_name, file_size, mime_type, upload_date, state
FROM file_metadata
WHERE state = sqlc.arg(state)
  AND (sqlc.arg(name_contains)::text = '' OR strpos(lower(original_file_name), lower(sqlc.arg(name_contains))) > 0)
  AND (sqlc.arg(mime_type)::text = '' OR split_part(mime_type, ';', 1) = sqlc.arg(mime_type))
  AND (sqlc.narg(uploaded_from)::timestamptz IS NULL OR upload_date >= sqlc.narg(uploaded_from))
  AND (sqlc.narg(uploaded_to)::timestamptz IS NULL OR upload_date < sqlc.narg(uploaded_to))
ORDER BY
  CASE WHEN sqlc.arg(sort_by)::text = 'uploadDate' AND sqlc.arg(sort_order)::text = 'asc' THEN upload_date END ASC,
  CASE WHEN sqlc.arg(sort_by) = 'uploadDate' AND sqlc.arg(sort_order) = 'desc' THEN upload_date END DESC,
  CASE WHEN sqlc.arg(sort_by) = 'fileName' AND sqlc.arg(sort_order) = 'asc' THEN original_file_name END ASC,
  CASE WHEN sqlc.arg(sort_by) = 'fileName' AND sqlc.arg(sort_order) = 'desc' THEN original_file_name END DESC,
  CASE WHEN sqlc.arg(sort_by) = 'fileSize' AND sqlc.arg(sort_order) = 'asc' THEN file_size END ASC,
  CASE WHEN sqlc.arg(sort_by) = 'fileSize' AND sqlc.arg(sort_order) = 'desc' THEN file_size END DESC,
  CASE WHEN sqlc.arg(sort_order) = 'asc' THEN id END ASC,
  CASE WHEN sqlc.arg(sort_order) = 'desc' THEN id END DESC
LIMIT sqlc.arg(page_limit)::bigint OFFSET sqlc.arg(page_offset)::bigint;

-- name: GetFileMetaByID :one
SELECT id, original_file_name, stored_file_name, file_size, mime_type, upload_date, state
FROM file_metadata
WHERE id = sqlc.arg(id) AND state = sqlc.arg(state);

-- name: ListArchiveFileMeta :many
SELECT id, original_file_name, stored_file_name, file_size, mime_type, upload_date, state
FROM file_metadata
WHERE state = sqlc.arg(state) AND id <= sqlc.arg(max_id)
ORDER BY id DESC
LIMIT sqlc.arg(batch_size)::bigint;

-- name: GetFileMetaByStorageID :one
SELECT id, original_file_name, stored_file_name, file_size, mime_type, upload_date, state
FROM file_metadata
WHERE stored_file_name = sqlc.arg(storage_id);

-- name: CreateFileMeta :one
INSERT INTO file_metadata (original_file_name, stored_file_name, file_size, mime_type, upload_date, state)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, original_file_name, stored_file_name, file_size, mime_type, upload_date, state;

-- name: ScheduleFileRemovals :many
WITH marked AS (
    UPDATE file_metadata
    SET state = sqlc.arg(next_state)
    WHERE id = ANY(sqlc.arg(ids)::bigint[]) AND state = sqlc.arg(current_state)
    RETURNING id, stored_file_name
), jobs AS (
    INSERT INTO file_jobs (storage_id, operation, available_at)
    SELECT stored_file_name, sqlc.arg(operation), now()
    FROM marked
    RETURNING storage_id
)
SELECT marked.id
FROM marked JOIN jobs ON jobs.storage_id = marked.stored_file_name;

-- name: MarkFileLoaded :execrows
UPDATE file_metadata
SET state = sqlc.arg(next_state)
WHERE stored_file_name = sqlc.arg(storage_id) AND state = sqlc.arg(current_state);

-- name: DeleteFileMetaByStorageIDAndState :exec
DELETE FROM file_metadata
WHERE stored_file_name = sqlc.arg(storage_id) AND state = sqlc.arg(state);
