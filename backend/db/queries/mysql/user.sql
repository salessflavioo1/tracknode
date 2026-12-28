-- name: InsertUser :exec
INSERT INTO users (id, company_id, email, password_hash, role, active, created_at, updated_at, privacy_accepted_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetUser :one
SELECT * FROM users WHERE id = ?;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = ?;

-- name: ListUsers :many
SELECT * FROM users WHERE company_id = ? ORDER BY email;

-- name: GetUserForUpdate :one
SELECT * FROM users WHERE id = ? FOR UPDATE;

-- name: LockActiveAdmins :many
SELECT id FROM users WHERE company_id = ? AND role = 'ADMIN' AND active = TRUE ORDER BY id FOR UPDATE;

-- name: UpdateUser :execrows
UPDATE users SET password_hash = ?, role = ?, active = ?, updated_at = ? WHERE id = ?;

-- name: DeleteUser :execrows
DELETE FROM users WHERE id = ?;
