-- Contas de cliente e posse dos itens (decisões contas-de-cliente e posse-dos-itens). Só acréscimos: o código anterior
-- continua funcionando num rollback, mas deixa de fora as contas CUSTOMER.
-- Código de 6 números enviado por e-mail. Existe também para e-mail sem conta, para a resposta não revelar quem tem
CREATE TABLE IF NOT EXISTS email_codes (
    email        VARCHAR(254) NOT NULL,
    purpose      VARCHAR(16)  NOT NULL,
    code_hash    CHAR(64)     NOT NULL,
    attempts     INT          NOT NULL,
    sent_at      DATETIME(6)  NOT NULL,
    expires_at   DATETIME(6)  NOT NULL,
    window_start DATETIME(6)  NOT NULL,
    window_sends INT          NOT NULL,
    PRIMARY KEY (email, purpose),
    INDEX idx_email_codes_window (window_start)
) DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_bin;

-- Dono atual de cada item. Não há histórico de donos: a linha do tempo diz só que a posse mudou. Sem COLLATE, como em
-- item_codes: as chaves estrangeiras exigem a mesma ordenação de products.id e users.id
CREATE TABLE IF NOT EXISTS item_owners (
    product_id VARCHAR(36) NOT NULL PRIMARY KEY,
    user_id    VARCHAR(36) NOT NULL,
    since      DATETIME(6) NOT NULL,
    notice     VARCHAR(8)  NULL,
    notice_at  DATETIME(6) NULL,
    CONSTRAINT ck_item_owners_notice CHECK (notice IN ('LOST', 'STOLEN')),
    CONSTRAINT fk_item_owners_product FOREIGN KEY (product_id) REFERENCES products (id),
    CONSTRAINT fk_item_owners_user FOREIGN KEY (user_id) REFERENCES users (id),
    INDEX idx_item_owners_user (user_id, since)
) DEFAULT CHARSET = utf8mb4;

-- Convite de transferência em aberto, um por item; some com a posse de quem o criou
CREATE TABLE IF NOT EXISTS item_transfers (
    product_id VARCHAR(36) NOT NULL PRIMARY KEY,
    code_hash  CHAR(64)    NOT NULL,
    expires_at DATETIME(6) NOT NULL,
    CONSTRAINT uq_item_transfers_hash UNIQUE (code_hash),
    CONSTRAINT fk_item_transfers_owner FOREIGN KEY (product_id) REFERENCES item_owners (product_id) ON DELETE CASCADE
) DEFAULT CHARSET = utf8mb4;

-- privacy_accepted_at: quando o cliente aceitou a política de privacidade; nulo nas contas de equipe
-- E-mail binário, como no PostgreSQL: ignorando acentos, a troca de senha pedida para um endereço parecido acharia a
-- conta de outra pessoa
ALTER TABLE users
    MODIFY email VARCHAR(254) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,
    ADD COLUMN privacy_accepted_at DATETIME(6) NULL,
    DROP CONSTRAINT ck_users_role,
    ADD CONSTRAINT ck_users_role CHECK (role IN ('ADMIN', 'OPERATOR', 'AUDITOR', 'PLATFORM', 'CUSTOMER'));
