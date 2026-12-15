-- Contrato em que cada prova foi registrada (provas antigas ficam NULL: o adaptador procura no atual e nos legados)
-- e adiamento por prova do reenviador. Um único ALTER: no MySQL o DDL confirma sozinho e não pode ficar pela metade
ALTER TABLE proofs
    ADD COLUMN on_chain_contract VARCHAR(42) NULL,
    ADD COLUMN on_chain_attempts INT         NOT NULL DEFAULT 0,
    ADD COLUMN on_chain_next_at  DATETIME(6) NULL;
