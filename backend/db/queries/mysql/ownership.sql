-- Emitir de novo troca o código: o anterior deixa de valer.
-- name: SaveItemCode :exec
INSERT INTO item_codes (product_id, code_hash, issued_at) VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE code_hash = VALUES(code_hash), issued_at = VALUES(issued_at);

-- name: GetItemCode :one
SELECT code_hash FROM item_codes WHERE product_id = ?;

-- name: DeleteItemCode :exec
DELETE FROM item_codes WHERE product_id = ?;

-- name: GetOwnedItem :one
SELECT o.product_id, o.user_id, o.since, o.notice, o.notice_at, t.expires_at AS transfer_expires_at
FROM item_owners o LEFT JOIN item_transfers t ON t.product_id = o.product_id
WHERE o.product_id = ?;

-- name: ListOwnedItems :many
SELECT o.product_id, o.user_id, o.since, o.notice, o.notice_at, t.expires_at AS transfer_expires_at
FROM item_owners o LEFT JOIN item_transfers t ON t.product_id = o.product_id
WHERE o.user_id = ? ORDER BY o.since DESC, o.product_id;

-- name: InsertItemOwner :exec
INSERT INTO item_owners (product_id, user_id, since) VALUES (?, ?, ?);

-- Ao mudar de dono, o aviso do anterior não acompanha o item.
-- name: MoveItemOwner :execrows
UPDATE item_owners SET user_id = ?, since = ?, notice = NULL, notice_at = NULL WHERE product_id = ?;

-- name: SetItemNotice :exec
UPDATE item_owners SET notice = ?, notice_at = ? WHERE product_id = ?;

-- name: DeleteItemOwner :exec
DELETE FROM item_owners WHERE product_id = ?;

-- name: DeleteUserItems :exec
DELETE FROM item_owners WHERE user_id = ?;

-- Um convite por item: criar outro troca o anterior.
-- name: SaveItemTransfer :exec
INSERT INTO item_transfers (product_id, code_hash, expires_at) VALUES (?, ?, ?)
ON DUPLICATE KEY UPDATE code_hash = VALUES(code_hash), expires_at = VALUES(expires_at);

-- name: GetItemTransferByHash :one
SELECT * FROM item_transfers WHERE code_hash = ?;

-- name: DeleteItemTransfer :exec
DELETE FROM item_transfers WHERE product_id = ?;
