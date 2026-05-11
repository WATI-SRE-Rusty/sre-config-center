-- name: ListUsers :many
SELECT
    users.id,
    users.email,
    users.display_name,
    users.avatar_url,
    COALESCE(active_global_role.role, users.role) AS role,
    users.status,
    users.created_from,
    users.first_login_at,
    users.last_login_at,
    users.created_at,
    users.updated_at
FROM users
LEFT JOIN LATERAL (
    SELECT role
    FROM role_assignments
    WHERE user_id = users.id
      AND scope_type = 'global'
      AND revoked_at IS NULL
    ORDER BY granted_at DESC, id DESC
    LIMIT 1
) AS active_global_role ON TRUE
ORDER BY lower(email);

-- name: GetUserByID :one
SELECT
    users.id,
    users.email,
    users.display_name,
    users.avatar_url,
    COALESCE(active_global_role.role, users.role) AS role,
    users.status,
    users.created_from,
    users.first_login_at,
    users.last_login_at,
    users.created_at,
    users.updated_at
FROM users
LEFT JOIN LATERAL (
    SELECT role
    FROM role_assignments
    WHERE user_id = users.id
      AND scope_type = 'global'
      AND revoked_at IS NULL
    ORDER BY granted_at DESC, id DESC
    LIMIT 1
) AS active_global_role ON TRUE
WHERE users.id = $1;

-- name: UpdateUserProfileAndStatus :one
UPDATE users
SET
    display_name = COALESCE(sqlc.narg(display_name), display_name),
    status = COALESCE(sqlc.narg(status), status),
    updated_at = $2
WHERE users.id = $1
RETURNING
    id,
    email,
    display_name,
    avatar_url,
    COALESCE((
        SELECT role
        FROM role_assignments
        WHERE user_id = users.id
          AND scope_type = 'global'
          AND revoked_at IS NULL
        ORDER BY granted_at DESC, id DESC
        LIMIT 1
    ), role) AS role,
    status,
    created_from,
    first_login_at,
    last_login_at,
    created_at,
    updated_at;

-- name: RevokeActiveRoleAssignmentsForUser :exec
UPDATE role_assignments
SET revoked_at = $2
WHERE user_id = $1
  AND revoked_at IS NULL;

-- name: ListActiveRoleAssignmentsForUser :many
SELECT *
FROM role_assignments
WHERE user_id = $1
  AND revoked_at IS NULL
ORDER BY scope_type, service_name, environment_name, granted_at DESC, id DESC;
