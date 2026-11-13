-- Role Methods


-- name: CreateRoleBasic :one
INSERT INTO role (name, privilege)
VALUES ($1, COALESCE(sqlc.narg('privilege'), 0)) RETURNING *;

-- name: CreateRole :one
INSERT INTO role (
    name,
    privilege,
    metadata
) VALUES (
    $1,
    COALESCE(sqlc.narg('privilege'), 0),
    COALESCE(sqlc.narg('metadata'), '{}'::jsonb)
) RETURNING *;

-- name: GetRole :one
SELECT * FROM role WHERE id = $1 LIMIT 1;

-- name: UpdateRole :one
UPDATE role SET
    name = COALESCE(sqlc.narg('name'), name),
    metadata = COALESCE(sqlc.narg('metadata'), metadata),
    modified = NOW()
WHERE id = $1 RETURNING *;

-- name: UpdateRolePrivilege :one
UPDATE role SET
    privilege = COALESCE(sqlc.narg('privilege'), privilege),
    modified = NOW()
WHERE id = $1 RETURNING *;

-- name: DeleteRole :exec
DELETE FROM role WHERE id = $1;




-- Listings


-- name: ListRolesIDASC :many
SELECT * FROM role
WHERE (sqlc.narg('name')::text IS NULL OR name ILIKE '%' || sqlc.narg('name') || '%')
    AND (sqlc.narg('id_min')::int4 IS NULL OR id >= sqlc.narg('id_min'))
    AND (sqlc.narg('id_max')::int4 IS NULL OR id <= sqlc.narg('id_max'))
    AND (sqlc.narg('privilege_min')::int4 IS NULL OR privilege >= sqlc.narg('privilege_min'))
    AND (sqlc.narg('privilege_max')::int4 IS NULL OR privilege <= sqlc.narg('privilege_max'))
    AND (sqlc.narg('created_min')::timestamptz IS NULL OR created >= sqlc.narg('created_min'))
    AND (sqlc.narg('created_max')::timestamptz IS NULL OR created <= sqlc.narg('created_max'))
    AND (sqlc.narg('modified_min')::timestamptz IS NULL OR modified >= sqlc.narg('modified_min'))
    AND (sqlc.narg('modified_max')::timestamptz IS NULL OR modified <= sqlc.narg('modified_max'))
ORDER BY id ASC LIMIT $1 OFFSET $2;

-- name: ListRolesIDDESC :many
SELECT * FROM role
WHERE (sqlc.narg('name')::text IS NULL OR name ILIKE '%' || sqlc.narg('name') || '%')
    AND (sqlc.narg('id_min')::int4 IS NULL OR id >= sqlc.narg('id_min'))
    AND (sqlc.narg('id_max')::int4 IS NULL OR id <= sqlc.narg('id_max'))
    AND (sqlc.narg('privilege_min')::int4 IS NULL OR privilege >= sqlc.narg('privilege_min'))
    AND (sqlc.narg('privilege_max')::int4 IS NULL OR privilege <= sqlc.narg('privilege_max'))
    AND (sqlc.narg('created_min')::timestamptz IS NULL OR created >= sqlc.narg('created_min'))
    AND (sqlc.narg('created_max')::timestamptz IS NULL OR created <= sqlc.narg('created_max'))
    AND (sqlc.narg('modified_min')::timestamptz IS NULL OR modified >= sqlc.narg('modified_min'))
    AND (sqlc.narg('modified_max')::timestamptz IS NULL OR modified <= sqlc.narg('modified_max'))
ORDER BY id DESC LIMIT $1 OFFSET $2;

-- name: ListRolesNameASC :many
SELECT * FROM role
WHERE (sqlc.narg('name')::text IS NULL OR name ILIKE '%' || sqlc.narg('name') || '%')
    AND (sqlc.narg('id_min')::int4 IS NULL OR id >= sqlc.narg('id_min'))
    AND (sqlc.narg('id_max')::int4 IS NULL OR id <= sqlc.narg('id_max'))
    AND (sqlc.narg('privilege_min')::int4 IS NULL OR privilege >= sqlc.narg('privilege_min'))
    AND (sqlc.narg('privilege_max')::int4 IS NULL OR privilege <= sqlc.narg('privilege_max'))
    AND (sqlc.narg('created_min')::timestamptz IS NULL OR created >= sqlc.narg('created_min'))
    AND (sqlc.narg('created_max')::timestamptz IS NULL OR created <= sqlc.narg('created_max'))
    AND (sqlc.narg('modified_min')::timestamptz IS NULL OR modified >= sqlc.narg('modified_min'))
    AND (sqlc.narg('modified_max')::timestamptz IS NULL OR modified <= sqlc.narg('modified_max'))
