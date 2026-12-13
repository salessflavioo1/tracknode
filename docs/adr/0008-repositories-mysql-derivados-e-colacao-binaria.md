# 0008. Repositories MySQL derivados do PostgreSQL e colação binária

- Status: aprovada (registro retroativo de decisão implementada; aprovada com o merge do PR #12 em 2026-12-13)
- Data: 2026-12-13

## Contexto
O ADR 0002 fixa `database/sql` nos quatro bancos com `sqlc` por dialeto. Manter dois arquivos de repository à mão por módulo gerava divergência, e MySQL/MariaDB comparam texto sem diferenciar maiúsculas por padrão, ao contrário do PostgreSQL.

## Decisão
1. **Editar só `repository_pg.go`.** `repository_mysql.go` é gerado por `backend/scripts/derive-mysql-repos.sh` (troca de pacote `dbgen`, nomes e `db.Postgres` → `db.MySQL`). O SQL de cada dialeto vive em `db/queries/<dialeto>/`.
2. **SQL que o `sqlc` não gera de forma portável** (ex.: `IN` de tamanho variável) é escrito à mão no `_pg.go` com `db.Rebind` e derivado para o MySQL pelo mesmo script; constantes compartilhadas ficam em `repository_common.go`, que não é derivado.
3. **Colação `utf8mb4_bin` no MySQL/MariaDB** (migration `mysql/0004_colacao_binaria`) para comparar texto como o PostgreSQL. Por isso `event.service` normaliza UUIDs para minúsculas.
4. **Migrations:** comentários não podem terminar em `;` (o divisor corta em `;` + quebra de linha).
5. **Testes de repository rodam nos quatro SGBDs** (`dbtest.Each`, `make db-up`).

## Consequências
- Adicionar módulo com persistência exige rodar o script e commitar os dois arquivos.
- Código derivado editado à mão é sobrescrito na próxima execução do script.
