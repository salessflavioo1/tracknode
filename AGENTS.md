# AGENTS.md — Diretrizes do TrackNode

Regras do projeto para qualquer agente ou pessoa. O que é só do Claude Code está no `CLAUDE.md`; como o harness funciona, em `docs/harness.md`.

## Produto e stack

- **Produto:** rastreabilidade e antifalsificação. Cada evento logístico gera uma prova SHA-256 registrada no `ProofRegistry` (Ethereum), verificável por QR code numa página pública com selo de integridade. O sistema continua operando se a blockchain cair.
- **Back-end:** Go idiomático, monólito modular em camadas, `net/http`, `database/sql` com `sqlc` por dialeto: `pgx/v5/stdlib` no PostgreSQL e `go-sql-driver/mysql` no MySQL/MariaDB (ADR 0002).
- **Bancos:** PostgreSQL, MySQL 8.0, MySQL LTS e MariaDB LTS. hml e produção rodam PostgreSQL, então os testes de integração usam só o PostgreSQL 18 por padrão; `TEST_DB_TODOS=1` inclui MySQL 8.0, MySQL 8.4 e MariaDB 11.8 e é obrigatório ao mexer em migration, query ou repository do dialeto MySQL (ADR 0013).
- **Front-end (`frontend/`):** página pública de verificação por QR (`/v/{id}`). TypeScript funcional, Feature-Sliced Design, React, Vite, TanStack Query.
- **Mobile (`mobile/`, app de operação):** Android nativo, Kotlin, Jetpack Compose (Material 3), Room, WorkManager, Android Keystore, App Links (`/v/{id}`), CameraX/ML Kit.
- **Blockchain (`contracts/`):** Solidity e Foundry (`forge`, `anvil`); bindings Go via `abigen`.

## Memória do projeto

- O que o time sabe vive em arquivos versionados (ADR 0005): `docs/arquitetura.md` (módulos, portas, contratos), `docs/regras-operacionais.md` (Coolify, migrations, blockchain), `docs/api.md` (contrato HTTP), `docs/runbook.md` (deploy, rollback, backup, segredos) e `docs/adr/indice.md`.
- Ordem de verdade: código > ADR que vale > documentos; documento que diverge do código se corrige na hora (divergência com ADR que vale: siga a ADR e avise o responsável). Antes de editar um módulo, leia a seção dele em `docs/arquitetura.md`. Mudou módulo, porta, variável de ambiente, migration ou regra de operação: atualize o documento na mesma mudança; módulo sem seção ganha a seção.
- Nenhum documento registra segredo, token, chave, IP de servidor ou URL de infraestrutura.
- **ADRs:** uma por decisão do produto (arquitetura, contrato entre módulos, ferramenta, política). Leia o índice `docs/adr/indice.md` e abra só a ADR do assunto que vale. Decisão que muda vira ADR nova com `- Substitui: ADR NNNN`; a antiga não se edita, só a linha dela no índice muda (ADR 0021). Mudança no harness não vira ADR: vai para `docs/harness.md`.

## Arquitetura e fronteiras

### Back-end (`backend/internal/<dominio>/`)

- **Camadas:** `handler` (HTTP) → `service` (regra de negócio) → `repository` (SQL). `handler` não tem regra de negócio; `repository` não decide regra de domínio.
- **Interfaces pequenas no consumidor:** só o `service` declara interfaces, com os métodos que usa, para fronteira real (repository, gateway externo, outro módulo).
- **Isolamento entre módulos:** um módulo não importa pacote interno de outro. Integração via portas/DTOs do consumidor, ligadas em `cmd/api`, a única raiz de composição.
- **Multi-SGBD:** driver e dialeto só em `repository` e `db/`; o banco ativo é escolhido na partida, em `cmd/api`. Edite só o `repository_pg.go`: o `_mysql.go` é derivado por `make sqlc` (ADR 0008). `platform/` é só infraestrutura técnica, sem regra de negócio.
- **Serviços externos nunca bloqueiam nem mentem:** toda chamada externa tem prazo; falha externa não derruba a operação nem vira veredito falso (use "pendente/indisponível").
- **Módulos:** `auth`, `product`, `event`, `proof` e `verification` (detalhe em `docs/arquitetura.md`).
- **Prova on-chain:** `proof` declara a porta `ChainRegistry`; o adaptador go-ethereum fica em `proof/chain_eth.go`, usa o binding de `platform/ethereum/proofregistry` e é injetado em `cmd/api`. Nenhum `service` importa go-ethereum. `event` define a porta de que precisa para a prova e nunca importa `proof`.
- **Blockchain nunca bloqueia o evento:** evento e prova local são gravados na mesma transação; o registro on-chain é assíncrono, com reenvio. Falha de blockchain nunca volta como erro a quem criou o evento.
- **Selo:** `Íntegro` só com prova local **e** on-chain conferidas; `Prova pendente` quando só a local confere; `Adulterado` quando os dados não batem com a prova ou com o on-chain.
- **Contrato:** `ProofRegistry` guarda só hashes (nunca dado de negócio ou pessoal), não sobrescreve um registro e emite evento. Chaves e RPC vêm de ambiente.
- **Verificação pública:** somente leitura, sem autenticação, sem dados de usuários.

### Mobile (`mobile/`)

