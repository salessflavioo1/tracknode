# Arquitetura: módulos, portas e contratos

Mapa do que o código faz e das regras que não aparecem só lendo um arquivo. As regras gerais (camadas, SOLID pragmático, invariantes) estão no `AGENTS.md`; as decisões, em `docs/adr/`; este arquivo guarda o detalhe por módulo. Origem: migrado do knowledge-graph em 2026-12-13 (ADR 0005). Se algo aqui divergir do código, vale o código: corrija este arquivo na mesma mudança.

## Composição (`backend/cmd/api`)

- Única raiz de composição. Os adaptadores `eventProducts` e `eventProofs` ligam `event` a `product` e `proof`; `newApp` escolhe os repositories pelo dialeto de `DB_DRIVER`. `proofData` é a única função que monta o `proof.EventData` (evento + retrato do produto + hash anterior), usada para criar (`eventProofs.Record`) e para verificar (`verificationVerifier`).
- Config só por variáveis de ambiente (`cmd/api/config.go`): `HTTP_ADDR`, `DB_DRIVER`, `DB_DSN`, `AUTO_MIGRATE`, `AUTH_JWT_SECRET`, `AUTH_ACCESS_TTL`, `AUTH_REFRESH_TTL`, `ADMIN_EMAIL`/`ADMIN_PASSWORD` (semeia o 1º admin), `ETH_RPC_URL`, `ETH_CONTRACT_ADDRESS`, `ETH_PRIVATE_KEY`, `ETH_CHAIN_ID`, `ETH_LEGACY_CONTRACTS`, `PROOF_RETRY_INTERVAL`, `TRUSTED_PROXIES`, `CORS_ALLOWED_ORIGINS`, `RATE_LIMIT`, `HSTS_MAX_AGE`, `ANDROID_APP_PACKAGE`. Modelo em `backend/.env.example`.
- Blockchain é opcional como um todo; ligada, exige contrato, chave e chain id. `ETH_CHAIN_ID` é obrigatório quando `ETH_RPC_URL` existe (sem padrão de mainnet) e é conferido contra o RPC na partida (`checkChainID`, 5 s; RPC inalcançável não impede a partida).
- Ordem dos middlewares em `main.go`, de fora para dentro: Recovery → SecurityHeaders → LimitBodyMiddleware (1 MiB) → `routes()` (CORS sobre o mux, depois auth e limite de taxa por rota).
- Expõe a API completa (auth, products, events, lookup, verificação pública, `blockchain/status`, `assetlinks.json`) e o reenvio periódico de provas. Contrato em `docs/api.md`.

## Módulos de domínio (`backend/internal/`)

### `auth`
- Perfis `ADMIN`/`OPERATOR`/`AUDITOR` (`AUDITOR` só lê). Porta `PasswordHasher` (bcrypt custo 12, máx. 72 bytes); senha mínima de 12 caracteres.
- `Authenticate` devolve sempre `ErrInvalidCredentials` (inexistente, errada ou inativo) e gasta um `Verify` com hash de referência quando o e-mail não existe.
- Sessão conforme ADR 0003; autorização por perfil nas rotas em `cmd/api/routes.go`. Leitura confia no perfil do token (até 15 min de atraso); gravação e gestão de usuários não (ADR 0027): as guardas `RequireActiveWrite` (`Guards().Write`, produtos e eventos) e `RequireActiveAdmin` (`Guards().Admin`, `/users`) releem o usuário no banco a cada pedido, e `UpdateUser` e `CreateUserAs` exigem, dentro da transação, que quem pede esteja entre os ADMINs ativos travados (`ErrForbidden` → 403). `CreateUser`, sem ator, é só para o bootstrap.
- `Service.UpdateUser(ctx, actorID, id, UserPatch)` aplica perfil, situação e senha numa só transação (tudo ou nada). Regras no service: ninguém desativa nem rebaixa a própria conta; o último ADMIN ativo não pode ser desativado nem rebaixado (os ADMINs ativos são travados com `LockActiveAdmins` antes do usuário, sempre nessa ordem, então rebaixamentos simultâneos não passam juntos); desativar ou trocar a senha revoga as sessões. `Refresh` e `Login` travam o usuário (`FindByIDForUpdate`) antes de gravar refresh token, na mesma ordem (usuário, depois tokens); o `Login` só abre a sessão se o hash da senha conferida ainda é o do banco (ADR 0027).
- Limite de senhas erradas no handler (`WithLoginFailureLimiter`): por par (origem, e-mail), só a falha consome ficha; a origem vem de `cmd/api` (IP, IPv6 agrupado por /64).

