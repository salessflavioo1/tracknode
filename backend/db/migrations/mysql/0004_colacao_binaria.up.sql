-- Comparação binária, igual à do PostgreSQL. O padrão (MySQL 8: utf8mb4_0900_ai_ci; MariaDB 11.8:
-- utf8mb4_uca1400_ai_ci) ignora maiúsculas e acentos e dava unicidade e busca diferentes de um banco para o outro.
-- Identificadores de negócio passam a ser binários; o padrão de cada tabela também, para colunas futuras.
-- Colunas de chave estrangeira ficam como estão (mudá-las exige mexer nos dois lados da FK; erro 3780).
-- Um ALTER por tabela: reaplicar é seguro se a migration parar no meio
ALTER TABLE products
    MODIFY sku      VARCHAR(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,
    MODIFY lot_code VARCHAR(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NULL,
    DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;

ALTER TABLE events
    MODIFY client_event_id VARCHAR(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,
    DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;

ALTER TABLE users DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;

ALTER TABLE proofs DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;

ALTER TABLE refresh_tokens DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;

-- clientEventId passa a ser normalizado em minúsculas pelo serviço; linhas antigas acompanham
UPDATE events SET client_event_id = LOWER(client_event_id) WHERE client_event_id <> LOWER(client_event_id);
