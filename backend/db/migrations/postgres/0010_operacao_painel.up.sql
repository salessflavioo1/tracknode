-- Operação do painel (decisões empresas-isoladas e codigo-secreto): plural dos nomes de exibição e códigos secretos.
-- Só acréscimos: o código anterior continua funcionando num rollback.
ALTER TABLE companies
    ADD COLUMN collection_label_plural VARCHAR(40) NOT NULL DEFAULT 'Coleções',
    ADD COLUMN item_label_plural VARCHAR(40) NOT NULL DEFAULT 'Itens';

-- Um código por item; só o SHA-256 é guardado
CREATE TABLE item_codes (
    product_id VARCHAR(36) NOT NULL PRIMARY KEY REFERENCES products (id),
    code_hash  CHAR(64)    NOT NULL,
    issued_at  TIMESTAMPTZ NOT NULL
);
