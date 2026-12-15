-- Contrato em que cada prova foi registrada (provas antigas ficam NULL: o adaptador procura no atual e nos legados)
-- e adiamento por prova do reenviador, para uma prova problemática não travar a fila inteira.
ALTER TABLE proofs
    ADD COLUMN on_chain_contract VARCHAR(42),
    ADD COLUMN on_chain_attempts INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN on_chain_next_at  TIMESTAMPTZ;
