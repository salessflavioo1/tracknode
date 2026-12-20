-- name: InsertProduct :exec
INSERT INTO products (id, name, sku, origin, lot_code, description, current_status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: GetProduct :one
SELECT * FROM products WHERE id = $1;

-- name: GetProductBySKU :one
SELECT * FROM products WHERE sku = $1;

-- Paginação por cursor (created_at, id), mais recentes primeiro.
-- name: ListProducts :many
SELECT * FROM products ORDER BY created_at DESC, id DESC LIMIT sqlc.arg('limit');

-- name: ListProductsAfter :many
SELECT * FROM products
WHERE created_at < sqlc.arg(after_at) OR (created_at = sqlc.arg(after_at) AND id < sqlc.arg(after_id))
ORDER BY created_at DESC, id DESC LIMIT sqlc.arg('limit');

-- name: ListProductsByLot :many
SELECT * FROM products WHERE lot_code = sqlc.arg(lot) ORDER BY created_at DESC, id DESC LIMIT sqlc.arg('limit');

-- name: ListProductsByLotAfter :many
SELECT * FROM products
WHERE lot_code = sqlc.arg(lot) AND (created_at < sqlc.arg(after_at) OR (created_at = sqlc.arg(after_at) AND id < sqlc.arg(after_id)))
ORDER BY created_at DESC, id DESC LIMIT sqlc.arg('limit');

-- name: UpdateProductStatus :execrows
UPDATE products SET current_status = $1, updated_at = $2 WHERE id = $3;
