-- name: InsertProduct :exec
INSERT INTO products (id, name, sku, origin, lot_code, description, current_status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetProduct :one
SELECT * FROM products WHERE id = ?;

-- name: GetProductBySKU :one
SELECT * FROM products WHERE sku = ?;

-- Paginação por cursor (created_at, id), mais recentes primeiro.
-- name: ListProducts :many
SELECT * FROM products ORDER BY created_at DESC, id DESC LIMIT ?;

-- name: ListProductsAfter :many
SELECT * FROM products
WHERE created_at < sqlc.arg(after_at) OR (created_at = sqlc.arg(after_at) AND id < sqlc.arg(after_id))
ORDER BY created_at DESC, id DESC LIMIT ?;

-- name: ListProductsByLot :many
SELECT * FROM products WHERE lot_code = sqlc.arg(lot) ORDER BY created_at DESC, id DESC LIMIT ?;

-- name: ListProductsByLotAfter :many
SELECT * FROM products
WHERE lot_code = sqlc.arg(lot) AND (created_at < sqlc.arg(after_at) OR (created_at = sqlc.arg(after_at) AND id < sqlc.arg(after_id)))
ORDER BY created_at DESC, id DESC LIMIT ?;

-- name: UpdateProductStatus :execrows
UPDATE products SET current_status = ?, updated_at = ? WHERE id = ?;
