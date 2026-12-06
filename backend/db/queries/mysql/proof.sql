-- name: InsertProof :exec
INSERT INTO proofs (event_id, hash, created_at) VALUES (?, ?, ?);

-- name: GetProof :one
SELECT * FROM proofs WHERE event_id = ?;

-- name: ListPendingProofs :many
SELECT * FROM proofs WHERE on_chain_tx_hash IS NULL ORDER BY created_at, event_id LIMIT ?;

-- name: MarkProofOnChain :execrows
UPDATE proofs SET on_chain_tx_hash = ?, on_chain_at = ? WHERE event_id = ? AND on_chain_tx_hash IS NULL;

-- name: CountProofs :one
SELECT COUNT(*) AS total, COUNT(on_chain_tx_hash) AS on_chain FROM proofs;
