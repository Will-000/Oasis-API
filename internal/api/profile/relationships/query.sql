-- Profile-Profile Methods


-- name: CreateRelation :one
INSERT INTO profile_profile (
    send_profile, receive_profile,
    type,
    public,
    blocked,
    metadata
) VALUES (
    $1, $2,
    COALESCE(sqlc.narg('type'), ''),
    COALESCE(sqlc.narg('public'), false),
    COALESCE(sqlc.narg('blocked'), false),
    COALESCE(sqlc.narg('metadata'), '{}'::jsonb)
) RETURNING *;

-- name: GetSenderRelations :many
SELECT * FROM profile_profile WHERE send_profile = $1 AND
public = COALESCE(sqlc.narg('public'), true) AND blocked = false;

-- name: GetReceiverRelations :many
SELECT * FROM profile_profile WHERE receive_profile = $1 AND
public = COALESCE(sqlc.narg('public'), true) AND blocked = COALESCE(sqlc.narg('blocked'), false);

-- name: GetSenderRelationsByType :many
SELECT * FROM profile_profile WHERE send_profile = $1 AND type = $2 AND
public = COALESCE(sqlc.narg('public'), true) AND blocked = false;

-- name: GetReceiverRelationsByType :many
SELECT * FROM profile_profile WHERE receive_profile = $1 AND type = $2 AND
public = COALESCE(sqlc.narg('public'), true) AND blocked = COALESCE(sqlc.narg('blocked'), false);

-- name: GetSenderRelation :one
SELECT * FROM profile_profile WHERE send_profile = $1 AND receive_profile = $2 AND
public = COALESCE(sqlc.narg('public'), true) AND blocked = false;

-- name: GetReceiverRelation :one
SELECT * FROM profile_profile WHERE send_profile = $1 AND receive_profile = $2 AND
public = COALESCE(sqlc.narg('public'), true) AND blocked = COALESCE(sqlc.narg('blocked'), false);

-- name: UpdateRelation :one
UPDATE profile_profile SET
    modified = NOW(),
    type = COALESCE(sqlc.narg('type'), type),
    metadata = COALESCE(sqlc.narg('metadata'), metadata)
WHERE send_profile = $1 AND receive_profile = $2 RETURNING *;

-- name: UpdateRelationBlockStatus :one
UPDATE profile_profile SET
    modified = NOW(),
    blocked = COALESCE(sqlc.narg('blocked'), blocked)
WHERE send_profile = $1 AND receive_profile = $2 RETURNING *;

-- name: DeleteRelation :exec
DELETE FROM profile_profile WHERE send_profile = $1 AND receive_profile = $2;
