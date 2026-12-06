-- name: InsertUser :exec
INSERT INTO users (id, email, password_hash, role, active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetUser :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: ListUsers :many
SELECT * FROM users ORDER BY email;

-- name: UpdateUser :execrows
UPDATE users SET password_hash = $1, role = $2, active = $3, updated_at = $4 WHERE id = $5;
