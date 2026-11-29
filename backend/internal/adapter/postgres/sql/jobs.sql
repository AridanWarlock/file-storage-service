-- name: EnqueueFileJobs :exec
INSERT INTO file_jobs (storage_id, operation, available_at)
SELECT
    unnest(sqlc.arg(storage_ids)::uuid[]),
    unnest(sqlc.arg(operations)::text[]),
    unnest(sqlc.arg(available_times)::timestamptz[]);

-- name: ExpediteUpload :exec
UPDATE file_jobs
SET available_at = now()
WHERE storage_id = sqlc.arg(storage_id) AND operation = sqlc.arg(operation) AND token IS NULL;

-- name: ClaimFileJobs :many
WITH next AS (
    SELECT storage_id
    FROM file_jobs
    WHERE available_at <= now()
    ORDER BY available_at, storage_id
    LIMIT sqlc.arg(batch_size)::bigint
    FOR UPDATE SKIP LOCKED
)
UPDATE file_jobs AS j
SET available_at = now() + (sqlc.arg(lease_seconds)::double precision * interval '1 second'),
    token = sqlc.arg(token)::uuid
FROM next
WHERE j.storage_id = next.storage_id
RETURNING j.storage_id, j.operation, j.available_at, j.token;

-- name: LockFileJob :one
SELECT storage_id
FROM file_jobs
WHERE storage_id = sqlc.arg(storage_id)
  AND token IS NOT DISTINCT FROM sqlc.narg(token)::uuid
FOR UPDATE;

-- name: LockRemovalJob :one
SELECT storage_id
FROM file_jobs
WHERE storage_id = sqlc.arg(storage_id) AND operation = sqlc.arg(operation)
FOR UPDATE;

-- name: DeleteFileJob :exec
DELETE FROM file_jobs WHERE storage_id = $1;