ORDER BY name ASC LIMIT $1 OFFSET $2;

-- name: ListRolesNameDESC :many
SELECT * FROM role
WHERE (sqlc.narg('name')::text IS NULL OR name ILIKE '%' || sqlc.narg('name') || '%')
    AND (sqlc.narg('id_min')::int4 IS NULL OR id >= sqlc.narg('id_min'))
    AND (sqlc.narg('id_max')::int4 IS NULL OR id <= sqlc.narg('id_max'))
    AND (sqlc.narg('privilege_min')::int4 IS NULL OR privilege >= sqlc.narg('privilege_min'))
    AND (sqlc.narg('privilege_max')::int4 IS NULL OR privilege <= sqlc.narg('privilege_max'))
    AND (sqlc.narg('created_min')::timestamptz IS NULL OR created >= sqlc.narg('created_min'))
    AND (sqlc.narg('created_max')::timestamptz IS NULL OR created <= sqlc.narg('created_max'))
    AND (sqlc.narg('modified_min')::timestamptz IS NULL OR modified >= sqlc.narg('modified_min'))
    AND (sqlc.narg('modified_max')::timestamptz IS NULL OR modified <= sqlc.narg('modified_max'))
ORDER BY name DESC LIMIT $1 OFFSET $2;

-- name: ListRolesPrivilegeASC :many
SELECT * FROM role
WHERE (sqlc.narg('name')::text IS NULL OR name ILIKE '%' || sqlc.narg('name') || '%')
    AND (sqlc.narg('id_min')::int4 IS NULL OR id >= sqlc.narg('id_min'))
    AND (sqlc.narg('id_max')::int4 IS NULL OR id <= sqlc.narg('id_max'))
    AND (sqlc.narg('privilege_min')::int4 IS NULL OR privilege >= sqlc.narg('privilege_min'))
    AND (sqlc.narg('privilege_max')::int4 IS NULL OR privilege <= sqlc.narg('privilege_max'))
    AND (sqlc.narg('created_min')::timestamptz IS NULL OR created >= sqlc.narg('created_min'))
    AND (sqlc.narg('created_max')::timestamptz IS NULL OR created <= sqlc.narg('created_max'))
    AND (sqlc.narg('modified_min')::timestamptz IS NULL OR modified >= sqlc.narg('modified_min'))
    AND (sqlc.narg('modified_max')::timestamptz IS NULL OR modified <= sqlc.narg('modified_max'))
ORDER BY privilege ASC LIMIT $1 OFFSET $2;

-- name: ListRolesPrivilegeDESC :many
SELECT * FROM role
WHERE (sqlc.narg('name')::text IS NULL OR name ILIKE '%' || sqlc.narg('name') || '%')
    AND (sqlc.narg('id_min')::int4 IS NULL OR id >= sqlc.narg('id_min'))
    AND (sqlc.narg('id_max')::int4 IS NULL OR id <= sqlc.narg('id_max'))
    AND (sqlc.narg('privilege_min')::int4 IS NULL OR privilege >= sqlc.narg('privilege_min'))
    AND (sqlc.narg('privilege_max')::int4 IS NULL OR privilege <= sqlc.narg('privilege_max'))
    AND (sqlc.narg('created_min')::timestamptz IS NULL OR created >= sqlc.narg('created_min'))
    AND (sqlc.narg('created_max')::timestamptz IS NULL OR created <= sqlc.narg('created_max'))
    AND (sqlc.narg('modified_min')::timestamptz IS NULL OR modified >= sqlc.narg('modified_min'))
    AND (sqlc.narg('modified_max')::timestamptz IS NULL OR modified <= sqlc.narg('modified_max'))
ORDER BY privilege DESC LIMIT $1 OFFSET $2;

