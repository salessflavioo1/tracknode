# 0013. Testes de integração só no PostgreSQL por padrão

- Status: aprovada (pedido do responsável em 2026-12-14)
- Data: 2026-12-14
- Substitui: ADR 0009, só os bancos do job `backend` do CI.

## Contexto
O AGENTS.md lista quatro SGBDs suportados (PostgreSQL, MySQL 8.0, MySQL LTS e MariaDB LTS), e até aqui todo teste de integração rodava nos quatro:
- localmente, com `make db-up` subindo os quatro contêineres de `docker-compose.test.yml`;
- no CI, no job do backend do `ci.yml` (ADR 0009).

Mas a hml e a produção rodam só PostgreSQL (`docker-compose.coolify.yml` usa `DB_DRIVER: postgres`, e o runbook diz que cada ambiente tem o próprio PostgreSQL). Testar MySQL e MariaDB em todo PR custa tempo de CI e de máquina: o pull e a subida de três imagens a mais, e cada teste de integração rodando quatro vezes. Esses três bancos não protegem nenhum ambiente real.

O repositório não diz qual versão do PostgreSQL a hml e a produção usam: é um recurso do Coolify, fora do Git. Por isso o alvo de teste continua sendo o PostgreSQL 18 que já estava no `docker-compose.test.yml`.

## Opções consideradas
1. **Manter os quatro em todo teste.** Custo: tempo e manutenção para bancos que nenhum ambiente usa.
2. **Apagar o código e as migrations de MySQL/MariaDB.** Ganho: menos código. Custo: perde o suporte declarado no AGENTS.md e no ADR 0002 sem uma decisão de produto; a volta seria cara.
3. **Testar só o PostgreSQL por padrão e deixar os outros três ligáveis por uma variável.** O código e as migrations de MySQL/MariaDB ficam como estão.

## Decisão
Opção 3.

- `docker-compose.test.yml`: `mysql80`, `mysql84` e `mariadb118` vão para o perfil `todos` do Compose. Sem o perfil, só o `pg` sobe.
- `backend/internal/platform/dbtest`: `Targets()` devolve só `postgres18`. Com `TEST_DB_TODOS=1`, devolve também os três alvos MySQL/MariaDB, com os mesmos endereços de antes.
- `Makefile`:
  - `TEST_DB_TODOS=1 make db-up` liga o perfil `todos`;
  - `make backend-test` repassa a variável aos testes;
  - `make db-down` derruba os quatro.
- `ci.yml`: o job do backend se chama "Backend Go (PostgreSQL)". A variável do repositório `TEST_DB_TODOS=1` (GitHub, Settings → Variables) liga o perfil `todos` e os quatro alvos de novo, sem editar o workflow. O `cache.yml` não sobe bancos e não muda.
- Quando testar os quatro: mudança em migration ou query do dialeto MySQL (`backend/db/migrations/mysql`, `backend/db/queries/mysql`, repositories MySQL) roda localmente com `TEST_DB_TODOS=1 make db-up backend-test` antes do PR.

## Consequências
- O CI do backend e o `make db-up` ficam mais rápidos: só uma imagem para baixar, e cada teste de integração roda uma vez em vez de quatro.
- O código de MySQL/MariaDB pode quebrar sem que o CI padrão perceba. A proteção passa a ser a regra acima, mais a variável do repositório quando o responsável quiser o CI completo.
- Se a hml ou a produção mudarem de banco ou de versão de PostgreSQL, este ADR e o alvo `postgres18` mudam junto.
- O ADR 0009 continua valendo; só a lista de bancos do job do backend mudou.
- O `AGENTS.md` deixa de dizer que os testes rodam nos quatro bancos.
