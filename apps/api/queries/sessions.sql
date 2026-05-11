-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE email = $1;

-- name: UpsertGoogleUser :one
INSERT INTO users (
    id,
    email,
    display_name,
    avatar_url,
    role,
    status,
    created_from,
    first_login_at,
    last_login_at,
    created_at,
    updated_at
) VALUES (
    $1,
    lower($2),
    $3,
    $4,
    'dev',
    'active',
    'google_sso',
    $5,
    $5,
    $5,
    $5
)
ON CONFLICT (email) DO UPDATE
SET
    display_name = EXCLUDED.display_name,
    avatar_url = EXCLUDED.avatar_url,
    last_login_at = EXCLUDED.last_login_at,
    updated_at = EXCLUDED.updated_at
RETURNING *;

-- name: CreateRoleAssignment :one
INSERT INTO role_assignments (
    id,
    user_id,
    role,
    scope_type,
    service_name,
    environment_name,
    granted_by,
    granted_at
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

-- name: ListActiveRoleAssignmentsByUser :many
SELECT *
FROM role_assignments
WHERE user_id = $1
  AND revoked_at IS NULL
ORDER BY granted_at ASC;

-- name: CreateSession :one
INSERT INTO sessions (
    id,
    user_id,
    session_hash,
    csrf_secret_hash,
    ip_address,
    user_agent,
    created_at,
    last_seen_at,
    expires_at
) VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7,
    $7,
    $8
)
RETURNING *;

-- name: GetActiveSessionByHash :one
SELECT
    sessions.id,
    sessions.user_id,
    sessions.session_hash,
    sessions.csrf_secret_hash,
    sessions.ip_address,
    sessions.user_agent,
    sessions.created_at,
    sessions.last_seen_at,
    sessions.expires_at,
    sessions.revoked_at,
    users.email,
    users.display_name,
    users.avatar_url,
    COALESCE(active_global_role.role, users.role) AS role,
    users.status
FROM sessions
JOIN users ON users.id = sessions.user_id
LEFT JOIN LATERAL (
    SELECT role
    FROM role_assignments
    WHERE user_id = users.id
      AND scope_type = 'global'
      AND revoked_at IS NULL
    ORDER BY granted_at DESC, id DESC
    LIMIT 1
) AS active_global_role ON TRUE
WHERE sessions.session_hash = $1
  AND sessions.revoked_at IS NULL
  AND sessions.expires_at > $2
  AND users.status = 'active';

-- name: TouchSessionLastSeen :exec
UPDATE sessions
SET last_seen_at = $2
WHERE session_hash = $1
  AND revoked_at IS NULL;

-- name: RevokeSessionByHash :exec
UPDATE sessions
SET revoked_at = $2
WHERE session_hash = $1
  AND revoked_at IS NULL;
