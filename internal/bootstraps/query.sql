-- name: BootstrapAdmin :exec
With a AS (
    INSERT INTO account (email, password)
    VALUES ($1, $2)
    ON CONFLICT (email) DO UPDATE
    SET password = EXCLUDED.password
    RETURNING id
),
r AS (
    INSERT INTO role(name, privilege) VALUES
    ('Administrator', 100)
    ON CONFLICT (name) DO UPDATE
    SET privilege = EXCLUDED.privilege
    RETURNING id
)
INSERT INTO profile (username, handle, account_id, role_id)
SELECT $3, $4, a.id, r.id
FROM a CROSS JOIN r
ON CONFLICT (handle) DO UPDATE
SET username = EXCLUDED.username,
    account_id = EXCLUDED.account_id,
    role_id = EXCLUDED.role_id;
