-- name: GetUserByUsername :one
SELECT
    u.id,
    u.farm_id,
    u.username,
    u.password_hash,
    u.display_name,
    u.status,
    COALESCE(r.name, '') AS role,
    u.created_by,
    u.created_at,
    u.updated_by,
    u.updated_at,
    u.version
FROM users u
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN roles r ON r.id = ur.role_id
WHERE u.username = $1;

-- name: ListUsersByFarm :many
SELECT
    u.id,
    u.farm_id,
    u.username,
    u.display_name,
    u.status,
    COALESCE(r.name, '') AS role,
    u.created_at,
    u.updated_at,
    u.version
FROM users u
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN roles r ON r.id = ur.role_id
WHERE u.farm_id = $1
ORDER BY u.username
LIMIT $2 OFFSET $3;
