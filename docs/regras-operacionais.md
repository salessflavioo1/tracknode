# Regras operacionais do TrackNode

Regras que valem para qualquer sessão (local ou na nuvem) e que não cabem no `AGENTS.md` nem no runbook. Procedimentos passo a passo estão em `docs/runbook.md`; decisões e alternativas, em `docs/adr/`. Origem: migrado do knowledge-graph em 2026-12-13 (ADR 0005).

## 1. Coolify e infraestrutura

- O Coolify publica sozinho a cada push: na branch `hml` para o ambiente hml e na `main` para prod (`docs/runbook.md`). Portanto **entrar na `hml` já é publicar**.
- A regra de uso do MCP `coolify` e de outras APIs de infraestrutura está no `AGENTS.md` ("Produção").
- Nunca copiar URL, IP ou token do Coolify para arquivos versionados, documentação, mensagem de commit ou descrição de PR. O MCP do Coolify é local (`claude mcp add-json -s local`, a partir do `.mcp.json.example`; o `.mcp.json` fica fora do Git); URL e token vêm de `${COOLIFY_MCP_URL}` e `${COOLIFY_TOKEN}`.
- Histórico: o commit `23465ad` (2026-12-09) versionou o IP do servidor no `.mcp.json`. O token nunca esteve no histórico e foi revogado por precaução; o IP continua no histórico do Git. Por isso o `.gitleaks.toml` tem regra para IPv4 público e para o token do Coolify, e o `.gitleaksignore` lista só achados revisados.
- Cadeia de proxies em produção: Traefik do Coolify → nginx (web) → api. O nginx repassa `X-Forwarded-For` com `$proxy_add_x_forwarded_for` e `TRUSTED_PROXIES` deve cobrir as redes internas; senão todo cliente cai no mesmo balde do limite de taxa.
- E2E e smoke contra ambiente remoto são só leitura; `E2E_ALLOW_WRITES=1` libera escrita, só em hml, nunca em prod.
- Backups: diários às 03:00, sem destino externo ainda (runbook, seção 3).

## 2. Migrations e `AUTO_MIGRATE`

- Com `AUTO_MIGRATE=true` (o padrão do código; `docker-compose.coolify.yml` fixa `true`), a API roda as migrations pendentes na partida (`cmd/api/main.go`, `db.Migrate`). **Como o Coolify publica a cada push na `hml`, uma migration que entra na `hml` roda no banco de hml no próximo deploy.** O mesmo vale para a `main` e prod.
- Migrations são só para frente. Existem arquivos `.down.sql`, mas o runner só aplica `.up.sql`, e o rollback de código no Coolify não desfaz o banco. Para desfazer, escreva uma nova migration.
- Cada versão existe nos dois dialetos (`backend/db/migrations/postgres` e `.../mysql`), com o mesmo número e o mesmo efeito. A única diferença hoje é `mysql/0004_colacao_binaria`, que só faz sentido em MySQL/MariaDB. Toda migration nova é testada no PostgreSQL (`make db-up && make backend-test`). Se ela mexe no dialeto MySQL, também nos quatro bancos: `TEST_DB_TODOS=1 make db-up backend-test` (ADR 0013).
- Bancos de teste (`docker-compose.test.yml`): por padrão as imagens vêm do Docker Hub (omarchy e CI, sem configurar nada). Em sessões na nuvem o Docker Hub costuma recusar por cota (429); nelas, defina `TEST_DB_IMAGE_PREFIX=mirror.gcr.io/library/` (espelho do Google das imagens oficiais, mesmas versões), por exemplo `TEST_DB_IMAGE_PREFIX=mirror.gcr.io/library/ make db-up`. O prefixo precisa terminar em `/`.
- O runner é próprio (`internal/platform/db/migrate.go`): ordem lexicográfica pelo nome do arquivo, tabela `schema_migrations`, divisão do arquivo por `;` + quebra de linha (**comentário não pode terminar em `;`**). No PostgreSQL o DDL é transacional e uma migration falha inteira; no MySQL/MariaDB o DDL confirma sozinho, então uma migration com vários comandos pode falhar pela metade. Prefira migrations pequenas e idempotentes no MySQL.
- Mudança destrutiva (apagar ou renomear coluna, mudar tipo) quebra o rollback de código e precisa de backup manual antes (*Backup now* no Coolify) e de pedido explícito do responsável.
- Schema, queries e migrations mudam juntos com o `sqlc generate` (`make sqlc`). Repositories MySQL são derivados dos `_pg.go` pelo script; edite só o `_pg.go`.
- `AUTO_MIGRATE=false` existe para operar migrations por fora; hoje nenhum ambiente o usa.
- Toda transação da API roda em READ COMMITTED (`platform/db.Manager.WithinTx`, ADR 0022). Num MySQL/MariaDB próprio, o binlog não pode estar em `STATEMENT` (escrever em READ COMMITTED dá erro 1665); `ROW` (padrão do MySQL 8.x) ou `MIXED` (padrão da MariaDB) funcionam. Origem: revisão de arquitetura da prova v2, 2026-12-20.

