CREATE TABLE users (
    id            VARCHAR(36)  PRIMARY KEY,
    email         VARCHAR(254) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role          VARCHAR(16)  NOT NULL CHECK (role IN ('ADMIN', 'OPERATOR', 'AUDITOR')),
    active        BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL,
    updated_at    TIMESTAMPTZ  NOT NULL
);

CREATE TABLE products (
    id             VARCHAR(36)  PRIMARY KEY,
    name           VARCHAR(200) NOT NULL,
    sku            VARCHAR(64)  NOT NULL UNIQUE,
    origin         VARCHAR(200),
    lot_code       VARCHAR(64),
    description    TEXT,
    current_status VARCHAR(20)  NOT NULL,
    created_at     TIMESTAMPTZ  NOT NULL,
    updated_at     TIMESTAMPTZ  NOT NULL
);
CREATE INDEX idx_products_lot_code ON products (lot_code);
CREATE INDEX idx_products_created_at ON products (created_at);

CREATE TABLE events (
    id              VARCHAR(36)  PRIMARY KEY,
    product_id      VARCHAR(36)  NOT NULL REFERENCES products (id),
    status          VARCHAR(24)  NOT NULL,
    stage           VARCHAR(16)  NOT NULL,
    location        VARCHAR(200),
    description     TEXT,
    occurred_at     TIMESTAMPTZ  NOT NULL,
    recorded_at     TIMESTAMPTZ  NOT NULL,
    latitude_e5     BIGINT,
    longitude_e5    BIGINT,
    accuracy_cm     BIGINT,
    client_event_id VARCHAR(36)  NOT NULL UNIQUE,
    created_at      TIMESTAMPTZ  NOT NULL
);
CREATE INDEX idx_events_product_time ON events (product_id, occurred_at);

CREATE TABLE proofs (
    event_id         VARCHAR(36) PRIMARY KEY REFERENCES events (id),
    hash             CHAR(64)    NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL,
    on_chain_tx_hash VARCHAR(66),
    on_chain_at      TIMESTAMPTZ
);
CREATE INDEX idx_proofs_pending ON proofs (on_chain_tx_hash, created_at);