### `product`
- Produtos e lotes. `Service.ApplyStatus` é a ponta que `event` usa via adaptador. SKU único (`ErrSKUConflict`). Campos opcionais usam string vazia, gravada como NULL.
- Não há rota de edição do cadastro: nome, SKU, origem, lote e descrição entram na prova v2 dos eventos (ADR 0022). `GET /products` é paginado por cursor (ADR 0023).

### `event`
- `Create` grava evento, muda o status do produto e grava a prova local **na mesma transação**; idempotente por `clientEventId` (inclusive na corrida: duplicate no insert devolve o vencedor). A chave é global, mas só é idempotente no mesmo produto: se o evento existente é de outro produto, `ErrClientEventConflict` (HTTP 409 `client_event_conflict`), sem gravar nada, nas duas pontas (conferência prévia e corrida).
- Portas declaradas no service: `Repository`, `TxRunner`, `Products` (`ApplyStatus`, que devolve o `ProductSnapshot` usado na prova), `Proofs` (`Record`, `Lookup`). Nunca importa `product` nem `proof`.
- Corrente de provas (ADR 0022): dentro da transação, `Create` trava o último evento do produto (`LatestByProductForUpdate`), busca o hash da prova dele e o passa como `PrevHash` (sem prova legível, recusa com `ErrBrokenChain` em vez de recomeçar a corrente); o `OccurredAt` novo é sempre posterior ao do anterior (+1 µs se o relógio voltou).
- `GET` da lista é paginado por cursor (`ListByProductPage`, ADR 0023); a verificação pública usa `ListByProduct`, com a lista inteira.
- A tabela de transições status → (etapa, status do produto) fica em `model.go` e espelha o protótipo (10 status). Coordenadas em graus×1e5 (`int64`), precisão em cm.
- `OccurredAt` é o instante do servidor em µs e entra na prova; `RecordedAt` é o do aparelho.
- UUIDs são normalizados para a forma canônica minúscula (ADR 0008).

