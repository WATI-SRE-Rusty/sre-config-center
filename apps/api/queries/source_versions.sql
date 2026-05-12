-- name: CreateSnapshot :one
INSERT INTO snapshots (
    id,
    source_id,
    storage_uri,
    content_hash,
    encryption_key_ref,
    contains_sensitive_material,
    created_by_request_id,
    created_at
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8
)
RETURNING *;

-- name: CreateSourceVersion :one
INSERT INTO source_versions (
    id,
    source_id,
    version_no,
    parent_version_id,
    origin_request_id,
    native_revision,
    snapshot_id,
    redacted_summary,
    created_at
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $8,
    $9
)
RETURNING *;

-- name: GetSourceVersionByID :one
SELECT *
FROM source_versions
WHERE id = $1;

-- name: ListSourceVersions :many
SELECT *
FROM source_versions
WHERE source_id = $1
ORDER BY version_no DESC;

-- name: GetLatestSourceVersionForSource :one
SELECT *
FROM source_versions
WHERE source_id = $1
ORDER BY version_no DESC
LIMIT 1;

-- name: SetSourceCurrentVersion :exec
UPDATE sources
SET
    current_version_id = $2,
    updated_at = $3
WHERE id = $1;
