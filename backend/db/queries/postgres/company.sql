-- name: InsertCompany :exec
INSERT INTO companies (id, name, active, collection_label, item_label, steps, created_at, updated_at, collection_label_plural, item_label_plural) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: GetCompany :one
SELECT * FROM companies WHERE id = $1;

-- name: ListCompanies :many
SELECT * FROM companies ORDER BY name, id;

-- name: GetCompanyForUpdate :one
SELECT * FROM companies WHERE id = $1 FOR NO KEY UPDATE;

-- name: UpdateCompany :execrows
UPDATE companies SET name = sqlc.arg(name), active = sqlc.arg(active), collection_label = sqlc.arg(collection_label), item_label = sqlc.arg(item_label), steps = sqlc.arg(steps), collection_label_plural = sqlc.arg(collection_label_plural), item_label_plural = sqlc.arg(item_label_plural), updated_at = sqlc.arg(updated_at) WHERE id = sqlc.arg(id);
