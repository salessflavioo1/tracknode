-- Hash da prova anterior do mesmo produto (o mesmo prevHash da forma canônica v2), para o registro on-chain
-- marcar a anterior como tendo sucessora (decisão sucessora-no-proofregistry). Nulo no primeiro evento e nas provas anteriores a esta migration.
ALTER TABLE proofs ADD COLUMN prev_hash CHAR(64) NULL;