- Cliente do mesmo back-end HTTP; regra de negócio e prova ficam no servidor, o app só valida formato.
- Offline: leituras do Room; eventos criados sem rede vão para a fila do WorkManager com `clientEventId` (UUID) idempotente. Resposta 403 deixa o item visível como não enviado.
- Quatro abas (Início, Produtos, Escanear, Perfil), cada uma com pilha própria; o App Link `/v/{id}` abre o produto na aba Escanear (guardado até o login).
- Tokens só no Android Keystore. Protótipo de referência: `docs/prototipo/tracknode-prototipo-app.html`.

### Front-end (`frontend/src/`)

- Hierarquia FSD: `app` → `pages` → `widgets` → `features` → `entities` → `shared`. Camada inferior não importa superior; fatias da mesma camada não se importam.
- Dados imutáveis (`readonly`), funções puras para regras e tipos discriminados / `Result` para falhas previsíveis.
- Queries e mutations em `entities/<dominio>` (ou `features/<acao>` em fluxo composto), com invalidação explícita de cache.

## Invariantes de código e domínio

- **Go:** erros tratados na hora (`if err != nil`), `context.Context` propagado, SQL explícito sem ORM.
- **Persistência portável:** schema, migrations e queries funcionam nos quatro bancos.
- **Prova SHA-256:** sobre uma serialização canônica e determinística; a mesma função cria e verifica.
- **Timestamps:** UTC com microssegundos (ISO-8601 com `Z`), iguais nos quatro bancos.
- **Idempotência:** repetir o mesmo `clientEventId` não duplica o evento.
- **Senhas:** mínimo de 12 caracteres, só com hash forte (bcrypt ou argon2id). Nunca logar senha, token ou chave.
- **Configuração:** só por variáveis de ambiente. Nada que aponte para produção (URL, rede, chave, chain id) tem padrão; ausente, a aplicação falha na partida.
- **Sessão (ADR 0003):** JWT HS256 de 15 min + refresh opaco de uso único, guardado só como SHA-256. Leitura exige login; escrita, `ADMIN`/`OPERATOR`; gestão de usuários, só `ADMIN`. Gravações e gestão de usuários conferem o perfil no banco (ADR 0027). Contrato em `docs/api.md`.

## Segurança e segredos

- Nunca versione chave privada, token, senha, `.env` real, dump de banco ou endereço/IP de infraestrutura. No Git, só `.env.example` com placeholders.
- O `.mcp.json` versionado só leva servidores sem segredo (Playwright e Open-Pencil); o Coolify fica no escopo local (`docs/harness.md`, "MCPs").
- Nunca use `git add -f` para forçar arquivo ignorado nem `--no-verify` para pular hooks. Revise `git status` e `git diff --staged` antes de commitar. O pre-commit roda o Gitleaks.
- **Produção:** MCPs e APIs de infraestrutura (Coolify) só para leitura, salvo pedido explícito do responsável (deploy, variável, restart, rollback). E2E contra ambiente remoto é só leitura por padrão (`E2E_ALLOW_WRITES=1` libera, só em hml, nunca em prod).
- Capturas de tela (`artifacts/screenshots/`) só com dados fictícios.

## Fluxo de branches

- **`hml`:** branch padrão e de integração; o Coolify publica a cada push. Entra só por PR, com o `CI ok` verde (ADR 0009).
- **`main`:** produção; só recebe a `hml` validada, por PR, quando o responsável pedir.
- **Branches de trabalho** (`claude/<tema>`, dependências) nascem da `hml` e voltam por PR. Commit e push nelas são livres.
- Merge, push direto em `hml`/`main`, mudar a branch padrão ou criar, apagar ou forçar branches remotas: só com pedido explícito. O `pre-push` local recusa push direto em `hml`/`main`; o resto é conduta.

## Testes

- **~70% unitários:** regras no `service` com fakes leves; funções puras no front-end.
- **~25% integração:** `repository` contra bancos reais; `handler` com `httptest`.
- **Contrato:** `forge test` para o `ProofRegistry`; o adaptador Go contra o EVM simulado do go-ethereum; `service` com fake da porta, incluindo "blockchain fora do ar".
- **Mobile:** unitários JVM para regras, UI e dados; instrumentados só para Room, WorkManager e leitura de QR.
- **~5% E2E:** fluxos críticos com Playwright (`pnpm e2e`, back-end no ar). Mexeu em `frontend/src`: rode `pnpm tela` (celular emulado, API simulada, fora do CI) antes do PR e diga o resultado.
- Teste falhando se corrige ou se reporta. Remover ou desativar teste, CI ou checagem só com pedido explícito.

## Telas e design

- Tela nova ou mudada no que o usuário vê (layout, estrutura, estados, fluxo): desenhe (Open-Pencil local ou mockup HTML com `frontend/src/shared/styles/tokens.css`, sem dado real), mande a imagem na conversa e só codifique depois do "aprovado" do responsável. Pedido de ajuste volta ao desenho.
- Mudança que não altera o que se vê (lógica, teste, esconder por permissão, bug, texto) vai direto.
- Tela nova: depois de implementar, captura em `artifacts/screenshots/<fluxo>.png` (o `pnpm tela` vale como em "Testes"). Playwright: prefira o snapshot de acessibilidade; screenshot só para conferir layout.
