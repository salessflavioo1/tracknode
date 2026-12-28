# Regras operacionais do TrackNode

O que vale na operação e não está no `AGENTS.md` (regras), no `docs/runbook.md` (procedimentos) nem no `docs/arquitetura.md` (módulos). Harness: `docs/harness.md`.

## 1. Coolify e infraestrutura

- O Coolify publica sozinho a cada push: na branch `hml` para o ambiente hml e na `main` para prod (`docs/runbook.md`). Portanto **cada push na `hml` já é publicar**: o trabalho vai direto nela (`AGENTS.md`, "Fluxo de branches") e o CI roda depois do deploy.
- Nunca copiar URL, IP ou token do Coolify para arquivos versionados, documentação, mensagem de commit ou descrição de PR; no MCP local, URL e token vêm de `${COOLIFY_MCP_URL}` e `${COOLIFY_TOKEN}`. Uso do MCP e das APIs de infraestrutura: `AGENTS.md` ("Segurança e segredos").
- Histórico: o commit `23465ad` (2026-12-09) versionou o IP do servidor no `.mcp.json`. O token nunca esteve no histórico e foi revogado por precaução; o IP continua no histórico do Git. Por isso o `.gitleaks.toml` tem regra para IPv4 público e para o token do Coolify, e o `.gitleaksignore` lista só achados revisados.
- Cadeia de proxies em produção: Traefik do Coolify → nginx (web) → api. O nginx repassa `X-Forwarded-For` com `$proxy_add_x_forwarded_for` e `TRUSTED_PROXIES` deve cobrir as redes internas; senão todo cliente cai no mesmo balde do limite de taxa.
- **Nome interno da API:** hml e prod ficam na mesma rede do Docker, onde o nome de serviço `api` resolve para as duas APIs. Em 2026-12-24 cada site mandava metade dos pedidos para a API do outro ambiente (sintoma: "Sessão expirada" logo depois do login). Por isso o nginx chama a API pelo `hostname` com `COOLIFY_RESOURCE_UUID` (`docker-compose.coolify.yml`), nunca por `api`. Como conferir: runbook, seção 6.
- Backups: diários às 03:00, sem destino externo ainda (runbook, seção 3).

## 2. Migrations e `AUTO_MIGRATE`

- Com `AUTO_MIGRATE=true` (o padrão do código; `docker-compose.coolify.yml` fixa `true`), a API roda as migrations pendentes na partida (`cmd/api/main.go`, `db.Migrate`). **Como o Coolify publica a cada push na `hml`, uma migration que entra na `hml` roda no banco de hml no próximo deploy.** O mesmo vale para a `main` e prod.
- Migrations são só para frente. Existem arquivos `.down.sql`, mas o runner só aplica `.up.sql`, e o rollback de código no Coolify não desfaz o banco. Para desfazer, escreva uma nova migration.
- Cada versão existe nos dois dialetos (`backend/db/migrations/postgres` e `.../mysql`), com o mesmo número e o mesmo efeito. A única diferença hoje é `mysql/0004_colacao_binaria`, que só faz sentido em MySQL/MariaDB. Como testar: `AGENTS.md` ("Bancos") e a skill `go-idiomatico`.
- Bancos de teste (`docker-compose.test.yml`): por padrão as imagens vêm do Docker Hub (omarchy e CI, sem configurar nada). Em sessões na nuvem o Docker Hub costuma recusar por cota (429); nelas, defina `TEST_DB_IMAGE_PREFIX=mirror.gcr.io/library/` (espelho do Google das imagens oficiais, mesmas versões), por exemplo `TEST_DB_IMAGE_PREFIX=mirror.gcr.io/library/ make db-up`. O prefixo precisa terminar em `/`.
- O runner é próprio (`internal/platform/db/migrate.go`): ordem lexicográfica pelo nome do arquivo, tabela `schema_migrations`, divisão do arquivo por `;` + quebra de linha (**comentário não pode terminar em `;`**). No PostgreSQL o DDL é transacional e uma migration falha inteira; no MySQL/MariaDB o DDL confirma sozinho, então uma migration com vários comandos pode falhar pela metade. Prefira migrations pequenas e idempotentes no MySQL.
- Mudança destrutiva (apagar ou renomear coluna, mudar tipo) quebra o rollback de código e precisa de backup manual antes (*Backup now* no Coolify) e de pedido explícito do responsável.
- Schema, queries e migrations mudam juntos com `make sqlc` (gera o sqlc e deriva os repositories MySQL dos `_pg.go`, decisão repositories-mysql-derivados).
- `AUTO_MIGRATE=false` existe para operar migrations por fora; hoje nenhum ambiente o usa.
- Toda transação da API roda em READ COMMITTED (`platform/db.Manager.WithinTx`, decisão prova-v2-encadeada). Num MySQL/MariaDB próprio, o binlog não pode estar em `STATEMENT` (escrever em READ COMMITTED dá erro 1665); `ROW` (padrão do MySQL 8.x) ou `MIXED` (padrão da MariaDB) funcionam. Origem: revisão de arquitetura da prova v2, 2026-12-20.

- **Empresas e itens numerados (0007 a 0009, decisões empresas-isoladas e itens-numerados):** faça backup manual antes. A 0007 leva o que existe para a empresa inicial, e a 0009 troca a unicidade global do SKU pela unicidade por empresa. Rollback só do código continua funcionando enquanto existir só a empresa inicial: o código anterior grava nela, mas não separa empresas. **Com uma segunda empresa, não volte o código para antes da 0007:** ele mostraria os dados de todas para todas.
- **Operação do painel (0010, decisão codigo-secreto):** só acrescenta. O rollback do código para a fase 1 é seguro; itens gerados nesse intervalo ficam sem código secreto até alguém pedir um novo no painel (`POST /item-codes`). No MySQL e na MariaDB, a tabela `item_codes` herda a ordenação padrão do servidor, que precisa ser a mesma de quando o banco foi criado: num servidor atualizado que mudou esse padrão, a chave estrangeira é recusada e a API não sobe.
- **Foto do modelo (0011, decisão foto-do-modelo):** só acrescenta a coluna `photo_id`; o rollback do código é seguro. Os arquivos ficam no volume `photos` do `docker-compose.coolify.yml`, fora do banco: apagar o volume apaga as fotos, sem afetar provas nem selos.
- **Posse (0012, decisões contas-de-cliente e posse-dos-itens):** só acrescenta tabelas e o perfil `CUSTOMER`. O rollback do código é possível, mas o código anterior não conhece os eventos de posse nem as contas de cliente: use só por pouco tempo.

## 3. Blockchain e contrato

- Um contrato novo é um deploy novo, em outro endereço: provas antigas continuam no contrato antigo, que passa para `ETH_LEGACY_CONTRACTS` (só leitura, mesma rede). Não há re-registro automático.
- O contrato com registro encadeado (`registerLinked`/`successorOf`, decisão sucessora-no-proofregistry) ainda precisa ser publicado em cada rede pelo responsável (`docs/runbook.md`, seção 4). A API detecta pelo bytecode qual contrato está configurado e funciona com os dois; com o antigo, apagar o último evento de um produto não é detectado.
- A carteira que envia provas **é** o `owner`; cada ambiente tem carteira dedicada, só com saldo de gas (decisão redes-ethereum-por-ambiente: Sepolia em hml, mainnet em prod). Chave privada, RPC e endereço do contrato vêm de variáveis do Coolify, nunca do repositório. Falta definir o saldo mínimo de gas que dispara alerta em prod.
