# Arquitetura: módulos, portas e contratos

Mapa do que o código faz e das regras que não aparecem só lendo um arquivo. As regras gerais (camadas, SOLID pragmático, invariantes) estão no `AGENTS.md`; as decisões, em `docs/adr/`; este arquivo guarda o detalhe por módulo. Origem: migrado do knowledge-graph em 2026-12-13 (ADR 0005). Se algo aqui divergir do código, vale o código: corrija este arquivo na mesma mudança.

## Composição (`backend/cmd/api`)

- Única raiz de composição. Os adaptadores `eventProducts` e `eventProofs` ligam `event` a `product` e `proof`; `newApp` escolhe os repositories pelo dialeto de `DB_DRIVER`. `proofDataFromEvent` reconstrói o `EventData` do banco para verificar.
- Config só por variáveis de ambiente (`cmd/api/config.go`): `HTTP_ADDR`, `DB_DRIVER`, `DB_DSN`, `AUTO_MIGRATE`, `AUTH_JWT_SECRET`, `AUTH_ACCESS_TTL`, `AUTH_REFRESH_TTL`, `ADMIN_EMAIL`/`ADMIN_PASSWORD` (semeia o 1º admin), `ETH_RPC_URL`, `ETH_CONTRACT_ADDRESS`, `ETH_PRIVATE_KEY`, `ETH_CHAIN_ID`, `ETH_LEGACY_CONTRACTS`, `PROOF_RETRY_INTERVAL`, `TRUSTED_PROXIES`, `CORS_ALLOWED_ORIGINS`, `RATE_LIMIT`, `HSTS_MAX_AGE`, `ANDROID_APP_PACKAGE`. Modelo em `backend/.env.example`.
- Blockchain é opcional como um todo; ligada, exige contrato, chave e chain id. `ETH_CHAIN_ID` é obrigatório quando `ETH_RPC_URL` existe (sem padrão de mainnet) e é conferido contra o RPC na partida (`checkChainID`, 5 s; RPC inalcançável não impede a partida).
- Ordem dos middlewares em `main.go`, de fora para dentro: Recovery → SecurityHeaders → LimitBodyMiddleware (1 MiB) → `routes()` (CORS sobre o mux, depois auth e limite de taxa por rota).
- Expõe a API completa (auth, products, events, lookup, verificação pública, `blockchain/status`, `assetlinks.json`) e o reenvio periódico de provas. Contrato em `docs/api.md`.

## Módulos de domínio (`backend/internal/`)

### `auth`
- Perfis `ADMIN`/`OPERATOR`/`AUDITOR` (`AUDITOR` só lê). Porta `PasswordHasher` (bcrypt custo 12, máx. 72 bytes); senha mínima de 12 caracteres.
- `Authenticate` devolve sempre `ErrInvalidCredentials` (inexistente, errada ou inativo) e gasta um `Verify` com hash de referência quando o e-mail não existe.
- Sessão conforme ADR 0003; autorização por perfil nas rotas em `cmd/api/routes.go`.

### `product`
- Produtos e lotes. `Service.ApplyStatus` é a ponta que `event` usa via adaptador. SKU único (`ErrSKUConflict`). Campos opcionais usam string vazia, gravada como NULL.

### `event`
- `Create` grava evento, muda o status do produto e grava a prova local **na mesma transação**; idempotente por `clientEventId` (inclusive na corrida: duplicate no insert devolve o vencedor). A chave é global, mas só é idempotente no mesmo produto: se o evento existente é de outro produto, `ErrClientEventConflict` (HTTP 409 `client_event_conflict`), sem gravar nada, nas duas pontas (conferência prévia e corrida).
- Portas declaradas no service: `Repository`, `TxRunner`, `Products` (`ApplyStatus`), `Proofs` (`Record`, `Lookup`). Nunca importa `product` nem `proof`.
- A tabela de transições status → (etapa, status do produto) fica em `model.go` e espelha o protótipo (10 status). Coordenadas em graus×1e5 (`int64`), precisão em cm.
- `OccurredAt` é o instante do servidor em µs e entra na prova; `RecordedAt` é o do aparelho.
- UUIDs são normalizados para a forma canônica minúscula (ADR 0008).

