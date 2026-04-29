-- name: ListActiveServices :many
SELECT *
FROM services
WHERE status = 'active'
ORDER BY name;

-- name: GetActiveServiceByName :one
SELECT *
FROM services
WHERE name = $1
  AND status = 'active';

-- name: ListActiveEnvironmentsByService :many
SELECT *
FROM environments
WHERE service_id = $1
  AND status = 'active'
ORDER BY stage, name;

-- name: GetActiveEnvironmentByName :one
SELECT *
FROM environments
WHERE service_id = $1
  AND name = $2
  AND status = 'active';

-- name: ListActiveSourcesByScope :many
SELECT *
FROM sources
WHERE service_id = $1
  AND environment_id = $2
  AND status = 'active'
ORDER BY display_name;

-- name: GetActiveSourceByID :one
SELECT *
FROM sources
WHERE id = $1
  AND status = 'active';

-- name: ListFragmentsBySource :many
SELECT *
FROM fragments
WHERE source_id = $1
ORDER BY display_name;

-- name: GetFragmentByID :one
SELECT *
FROM fragments
WHERE id = $1;