## 2b. CI (ADR 0009)

- `.github/workflows/ci.yml` roda só em PR (para `hml` ou `main`); o Gitleaks roda em todo PR e cada parte só quando sua pasta muda; `CI ok` é o check a conferir. `.github/workflows/cache.yml` roda no push da `hml` só quando mudam as dependências, para gravar os caches que os PRs leem. Não crie gatilhos em outras branches: o plano gratuito tem limite de minutos.
- Teste falhando se corrige ou se reporta; não se desliga job, check ou teste para liberar merge.
- Fora do Actions: E2E Playwright e Maestro no emulador (máquina do responsável).
- Branches, PR e merge: `AGENTS.md` ("Fluxo de Branches") e ADR 0009.

## 3. Blockchain e contrato

- `ProofRegistry` guarda só o hash, é imutável por evento e só o `owner` registra. Mudar o `.sol` exige `make contracts-test`, `make bindings` e commit do binding junto (nunca editar o binding à mão).
- Um contrato novo é um deploy novo, em outro endereço: provas antigas continuam no contrato antigo, que passa para `ETH_LEGACY_CONTRACTS` (só leitura, mesma rede). Não há re-registro automático.
- O contrato com registro encadeado (`registerLinked`/`successorOf`, ADR 0028) ainda precisa ser publicado em cada rede pelo responsável (`docs/runbook.md`, seção 4). A API detecta pelo bytecode qual contrato está configurado e funciona com os dois; com o antigo, apagar o último evento de um produto não é detectado.
- O teste `test_DeployRecusaOwnerZero` do forge pode falhar de vez em quando: três testes mudam `OWNER_ADDRESS` com `vm.setEnv`, que vale para o processo todo, e o forge roda testes em paralelo. Rodar de novo passa; corrigir exige mudar os testes (achado em 2026-12-20, não corrigido).
- A carteira que envia provas **é** o `owner`; cada ambiente tem carteira dedicada, só com saldo de gas (ADR 0004: Sepolia em hml, mainnet em prod). Chave privada, RPC e endereço do contrato vêm de variáveis do Coolify, nunca do repositório. O ADR 0004 ainda está **proposto**, aguardando o responsável confirmar carteiras e o saldo mínimo de gás.
- Falha ou lentidão da blockchain nunca bloqueia nem mente: o evento fica `PENDING`, nunca `TAMPERED` por falha de rede (AGENTS.md; detalhes em `docs/arquitetura.md`).
- Testes: `forge test` para o contrato; EVM simulado do go-ethereum (`ethclient/simulated`) para o adaptador; fake da porta no `service`. O `anvil` serve ao ambiente de desenvolvimento, não aos testes automatizados.
- Mudança de contrato, de canonização da prova ou de porta `proof` → `ChainRegistry` passa pelo `arquiteto-revisor` e, no caso da canonização, por ADR.

## 4. App Android (`mobile/`)

- O app é o cliente de operação e fica em `mobile/`; o front-end web (`frontend/`) é só a página pública de verificação. Regra de negócio e prova ficam no servidor; o app só valida formato.
- Tokens só no Android Keystore (AES-GCM); nunca em `SharedPreferences` em texto puro. `LocalDataGuard` guarda apenas o id do dono dos dados locais.
- Testes automáticos: unitários JVM (`make mobile-test`, que roda `./gradlew :app:testDebugUnitTest`, sem aparelho nem emulador) e build (`make mobile-build`). Instrumentados só para Room e WorkManager e só em aparelho/emulador.
- Validação em emulador/aparelho (fluxos offline, câmera, App Link, Maestro) acontece na máquina do responsável (omarchy), **não no GitHub Actions**, por enquanto.
- Mudar o desenho de telas: segue "Telas e design" do `AGENTS.md`, depois codificar, depois conferir no aparelho. Capturas de tela só com dados fictícios, em `artifacts/screenshots/`.
- Mais regras e lições do app: `docs/arquitetura.md`, seção "App Android".

## 5. Harness do Claude Code

Em `docs/harness.md`: peças, instalação local e na nuvem, MCPs e as regras do harness.

## 6. Documentação como memória

- Esta pasta `docs/` é a memória do projeto (ADR 0005). Quem muda módulo, porta, variável de ambiente, migration ou regra de operação atualiza o documento correspondente na mesma mudança.
- Ao encontrar documento que diverge do código, corrija o documento (e, se for ADR que vale, siga a ADR e avise o responsável sobre a divergência).
- ADRs (ADR 0021): o índice `docs/adr/indice.md` diz qual vale; ADR aprovada não se edita, é substituída por uma nova. Mudança no harness não vira ADR: vai para `docs/harness.md`.
