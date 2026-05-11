-- name: ListUsers :many
SELECT *
FROM users
ORDER BY lower(email);

-- name: GetUserByID :one
SELECT *
FROM users
WHERE id = $1;

-- name: UpdateUserProfileAndStatus :one
UPDATE users
SET
    display_name = COALESCE(sqlc.narg(display_name), display_name),
    status = COALESCE(sqlc.narg(status), status),
    updated_at = $2
WHERE id = $1
RETURNING *;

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
