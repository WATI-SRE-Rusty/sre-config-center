-- name: CreateRequest :one
INSERT INTO requests (
    id,
    request_no,
    type,
    status,
    service_id,
    environment_id,
    source_id,
    fragment_id,
    requester_id,
    requester_role,
    required_approver_role,
    approval_rule,
    idempotency_key,
    expected_native_revision,
    payload_ref,
    redacted_payload,
    redacted_diff,
    created_at,
    expires_at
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
    $10,
    $11,
    $12,
    $13,
    $14,
    $15,
    $16,
    $17,
    $18,
    $19
)
RETURNING *;

-- name: GetRequestByID :one
SELECT *
FROM requests
WHERE id = $1;

-- name: GetRequestByIdempotencyKey :one
SELECT *
FROM requests
WHERE requester_id = $1
  AND service_id = $2
  AND environment_id = $3
  AND type = $4
  AND idempotency_key = $5;

-- name: ListRecentRequests :many
SELECT *
FROM requests
ORDER BY created_at DESC
LIMIT $1;

-- name: CountExecutingRequestsByScope :one
SELECT count(*)
FROM requests
WHERE service_id = $1
  AND environment_id = $2
  AND status = 'executing'
  AND id <> $3;

-- name: UpdateRequestStatus :one
UPDATE requests
SET
    status = $2,
    submitted_at = COALESCE($3, submitted_at),
    approved_at = COALESCE($4, approved_at),
    executed_at = COALESCE($5, executed_at),
    completed_at = COALESCE($6, completed_at)
WHERE id = $1
RETURNING *;

-- name: StartRequestExecution :one
UPDATE requests
SET
    status = 'executing',
    executed_at = COALESCE($2, executed_at)
WHERE id = $1
  AND status = 'approved'
RETURNING *;

-- name: CreateRequestDecision :one
INSERT INTO request_decisions (
    id,
    request_id,
    decision,
    actor_id,
    actor_role,
    reason,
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

-- name: CreateRequestStep :one
INSERT INTO request_steps (
    id,
    request_id,
    step_name,
    status,
    started_at,
    finished_at,
    error_code,
    redacted_error_message,
    metadata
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
