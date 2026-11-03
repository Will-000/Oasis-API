-- Account Login


-- name: GetAuthByEmail :one
SELECT id, password
FROM account WHERE email = $1;

-- name: GetAuthByPhone :one
SELECT id, password
FROM account WHERE phone = $1;

-- name: CreateSession :exec
INSERT INTO profile_session (
    account_id, hash_token,
    user_agent, expires
) VALUES (
    $1, $2,
    $3, $4
);




-- Profile Login


-- name: GetAuthProfile :one
SELECT p.id, p.username, p.handle, p.role_id, r.privilege, p.is_primary
FROM profile AS p
JOIN role AS r ON r.id = p.role_id
WHERE p.id = $1 AND p.account_id = $2;

-- name: ListAuthProfiles :many
SELECT p.id, p.username, p.handle, p.role_id, r.privilege, p.is_primary
FROM profile AS p
JOIN role AS r ON r.id = p.role_id
WHERE p.account_id = $1;




-- Session

-- name: GetSessionByHash :one
UPDATE profile_session SET
    last_used = NOW()
WHERE hash_token = $1 AND expires > NOW()
RETURNING *;

-- name: UpdateExistingSession :exec
UPDATE profile_session SET
    hash_token = $1,
    expires = $2,
    user_agent = $3,
    last_used = NOW(),
    revoked = NULL
WHERE hash_token = $4;
