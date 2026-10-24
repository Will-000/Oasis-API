-- name: CheckForAdmin :one
SELECT id, name, password FROM "user" WHERE name = $1;

-- name: BootstrapRoles :exec
INSERT INTO role(name, privilege) VALUES
('Administrator', 100),
('Moderator', 50),
('Standard User', 10)
ON CONFLICT (name) DO NOTHING;

-- name: BootstrapAdmin :exec
INSERT INTO "user"(name, password, role_id) SELECT $1, $2, r.id
FROM role AS r WHERE r.name = 'Administrator'
ON CONFLICT (name) DO NOTHING;

-- name: ResetAdminPassword :exec
UPDATE "user" SET
    password = $2
WHERE id = $1;
