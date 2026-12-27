-- Empresas e isolamento (decisão empresas-isoladas). Tudo o que já existe vai para a empresa inicial. O DEFAULT
-- mantém o código anterior a esta migration funcionando num rollback; o código novo sempre informa a empresa.
CREATE TABLE companies (
    id               VARCHAR(36)  PRIMARY KEY,
    name             VARCHAR(200) NOT NULL UNIQUE,
    active           BOOLEAN      NOT NULL DEFAULT TRUE,
    collection_label VARCHAR(40)  NOT NULL,
    item_label       VARCHAR(40)  NOT NULL,
    steps            TEXT         NOT NULL,
    created_at       TIMESTAMPTZ  NOT NULL,
    updated_at       TIMESTAMPTZ  NOT NULL
);

INSERT INTO companies (id, name, active, collection_label, item_label, steps, created_at, updated_at)
VALUES ('00000000-0000-4000-8000-000000000001', 'Empresa inicial', TRUE, 'Coleção', 'Item', '[]', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Nulo só na conta da plataforma, que não pertence a empresa nenhuma
ALTER TABLE users ADD COLUMN company_id VARCHAR(36) DEFAULT '00000000-0000-4000-8000-000000000001' REFERENCES companies (id);
ALTER TABLE users DROP CONSTRAINT users_role_check;
ALTER TABLE users ADD CONSTRAINT ck_users_role CHECK (role IN ('ADMIN', 'OPERATOR', 'AUDITOR', 'PLATFORM'));
CREATE INDEX idx_users_company ON users (company_id);

ALTER TABLE products ADD COLUMN company_id VARCHAR(36) NOT NULL DEFAULT '00000000-0000-4000-8000-000000000001' REFERENCES companies (id);
CREATE INDEX idx_products_company_created ON products (company_id, created_at);
