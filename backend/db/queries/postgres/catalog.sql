-- name: InsertCollection :exec
INSERT INTO collections (id, company_id, name, description, archived, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: InsertModel :exec
INSERT INTO product_models (id, company_id, collection_id, name, code, origin, description, edition_size, attributes, generated_count, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12);

-- name: InsertBatch :exec
INSERT INTO item_batches (id, company_id, model_id, first_serial, quantity, attributes, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetCollection :one
SELECT * FROM collections WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id);

-- name: GetCollectionForUpdate :one
SELECT * FROM collections WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id) FOR NO KEY UPDATE;

-- name: ListCollections :many
SELECT * FROM collections WHERE company_id = $1 ORDER BY created_at DESC, id DESC;

-- name: UpdateCollection :execrows
UPDATE collections SET name = sqlc.arg(name), description = sqlc.arg(description), archived = sqlc.arg(archived), updated_at = sqlc.arg(updated_at)
WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id);

-- Itens já gerados nos modelos da coleção: acima de zero, o nome dela está travado.
-- name: CountCollectionGenerated :one
SELECT COUNT(*) FROM product_models WHERE collection_id = $1 AND generated_count > 0;

-- name: GetModel :one
SELECT * FROM product_models WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id);

-- name: GetModelForUpdate :one
SELECT * FROM product_models WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id) FOR NO KEY UPDATE;

-- name: ListModels :many
SELECT * FROM product_models WHERE company_id = $1 ORDER BY created_at DESC, id DESC;

-- name: ListModelsByCollection :many
SELECT * FROM product_models WHERE company_id = sqlc.arg(company_id) AND collection_id = sqlc.arg(collection_id) ORDER BY created_at DESC, id DESC;

-- name: UpdateModel :execrows
UPDATE product_models SET name = sqlc.arg(name), code = sqlc.arg(code), origin = sqlc.arg(origin), description = sqlc.arg(description), edition_size = sqlc.arg(edition_size), attributes = sqlc.arg(attributes), generated_count = sqlc.arg(generated_count), updated_at = sqlc.arg(updated_at)
WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id);

-- name: GetBatch :one
SELECT * FROM item_batches WHERE id = $1;

-- A foto fica fora do UpdateModel: muda mesmo com o cadastro travado, porque não entra na prova.
-- name: SetModelPhoto :execrows
UPDATE product_models SET photo_id = sqlc.arg(photo_id), updated_at = sqlc.arg(updated_at)
WHERE company_id = sqlc.arg(company_id) AND id = sqlc.arg(id);
