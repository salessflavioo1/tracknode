# 0002. Persistência: `database/sql` nos quatro bancos, sqlc por dialeto, transação por contexto

- Status: aprovada (aprovação escrita do responsável na conversa de 2026-12-05)
- Data: 2026-12-05

## Contexto
O AGENTS.md pede `sqlc` + `pgx` para PostgreSQL e `database/sql` + driver MySQL para MySQL/MariaDB. O módulo `event` precisa gravar evento, prova e novo status do produto na mesma transação, atravessando três módulos sem que um importe o outro. Isso exige uma transação que os repositories de módulos diferentes compartilhem.

## Opções consideradas
1. **`pgxpool` no PostgreSQL e `database/sql` no MySQL.** Segue o texto do AGENTS.md ao pé da letra. Custo: dois tipos de transação (`pgx.Tx` e `*sql.Tx`), e a porta de transação do `service` teria de esconder as duas.
2. **`database/sql` nos quatro bancos, com `pgx` via `pgx/v5/stdlib` no PostgreSQL.** O driver continua sendo o pgx. O sqlc gera com `sql_package: database/sql` nos dois dialetos, e uma única porta de transação serve a todos. Custo: perde recursos exclusivos do `pgxpool` (COPY, LISTEN/NOTIFY), que o projeto não usa.
3. **Transação passada explicitamente como parâmetro de cada método.** Sem estado oculto. Custo: o `service` passaria a conhecer `*sql.Tx`, quebrando o isolamento de SGBD.

## Decisão
Opção 2. Um `platform/db.Manager` guarda a transação no `context.Context`; os repositories pedem o executor ao `Manager` e usam o código gerado pelo sqlc do seu dialeto (`dbgen/pg` e `dbgen/mysql`). O `service` só conhece uma porta `WithinTx(ctx, fn)`.

## Consequências
- Uma única implementação de transação e de migrations para os quatro bancos.
- O AGENTS.md deve passar a dizer "pgx via `database/sql`" no PostgreSQL. Isso depende da aprovação deste ADR.
- Código gerado do sqlc fica em `internal/platform/dbgen/` e só os `repository_*.go` o importam.
- Sem `pgxpool`, ajustes de pool usam `sql.DB.SetMaxOpenConns` e afins.
