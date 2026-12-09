-- name: InsertEvent :exec
INSERT INTO events (id, product_id, status, stage, location, description, occurred_at, recorded_at, latitude_e5, longitude_e5, accuracy_cm, client_event_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetEvent :one
SELECT * FROM events WHERE id = ?;

-- name: GetEventByClientEventID :one
SELECT * FROM events WHERE client_event_id = ?;

-- name: ListEventsByProduct :many
SELECT * FROM events WHERE product_id = ? ORDER BY occurred_at DESC, id DESC;
