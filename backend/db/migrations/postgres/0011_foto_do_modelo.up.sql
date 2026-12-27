-- Foto do modelo (decisão foto-do-modelo): só o identificador do arquivo; NULL = sem foto. Não entra na prova.
-- Só acréscimo: o código anterior continua funcionando num rollback.
ALTER TABLE product_models ADD COLUMN photo_id VARCHAR(36) NULL;
