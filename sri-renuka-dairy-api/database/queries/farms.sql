-- name: GetFarmByID :one
SELECT
    id,
    name,
    code,
    timezone,
    status,
    created_by,
    created_at,
    updated_by,
    updated_at,
    version
FROM farms
WHERE id = $1;

-- name: ListFarmsForUser :many
SELECT
    f.id,
    f.name,
    f.code,
    f.timezone,
    f.status,
    f.created_by,
    f.created_at,
    f.updated_by,
    f.updated_at,
    f.version
FROM farms f
INNER JOIN user_farm_memberships m ON m.farm_id = f.id
WHERE m.user_id = $1
ORDER BY f.name
LIMIT $2 OFFSET $3;
