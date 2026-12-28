-- Códigos de 6 números do cadastro e da troca de senha (decisão contas-de-cliente).
-- name: GetEmailCodeForUpdate :one
SELECT * FROM email_codes WHERE email = ? AND purpose = ? FOR UPDATE;

-- name: InsertEmailCode :exec
INSERT INTO email_codes (email, purpose, code_hash, attempts, sent_at, expires_at, window_start, window_sends) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateEmailCode :exec
UPDATE email_codes SET code_hash = ?, attempts = ?, sent_at = ?, expires_at = ?, window_start = ?, window_sends = ? WHERE email = ? AND purpose = ?;

-- name: DeleteEmailCodes :exec
DELETE FROM email_codes WHERE email = ?;

-- name: DeleteOldEmailCodes :exec
DELETE FROM email_codes WHERE window_start < ?;