-- name: ListRolesCreatedASC :many
SELECT * FROM role
WHERE (sqlc.narg('name')::text IS NULL OR name ILIKE '%' || sqlc.narg('name') || '%')
    AND (sqlc.narg('id_min')::int4 IS NULL OR id >= sqlc.narg('id_min'))
    AND (sqlc.narg('id_max')::int4 IS NULL OR id <= sqlc.narg('id_max'))
    AND (sqlc.narg('privilege_min')::int4 IS NULL OR privilege >= sqlc.narg('privilege_min'))
    AND (sqlc.narg('privilege_max')::int4 IS NULL OR privilege <= sqlc.narg('privilege_max'))
    AND (sqlc.narg('created_min')::timestamptz IS NULL OR created >= sqlc.narg('created_min'))
    AND (sqlc.narg('created_max')::timestamptz IS NULL OR created <= sqlc.narg('created_max'))
    AND (sqlc.narg('modified_min')::timestamptz IS NULL OR modified >= sqlc.narg('modified_min'))
    AND (sqlc.narg('modified_max')::timestamptz IS NULL OR modified <= sqlc.narg('modified_max'))
ORDER BY created ASC LIMIT $1 OFFSET $2;

-- name: ListRolesCreatedDESC :many
SELECT * FROM role
WHERE (sqlc.narg('name')::text IS NULL OR name ILIKE '%' || sqlc.narg('name') || '%')
    AND (sqlc.narg('id_min')::int4 IS NULL OR id >= sqlc.narg('id_min'))
    AND (sqlc.narg('id_max')::int4 IS NULL OR id <= sqlc.narg('id_max'))
    AND (sqlc.narg('privilege_min')::int4 IS NULL OR privilege >= sqlc.narg('privilege_min'))
    AND (sqlc.narg('privilege_max')::int4 IS NULL OR privilege <= sqlc.narg('privilege_max'))
    AND (sqlc.narg('created_min')::timestamptz IS NULL OR created >= sqlc.narg('created_min'))
    AND (sqlc.narg('created_max')::timestamptz IS NULL OR created <= sqlc.narg('created_max'))
    AND (sqlc.narg('modified_min')::timestamptz IS NULL OR modified >= sqlc.narg('modified_min'))
    AND (sqlc.narg('modified_max')::timestamptz IS NULL OR modified <= sqlc.narg('modified_max'))
ORDER BY created DESC LIMIT $1 OFFSET $2;

-- name: ListRolesModifiedASC :many
SELECT * FROM role
WHERE (sqlc.narg('name')::text IS NULL OR name ILIKE '%' || sqlc.narg('name') || '%')
    AND (sqlc.narg('id_min')::int4 IS NULL OR id >= sqlc.narg('id_min'))
    AND (sqlc.narg('id_max')::int4 IS NULL OR id <= sqlc.narg('id_max'))
    AND (sqlc.narg('privilege_min')::int4 IS NULL OR privilege >= sqlc.narg('privilege_min'))
    AND (sqlc.narg('privilege_max')::int4 IS NULL OR privilege <= sqlc.narg('privilege_max'))
    AND (sqlc.narg('created_min')::timestamptz IS NULL OR created >= sqlc.narg('created_min'))
    AND (sqlc.narg('created_max')::timestamptz IS NULL OR created <= sqlc.narg('created_max'))
    AND (sqlc.narg('modified_min')::timestamptz IS NULL OR modified >= sqlc.narg('modified_min'))
    AND (sqlc.narg('modified_max')::timestamptz IS NULL OR modified <= sqlc.narg('modified_max'))
ORDER BY modified ASC LIMIT $1 OFFSET $2;

-- name: ListRolesModifiedDESC :many
SELECT * FROM role
WHERE (sqlc.narg('name')::text IS NULL OR name ILIKE '%' || sqlc.narg('name') || '%')
    AND (sqlc.narg('id_min')::int4 IS NULL OR id >= sqlc.narg('id_min'))
    AND (sqlc.narg('id_max')::int4 IS NULL OR id <= sqlc.narg('id_max'))
    AND (sqlc.narg('privilege_min')::int4 IS NULL OR privilege >= sqlc.narg('privilege_min'))
    AND (sqlc.narg('privilege_max')::int4 IS NULL OR privilege <= sqlc.narg('privilege_max'))
    AND (sqlc.narg('created_min')::timestamptz IS NULL OR created >= sqlc.narg('created_min'))
    AND (sqlc.narg('created_max')::timestamptz IS NULL OR created <= sqlc.narg('created_max'))
    AND (sqlc.narg('modified_min')::timestamptz IS NULL OR modified >= sqlc.narg('modified_min'))
    AND (sqlc.narg('modified_max')::timestamptz IS NULL OR modified <= sqlc.narg('modified_max'))
ORDER BY modified DESC LIMIT $1 OFFSET $2;
