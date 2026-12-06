-- name: InsertProof :exec
INSERT INTO proofs (event_id, hash, created_at) VALUES ($1, $2, $3);

-- name: GetProof :one
SELECT * FROM proofs WHERE event_id = $1;

-- name: ListPendingProofs :many
SELECT * FROM proofs WHERE on_chain_tx_hash IS NULL ORDER BY created_at, event_id LIMIT $1;

-- name: MarkProofOnChain :execrows
UPDATE proofs SET on_chain_tx_hash = $1, on_chain_at = $2 WHERE event_id = $3 AND on_chain_tx_hash IS NULL;

-- name: CountProofs :one
SELECT COUNT(*) AS total, COUNT(on_chain_tx_hash) AS on_chain FROM proofs;
