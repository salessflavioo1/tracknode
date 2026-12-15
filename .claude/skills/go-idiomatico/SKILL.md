---
name: go-idiomatico
description: Go imperativo com net/http e persistência multi-SGBD (PostgreSQL com sqlc/pgx, MySQL 8.0/LTS e MariaDB LTS), com tratamento de erros, datas UTC e transações. Use antes de criar ou editar qualquer .go, .sql ou configuração do sqlc em backend/ (handler, service, repository, migration, query, modelo e os testes deles), mesmo numa mudança pequena.
---

# Go Idiomático & Persistência Multi-SGBD

## 1. Estilo Imperativo e Clareza
- Prefira código direto, explícito e linear; evite abstrações mágicas, reflection desnecessária ou frameworks pesados.
- Propague `context.Context` como primeiro parâmetro (`ctx context.Context`) em todos os métodos de `service` e `repository`.
- Mantenha assinaturas simples: aceite structs/valores concretos e retorne tipos concretos (interfaces apenas onde o consumidor definir uma porta).

## 2. Tratamento de Erros Explícito
- Trate erros imediatamente com `if err != nil`. Nunca ignore retornos de erro com `_` sem justificativa clara.
- Defina erros de domínio como valores sentinela em `model.go` (ex.: `var ErrNotFound = errors.New("...")`, `var ErrConflict = errors.New("...")`).
- Encapsule erros de infraestrutura preservando a cadeia com `%w`:
  ```go
  if err != nil {
      return Model{}, fmt.Errorf("buscar registro por id: %w", err)
  }
  ```
- Na camada `handler`, inspecione erros com `errors.Is` / `errors.As` para mapear para o status HTTP correto (`404`, `409`, `422`, `500`), nunca expondo detalhes internos de SQL ao cliente.

## 3. Invariantes de Dados e Domínio
- **Datas e horários:** Use `time.Time` sempre em UTC (`time.Now().UTC()`).
- **Identificadores:** Tipagem explícita (ex.: UUID em string de 36 chars ou `int64`) consistente entre `model.go` e os schemas SQL.

## 4. HTTP com `net/http` (Biblioteca Padrão)
- Use `http.ServeMux` com roteamento por método e path do Go 1.22+ (ex.: `"POST /api/v1/recursos"`, `"GET /api/v1/recursos/{id}"`).
- Limite o tamanho do corpo da requisição com `http.MaxBytesReader` antes de decodificar JSON.
- Valide campos obrigatórios e formatos na entrada do `handler` ou no início do `service`, retornando payload de erro JSON padronizado.

## 5. Persistência Multi-SGBD (PostgreSQL LTS, MySQL 8.0, MySQL LTS e MariaDB LTS)
- **Sem ORMs:** Use SQL explícito e tipado, sem reflexão em runtime.
- **PostgreSQL (LTS mais recente):**
  - Driver `pgx/v5` via `database/sql` (`pgx/v5/stdlib`, ADR 0002 — sem `pgxpool`) com `sqlc` (`engine: postgresql`, `sql_package: database/sql`).
  - Placeholders `$1, $2...` e `TIMESTAMPTZ` para datas UTC.
- **MySQL 8.0, MySQL (LTS mais recente) e MariaDB (LTS mais recente):**
  - Driver `github.com/go-sql-driver/mysql` via `database/sql` (com `parseTime=true&loc=UTC`) e `sqlc` (`engine: mysql`) ou queries parametrizadas explícitas.
  - Placeholders `?`, `DATETIME(6)` ou `TIMESTAMP(6)` em UTC e `CHAR(36)` / `VARCHAR(36)` para UUIDs.
  - Tabelas novas declaram `DEFAULT CHARSET = utf8mb4 COLLATE = utf8mb4_bin` (comparação binária, igual ao PostgreSQL; migration mysql/0004). Normalize no `service` o que precisa ser igual em todo banco (UUID canônico em minúsculas, e-mail em minúsculas, texto aparado).
  - Migrations MySQL: o DDL confirma sozinho, então prefira um `ALTER TABLE` por tabela (vários ADD/MODIFY no mesmo comando) e repita a definição completa da coluna no `MODIFY` (inclusive `NOT NULL`).
  - O migrador (`platform/db.Migrate`) separa os comandos por `;` + quebra de linha: nenhuma linha de comentário pode terminar em `;`.
  - Toda migration nova tem `.down.sql` e é testada (`make db-up`), inclusive o caminho de upgrade sobre um schema já existente. O padrão é só o PostgreSQL; se a mudança toca o dialeto MySQL, teste nos quatro bancos com `TEST_DB_TODOS=1 make db-up backend-test` (ADR 0013).
  - Evite sintaxes divergentes entre MySQL 8.0 e MariaDB LTS (ex.: prefira SQL padrão compatível com ambos em vez de recursos exclusivos de uma única versão).
- **Fronteira de tipos:** Converta qualquer struct gerada pelo `sqlc` para os tipos puros de `model.go` dentro do `repository` — nunca vaze tipos gerados pelo `sqlc` para `service` ou `handler`.
- **Transações:** Uma única implementação para os quatro bancos (ADR 0002): `platform/db.Manager.WithinTx(ctx, fn)` guarda a `*sql.Tx` no `context.Context` e os repositories pegam o executor com `Manager.Executor(ctx)`. O `service` só conhece a porta `WithinTx`; nunca `*sql.Tx` nem `pgx.Tx`.

## 6. Configuração e Integrações Externas
- Configuração só por variáveis de ambiente, lidas em `cmd/api`. Valores que apontam para produção (URL, chave, rede, `ETH_CHAIN_ID`) **não têm padrão**: ausentes, a aplicação falha na partida com mensagem clara. Quando der, confira na partida se o valor bate com o serviço real (ex.: chain id do RPC, `checkChainID`).
- Toda chamada externa (RPC Ethereum, API de terceiros) tem prazo (`context.WithTimeout`). Falha externa nunca vira veredito falso para o usuário (ex.: "Adulterado"): devolva um estado explícito ("Prova pendente").
- Filas de reenvio não podem travar num item problemático: adie só o item (backoff com teto) e siga o lote; com o serviço inteiro fora, pare sem adiar ninguém.