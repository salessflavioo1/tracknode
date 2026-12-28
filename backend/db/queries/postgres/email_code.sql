-- Códigos de 6 números do cadastro e da troca de senha (decisão contas-de-cliente).
-- name: GetEmailCodeForUpdate :one
SELECT * FROM email_codes WHERE email = $1 AND purpose = $2 FOR UPDATE;

-- name: InsertEmailCode :exec
INSERT INTO email_codes (email, purpose, code_hash, attempts, sent_at, expires_at, window_start, window_sends) VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: UpdateEmailCode :exec
UPDATE email_codes SET code_hash = $1, attempts = $2, sent_at = $3, expires_at = $4, window_start = $5, window_sends = $6 WHERE email = $7 AND purpose = $8;

-- name: DeleteEmailCodes :exec
DELETE FROM email_codes WHERE email = $1;

-- name: DeleteOldEmailCodes :exec
DELETE FROM email_codes WHERE window_start < $1;