### `proof`
- Prova SHA-256 e registro on-chain. `Canonical(version, EventData)` gera JSON compacto de ordem fixa (timestamps UTC em micros, coordenadas em graus×1e5). A v1 cobre só o evento; a v2 (atual, ADR 0022) cobre também nome, SKU, origem, lote e descrição do produto e o hash da prova anterior do mesmo produto. Cada prova grava `canonical_version` e é verificada na própria versão; versão desconhecida, entrada inválida ou hash gravado ilegível (`Proof.HashUnreadable`, que o repository marca em vez de falhar) vira `TAMPERED`; a prova ilegível fica fora do `Lookup` e o `RetryPending` só a adia. Mudar a canonização exige nova versão **e ADR**; os vetores fixos em `canonical_test.go` não se editam para "fazer passar".
- Fim da corrente (ADR 0028): a prova guarda `PrevHash` (`proofs.prev_hash`); o reenvio confere o elo na linha do tempo (porta `Timeline`, `WithTimeline`, ligada a `event.Service.PrevProofHash`) e registra com `registerLinked`, que anota a prova como sucessora da anterior; `CheckSuccessor` lê a anotação (`successorOf`). Com o contrato antigo (sem o seletor de `successorOf` no bytecode), registra com `register` e não há o que dizer (`ErrLinksUnsupported`): apagar só o último evento continua não detectado até o deploy do contrato novo.
- `Service.Record` grava só a prova local e nunca chama a blockchain.
- Porta `ChainRegistry` (`Register(ctx, h, prev)`, `SuccessorsOf`, `Exists(ctx, contract, h)`, `Inspect`, `Contract`), implementada por `EthRegistry` em `chain_eth.go`, único arquivo que importa go-ethereum.
- `Verify` devolve `INTACT`/`PENDING`/`TAMPERED`. Prazos, disjuntor de leitura (`readBreaker` em `breaker.go`), backoff do `RetryPending` (`DeferRetry`) e a transação em voo (`inflight` em `chain_eth.go`): ADR 0006; os valores estão nas constantes do código (`service.go`, `breaker.go`).
- `EthRegistry.Register` é idempotente: se o hash já existe, devolve a transação original lida do evento `ProofRegistered`.
- Cada prova grava `on_chain_contract`; contratos anteriores ficam em `ETH_LEGACY_CONTRACTS` (só leitura, mesma rede). Contrato desconhecido → `ErrUnknownContract` → `SealPending`, nunca Adulterado. Sem re-registro automático (ADR 0004).
- `findRegistration` usa o `registeredAt` do contrato e busca binária pelo bloco com esse timestamp, filtrando logs só nesse intervalo.
- `Repository.FindByEventIDs` busca em lote (`IN` em lotes de 500, constante `lookupChunk` em `repository_common.go`). SQL escrito à mão no `repository_pg.go` e derivado para MySQL (ADR 0008).
- `GET /api/v1/blockchain/status`: `enabled`, `reachable`, `contractVerified`, `currentBlock`, `totalProofs`, `registeredProofs`, `pendingProofs`, `registrationFailures` (falhas de registro desde que o processo subiu).
- Testes: fakes no service e EVM simulado do go-ethereum para o adaptador (inclui o caso sem minerador automático).

### `verification`
- Relatório público de integridade por produto. Portas: `Products`, `Events`, `Verifier` (ligadas em `cmd/api` por adaptadores). `Verifier.Verify` recebe o produto, o evento e o hash da prova do evento anterior como está hoje no banco (a lista vem do mais recente para o mais antigo). Selo geral = o pior dos eventos (TAMPERED > PENDING > INTACT; NONE se não há eventos). Evento sem prova no banco conta como TAMPERED. Sucessoras (ADR 0028): para cada evento com prova local conferida, `Verifier.CheckSuccessor` diz qual prova está anotada on-chain como a seguinte; se for outra que não a do evento seguinte da linha do tempo, o evento vira TAMPERED (no topo, só depois de reler a linha do tempo); rede fora derruba INTACT para PENDING.
- Cache por produto e verificação dos eventos em paralelo: ADR 0006 (item 4); ajustes em `WithCacheTTL` e `verifyParallelism`.
- Rota `GET /api/v1/public/verifications/{productId}`: sem autenticação e sem dados de usuários.

## Plataforma (`backend/internal/platform/`)

### `db`
- `Open` por dialeto (`postgres` | `mysql`/`mariadb` com UTC, `parseTime`, `ClientFoundRows`); `Manager.WithinTx` guarda a transação no context (aninhada reaproveita) e abre sempre em READ COMMITTED, igual ao padrão do PostgreSQL (no MySQL/MariaDB, REPEATABLE READ dava foto antiga depois de esperar trava; ADR 0022); `Migrate` embutido; `Rebind`; `IsUniqueViolation`/`IsForeignKeyViolation`. ADR 0002.
- O sqlc gera `dbgen/pg` e `dbgen/mysql`. **Edite só o `repository_pg.go`**: o `_mysql.go` é derivado por `backend/scripts/derive-mysql-repos.sh`, e MySQL/MariaDB usam colação binária (ADR 0008).
- Testes de repository rodam via `dbtest.Each` (`docker-compose.test.yml`, `make db-up`). Por padrão, só no postgres 18, o banco da hml e da produção. Com `TEST_DB_TODOS=1` rodam também em mysql 8.0, mysql 8.4 e mariadb 11.8, no perfil `todos` do compose (ADR 0013). As imagens vêm do Docker Hub; `TEST_DB_IMAGE_PREFIX` (opcional) troca o registro, por exemplo `mirror.gcr.io/library/` em sessões na nuvem (ver `docs/regras-operacionais.md`, seção 2).

