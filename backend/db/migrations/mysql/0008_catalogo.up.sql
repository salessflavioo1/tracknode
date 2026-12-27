-- Coleções, modelos e itens numerados (decisão itens-numerados). O item continua sendo a linha de products: guarda
-- uma cópia do que a prova v3 cobre, então conferir uma prova não depende das tabelas do catálogo
CREATE TABLE IF NOT EXISTS collections (
    id          VARCHAR(36)  NOT NULL PRIMARY KEY,
    company_id  VARCHAR(36)  NOT NULL,
    name        VARCHAR(200) NOT NULL,
    description TEXT         NULL,
    archived    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at  DATETIME(6)  NOT NULL,
    updated_at  DATETIME(6)  NOT NULL,
    CONSTRAINT uq_collections_company_name UNIQUE (company_id, name),
    CONSTRAINT fk_collections_company FOREIGN KEY (company_id) REFERENCES companies (id)
) DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_bin;

CREATE TABLE IF NOT EXISTS product_models (
    id              VARCHAR(36)  NOT NULL PRIMARY KEY,
    company_id      VARCHAR(36)  NOT NULL,
    collection_id   VARCHAR(36)  NOT NULL,
    name            VARCHAR(200) NOT NULL,
    code            VARCHAR(50)  NOT NULL,
    origin          VARCHAR(200) NULL,
    description     TEXT         NULL,
    edition_size    INT          NOT NULL DEFAULT 0,
    attributes      TEXT         NOT NULL,
    generated_count INT          NOT NULL DEFAULT 0,
    created_at      DATETIME(6)  NOT NULL,
    updated_at      DATETIME(6)  NOT NULL,
    CONSTRAINT uq_product_models_company_code UNIQUE (company_id, code),
    CONSTRAINT fk_product_models_company FOREIGN KEY (company_id) REFERENCES companies (id),
    CONSTRAINT fk_product_models_collection FOREIGN KEY (collection_id) REFERENCES collections (id)
) DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_bin;

-- O id é o clientBatchId do aparelho ou do painel: repetir o pedido não gera itens de novo
CREATE TABLE IF NOT EXISTS item_batches (
    id           VARCHAR(36) NOT NULL PRIMARY KEY,
    company_id   VARCHAR(36) NOT NULL,
    model_id     VARCHAR(36) NOT NULL,
    first_serial INT         NOT NULL,
    quantity     INT         NOT NULL,
    attributes   TEXT        NOT NULL,
    created_at   DATETIME(6) NOT NULL,
    CONSTRAINT fk_item_batches_company FOREIGN KEY (company_id) REFERENCES companies (id),
    CONSTRAINT fk_item_batches_model FOREIGN KEY (model_id) REFERENCES product_models (id)
) DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_bin;

ALTER TABLE products
    ADD COLUMN model_id        VARCHAR(36) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NULL,
    ADD COLUMN collection_name VARCHAR(200) NULL,
    ADD COLUMN model_code      VARCHAR(50)  NULL,
    ADD COLUMN serial_number   INT          NOT NULL DEFAULT 0,
    ADD COLUMN edition_size    INT          NOT NULL DEFAULT 0,
    ADD COLUMN attributes      TEXT         NULL,
    ADD CONSTRAINT fk_products_model FOREIGN KEY (model_id) REFERENCES product_models (id),
    ADD CONSTRAINT uq_products_model_serial UNIQUE (model_id, serial_number);
