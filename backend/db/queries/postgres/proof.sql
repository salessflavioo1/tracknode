-- name: InsertProof :exec
INSERT INTO proofs (event_id, hash, created_at, canonical_version, prev_hash) VALUES ($1, $2, $3, $4, $5);

-- name: GetProof :one
SELECT * FROM proofs WHERE event_id = $1;

-- name: ListPendingProofs :many
SELECT * FROM proofs
WHERE on_chain_tx_hash IS NULL AND (on_chain_next_at IS NULL OR on_chain_next_at <= $1)
ORDER BY created_at, event_id LIMIT $2;

-- name: MarkProofOnChain :execrows
UPDATE proofs SET on_chain_tx_hash = $1, on_chain_contract = $2, on_chain_at = $3, on_chain_next_at = NULL
WHERE event_id = $4 AND on_chain_tx_hash IS NULL;

-- name: DeferProofRetry :execrows
UPDATE proofs SET on_chain_attempts = on_chain_attempts + 1, on_chain_next_at = $1
WHERE event_id = $2 AND on_chain_tx_hash IS NULL;

-- Só as provas dos itens da empresa.
-- name: CountProofs :one
SELECT COUNT(*) AS total, COUNT(pr.on_chain_tx_hash) AS on_chain
FROM proofs pr JOIN events e ON e.id = pr.event_id JOIN products p ON p.id = e.product_id
WHERE p.company_id = $1;