### `httpserver` e `httpx`
- `httpserver.New` (timeouts 5s/15s/30s/60s, `MaxHeaderBytes` 64 KiB, sobrescrevíveis por `Options`), `Recovery`, `SecurityHeaders` (CSP, `HSTSMaxAge`; `HSTS_MAX_AGE=0` desliga) e `LimitBodyMiddleware`.
- `httpx.RouteErrorsAsJSON` envolve o mux em `routes()` (por dentro do CORS): quando nenhuma rota casa (`mux.Handler` sem padrão), devolve `404 not_found` ou `405 method_not_allowed` (com `Allow`) no envelope JSON em vez do texto do `ServeMux`.
- `httpx.LimitBody` é o único ponto com `http.MaxBytesReader`. `httpserver` importa `httpx`, nunca o contrário (evita ciclo).
- Sem log de requisições e sem CSRF (auth é Bearer, sem cookies). O `WriteTimeout` global de 30 s vale; resposta longa exigiria `ResponseController.SetWriteDeadline`.

## Contrato HTTP (resumo; o completo está em `docs/api.md`)

- Leitura exige login; escrita (`POST` products/events) só `ADMIN` e `OPERATOR`; usuários só `ADMIN`; login/refresh/logout e verificação pública dispensam token (ADR 0003).
- Rota de SKU: `GET /api/v1/lookup/sku/{sku}` (`/products/by-sku/{sku}` colidia com `/products/{id}/events` no `ServeMux`).
- `POST events` devolve o evento com `transactionHash` (hash da prova) e `onChainTxHash` nulo enquanto pendente.
- Limite de taxa (`httpx.RateLimiter`, balde de fichas em memória): login 10/min por IP + 10 senhas erradas/15 min por par (IP, e-mail), contando só as falhas; refresh e logout 30/min por IP (balde comum); verificação pública 60/min por IP. Resposta 429 com `Retry-After`. A política é ligada em `cmd/api/routes.go`; os módulos não a conhecem. `RATE_LIMIT=false` desliga.
- IP do cliente: `httpx.ClientIP` só confia em `X-Forwarded-For` se a conexão vier de proxy listado em `TRUSTED_PROXIES` (usa o último hop não confiável); sem proxies declarados o cabeçalho é ignorado. Para os limites, `httpx.ByIP` agrupa IPv6 por /64 (`LimitKey`): quem tem um bloco /64 troca de endereço a cada pedido.
- CORS opcional (`CORS_ALLOWED_ORIGINS`, origens exatas, sem curinga, sem credenciais), desligado por padrão.
- Limitação conhecida: os limites são em memória, por instância. Com várias instâncias, mover para o proxy ou para armazenamento compartilhado.

## Sessão (ADR 0003, resumo)

Access JWT HS256 de 15 min (só HS256 aceito; `AUTH_JWT_SECRET` ≥ 32 bytes) + refresh opaco de 256 bits guardado só como SHA-256, 30 dias, uso único com rotação; reuso revoga a família inteira. Desativar usuário e trocar senha revogam todas as sessões; o perfil é relido do banco a cada refresh. Tabela `refresh_tokens` (migration `0002`).

## Contrato Solidity (`contracts/`)

- `ProofRegistry.sol` (Solidity 0.8.28, Foundry) guarda só `bytes32` hash e o timestamp do bloco. `register(hash)` só pelo `owner` imutável; reverte com `AlreadyRegistered`, `EmptyHash`, `NotOwner`, `ZeroOwner`; nunca sobrescreve.
- Binding Go gerado por `make bindings` em `backend/internal/platform/ethereum/proofregistry`: **não editar à mão**. Mudou o `.sol` → `make contracts-test` e `make bindings`, e commitar o binding junto.
- Redes e carteiras por ambiente: ADR 0004. Procedimento de deploy do contrato: `docs/runbook.md`, seção 4.

