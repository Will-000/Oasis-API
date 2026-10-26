-- name: GetUserAuthByID :one
SELECT u.id, u.password, u.role_id, r.privilege
FROM "user" AS u
INNER JOIN "role" AS r ON r.id = u.role_id
WHERE u.id = $1;

-- name: GetUserAuthByName :one
SELECT u.id, u.password, u.role_id, r.privilege
FROM "user" AS u
INNER JOIN "role" AS r ON r.id = u.role_id
WHERE u.name = $1;

-- name: GetUserAuthByEmail :one
SELECT u.id, u.password, u.role_id, r.privilege
FROM "user" AS u
INNER JOIN "role" AS r ON r.id = u.role_id
WHERE u.email = $1;

-- name: GetUserAuthByPhone :one
SELECT u.id, u.password, u.role_id, r.privilege
FROM "user" AS u
INNER JOIN "role" AS r ON r.id = u.role_id
WHERE u.phone = $1;
