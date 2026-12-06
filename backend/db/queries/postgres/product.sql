-- name: InsertProduct :exec
INSERT INTO products (id, name, sku, origin, lot_code, description, current_status, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: GetProduct :one
SELECT * FROM products WHERE id = $1;

-- name: GetProductBySKU :one
SELECT * FROM products WHERE sku = $1;

-- name: ListProducts :many
SELECT * FROM products ORDER BY created_at DESC, id DESC;

-- name: ListProductsByLot :many
SELECT * FROM products WHERE lot_code = $1 ORDER BY created_at DESC, id DESC;

-- name: UpdateProductStatus :execrows
UPDATE products SET current_status = $1, updated_at = $2 WHERE id = $3;
