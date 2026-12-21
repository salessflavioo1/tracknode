-- name: InsertEvent :exec
INSERT INTO events (id, product_id, status, stage, location, description, occurred_at, recorded_at, latitude_e5, longitude_e5, accuracy_cm, client_event_id, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: GetEvent :one
SELECT * FROM events WHERE id = $1;

-- name: GetEventByClientEventID :one
SELECT * FROM events WHERE client_event_id = $1;

-- name: ListEventsByProduct :many
SELECT * FROM events WHERE product_id = $1 ORDER BY occurred_at DESC, id DESC;

-- Último evento do produto com leitura travada, dentro da transação de criação (READ COMMITTED em
-- todo banco): o elo da corrente de provas aponta para o último evento confirmado (decisão prova-v2-encadeada).
-- name: LatestEventByProductForUpdate :one
SELECT * FROM events WHERE product_id = $1 ORDER BY occurred_at DESC, id DESC LIMIT 1 FOR UPDATE;

-- Paginação por cursor (occurred_at, id), mais recente primeiro.
-- name: ListEventsByProductFirst :many
SELECT * FROM events WHERE product_id = sqlc.arg(product_id)
ORDER BY occurred_at DESC, id DESC LIMIT sqlc.arg('limit');

-- name: ListEventsByProductAfter :many
SELECT * FROM events
WHERE product_id = sqlc.arg(product_id)
  AND (occurred_at < sqlc.arg(after_at) OR (occurred_at = sqlc.arg(after_at) AND id < sqlc.arg(after_id)))
ORDER BY occurred_at DESC, id DESC LIMIT sqlc.arg('limit');
