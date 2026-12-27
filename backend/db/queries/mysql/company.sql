-- name: InsertCompany :exec
INSERT INTO companies (id, name, active, collection_label, item_label, steps, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetCompany :one
SELECT * FROM companies WHERE id = ?;

-- name: ListCompanies :many
SELECT * FROM companies ORDER BY name, id;

-- name: GetCompanyForUpdate :one
SELECT * FROM companies WHERE id = ? FOR UPDATE;

-- name: UpdateCompany :execrows
UPDATE companies SET name = sqlc.arg(name), active = sqlc.arg(active), collection_label = sqlc.arg(collection_label), item_label = sqlc.arg(item_label), steps = sqlc.arg(steps), updated_at = sqlc.arg(updated_at) WHERE id = sqlc.arg(id);
