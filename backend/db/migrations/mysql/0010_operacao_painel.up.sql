-- Operação do painel (decisões empresas-isoladas e codigo-secreto): plural dos nomes de exibição e códigos secretos.
-- Só acréscimos: o código anterior continua funcionando num rollback.
-- Um código por item; só o SHA-256 é guardado. Sem COLLATE: products.id ficou com a ordenação padrão do servidor (0001),
-- e a chave estrangeira exige a mesma
CREATE TABLE IF NOT EXISTS item_codes (
    product_id VARCHAR(36) NOT NULL PRIMARY KEY,
    code_hash  CHAR(64)    NOT NULL,
    issued_at  DATETIME(6) NOT NULL,
    CONSTRAINT fk_item_codes_product FOREIGN KEY (product_id) REFERENCES products (id)
) DEFAULT CHARSET = utf8mb4;

ALTER TABLE companies
    ADD COLUMN collection_label_plural VARCHAR(40) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT 'Coleções',
    ADD COLUMN item_label_plural VARCHAR(40) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT 'Itens';
