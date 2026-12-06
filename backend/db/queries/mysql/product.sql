-- name: InsertProduct :exec
INSERT INTO products (id, name, sku, origin, lot_code, description, current_status, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetProduct :one
SELECT * FROM products WHERE id = ?;

-- name: GetProductBySKU :one
SELECT * FROM products WHERE sku = ?;

-- name: ListProducts :many
SELECT * FROM products ORDER BY created_at DESC, id DESC;

-- name: ListProductsByLot :many
SELECT * FROM products WHERE lot_code = ? ORDER BY created_at DESC, id DESC;

-- name: UpdateProductStatus :execrows
UPDATE products SET current_status = ?, updated_at = ? WHERE id = ?;
