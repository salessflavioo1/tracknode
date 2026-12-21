---
name: go-idiomatico
description: Go imperativo com net/http e persistência multi-SGBD (PostgreSQL com sqlc/pgx, MySQL 8.0/LTS e MariaDB LTS), com tratamento de erros, datas UTC e transações. Use antes de criar ou editar qualquer .go, .sql ou configuração do sqlc em backend/ (handler, service, repository, migration, query, modelo e os testes deles), mesmo numa mudança pequena.
---

# Go e persistência multi-SGBD no TrackNode

Camadas, fronteiras e invariantes estão no `AGENTS.md`; o detalhe de cada módulo, em `docs/arquitetura.md`. Aqui fica só o que se aplica ao escrever o código.

## Erros e HTTP
- Erros de domínio são sentinelas no `model.go` do módulo (`ErrNotFound`, `ErrConflict`...); erro de infraestrutura sobe com `fmt.Errorf("...: %w", err)`.
- O `handler` traduz com `errors.Is`/`errors.As` para o status (`404`, `409`, `422`, `500`) no envelope JSON de `docs/api.md`, sem expor SQL.
- Rotas com o padrão do `ServeMux` do Go 1.22+ (`"POST /api/v1/recursos"`). O limite de corpo já vem do `httpx.LimitBody` (único ponto com `http.MaxBytesReader`, `platform/httpx/httpx.go`): não repita no handler.
- `context.Context` é o primeiro parâmetro de todo método de `service` e `repository`.

## Persistência
- **Edite só o `repository_pg.go`.** O `repository_mysql.go` é derivado por `backend/scripts/derive-mysql-repos.sh` (decisão repositories-mysql-derivados); `make sqlc` roda o `sqlc generate` e o script. O SQL de cada dialeto fica em `db/queries/<dialeto>/`.
- Tipos gerados pelo sqlc (`dbgen/pg`, `dbgen/mysql`) são convertidos para os tipos de `model.go` dentro do `repository`; nunca chegam ao `service` ou ao `handler`.
- Transações: `platform/db.Manager.WithinTx(ctx, fn)` guarda a transação no `context` e os repositories pegam o executor com `Manager.Executor(ctx)`. O `service` só conhece a porta `WithinTx`; nunca `*sql.Tx`.
- PostgreSQL: placeholders `$1`, `TIMESTAMPTZ`. MySQL/MariaDB: placeholders `?`, `DATETIME(6)`/`TIMESTAMP(6)` em UTC, `CHAR(36)` para UUID, tabela nova com `DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_bin`. Normalize no `service` o que precisa ser igual em todo banco (UUID e e-mail em minúsculas, texto aparado).
- Evite sintaxe que só o MySQL 8.0 ou só a MariaDB aceita.

## Migrations
- Cada versão existe nos dois dialetos, com o mesmo número (`backend/db/migrations/postgres` e `.../mysql`).
- São só para frente: o migrador aplica apenas `*.up.sql`; desfazer é uma migration nova (`docs/regras-operacionais.md`, seção 2). Não é preciso escrever `.down.sql`.
- O migrador corta o arquivo em `;` + quebra de linha: nenhuma linha de comentário pode terminar em `;`.
- No MySQL o DDL confirma sozinho: um `ALTER TABLE` por tabela, com a definição completa da coluna no `MODIFY` (inclusive `NOT NULL`).
- Testar: `make db-up backend-test`; com mudança no dialeto MySQL, também `TEST_DB_TODOS=1` (`AGENTS.md`, "Bancos").

## Configuração e serviços externos
- Variáveis lidas só em `cmd/api/config.go`. Valor que aponta para produção (URL, chave, rede, `ETH_CHAIN_ID`) não tem padrão; quando der, confira na partida contra o serviço real (ex.: `checkChainID`).
- Chamada externa sempre com `context.WithTimeout`; falha vira "pendente", nunca veredito falso.
- Fila de reenvio não trava num item: adie só o item (backoff com teto) e siga o lote; com o serviço inteiro fora, pare sem adiar ninguém.
