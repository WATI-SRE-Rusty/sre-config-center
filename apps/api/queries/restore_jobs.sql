-- name: CreateRestoreJob :one
INSERT INTO restore_jobs (
    id,
    request_id,
    source_id,
    from_version_id,
    target_version_id,
    status,
    created_at
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7
)
RETURNING *;

-- name: GetRestoreJobByRequestID :one
SELECT *
FROM restore_jobs
WHERE request_id = $1;

-- name: UpdateRestoreJobStatus :one
UPDATE restore_jobs
SET
    status = $2,
    target_version_id = COALESCE($3, target_version_id),
    started_at = COALESCE($4, started_at),
    finished_at = COALESCE($5, finished_at),
    error_code = COALESCE($6, error_code)
WHERE id = $1
RETURNING *;
