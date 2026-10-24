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




-- User Methods


-- name: CreateUserBasic :one
INSERT INTO "user" (name) VALUES ($1) RETURNING id, name, created, modified, metadata;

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
) RETURNING id, name, created, modified, metadata;

-- name: GetUser :one
SELECT id, name, created, modified, profile, bio, role_id, metadata
FROM "user" WHERE id = $1 AND deleted IS NULL LIMIT 1;

-- name: ListUsers :many
SELECT id, name, created, modified, profile, bio, role_id, metadata
FROM "user" WHERE deleted IS NULL ORDER BY id;

-- name: GetAnyUser :one
SELECT id, name, created, modified, deleted, profile, bio, role_id, metadata
FROM "user" WHERE id = $1 LIMIT 1;

-- name: ListAllUsers :many
SELECT id, name, created, modified, deleted, profile, bio, role_id, metadata
FROM "user" ORDER BY id;

-- name: GetUserAuthByID :one
SELECT id, name, email, phone, password FROM "user" WHERE id = $1 LIMIT 1;

-- name: GetUserAuthByEmail :one
SELECT id, name, email, phone, password FROM "user" WHERE email = $1 LIMIT 1;

-- name: GetUserAuthByPhone :one
SELECT id, name, email, phone, password FROM "user" WHERE phone = $1 LIMIT 1;

-- name: UpdateUser :one
UPDATE "user" SET
    profile = COALESCE(sqlc.narg('profile'), profile),
    bio = COALESCE(sqlc.narg('bio'), bio),
    metadata = COALESCE(sqlc.narg('metadata'), metadata),
    modified = Now()
WHERE id = $1 RETURNING id, name, created, modified, metadata, profile, bio;

-- name: UpdateUserName :one
UPDATE "user" SET
    name = COALESCE(sqlc.narg('name'), name),
    modified = Now()
WHERE id = $1 RETURNING id, name, created, modified, metadata;

-- name: UpdateUserRole :one
UPDATE "user" SET
    role_id = COALESCE(sqlc.narg('role_id'), role_id),
    modified = Now()
WHERE id = $1 RETURNING id, name, created, modified, metadata, role_id;

-- name: UpdateUserEmail :one
UPDATE "user" SET
    email = COALESCE(sqlc.narg('email'), email),
    modified = Now()
WHERE id = $1 RETURNING id, name, created, modified, metadata, email;

-- name: UpdateUserPhone :one
UPDATE "user" SET
    phone = COALESCE(sqlc.narg('phone'), phone),
    modified = Now()
WHERE id = $1 RETURNING id, name, created, modified, metadata, phone;

-- name: UpdateUserPassword :one
UPDATE "user" SET
    password = COALESCE(sqlc.narg('password'), password),
    modified = Now()
WHERE id = $1 RETURNING id, name, created, modified, metadata;

-- name: RecoverUser :one
UPDATE "user" SET
    deleted = NULL,
    modified = Now()
WHERE id = $1 AND deleted != NULL RETURNING id, name, created, modified, metadata, deleted;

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


-- name: CreateUserMediaStateBasic :one
INSERT INTO user_media (user_id, media_id) VALUES ($1, $2) RETURNING *;

-- name: GetUserMediaState :one
SELECT * FROM user_media WHERE user_id = $1 AND media_id = $2 LIMIT 1;

-- name: GetUsersMediaState :many
SELECT * FROM user_media WHERE user_id = $1;

-- name: UpsertUserMediaState :one
INSERT INTO user_media (
    user_id, media_id, modified,
    viewed, progress, "like", "dislike", favorite, metadata
) VALUES (
    $1, $2, NOW(),
    COALESCE(sqlc.narg('viewed'), false),
    COALESCE(sqlc.narg('progress'), 0),
    COALESCE(sqlc.narg('like'), false),
    COALESCE(sqlc.narg('dislike'), false),
    COALESCE(sqlc.narg('favorite'), false),
    COALESCE(sqlc.narg('metadata'), '{}'::jsonb)
)
ON CONFLICT (user_id, media_id) DO UPDATE SET
    modified = NOW(),
    viewed = COALESCE(sqlc.narg('viewed'), user_media.viewed),
    progress = COALESCE(sqlc.narg('progress'), user_media.progress),
    "like" = COALESCE(sqlc.narg('like'), user_media."like"),
    "dislike" = COALESCE(sqlc.narg('dislike'), user_media."dislike"),
    favorite = COALESCE(sqlc.narg('favorite'), user_media.favorite),
    metadata = COALESCE(sqlc.narg('metadata'), user_media.metadata)
RETURNING *;

-- name: UpdateUserMediaPermission :one
UPDATE user_media SET permission = $3
WHERE user_id = $1 AND media_id = $2 RETURNING *;

-- name: UpdateUserMediaOwned :one
UPDATE user_media SET owned = $3
WHERE user_id = $1 AND media_id = $2 RETURNING *;

-- name: DeleteUserMediaState :exec
DELETE FROM user_media WHERE user_id = $1 AND media_id = $2;

-- name: DeleteAllUserMediaStates :exec
DELETE FROM user_media WHERE user_id = $1;




-- User-Collection Methods


-- name: CreateUserCollectionStateBasic :one
INSERT INTO user_collection (user_id, collection_id) VALUES ($1, $2) RETURNING *;

-- name: GetUserCollectionState :one
SELECT * FROM user_collection WHERE user_id = $1 AND collection_id = $2 LIMIT 1;

-- name: GetUsersCollectionState :many
SELECT * FROM user_collection WHERE user_id = $1;

-- name: UpsertUserCollectionState :one
INSERT INTO user_collection (
    user_id, collection_id, modified,
    viewed, progress, "like", "dislike", favorite, metadata
) VALUES (
    $1, $2, NOW(),
    COALESCE(sqlc.narg('viewed'), false),
    COALESCE(sqlc.narg('progress'), 0),
    COALESCE(sqlc.narg('like'), false),
    COALESCE(sqlc.narg('dislike'), false),
    COALESCE(sqlc.narg('favorite'), false),
    COALESCE(sqlc.narg('metadata'), '{}'::jsonb)
)
ON CONFLICT (user_id, collection_id) DO UPDATE SET
    modified = NOW(),
    viewed = COALESCE(sqlc.narg('viewed'), user_collection.viewed),
    progress = COALESCE(sqlc.narg('progress'), user_collection.progress),
    "like" = COALESCE(sqlc.narg('like'), user_collection."like"),
    "dislike" = COALESCE(sqlc.narg('dislike'), user_collection."dislike"),
    favorite = COALESCE(sqlc.narg('favorite'), user_collection.favorite),
    metadata = COALESCE(sqlc.narg('metadata'), user_collection.metadata)
RETURNING *;

-- name: UpdateUserCollectionPermission :one
UPDATE user_collection SET permission = $3
WHERE user_id = $1 AND collection_id = $2 RETURNING *;

-- name: UpdateUserCollectionOwned :one
UPDATE user_collection SET owned = $3
WHERE user_id = $1 AND collection_id = $2 RETURNING *;

-- name: DeleteUserCollectionState :exec
DELETE FROM user_collection WHERE user_id = $1 AND collection_id = $2;

-- name: DeleteAllUserCollectionStates :exec
DELETE FROM user_collection WHERE user_id = $1;
