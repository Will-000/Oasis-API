-- Profile-Collection Methods


-- name: CreateProfileCollectionStateBasic :one
INSERT INTO profile_collection (
    profile_id, collection_id,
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

-- name: GetProfileCollectionState :one
SELECT * FROM profile_collection WHERE profile_id = $1 AND collection_id = $2 LIMIT 1;

-- name: UpsertProfileCollectionState :one
INSERT INTO profile_collection (
    profile_id, collection_id, modified,
    viewed,
    progress,
    "like",
    "dislike",
    favorite,
    metadata
) VALUES (
    $1, $2, NOW(),
    COALESCE(sqlc.narg('viewed'), false),
    COALESCE(sqlc.narg('progress'), 0.0),
    COALESCE(sqlc.narg('like'), false),
    COALESCE(sqlc.narg('dislike'), false),
    COALESCE(sqlc.narg('favorite'), false),
    COALESCE(sqlc.narg('metadata'), '{}'::jsonb)
)
ON CONFLICT (profile_id, collection_id) DO UPDATE SET
    modified = NOW(),
    viewed = COALESCE(sqlc.narg('viewed'), profile_collection.viewed),
    progress = COALESCE(sqlc.narg('progress'), profile_collection.progress),
    "like" = COALESCE(sqlc.narg('like'), profile_collection."like"),
    "dislike" = COALESCE(sqlc.narg('dislike'), profile_collection."dislike"),
    favorite = COALESCE(sqlc.narg('favorite'), profile_collection.favorite),
    metadata = COALESCE(sqlc.narg('metadata'), profile_collection.metadata)
RETURNING *;

-- name: UpdateProfileCollectionPermission :one
UPDATE profile_collection SET permission = COALESCE(sqlc.narg('permission'), permission)
WHERE profile_id = $1 AND collection_id = $2 RETURNING *;

-- name: DeleteProfileCollectionState :exec
DELETE FROM profile_collection WHERE profile_id = $1 AND collection_id = $2;
