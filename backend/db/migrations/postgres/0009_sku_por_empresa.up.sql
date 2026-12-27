-- O código do item (SKU) passa a ser único por empresa: com a unicidade global, uma empresa saberia, pelo conflito,
-- que outra usa o mesmo código
ALTER TABLE products
    DROP CONSTRAINT products_sku_key,
    ADD CONSTRAINT uq_products_company_sku UNIQUE (company_id, sku);
