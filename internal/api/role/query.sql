-- Role Methods


-- name: CreateRoleBasic :one
INSERT INTO role (name)
VALUES ($1) RETURNING *;

-- name: CreateRole :one
INSERT INTO role (name, metadata)
VALUES ($1, COALESCE(sqlc.narg('metadata'), '{}'::jsonb)) RETURNING *;

-- name: GetRole :one
SELECT * FROM role WHERE id = $1 LIMIT 1;

-- name: ListRoles :many
SELECT * FROM role ORDER BY id;

-- name: UpdateRole :one
UPDATE role SET
    name = COALESCE(sqlc.narg('name'), name), modified = NOW(),
    metadata = COALESCE(sqlc.narg('metadata'), metadata)
WHERE id = $1 RETURNING *;

-- name: DeleteRole :exec
DELETE FROM role WHERE id = $1;
