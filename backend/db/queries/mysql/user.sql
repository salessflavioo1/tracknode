-- name: InsertUser :exec
INSERT INTO users (id, email, password_hash, role, active, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: GetUser :one
SELECT * FROM users WHERE id = ?;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = ?;

-- name: ListUsers :many
SELECT * FROM users ORDER BY email;

-- name: GetUserForUpdate :one
SELECT * FROM users WHERE id = ? FOR UPDATE;

-- name: LockActiveAdmins :many
SELECT id FROM users WHERE role = 'ADMIN' AND active = TRUE ORDER BY id FOR UPDATE;

-- name: UpdateUser :execrows
UPDATE users SET password_hash = ?, role = ?, active = ?, updated_at = ? WHERE id = ?;
