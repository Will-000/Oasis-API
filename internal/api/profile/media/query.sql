-- Profile-Media Methods


-- name: CreateProfileMediaStateBasic :one
INSERT INTO profile_media (
    profile_id, media_id,
    viewed,
    progress,
    "like",
    "dislike",
    favorite,
    metadata
) VALUES (
    $1, $2,
    COALESCE(sqlc.narg('viewed'), false),
    COALESCE(sqlc.narg('progress'), 0.0),
    COALESCE(sqlc.narg('like'), false),
    COALESCE(sqlc.narg('dislike'), false),
    COALESCE(sqlc.narg('favorite'), false),
    COALESCE(sqlc.narg('metadata'), '{}'::jsonb)
) RETURNING *;

-- name: GetProfileMediaState :one
SELECT * FROM profile_media WHERE profile_id = $1 AND media_id = $2 LIMIT 1;

-- name: UpsertProfileMediaState :one
INSERT INTO profile_media (
    profile_id, media_id, modified,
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
ON CONFLICT (profile_id, media_id) DO UPDATE SET
    modified = NOW(),
    viewed = COALESCE(sqlc.narg('viewed'), profile_media.viewed),
    progress = COALESCE(sqlc.narg('progress'), profile_media.progress),
    "like" = COALESCE(sqlc.narg('like'), profile_media."like"),
    "dislike" = COALESCE(sqlc.narg('dislike'), profile_media."dislike"),
    favorite = COALESCE(sqlc.narg('favorite'), profile_media.favorite),
    metadata = COALESCE(sqlc.narg('metadata'), profile_media.metadata)
RETURNING *;

-- name: UpdateProfileMediaPermission :one
UPDATE profile_media SET permission = COALESCE(sqlc.narg('permission'), permission)
WHERE profile_id = $1 AND media_id = $2 RETURNING *;

-- name: DeleteProfileMediaState :exec
DELETE FROM profile_media WHERE profile_id = $1 AND media_id = $2;
