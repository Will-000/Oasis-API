-- Role Methods


-- name: CreateRole :one
INSERT INTO role (name, metadata)
VALUES ($1, COALESCE(sqlc.narg('metadata'), '{}'::jsonb)) RETURNING *;

-- name: GetRole :one
SELECT * FROM role WHERE id = sqlc.arg('id') LIMIT 1;

-- name: ListRoles :many
SELECT * FROM role ORDER BY id;

-- name: UpdateRole :exec
UPDATE role SET
    name = COALESCE(sqlc.narg('name'), name), modified = NOW(),
    metadata = COALESCE(sqlc.narg('metadata'), metadata)
WHERE id = $1;

-- name: DeleteRole :exec
DELETE FROM role WHERE id = $1;




-- User Methods


-- name: CreateUserBasic :one
INSERT INTO "user" (name) VALUES ($1) RETURNING *;

-- name: CreateUser :one
INSERT INTO "user" (
    name, role_id,
    email, phone,
    profile, bio,
    password, metadata
) VALUES (
    $1, $2,
    $3, $4,
    $5, $6,
    $7, COALESCE(sqlc.narg('metadata'), '{}'::jsonb)
) RETURNING *;

-- name: GetUser :one
SELECT * FROM "user" WHERE id = $1 AND deleted IS NULL LIMIT 1;

-- name: ListUsers :many
SELECT * FROM "user" WHERE deleted IS NULL ORDER BY id;

-- name: GetAnyUser :one
SELECT * FROM "user" WHERE id = $1 LIMIT 1;

-- name: ListAllUsers :many
SELECT * FROM "user" ORDER BY id;

-- name: UpdateUser :one
UPDATE "user" SET
    name = COALESCE(sqlc.narg('name'), name),
    role_id = COALESCE(sqlc.narg('role_id'), role_id),
    email = COALESCE(sqlc.narg('email'), email),
    phone = COALESCE(sqlc.narg('phone'), phone),
    profile = COALESCE(sqlc.narg('profile'), profile),
    bio = COALESCE(sqlc.narg('bio'), bio),
    password = COALESCE(sqlc.narg('password'), password),
    metadata = COALESCE(sqlc.narg('metadata'), metadata),
    modified = Now()
WHERE id = $1 RETURNING *;

-- name: DeleteUser :exec
UPDATE "user" SET deleted = NOW() WHERE id = $1;

-- name: ForceDeleteUser :exec
DELETE FROM "user" WHERE id = $1;




-- User-User Methods


-- name: CreateUserConnection :one
INSERT INTO user_user (
    user_a_id, user_b_id,
    type, metadata
) VALUES (
    $1, $2,
    $3, COALESCE(sqlc.narg('metadata'), '{}'::jsonb)
) RETURNING *;

-- name: GetUserAConnections :many
SELECT * FROM user_user WHERE user_a_id = $1;

-- name: GetUserBConnections :many
SELECT * FROM user_user WHERE user_b_id = $1;

-- name: GetUserAConnectionsByType :many
SELECT * FROM user_user WHERE user_a_id = $1 AND type = $2;

-- name: GetUserBConnectionsByType :many
SELECT * FROM user_user WHERE user_b_id = $1 AND type = $2;

-- name: GetUsersConnection :one
SELECT * FROM user_user WHERE user_a_id = $1 AND user_b_id = $2 LIMIT 1;

-- name: UpdateUserConnection :one
UPDATE user_user SET
    type = $3, modified = NOW(),
    metadata = COALESCE(sqlc.narg('metadata'), metadata)
WHERE user_a_id = $1 AND user_b_id = $2 RETURNING *;

-- name: DeleteUsersConnection :exec
DELETE FROM user_user WHERE user_a_id = $1 AND user_b_id = $2;




-- User-Media Methods


-- name: CreateUserMediaState :one
INSERT INTO user_media (
    user_id, media_id,
    owned, permission,
    metadata
) VALUES (
    $1, $2,
    $3, COALESCE(sqlc.narg('permission'), 'none'::permissions),
    COALESCE(sqlc.narg('metadata'), '{}'::jsonb)
) RETURNING *;

-- name: GetUserMediaState :one
SELECT * FROM user_media WHERE user_id = $1 AND media_id = $2 LIMIT 1;

-- name: GetUsersMediaState :many
SELECT * FROM user_media WHERE user_id = $1;

-- -- name: GetMediaUserStates :many
-- SELECT * FROM user_media WHERE media_id = $1;

-- name: UpdateUserMediaState :one
UPDATE user_media SET
    owned = COALESCE(sqlc.narg('owned'), owned), modified = NOW(),
    viewed = COALESCE(sqlc.narg('viewed'), viewed),
    progress = COALESCE(sqlc.narg('progress'), progress),
    "like" = COALESCE(sqlc.narg('like'), "like"),
    "dislike" = COALESCE(sqlc.narg('dislike'), "dislike"),
    favorite = COALESCE(sqlc.narg('favorite'), favorite),
    metadata = COALESCE(sqlc.narg('metadata'), metadata),
    permission = COALESCE(sqlc.narg('permission'), permission)
WHERE user_id = $1 AND media_id = $2 RETURNING *;

-- name: DeleteUserMediaState :exec
DELETE FROM user_media WHERE user_id = $1 AND media_id = $2;

-- name: DeleteAllUserMediaStates :exec
DELETE FROM user_media WHERE user_id = $1;




-- User-Collection Methods


-- name: CreateUserCollectionState :one
INSERT INTO user_collection (
    user_id, collection_id,
    owned, permission,
    metadata
) VALUES (
    $1, $2,
    $3, COALESCE(sqlc.narg('permission'), 'none'::permissions),
    COALESCE(sqlc.narg('metadata'), '{}'::jsonb)
) RETURNING *;

-- name: GetUserCollectionState :one
SELECT * FROM user_collection WHERE user_id = $1 AND collection_id = $2 LIMIT 1;

-- name: GetUsersCollectionState :many
SELECT * FROM user_collection WHERE user_id = $1;

-- -- name: GetCollectionUserStates :many
-- SELECT * FROM user_collection WHERE collection_id = $1;

-- name: UpdateUserCollectionState :one
UPDATE user_collection SET
    owned = COALESCE(sqlc.narg('owned'), owned), modified = NOW(),
    viewed = COALESCE(sqlc.narg('viewed'), viewed),
    progress = COALESCE(sqlc.narg('progress'), progress),
    "like" = COALESCE(sqlc.narg('like'), "like"),
    "dislike" = COALESCE(sqlc.narg('dislike'), "dislike"),
    favorite = COALESCE(sqlc.narg('favorite'), favorite),
    metadata = COALESCE(sqlc.narg('metadata'), metadata),
    permission = COALESCE(sqlc.narg('permission'), permission)
WHERE user_id = $1 AND collection_id = $2 RETURNING *;

-- name: DeleteUserCollectionState :exec
DELETE FROM user_collection WHERE user_id = $1 AND collection_id = $2;

-- name: DeleteAllUserCollectionStates :exec
DELETE FROM user_collection WHERE user_id = $1;