### `proof`
- Prova SHA-256 e registro on-chain. `Canonical(EventData)` gera JSON compacto de ordem fixa (v=1, timestamps UTC em micros, coordenadas em graus×1e5). Mudar a canonização exige nova `canonicalVersion` **e ADR**; o vetor fixo em `canonical_test.go` não se edita para "fazer passar".
- `Service.Record` grava só a prova local e nunca chama a blockchain.
- Porta `ChainRegistry` (`Register`, `Exists(ctx, contract, h)`, `Inspect`, `Contract`), implementada por `EthRegistry` em `chain_eth.go`, único arquivo que importa go-ethereum.
- `Verify` devolve `INTACT`/`PENDING`/`TAMPERED`. Prazos, disjuntor de leitura (`readBreaker` em `breaker.go`), backoff do `RetryPending` (`DeferRetry`) e a transação em voo (`inflight` em `chain_eth.go`): ADR 0006; os valores estão nas constantes do código (`service.go`, `breaker.go`).
- `EthRegistry.Register` é idempotente: se o hash já existe, devolve a transação original lida do evento `ProofRegistered`.
- Cada prova grava `on_chain_contract`; contratos anteriores ficam em `ETH_LEGACY_CONTRACTS` (só leitura, mesma rede). Contrato desconhecido → `ErrUnknownContract` → `SealPending`, nunca Adulterado. Sem re-registro automático (ADR 0004).
- `findRegistration` usa o `registeredAt` do contrato e busca binária pelo bloco com esse timestamp, filtrando logs só nesse intervalo.
- `Repository.FindByEventIDs` busca em lote (`IN` em lotes de 500, constante `lookupChunk` em `repository_common.go`). SQL escrito à mão no `repository_pg.go` e derivado para MySQL (ADR 0008).
- `GET /api/v1/blockchain/status`: `enabled`, `reachable`, `contractVerified`, `currentBlock`, `totalProofs`, `registeredProofs`, `pendingProofs`, `registrationFailures` (falhas de registro desde que o processo subiu).
- Testes: fakes no service e EVM simulado do go-ethereum para o adaptador (inclui o caso sem minerador automático).

### `verification`
- Relatório público de integridade por produto. Portas: `Products`, `Events`, `Verifier` (ligadas em `cmd/api` por adaptadores). Selo geral = o pior dos eventos (TAMPERED > PENDING > INTACT; NONE se não há eventos). Evento sem prova no banco conta como TAMPERED.
- Cache por produto e verificação dos eventos em paralelo: ADR 0006 (item 4); ajustes em `WithCacheTTL` e `verifyParallelism`.
- Rota `GET /api/v1/public/verifications/{productId}`: sem autenticação e sem dados de usuários.

## Plataforma (`backend/internal/platform/`)

### `db`
- `Open` por dialeto (`postgres` | `mysql`/`mariadb` com UTC, `parseTime`, `ClientFoundRows`); `Manager.WithinTx` guarda a transação no context (aninhada reaproveita); `Migrate` embutido; `Rebind`; `IsUniqueViolation`/`IsForeignKeyViolation`. ADR 0002.
- O sqlc gera `dbgen/pg` e `dbgen/mysql`. **Edite só o `repository_pg.go`**: o `_mysql.go` é derivado por `backend/scripts/derive-mysql-repos.sh`, e MySQL/MariaDB usam colação binária (ADR 0008).
- Testes de repository rodam nos 4 SGBDs via `dbtest.Each` (`docker-compose.test.yml`, `make db-up`): postgres 18, mysql 8.0, mysql 8.4, mariadb 11.8. As imagens vêm do Docker Hub; `TEST_DB_IMAGE_PREFIX` (opcional) troca o registro, por exemplo `mirror.gcr.io/library/` em sessões na nuvem (ver `docs/regras-operacionais.md`, seção 2).

