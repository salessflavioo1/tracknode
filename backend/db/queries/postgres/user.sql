-- name: InsertUser :exec
INSERT INTO users (id, company_id, email, password_hash, role, active, created_at, updated_at, privacy_accepted_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: ListUsers :many
SELECT * FROM users WHERE company_id = $1 ORDER BY email;

-- name: GetUserForUpdate :one
SELECT * FROM users WHERE id = $1 FOR NO KEY UPDATE;

-- name: LockActiveAdmins :many
-- NO KEY UPDATE: não bloqueia a checagem de chave estrangeira de refresh_tokens (FOR KEY SHARE), então
-- um refresh do mesmo usuário em andamento não forma ciclo de travas com UpdateUser.
SELECT id FROM users WHERE company_id = $1 AND role = 'ADMIN' AND active = TRUE ORDER BY id FOR NO KEY UPDATE;

-- name: UpdateUser :execrows
UPDATE users SET password_hash = $1, role = $2, active = $3, updated_at = $4 WHERE id = $5;

-- name: DeleteUser :execrows
DELETE FROM users WHERE id = $1;
