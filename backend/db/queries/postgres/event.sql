-- name: InsertEvent :exec
INSERT INTO events (id, product_id, status, stage, location, description, occurred_at, recorded_at, latitude_e5, longitude_e5, accuracy_cm, client_event_id, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13);

-- name: GetEvent :one
SELECT * FROM events WHERE id = $1;

-- name: GetEventByClientEventID :one
SELECT * FROM events WHERE client_event_id = $1;

-- name: ListEventsByProduct :many
SELECT * FROM events WHERE product_id = $1 ORDER BY occurred_at DESC, id DESC;
