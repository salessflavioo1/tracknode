CREATE TABLE users (
    id            VARCHAR(36)  NOT NULL PRIMARY KEY,
    email         VARCHAR(254) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role          VARCHAR(16)  NOT NULL,
    active        BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    DATETIME(6)  NOT NULL,
    updated_at    DATETIME(6)  NOT NULL,
    CONSTRAINT uq_users_email UNIQUE (email),
    CONSTRAINT ck_users_role CHECK (role IN ('ADMIN', 'OPERATOR', 'AUDITOR'))
) DEFAULT CHARSET = utf8mb4;

CREATE TABLE products (
    id             VARCHAR(36)  NOT NULL PRIMARY KEY,
    name           VARCHAR(200) NOT NULL,
    sku            VARCHAR(64)  NOT NULL,
    origin         VARCHAR(200) NULL,
    lot_code       VARCHAR(64)  NULL,
    description    TEXT         NULL,
    current_status VARCHAR(20)  NOT NULL,
    created_at     DATETIME(6)  NOT NULL,
    updated_at     DATETIME(6)  NOT NULL,
    CONSTRAINT uq_products_sku UNIQUE (sku),
    INDEX idx_products_lot_code (lot_code),
    INDEX idx_products_created_at (created_at)
) DEFAULT CHARSET = utf8mb4;

CREATE TABLE events (
    id              VARCHAR(36)  NOT NULL PRIMARY KEY,
    product_id      VARCHAR(36)  NOT NULL,
    status          VARCHAR(24)  NOT NULL,
    stage           VARCHAR(16)  NOT NULL,
    location        VARCHAR(200) NULL,
    description     TEXT         NULL,
    occurred_at     DATETIME(6)  NOT NULL,
    recorded_at     DATETIME(6)  NOT NULL,
    latitude_e5     BIGINT       NULL,
    longitude_e5    BIGINT       NULL,
    accuracy_cm     BIGINT       NULL,
    client_event_id VARCHAR(36)  NOT NULL,
    created_at      DATETIME(6)  NOT NULL,
    CONSTRAINT uq_events_client_event_id UNIQUE (client_event_id),
    CONSTRAINT fk_events_product FOREIGN KEY (product_id) REFERENCES products (id),
    INDEX idx_events_product_time (product_id, occurred_at)
) DEFAULT CHARSET = utf8mb4;

CREATE TABLE proofs (
    event_id         VARCHAR(36) NOT NULL PRIMARY KEY,
    hash             CHAR(64)    NOT NULL,
    created_at       DATETIME(6) NOT NULL,
    on_chain_tx_hash VARCHAR(66) NULL,
    on_chain_at      DATETIME(6) NULL,
    CONSTRAINT fk_proofs_event FOREIGN KEY (event_id) REFERENCES events (id),
    INDEX idx_proofs_pending (on_chain_tx_hash, created_at)
) DEFAULT CHARSET = utf8mb4;