### `httpserver` e `httpx`
- `httpserver.New` (timeouts 5s/15s/30s/60s, `MaxHeaderBytes` 64 KiB, sobrescrevíveis por `Options`), `Recovery`, `SecurityHeaders` (CSP, `HSTSMaxAge`; `HSTS_MAX_AGE=0` desliga) e `LimitBodyMiddleware`.
- `httpx.RouteErrorsAsJSON` envolve o mux em `routes()` (por dentro do CORS): quando nenhuma rota casa (`mux.Handler` sem padrão), devolve `404 not_found` ou `405 method_not_allowed` (com `Allow`) no envelope JSON em vez do texto do `ServeMux`.
- `httpx.LimitBody` é o único ponto com `http.MaxBytesReader`. `httpserver` importa `httpx`, nunca o contrário (evita ciclo).
- Sem log de requisições e sem CSRF (auth é Bearer, sem cookies). O `WriteTimeout` global de 30 s vale; resposta longa exigiria `ResponseController.SetWriteDeadline`.

## Contrato HTTP (resumo; o completo está em `docs/api.md`)

- Leitura exige login; escrita (`POST` products/events) só `ADMIN` e `OPERATOR`; usuários só `ADMIN`; login/refresh/logout e verificação pública dispensam token (ADR 0003).
- Rota de SKU: `GET /api/v1/lookup/sku/{sku}` (`/products/by-sku/{sku}` colidia com `/products/{id}/events` no `ServeMux`).
- `POST events` devolve o evento com `transactionHash` (hash da prova) e `onChainTxHash` nulo enquanto pendente.
- Limite de taxa (`httpx.RateLimiter`, balde de fichas em memória): login 10/min por IP + 10/15 min por e-mail; refresh 30/min por IP; verificação pública 60/min por IP. Resposta 429 com `Retry-After`. A política é ligada em `cmd/api/routes.go`; os módulos não a conhecem. `RATE_LIMIT=false` desliga.
- IP do cliente: `httpx.ClientIP` só confia em `X-Forwarded-For` se a conexão vier de proxy listado em `TRUSTED_PROXIES` (usa o último hop não confiável); sem proxies declarados o cabeçalho é ignorado.
- CORS opcional (`CORS_ALLOWED_ORIGINS`, origens exatas, sem curinga, sem credenciais), desligado por padrão.
- Limitação conhecida: os limites são em memória, por instância. Com várias instâncias, mover para o proxy ou para armazenamento compartilhado.

## Sessão (ADR 0003, resumo)

Access JWT HS256 de 15 min (só HS256 aceito; `AUTH_JWT_SECRET` ≥ 32 bytes) + refresh opaco de 256 bits guardado só como SHA-256, 30 dias, uso único com rotação; reuso revoga a família inteira. Desativar usuário e trocar senha revogam todas as sessões; o perfil é relido do banco a cada refresh. Tabela `refresh_tokens` (migration `0002`).

## Contrato Solidity (`contracts/`)

- `ProofRegistry.sol` (Solidity 0.8.28, Foundry) guarda só `bytes32` hash e o timestamp do bloco. `register(hash)` só pelo `owner` imutável; reverte com `AlreadyRegistered`, `EmptyHash`, `NotOwner`, `ZeroOwner`; nunca sobrescreve.
- Binding Go gerado por `make bindings` em `backend/internal/platform/ethereum/proofregistry`: **não editar à mão**. Mudou o `.sol` → `make contracts-test` e `make bindings`, e commitar o binding junto.
- Redes e carteiras por ambiente: ADR 0004. Procedimento de deploy do contrato: `docs/runbook.md`, seção 4.

## Front-end (`frontend/`)

