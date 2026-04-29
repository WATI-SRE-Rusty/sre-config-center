-- name: CreateAuditEvent :one
INSERT INTO audit_events (
    id,
    actor_user_id,
    actor_email,
    actor_role,
    action,
    result,
    service_id,
    environment_id,
    source_id,
    fragment_id,
    request_id,
    client_ip,
    user_agent,
    redacted_metadata,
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
    $10,
    $11,
    $12,
    $13,
    $14,
    $15
)
RETURNING *;

-- name: ListAuditEventsForRequest :many
SELECT *
FROM audit_events
WHERE request_id = $1
ORDER BY created_at ASC;
