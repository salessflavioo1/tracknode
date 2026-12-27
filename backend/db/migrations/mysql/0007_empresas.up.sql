-- Empresas e isolamento (decisão empresas-isoladas). Tudo o que já existe vai para a empresa inicial. O DEFAULT
-- mantém o código anterior a esta migration funcionando num rollback; o código novo sempre informa a empresa.
CREATE TABLE IF NOT EXISTS companies (
    id               VARCHAR(36)  NOT NULL PRIMARY KEY,
    name             VARCHAR(200) NOT NULL,
    active           BOOLEAN      NOT NULL DEFAULT TRUE,
    collection_label VARCHAR(40)  NOT NULL,
    item_label       VARCHAR(40)  NOT NULL,
    steps            TEXT         NOT NULL,
    created_at       DATETIME(6)  NOT NULL,
    updated_at       DATETIME(6)  NOT NULL,
    CONSTRAINT uq_companies_name UNIQUE (name)
) DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_bin;

INSERT IGNORE INTO companies (id, name, active, collection_label, item_label, steps, created_at, updated_at)
VALUES ('00000000-0000-4000-8000-000000000001', 'Empresa inicial', TRUE, 'Coleção', 'Item', '[]', UTC_TIMESTAMP(6), UTC_TIMESTAMP(6));

-- Nulo só na conta da plataforma, que não pertence a empresa nenhuma
ALTER TABLE users
    ADD COLUMN company_id VARCHAR(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NULL DEFAULT '00000000-0000-4000-8000-000000000001',
    ADD CONSTRAINT fk_users_company FOREIGN KEY (company_id) REFERENCES companies (id),
    DROP CONSTRAINT ck_users_role,
    ADD CONSTRAINT ck_users_role CHECK (role IN ('ADMIN', 'OPERATOR', 'AUDITOR', 'PLATFORM'));

ALTER TABLE products
    ADD COLUMN company_id VARCHAR(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT '00000000-0000-4000-8000-000000000001',
    ADD CONSTRAINT fk_products_company FOREIGN KEY (company_id) REFERENCES companies (id),
    ADD INDEX idx_products_company_created (company_id, created_at);
