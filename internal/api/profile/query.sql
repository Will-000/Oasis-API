-- Profile Methods


-- name: CreateProfile :one
WITH r AS (
    INSERT INTO role (name, privilege)
    VALUES ('user', $6)
    ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
    RETURNING id
)
INSERT INTO profile (
    account_id, username,
    handle, profile_picture,
    bio, role_id,
    is_primary, metadata
) Values (
    $1, $2,
    $3, $4,
    $5, (SELECT id FROM r),
    $7, COALESCE(sqlc.narg('metadata'), '{}'::jsonb)
)
RETURNING id, username, handle, created, modified, profile_picture, bio, role_id, metadata;

-- name: GetProfile :one
SELECT id, username, handle, created, modified, profile_picture, bio, role_id, metadata
FROM profile WHERE id = $1 AND deleted IS NULL;

-- name: ListProfiles :many
SELECT id, username, handle, created, modified, profile_picture, bio, role_id, metadata
FROM profile WHERE deleted IS NULL;

-- name: UpdateProfile :one
UPDATE profile SET
    username = COALESCE(sqlc.narg('username'), username),
    profile_picture = COALESCE(sqlc.narg('profile_picture'), profile_picture),
    bio = COALESCE(sqlc.narg('bio'), bio),
    metadata = COALESCE(sqlc.narg('metadata'), metadata),
    modified = Now()
WHERE id = $1 AND deleted IS NULL
RETURNING id, username, handle, created, modified, profile_picture, bio, role_id, metadata;

-- name: UpdateProfileHandle :one
UPDATE profile SET
    handle = COALESCE(sqlc.narg('handle'), handle),
    modified = Now()
WHERE id = $1 AND deleted IS NULL
RETURNING id, username, handle, created, modified, profile_picture, bio, role_id, metadata;

-- name: UpdateProfileRole :one
UPDATE profile SET
    role_id = COALESCE(sqlc.narg('role_id'), role_id),
    modified = Now()
WHERE id = $1 AND deleted IS NULL
RETURNING id, username, handle, created, modified, profile_picture, bio, role_id, metadata;

-- name: RecoverProfile :one
UPDATE profile SET
    deleted = NULL,
    modified = Now()
WHERE id = $1 AND deleted IS NOT NULL
RETURNING id, username, handle, created, modified, profile_picture, bio, role_id, metadata;

-- name: DeactivateProfile :exec
UPDATE profile SET deleted = NOW() WHERE id = $1 AND deleted IS NULL;

-- name: DeleteProfile :exec
DELETE FROM profile WHERE id = $1;