## Front-end (`frontend/`)

- Página pública de verificação `/v/{uuid}`. React 19 + Vite + TS estrito + TanStack Query, FSD. Os tokens de cor e tipografia ficam em `frontend/src/shared/styles/tokens.css`; desenho novo segue a "Aprovação de design" do `AGENTS.md` (ADR 0026).
- `entities/verification` valida o JSON da API na borda (`parseReport`) e tem o hook `useVerification` (1 retry só para rede/5xx). `widgets/verification-report` nunca esconde evento antigo `PENDING`/`TAMPERED` atrás de "ver anteriores". Caminho que não é `/v/{uuid}` não consulta o servidor.
- Em produção, servir `dist/` com fallback para `index.html` em `/v/*` e API na mesma origem (ou `CORS_ALLOWED_ORIGINS`).
- Testes: vitest (unitário/componente) + E2E Playwright (mobile e desktop). Os E2E que criam dados exigem `E2E_ADMIN_EMAIL`/`E2E_ADMIN_PASSWORD` e, contra URL remota, `E2E_ALLOW_WRITES=1`. Cores do selo em `src/shared/styles/tokens.css`.

## App Android (`mobile/`)

- Kotlin + Compose M3, minSdk 26. Camadas: `domain` (puro) / `data` (api, session, db Room, repo, work) / `ui`. DI manual em `AppContainer`. Versões de AGP e compileSdk: ver `mobile/build.gradle.kts` e `mobile/app/build.gradle.kts`.
- **Sessão, fila offline, dono dos dados locais, "verde só depois de verificar", desenho e marca:** ADR 0007. Onde está no código: `SessionManager` e `AesGcmBox` (sessão cifrada), `LocalDataGuard` em `data/session/LocalDataOwner.kt` (chamado por `SessionManager.login` via `othersQueued`, que segura o login com `ApiError.OtherUserQueue` quando há fila de outra conta, e `beforeSessionStart`; aviso na tela de login, ADR 0027), `OutboxProcessor` (puro, com `ApiError.isTransient()`) + `OutboxWorker` (WorkManager), regras puras da tela em `domain/ProofRefresh.kt`.
- **Detalhe do produto:** cargas numeradas (`loadGen`) para só a mais recente gravar na tela; recarga silenciosa não troca tela online por cache nem por erro; `watchPendingProofs` consulta de novo (esperas 3/5/8/13/20/30 s) só enquanto a tela está visível e há prova pendente vinda do servidor.
- **Decisão de produto (responsável, 2026-12-07)** fora do ADR: troca de perfil pelo link "Alterar perfil" (diálogo).
- **Marca no app:** `res/drawable/ic_brand.xml` (também foreground do ícone adaptativo, fundo branco) e `res/font/space_grotesk_bold.ttf` (OFL em `mobile/licenses`), copiados de `frontend/public/favicon.svg`.
- **UI:** componentes em `ui/common` (ícones próprios, sem `icons-extended`). Antes de codificar, conferir o desenho aprovado (protótipo em `docs/prototipo/` e, para telas novas, o desenho aprovado no Open-Pencil ou em mockup HTML, ADR 0026) e depois conferir no aparelho.
- **Lições que só apareceram no aparelho:** o Keystore recusa IV do chamador; `body.string()` na thread principal dá `NetworkOnMainThreadException` (o `HttpExecutor` usa `Dispatchers.IO`); `PreviewView` como `SurfaceView` vazava (usar modo `COMPATIBLE`). `adb reverse --remove` não derruba conexões já abertas (keep-alive): espere mais de 60 s antes de testar offline. Aparelho por cabo usa `http://localhost:8080/` (`127.0.0.1` é bloqueado pela network security config). Testes instrumentais desinstalam o app ao terminar.
- Roteiro de fumaça manual em `mobile/README.md`.
