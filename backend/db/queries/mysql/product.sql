-- name: InsertProduct :exec
INSERT INTO products (id, company_id, name, sku, origin, lot_code, description, current_status, created_at, updated_at, model_id, collection_name, model_code, serial_number, edition_size, attributes) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- Sem filtro de empresa: só a verificação pública e o cadastro lido na transação do evento usam.
-- name: GetProduct :one
SELECT * FROM products WHERE id = ?;

-- Trava o item até o fim da transação: é o que põe em fila as mudanças de posse e as etapas do mesmo item.
-- name: GetProductForUpdate :one
SELECT * FROM products WHERE id = ? FOR UPDATE;

-- name: GetCompanyProduct :one
SELECT * FROM products WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id);

-- name: GetProductBySKU :one
SELECT * FROM products WHERE company_id = sqlc.arg(company_id) AND sku = sqlc.arg(sku);

-- Itens de um lote de geração, na ordem dos números.
-- name: ListProductsBySerial :many
SELECT * FROM products
WHERE company_id = sqlc.arg(company_id) AND model_id = sqlc.arg(model_id) AND serial_number >= sqlc.arg(first_serial) AND serial_number <= sqlc.arg(last_serial)
ORDER BY serial_number;

-- Paginação por cursor (created_at, id), mais recentes primeiro. Toda lista é de uma empresa.
-- name: ListProducts :many
SELECT * FROM products WHERE company_id = sqlc.arg(company_id) ORDER BY created_at DESC, id DESC LIMIT ?;

-- name: ListProductsAfter :many
SELECT * FROM products
WHERE company_id = sqlc.arg(company_id) AND (created_at < sqlc.arg(after_at) OR (created_at = sqlc.arg(after_at) AND id < sqlc.arg(after_id)))
ORDER BY created_at DESC, id DESC LIMIT ?;

-- name: ListProductsByLot :many
SELECT * FROM products WHERE company_id = sqlc.arg(company_id) AND lot_code = sqlc.arg(lot) ORDER BY created_at DESC, id DESC LIMIT ?;

-- name: ListProductsByLotAfter :many
SELECT * FROM products
WHERE company_id = sqlc.arg(company_id) AND lot_code = sqlc.arg(lot) AND (created_at < sqlc.arg(after_at) OR (created_at = sqlc.arg(after_at) AND id < sqlc.arg(after_id)))
ORDER BY created_at DESC, id DESC LIMIT ?;

-- name: ListProductsByModel :many
SELECT * FROM products WHERE company_id = sqlc.arg(company_id) AND model_id = sqlc.arg(model_id) ORDER BY created_at DESC, id DESC LIMIT ?;

-- name: ListProductsByModelAfter :many
SELECT * FROM products
WHERE company_id = sqlc.arg(company_id) AND model_id = sqlc.arg(model_id) AND (created_at < sqlc.arg(after_at) OR (created_at = sqlc.arg(after_at) AND id < sqlc.arg(after_id)))
ORDER BY created_at DESC, id DESC LIMIT ?;

-- name: UpdateProductStatus :execrows
UPDATE products SET current_status = sqlc.arg(current_status), updated_at = sqlc.arg(updated_at) WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id);

-- products.name usa a ordenação do servidor, que ignora acentos: o COLLATE dá o mesmo resultado do PostgreSQL.
-- Busca do painel: filtro nulo (ou status vazio) não filtra. A primeira página usa um cursor no futuro.
-- name: SearchProducts :many
SELECT * FROM products
WHERE company_id = sqlc.arg(company_id)
  AND (sqlc.arg(model_id) IS NULL OR model_id = sqlc.arg(model_id))
  AND (sqlc.arg(collection_name) IS NULL OR collection_name = sqlc.arg(collection_name))
  AND (sqlc.arg(lot) IS NULL OR lot_code = sqlc.arg(lot))
  AND (sqlc.arg(status) = '' OR current_status = sqlc.arg(status))
  AND (LOWER(sku) LIKE sqlc.arg(pattern) OR LOWER(name) COLLATE utf8mb4_bin LIKE sqlc.arg(pattern))
  AND (created_at < sqlc.arg(after_at) OR (created_at = sqlc.arg(after_at) AND id < sqlc.arg(after_id)))
ORDER BY created_at DESC, id DESC LIMIT ?;

-- name: CountProductsByStatus :many
SELECT current_status, COUNT(*) AS total FROM products
WHERE company_id = sqlc.arg(company_id)
  AND (sqlc.arg(model_id) IS NULL OR model_id = sqlc.arg(model_id))
  AND (sqlc.arg(collection_name) IS NULL OR collection_name = sqlc.arg(collection_name))
  AND (sqlc.arg(lot) IS NULL OR lot_code = sqlc.arg(lot))
  AND (sqlc.arg(status) = '' OR current_status = sqlc.arg(status))
  AND (LOWER(sku) LIKE sqlc.arg(pattern) OR LOWER(name) COLLATE utf8mb4_bin LIKE sqlc.arg(pattern))
GROUP BY current_status;
