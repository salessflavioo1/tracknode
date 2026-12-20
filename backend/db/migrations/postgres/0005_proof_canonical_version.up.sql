-- Versão da canonização usada no hash de cada prova (decisão prova-v2-encadeada). Provas antigas ficam na versão 1,
-- que cobre só o evento; a versão 2 cobre também os dados do produto e o hash do evento anterior.
ALTER TABLE proofs ADD COLUMN canonical_version SMALLINT NOT NULL DEFAULT 1;
