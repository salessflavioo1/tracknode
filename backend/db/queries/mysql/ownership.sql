-- Emitir de novo troca o código: o anterior deixa de valer.
-- name: SaveItemCode :exec
INSERT INTO item_codes (product_id, code_hash, issued_at) VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE code_hash = VALUES(code_hash), issued_at = VALUES(issued_at);
