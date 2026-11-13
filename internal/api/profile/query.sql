-- Profile Methods


-- name: GetProfile :one
SELECT * FROM profile WHERE id = $1 AND deleted IS NULL;

-- name: UpdateProfile :one
UPDATE profile SET
    username = COALESCE(sqlc.narg('username'), username),
    profile_picture = COALESCE(sqlc.narg('profile_picture'), profile_picture),
    bio = COALESCE(sqlc.narg('bio'), bio),
    metadata = COALESCE(sqlc.narg('metadata'), metadata),
    modified = Now()
WHERE id = $1 AND deleted IS NULL
RETURNING *;

-- name: UpdateProfileHandle :one
UPDATE profile SET
    handle = COALESCE(sqlc.narg('handle'), handle),
    modified = Now()
WHERE id = $1 AND deleted IS NULL
RETURNING *;

-- name: UpdateProfileRole :one
UPDATE profile SET
    role_id = COALESCE(sqlc.narg('role_id'), role_id),
    modified = Now()
WHERE id = $1 AND deleted IS NULL
RETURNING *;

-- name: RecoverProfile :one
UPDATE profile SET
    deleted = NULL,
    modified = Now()
WHERE id = $1 AND deleted IS NOT NULL
RETURNING *;

-- name: DeactivateProfile :exec
UPDATE profile SET deleted = NOW() WHERE id = $1 AND deleted IS NULL;

-- name: DeleteProfile :exec
DELETE FROM profile WHERE id = $1;
