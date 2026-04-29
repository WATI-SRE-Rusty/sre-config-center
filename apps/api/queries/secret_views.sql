-- name: CreateSecretView :one
INSERT INTO secret_views (
    id,
    request_id,
    source_id,
    fragment_id,
    secret_ref,
    viewer_id,
    status,
    single_use_token_hash,
    expires_at,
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
    $9,
    $10
)
RETURNING *;

-- name: GetSecretViewByID :one
SELECT *
FROM secret_views
WHERE id = $1;

-- name: GetApprovedSecretViewForConsume :one
SELECT *
FROM secret_views
WHERE id = $1
  AND single_use_token_hash = $2
  AND status = 'approved'
  AND expires_at > $3;

-- name: MarkSecretViewConsumed :one
UPDATE secret_views
SET
    status = 'consumed',
    consumed_at = $2
WHERE id = $1
  AND status = 'approved'
RETURNING *;

-- name: UpdateSecretViewStatus :one
UPDATE secret_views
SET status = $2
WHERE id = $1
RETURNING *;
