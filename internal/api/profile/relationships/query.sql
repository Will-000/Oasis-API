-- Profile-Profile Methods


-- name: CreateProfileConnection :one
INSERT INTO profile_profile (
    send_profile, receive_profile,
    type, metadata
) VALUES (
    $1, $2,
    $3, COALESCE(sqlc.narg('metadata'), '{}'::jsonb)
) RETURNING *;

-- name: GetProfileAConnections :many
SELECT * FROM profile_profile WHERE send_profile = $1;

-- name: GetProfileBConnections :many
SELECT * FROM profile_profile WHERE receive_profile = $1;

-- name: GetProfileAConnectionsByType :many
SELECT * FROM profile_profile WHERE send_profile = $1 AND type = $2;

-- name: GetProfileBConnectionsByType :many
SELECT * FROM profile_profile WHERE receive_profile = $1 AND type = $2;

-- name: GetProfilesConnection :one
SELECT * FROM profile_profile WHERE send_profile = $1 AND receive_profile = $2 LIMIT 1;

-- name: UpdateProfileConnection :one
UPDATE profile_profile SET
    type = $3, modified = NOW(),
    metadata = COALESCE(sqlc.narg('metadata'), metadata)
WHERE send_profile = $1 AND receive_profile = $2 RETURNING *;

-- name: DeleteProfilesConnection :exec
DELETE FROM profile_profile WHERE send_profile = $1 AND receive_profile = $2;