- Página pública de verificação `/v/{uuid}`. React 19 + Vite + TS estrito + TanStack Query, FSD. Protótipo aprovado no Paper (arquivo "TrackNode · Página pública de verificação").
- `entities/verification` valida o JSON da API na borda (`parseReport`) e tem o hook `useVerification` (1 retry só para rede/5xx). `widgets/verification-report` nunca esconde evento antigo `PENDING`/`TAMPERED` atrás de "ver anteriores". Caminho que não é `/v/{uuid}` não consulta o servidor.
- Em produção, servir `dist/` com fallback para `index.html` em `/v/*` e API na mesma origem (ou `CORS_ALLOWED_ORIGINS`).
- Testes: vitest (unitário/componente) + E2E Playwright (mobile e desktop). Os E2E que criam dados exigem `E2E_ADMIN_EMAIL`/`E2E_ADMIN_PASSWORD` e, contra URL remota, `E2E_ALLOW_WRITES=1`. Cores do selo em `src/shared/styles/tokens.css`.

## App Android (`mobile/`)

- Kotlin + Compose M3, minSdk 26. Camadas: `domain` (puro) / `data` (api, session, db Room, repo, work) / `ui`. DI manual em `AppContainer`. Versões de AGP e compileSdk: ver `mobile/build.gradle.kts` e `mobile/app/build.gradle.kts`.
- **Sessão, fila offline, dono dos dados locais, "verde só depois de verificar", desenho e marca:** ADR 0007. Onde está no código: `SessionManager` e `AesGcmBox` (sessão cifrada), `LocalDataGuard` em `data/session/LocalDataOwner.kt` (chamado por `SessionManager.login` via `beforeSessionStart`), `OutboxProcessor` (puro, com `ApiError.isTransient()`) + `OutboxWorker` (WorkManager), regras puras da tela em `domain/ProofRefresh.kt`.
- **Detalhe do produto:** cargas numeradas (`loadGen`) para só a mais recente gravar na tela; recarga silenciosa não troca tela online por cache nem por erro; `watchPendingProofs` consulta de novo (esperas 3/5/8/13/20/30 s) só enquanto a tela está visível e há prova pendente vinda do servidor.
- **Decisão de produto (responsável, 2026-12-07)** fora do ADR: troca de perfil pelo link "Alterar perfil" (diálogo).
- **Marca no app:** `res/drawable/ic_brand.xml` (também foreground do ícone adaptativo, fundo branco) e `res/font/space_grotesk_bold.ttf` (OFL em `mobile/licenses`), copiados de `frontend/public/favicon.svg`.
- **UI:** componentes em `ui/common` (ícones próprios, sem `icons-extended`). Reabrir os quadros do Paper antes de codificar e conferir no aparelho.
- **Lições que só apareceram no aparelho:** o Keystore recusa IV do chamador; `body.string()` na thread principal dá `NetworkOnMainThreadException` (o `HttpExecutor` usa `Dispatchers.IO`); `PreviewView` como `SurfaceView` vazava (usar modo `COMPATIBLE`). `adb reverse --remove` não derruba conexões já abertas (keep-alive): espere mais de 60 s antes de testar offline. Aparelho por cabo usa `http://localhost:8080/` (`127.0.0.1` é bloqueado pela network security config). Testes instrumentais desinstalam o app ao terminar.
- Roteiro de fumaça manual em `mobile/README.md`.

## Conferido no código em 2026-12-13

Existência dos arquivos e constantes citados em `proof` (`breaker.go`, `chain_eth.go`, `repository_common.go`, `canonical_test.go`, `canonicalVersion = 1`, `slowReadThreshold`, `maxReadsInFlight`), `derive-mysql-repos.sh`, `dbtest`, `httpserver`, `httpx`, `verification`, `Deploy.s.sol`, `favicon.svg`, `ProofRefresh.kt`, `LocalDataOwner.kt`, `OutboxProcessor.kt`, a lista de variáveis de `config.go` (`AUTO_MIGRATE` e o uso em `main.go`), o runner de migrations e os alvos do `Makefile`. O comportamento descrito (backoff, disjuntor, cache, limites de taxa, lições do aparelho) vem do grafo, sem releitura linha a linha: confira no código antes de apoiar uma decisão nele.
