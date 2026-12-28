-- Contas de cliente e posse dos itens (decisões contas-de-cliente e posse-dos-itens). Só acréscimos: o código anterior
-- continua funcionando num rollback, mas deixa de fora as contas CUSTOMER.
ALTER TABLE users DROP CONSTRAINT ck_users_role;
ALTER TABLE users ADD CONSTRAINT ck_users_role CHECK (role IN ('ADMIN', 'OPERATOR', 'AUDITOR', 'PLATFORM', 'CUSTOMER'));
-- Quando o cliente aceitou a política de privacidade; nulo nas contas de equipe
ALTER TABLE users ADD COLUMN privacy_accepted_at TIMESTAMPTZ NULL;

-- Código de 6 números enviado por e-mail. Existe também para e-mail sem conta, para a resposta não revelar quem tem
CREATE TABLE email_codes (
    email        VARCHAR(254) NOT NULL,
    purpose      VARCHAR(16)  NOT NULL,
    code_hash    CHAR(64)     NOT NULL,
    attempts     INT          NOT NULL,
    sent_at      TIMESTAMPTZ  NOT NULL,
    expires_at   TIMESTAMPTZ  NOT NULL,
    window_start TIMESTAMPTZ  NOT NULL,
    window_sends INT          NOT NULL,
    PRIMARY KEY (email, purpose)
);
CREATE INDEX idx_email_codes_window ON email_codes (window_start);

-- Dono atual de cada item. Não há histórico de donos: a linha do tempo diz só que a posse mudou
CREATE TABLE item_owners (
    product_id VARCHAR(36) NOT NULL PRIMARY KEY REFERENCES products (id),
    user_id    VARCHAR(36) NOT NULL REFERENCES users (id),
    since      TIMESTAMPTZ NOT NULL,
    notice     VARCHAR(8)  NULL CHECK (notice IN ('LOST', 'STOLEN')),
    notice_at  TIMESTAMPTZ NULL
);
CREATE INDEX idx_item_owners_user ON item_owners (user_id, since);

-- Convite de transferência em aberto, um por item; some com a posse de quem o criou
CREATE TABLE item_transfers (
    product_id VARCHAR(36) NOT NULL PRIMARY KEY REFERENCES item_owners (product_id) ON DELETE CASCADE,
    code_hash  CHAR(64)    NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL
);
