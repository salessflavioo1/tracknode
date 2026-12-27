-- Emitir de novo troca o código: o anterior deixa de valer.
-- name: SaveItemCode :exec
INSERT INTO item_codes (product_id, code_hash, issued_at) VALUES ($1, $2, $3)
ON CONFLICT (product_id) DO UPDATE SET code_hash = EXCLUDED.code_hash, issued_at = EXCLUDED.issued_at;
