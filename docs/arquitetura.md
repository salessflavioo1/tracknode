# Arquitetura: módulos, portas e contratos

Mapa do que o código faz e das regras que não aparecem só lendo um arquivo. As regras gerais (camadas, SOLID pragmático, invariantes) estão no `AGENTS.md`; as decisões, no knowledge-graph (`docs/knowledge-graph.jsonl`); este arquivo guarda o detalhe por módulo. Se algo aqui divergir do código, vale o código: corrija este arquivo na mesma mudança.

## Composição (`backend/cmd/api`)

- Única raiz de composição. `newRepos` escolhe os repositories do dialeto. `companyOf` dá a empresa do pedido aos handlers, `catalogItems` liga `catalog` a `product` e `event`, e `authCompanies`/`companyAdmins` ligam `auth` e `company`. Os adaptadores `eventProducts` e `eventProofs` ligam `event` a `product` e `proof`; `newApp` escolhe os repositories pelo dialeto de `DB_DRIVER`. `proofData` é a única função que monta o `proof.EventData` (evento + retrato do produto + hash anterior), usada para criar (`eventProofs.Record`) e para verificar (`verificationVerifier`).
- Config só por variáveis de ambiente (`cmd/api/config.go`): `HTTP_ADDR`, `DB_DRIVER`, `DB_DSN`, `AUTO_MIGRATE`, `AUTH_JWT_SECRET`, `AUTH_ACCESS_TTL`, `AUTH_REFRESH_TTL`, `ADMIN_EMAIL`/`ADMIN_PASSWORD` (semeia o 1º admin da empresa inicial), `PLATFORM_EMAIL`/`PLATFORM_PASSWORD` (cria a conta da plataforma; opcional), `ETH_RPC_URL`, `ETH_CONTRACT_ADDRESS`, `ETH_PRIVATE_KEY`, `ETH_CHAIN_ID`, `ETH_LEGACY_CONTRACTS`, `PROOF_RETRY_INTERVAL`, `TRUSTED_PROXIES`, `CORS_ALLOWED_ORIGINS`, `RATE_LIMIT`, `HSTS_MAX_AGE`, `PHOTOS_DIR` (vazia ou inacessível, só as fotos ficam desligadas), `SMTP_HOST`/`SMTP_PORT`/`SMTP_USERNAME`/`SMTP_PASSWORD`/`MAIL_FROM` (sem `SMTP_HOST`, só o e-mail fica desligado; pela metade, a partida falha), `ANDROID_APP_PACKAGE`. Modelo em `backend/.env.example`.
- Blockchain é opcional como um todo; ligada, exige contrato, chave e chain id. `ETH_CHAIN_ID` é obrigatório quando `ETH_RPC_URL` existe (sem padrão de mainnet) e é conferido contra o RPC na partida (`checkChainID`, 5 s; RPC inalcançável não impede a partida).
- Ordem dos middlewares em `main.go`, de fora para dentro: Recovery → SecurityHeaders → LimitBodyMiddleware (1 MiB) → `routes()` (CORS sobre o mux, depois auth e limite de taxa por rota).
- Expõe a API completa (auth, products, events, lookup, verificação pública, `blockchain/status`, `assetlinks.json`) e o reenvio periódico de provas. Contrato em `docs/api.md`.

## Módulos de domínio (`backend/internal/`)

### `company`
- Empresas (decisão empresas-isoladas). `Create` grava a empresa e o primeiro ADMIN na mesma transação (porta `Admins`). `UpdateSettings` é do ADMIN da empresa: nomes de exibição do agrupador e do item, e etapas oferecidas nas telas (`Steps`, só apresentação). `UpdateByPlatform` renomeia, desativa e reativa.
- `InitialID` é a empresa criada pela migration 0007, dona de tudo o que existia antes.

### `catalog`
- Coleções, modelos e geração de itens numerados (decisão itens-numerados). `Generate` trava a coleção, depois o modelo, confere o `clientBatchId` (tabela `item_batches`), numera a partir de `generated_count` e chama a porta `Items`, que grava cada item com o evento Criado e a prova, tudo na mesma transação.
- `ErrLocked`: com itens gerados, o modelo e o nome da coleção não mudam, porque a prova v3 os cobre.
- **Foto do modelo** (`photo.go`, decisão foto-do-modelo): porta `Photos`, ligada por `WithPhotos`; sem ela, trocar foto dá `ErrPhotosUnavailable` e o resto funciona. `cleanPhoto` regrava a imagem em JPEG, o que apaga os dados escondidos (local, aparelho). Cada troca gera um id novo e apaga o arquivo antigo depois de confirmar no banco.

### `ownership`
- **Código secreto** (`service.go`, decisão codigo-secreto): `Issue`, chamado na transação da geração, e `Reissue`, para itens que já existem e não têm dono. O banco guarda `HashCode(id, código)`; nenhuma rota lê o código depois.
- **Posse** (`possession.go`, decisão posse-dos-itens): `Claim`, `StartTransfer`/`AcceptTransfer`, `SetNotice`, `Release` e `ReleaseAll` (exclusão da conta). Toda mudança passa por `change`, que trava a conta e depois o item, nessa ordem. `Public` e `ForCompany` nunca devolvem o dono.
- Portas, ligadas em `cmd/api`: `Items` (travar e descrever o item), `Accounts` (conta de cliente ativa, travada) e `Timeline` (evento de posse com a prova, na mesma transação).
- Os limites de código errado (`Limits`) ficam no handler e só contam as falhas.

### `auth`
- **Empresa:** `User.CompanyID` nunca muda e vai no token; `Claims.consistent` exige empresa na equipe e nenhuma na plataforma. Gestão de usuários, trava de administradores e "último ADMIN" são por empresa. `enabled` (conta e empresa ativas) vale no login, no refresh e nas guardas que releem o banco. Guardas: `Read` (equipe, pelo token), `Write`, `Admin` e `Platform`.
- Perfis `ADMIN`/`OPERATOR`/`AUDITOR` (`AUDITOR` só lê). Porta `PasswordHasher` (bcrypt custo 12, máx. 72 bytes); senha mínima de 12 caracteres.
- `Authenticate` devolve sempre `ErrInvalidCredentials` (inexistente, errada ou inativo) e gasta um `Verify` com hash de referência quando o e-mail não existe.
- Sessão conforme decisão sessao-jwt-e-refresh; autorização por perfil nas rotas em `cmd/api/routes.go`. Leitura confia no perfil do token (até 15 min de atraso); gravação e gestão de usuários não (decisão perfil-conferido-no-banco): as guardas `RequireActiveWrite` (`Guards().Write`, produtos e eventos) e `RequireActiveAdmin` (`Guards().Admin`, `/users`) releem o usuário no banco a cada pedido, e `UpdateUser` e `CreateUserAs` exigem, dentro da transação, que quem pede esteja entre os ADMINs ativos travados (`ErrForbidden` → 403). `CreateUser`, sem ator, é só para o bootstrap.
- `Service.UpdateUser(ctx, actorID, id, UserPatch)` aplica perfil, situação e senha numa só transação (tudo ou nada). Regras no service: ninguém desativa nem rebaixa a própria conta; o último ADMIN ativo não pode ser desativado nem rebaixado (os ADMINs ativos são travados com `LockActiveAdmins` antes do usuário, sempre nessa ordem, então rebaixamentos simultâneos não passam juntos); desativar ou trocar a senha revoga as sessões. `Refresh` e `Login` travam o usuário (`FindByIDForUpdate`) antes de gravar refresh token, na mesma ordem (usuário, depois tokens); o `Login` só abre a sessão se o hash da senha conferida ainda é o do banco (decisão perfil-conferido-no-banco).
- **Painel web** (`panel.go`, decisão sessao-do-painel): `/auth/panel/{login,refresh,logout}` usam o mesmo service e os mesmos limites; muda só o transporte do refresh, num cookie `HttpOnly`.
- **Contas de cliente** (`customer.go`, decisão contas-de-cliente): cadastro e senha por código de e-mail (`email_codes`), troca de senha e exclusão. Portas `Mailer` (`WithMailer`; sem ela, `ErrMailUnavailable`) e `Possessions` (encerra as posses na exclusão). Guarda `Customer`, que relê o banco. `CUSTOMER` não tem empresa e fica fora da gestão de usuários.
- Limite de senhas erradas no handler (`WithLoginFailureLimiter`): por par (origem, e-mail), só a falha consome ficha; a origem vem de `cmd/api` (IP, IPv6 agrupado por /64).

### `product`
- Itens: produtos avulsos e itens numerados (`Numbered`, cópia do modelo feita na geração). `Get` filtra pela empresa; `GetPublic`, sem filtro, é só da verificação pública. A lista aceita filtros que se somam (`Filter`), e a porta `Timeline` (ligada em `cmd/api` ao módulo de eventos) dá o último registro de cada item. `Summary` conta por status. `Service.ApplyStatus` é a ponta que `event` usa via adaptador. SKU único por empresa (`ErrSKUConflict`). Campos opcionais usam string vazia, gravada como NULL.
- Não há rota de edição do cadastro: nome, SKU, origem, lote e descrição entram na prova dos eventos (decisões prova-v2-encadeada e prova-v3-itens). `GET /products` é paginado por cursor (decisão paginacao-por-cursor).

### `event`
- `Create` grava evento, muda o status do produto e grava a prova local **na mesma transação**; idempotente por `clientEventId` (inclusive na corrida: duplicate no insert devolve o vencedor). A chave é global, mas só é idempotente no mesmo produto: se o evento existente é de outro produto, `ErrClientEventConflict` (HTTP 409 `client_event_conflict`), sem gravar nada, nas duas pontas (conferência prévia e corrida).
- Portas declaradas no service: `Repository`, `TxRunner`, `Products` (`CheckOwned`, que barra produto de outra empresa antes de tudo, e `ApplyStatus`, que devolve o `ProductSnapshot` usado na prova), `Proofs` (`Record`, `Lookup`). Nunca importa `product` nem `proof`.
- Corrente de provas (decisão prova-v2-encadeada): dentro da transação, `Create` trava o último evento do produto (`LatestByProductForUpdate`), busca o hash da prova dele e o passa como `PrevHash` (sem prova legível, recusa com `ErrBrokenChain` em vez de recomeçar a corrente); o `OccurredAt` novo é sempre posterior ao do anterior (+1 µs se o relógio voltou).
- `GET` da lista é paginado por cursor (`ListByProductPage`, decisão paginacao-por-cursor); a verificação pública usa `ListByProduct`, com a lista inteira.
- A tabela de transições status → (etapa, status do produto) fica em `model.go` e parte da do protótipo, com `SOLD` a mais (11 status). `closed`, no mesmo arquivo, diz o que cabe depois de Entregue, Vendido e Cancelado (`ErrOutOfOrder`, decisão ordem-das-etapas). `CreateMany` registra a mesma etapa em até 100 itens, uma transação por item. Coordenadas em graus×1e5 (`int64`), precisão em cm.
- `CLAIMED` e `TRANSFERRED` (etapa `OWNERSHIP`) são da posse: a equipe não os registra e eles não mudam o status do produto.
- `OccurredAt` é o instante do servidor em µs e entra na prova; `RecordedAt` é o do aparelho.
- UUIDs são normalizados para a forma canônica minúscula (decisão repositories-mysql-derivados).

### `proof`
- Prova SHA-256 e registro on-chain. `Canonical(version, EventData)` gera JSON compacto de ordem fixa (timestamps UTC em micros, coordenadas em graus×1e5). A v1 cobre só o evento; a v2 (decisão prova-v2-encadeada) cobre também nome, SKU, origem, lote e descrição do produto e o hash da prova anterior do mesmo produto; a v3 (atual, decisão prova-v3-itens) acrescenta a empresa e os dados do item numerado. Cada prova grava `canonical_version` e é verificada na própria versão; versão desconhecida, entrada inválida ou hash gravado ilegível (`Proof.HashUnreadable`, que o repository marca em vez de falhar) vira `TAMPERED`; a prova ilegível fica fora do `Lookup` e o `RetryPending` só a adia. Mudar a canonização exige nova versão **e ADR**; os vetores fixos em `canonical_test.go` não se editam para "fazer passar".
- Fim da corrente (decisão sucessora-no-proofregistry): a prova guarda `PrevHash` (`proofs.prev_hash`); o reenvio confere o elo na linha do tempo (porta `Timeline`, `WithTimeline`, ligada a `event.Service.PrevProofHash`) e registra com `registerLinked`, que anota a prova como sucessora da anterior; `CheckSuccessor` lê a anotação (`successorOf`). Com o contrato antigo (sem o seletor de `successorOf` no bytecode), registra com `register` e não há o que dizer (`ErrLinksUnsupported`): apagar só o último evento continua não detectado até o deploy do contrato novo.
- `Service.Record` grava só a prova local e nunca chama a blockchain.
- Porta `ChainRegistry` (`Register(ctx, h, prev)`, `SuccessorsOf`, `Exists(ctx, contract, h)`, `Inspect`, `Contract`), implementada por `EthRegistry` em `chain_eth.go`, único arquivo que importa go-ethereum.
- `Verify` devolve `INTACT`/`PENDING`/`TAMPERED`. Prazos, disjuntor de leitura (`readBreaker` em `breaker.go`), backoff do `RetryPending` (`DeferRetry`) e a transação em voo (`inflight` em `chain_eth.go`): decisão verificacao-publica-resiliente; os valores estão nas constantes do código (`service.go`, `breaker.go`).
- `EthRegistry.Register` é idempotente: se o hash já existe, devolve a transação original lida do evento `ProofRegistered`.
- Cada prova grava `on_chain_contract`; contratos anteriores ficam em `ETH_LEGACY_CONTRACTS` (só leitura, mesma rede). Contrato desconhecido → `ErrUnknownContract` → `SealPending`, nunca Adulterado. Sem re-registro automático (decisão redes-ethereum-por-ambiente).
- `findRegistration` usa o `registeredAt` do contrato e busca binária pelo bloco com esse timestamp, filtrando logs só nesse intervalo.
- `Repository.FindByEventIDs` busca em lote (`IN` em lotes de 500, constante `lookupChunk` em `repository_common.go`). SQL escrito à mão no `repository_pg.go` e derivado para MySQL (decisão repositories-mysql-derivados).
- `GET /api/v1/blockchain/status` (contagens só da empresa de quem pede, menos `registrationFailures`, que é do processo inteiro): `enabled`, `reachable`, `contractVerified`, `currentBlock`, `totalProofs`, `registeredProofs`, `pendingProofs`, `registrationFailures` (falhas de registro desde que o processo subiu) e `chainId` (`NewHandler(svc, chainID)` recebe de `cmd/api` o `ETH_CHAIN_ID`; 0 sai como `null`).
- Testes: fakes no service e EVM simulado do go-ethereum para o adaptador (inclui o caso sem minerador automático).

### `verification`
- Relatório público de integridade por produto. Portas: `Products`, `Events`, `Verifier` (ligadas em `cmd/api` por adaptadores). `Verifier.Verify` recebe o produto, o evento e o hash da prova do evento anterior como está hoje no banco (a lista vem do mais recente para o mais antigo). Selo geral = o pior dos eventos (TAMPERED > PENDING > INTACT; NONE se não há eventos). Evento sem prova no banco conta como TAMPERED. Sucessoras (decisão sucessora-no-proofregistry): para cada evento com prova local conferida, `Verifier.CheckSuccessor` diz qual prova está anotada on-chain como a seguinte; se for outra que não a do evento seguinte da linha do tempo, o evento vira TAMPERED (no topo, só depois de reler a linha do tempo); rede fora derruba INTACT para PENDING.
- Cache por produto e verificação dos eventos em paralelo: decisão verificacao-publica-resiliente (item 4); ajustes em `WithCacheTTL` e `verifyParallelism`.
- Rota `GET /api/v1/public/verifications/{productId}`: sem autenticação e sem dados de usuários. O relatório traz `chainId`: `NewHandler(svc, chainID)` recebe de `cmd/api` o `ETH_CHAIN_ID` (0 com a blockchain desligada, que sai como `null`).
- `ownership` (tem dono e aviso) vem do módulo de posse pelo mesmo adaptador e não muda o selo; se a consulta falha, sai `null`.
- Nome da empresa e foto vêm de `company` e `catalog` pelo adaptador de `cmd/api` e não entram na prova: em qualquer falha ao buscá-los, a página sai sem eles e o selo continua dizendo o que houve.

## Plataforma (`backend/internal/platform/`)

### `db`
- `Open` por dialeto (`postgres` | `mysql`/`mariadb` com UTC, `parseTime`, `ClientFoundRows`); `Manager.WithinTx` guarda a transação no context (aninhada reaproveita) e abre sempre em READ COMMITTED, igual ao padrão do PostgreSQL (no MySQL/MariaDB, REPEATABLE READ dava foto antiga depois de esperar trava; decisão prova-v2-encadeada); `Migrate` embutido; `Rebind`; `IsUniqueViolation`/`IsForeignKeyViolation`. decisão persistencia-database-sql-sqlc.
- O sqlc gera `dbgen/pg` e `dbgen/mysql`. **Edite só o `repository_pg.go`**: o `_mysql.go` é derivado por `backend/scripts/derive-mysql-repos.sh`, e MySQL/MariaDB usam colação binária (decisão repositories-mysql-derivados).
- Testes de repository rodam via `dbtest.Each` (`docker-compose.test.yml`, `make db-up`): por padrão só no postgres 18; com `TEST_DB_TODOS=1`, também nos outros três bancos (`AGENTS.md`, decisão testes-so-postgresql). Sem o banco no ar, `make backend-test` (`TEST_DB_OBRIGATORIO=1`) e o CI falham; o `go test` direto pula esses testes. `TEST_DB_IMAGE_PREFIX` troca o registro das imagens (`docs/regras-operacionais.md`, seção 2).

### `files`
- `Disk` guarda arquivos numa pasta (`PHOTOS_DIR`), presa por `os.Root`. Grava num temporário e renomeia, então nunca se lê um arquivo pela metade (um processo morto no meio pode deixar um `.tmp-*`, sem efeito). Hoje só as fotos dos modelos.

### `mailer`
- `SMTP` envia uma mensagem (TLS direto na 465, STARTTLS obrigatório nas outras; sem cifra só na própria máquina). `Queue` envia em segundo plano, com 20 s por mensagem: o pedido nunca espera o servidor de e-mail. Falha vai para o log sem o endereço, e reiniciar perde a fila.

### `httpserver` e `httpx`
- `httpserver.New` (timeouts 5s/15s/30s/60s, `MaxHeaderBytes` 64 KiB, sobrescrevíveis por `Options`), `Recovery`, `SecurityHeaders` (CSP, `HSTSMaxAge`; `HSTS_MAX_AGE=0` desliga) e `LimitBodyMiddleware`.
- `httpx.RouteErrorsAsJSON` envolve o mux em `routes()` (por dentro do CORS): quando nenhuma rota casa (`mux.Handler` sem padrão), devolve `404 not_found` ou `405 method_not_allowed` (com `Allow`) no envelope JSON em vez do texto do `ServeMux`.
- `httpx.LimitBody` é o único ponto com `http.MaxBytesReader`. `httpserver` importa `httpx`, nunca o contrário (evita ciclo).
- Sem log de requisições. As rotas usam Bearer, sem cookies, e por isso não precisam de CSRF; a exceção é `/auth/panel`, que tem a própria proteção (decisão sessao-do-painel). O `WriteTimeout` global de 30 s vale; resposta longa exigiria `ResponseController.SetWriteDeadline`.

## Contrato HTTP (resumo; o completo está em `docs/api.md`)

- Leitura exige login; escrita (`POST` products/events) só `ADMIN` e `OPERATOR`; usuários só `ADMIN`; login/refresh/logout e verificação pública dispensam token (decisão sessao-jwt-e-refresh).
- Rota de SKU: `GET /api/v1/lookup/sku/{sku}` (`/products/by-sku/{sku}` colidia com `/products/{id}/events` no `ServeMux`).
- `POST events` devolve o evento com `transactionHash` (hash da prova) e `onChainTxHash` nulo enquanto pendente.
- Limite de taxa (`httpx.RateLimiter`, balde de fichas em memória): login 10/min por IP + 10 senhas erradas/15 min por par (IP, e-mail), contando só as falhas; refresh e logout 30/min por IP (balde comum); códigos por e-mail, com limite por minuto, por dia e no total (`docs/api.md`); verificação pública 60/min por IP; fotos 120/min por IP. Resposta 429 com `Retry-After`. A política é ligada em `cmd/api/routes.go`; os módulos não a conhecem. `RATE_LIMIT=false` desliga.
- IP do cliente: `httpx.ClientIP` só confia em `X-Forwarded-For` se a conexão vier de proxy listado em `TRUSTED_PROXIES` (usa o último hop não confiável); sem proxies declarados o cabeçalho é ignorado. Para os limites, `httpx.ByIP` agrupa IPv6 por /64 (`LimitKey`): quem tem um bloco /64 troca de endereço a cada pedido.
- CORS opcional (`CORS_ALLOWED_ORIGINS`, origens exatas, sem curinga, sem credenciais), desligado por padrão.
- Limitação conhecida: os limites são em memória, por instância. Com várias instâncias, mover para o proxy ou para armazenamento compartilhado.

## Sessão (decisões sessao-jwt-e-refresh e sessao-do-painel, resumo)

Access JWT HS256 de 15 min (só HS256 aceito; `AUTH_JWT_SECRET` ≥ 32 bytes) + refresh opaco de 256 bits guardado só como SHA-256, 30 dias, uso único com rotação; reuso revoga a família inteira. Desativar usuário e trocar senha revogam todas as sessões; o perfil é relido do banco a cada refresh. Tabela `refresh_tokens` (migration `0002`).

## Contrato Solidity (`contracts/`)

- `ProofRegistry.sol` (Solidity 0.8.28, Foundry) guarda só hashes `bytes32`: o timestamp do bloco de cada um e, no registro encadeado, qual prova é a sucessora (decisão sucessora-no-proofregistry). `register(hash)` e `registerLinked(hash, prev)` só pelo `owner` imutável; `successorOf(hash)`, `exists` e `registeredAt` são leitura. Reverte com `AlreadyRegistered`, `EmptyHash`, `NotOwner`, `ZeroOwner` e `SelfLink`; emite `ProofRegistered` e `ProofLinked`; nunca sobrescreve.
- Binding Go gerado por `make bindings` em `backend/internal/platform/ethereum/proofregistry`: **não editar à mão**. Mudou o `.sol` → `make contracts-test` e `make bindings`, e commitar o binding junto.
- Redes e carteiras por ambiente: decisão redes-ethereum-por-ambiente. Procedimento de deploy do contrato: `docs/runbook.md`, seção 4.

## Front-end (`frontend/`)

- Página pública de verificação `/v/{uuid}`. React 19 + Vite + TS estrito + TanStack Query, FSD. Os tokens de cor e tipografia ficam em `frontend/src/shared/styles/tokens.css`; desenho novo segue "Telas e design" do `AGENTS.md`.
- **Painel da equipe** em `/painel` (`app/panel`, carregado à parte da página pública): grupos, modelos, geração, itens, etapa em vários itens, folhas de impressão, equipe e ajustes; a conta PLATFORM vê só empresas. `shared/api/panel.ts` guarda o access token em memória e renova a sessão uma vez só entre abas (Web Locks). Um `QueryClient` por conta: nada de uma sobra para a outra. Os nomes da empresa aparecem no menu e nos títulos; os textos fixos dizem "item". As listas mostram "Registrada" ou "Pendente", nunca o selo: veredito só no item, depois de verificar.
- **Posse** na página pública (`OwnerNotice`: aviso de perda ou roubo acima do selo) e no item do painel (`Possession`). `/privacidade` é a política de privacidade, com texto provisório.
- **Folhas de impressão** (`features/print-sheets`): QR gerado no navegador (`qrcode-generator`). A de códigos secretos só existe enquanto a tela está aberta, porque o servidor não mostra o código de novo (decisão codigo-secreto).
- `entities/verification` valida o JSON da API na borda (`parseReport`) e tem o hook `useVerification` (1 retry só para rede/5xx). `widgets/verification-report` nunca esconde evento antigo `PENDING`/`TAMPERED` atrás de "ver anteriores". Caminho que não é `/v/{uuid}` não consulta o servidor. `txExplorerUrl` liga cada `onChainTxHash` ao Etherscan só para chain id 1 ou 11155111 e hash no formato de transação; fora disso, o hash aparece sem link.
- **Foto do modelo** (`features/model-photo`): o navegador reduz a imagem para até 1600 pixels e 1 MB antes de enviar. Na página pública, foto que não carrega some, junto com a legenda.
- Em produção, servir `dist/` com fallback para `index.html` em `/v/*` e API na mesma origem (ou `CORS_ALLOWED_ORIGINS`).
- Testes: vitest (unitário/componente), E2E Playwright (mobile e desktop) e `pnpm tela`; comandos e variáveis do E2E em `frontend/README.md`.

## App Android (`mobile/`)

- Kotlin + Compose M3, minSdk 26. Camadas: `domain` (puro) / `data` (api, session, db Room, repo, work) / `ui`. DI manual em `AppContainer`, que implementa `AppDeps`: os ViewModels recebem `AppDeps` (nos testes JVM, um container com fakes); o `ProductDetailViewModel` recebe só as funções e fluxos que usa, para os testes controlarem a ordem das respostas e o tempo. Versões de AGP e compileSdk: ver `mobile/build.gradle.kts` e `mobile/app/build.gradle.kts`.
- **Sessão, fila offline, dono dos dados locais, "verde só depois de verificar", desenho e marca:** decisão mobile-sessao-fila-dados-locais. Onde está no código: `SessionManager` e `AesGcmBox` (sessão cifrada), `LocalDataGuard` em `data/session/LocalDataOwner.kt` (chamado por `SessionManager.login` via `othersQueued`, que segura o login com `ApiError.OtherUserQueue` quando há fila de outra conta, e `beforeSessionStart`; aviso na tela de login, decisão perfil-conferido-no-banco), `OutboxProcessor` (puro, com `ApiError.isTransient()`) + `OutboxWorker` (WorkManager), regras puras da tela em `domain/ProofRefresh.kt`.
- **Sem conta** (`VisitorShell`, `ui/visitor`): abertura, leitor só de QR e a ficha pública do item, com os dados de `GET /public/verifications`. A equipe vê a mesma ficha ao abrir item de outra empresa (`DetailState.NotOurs`). A `MainActivity` é `singleTask`: com duas telas na pilha, a de baixo consumia o link do QR.
- **Cliente** (`CustomerShell`, `ui/customer`): abas Meus itens, Escanear e Conta, com a mesma entrada da equipe. O perfil da sessão escolhe a área. Sem cópia no aparelho: sem rede, mostra erro e "tentar de novo". `domain/ScanCode.kt` reconhece o QR do convite (`tracknode:transfer:`). O selo pendente é consultado de novo com as esperas de `domain/ProofRefresh.kt`.
- **Detalhe do produto:** cargas numeradas (`loadGen`) para só a mais recente gravar na tela; recarga silenciosa não troca tela online por cache nem por erro; `watchPendingProofs` consulta de novo (esperas 3/5/8/13/20/30 s) só enquanto a tela está visível e há prova pendente vinda do servidor.
- **Decisão de produto (responsável, 2026-12-07)** fora das decisões registradas: troca de perfil pelo link "Alterar perfil" (diálogo).
- **Link do Etherscan:** `domain/Explorer.kt` monta a URL (chain id 1 ou 11155111 e hash no formato de transação); a rede vem de `blockchain/status`, à parte da carga da tela. Sem ela, o código aparece sem link.
- **Busca:** `domain/Items.kt`, no aparelho e sobre a lista inteira (parte do código, nome, coleção ou lote, sem maiúsculas nem acentos). Dá o mesmo resultado sem rede.
- **Nomes da empresa:** `CompanyRepository` guarda no aparelho o nome dos itens e das etapas (`GET /company`); sem resposta, vale o que já se sabe ou o padrão ("Item", "Itens"). Sair ou trocar de conta apaga.
- **Etapa em vários itens:** `EventRepository.registerMany` põe um evento por item na fila, todos ou nenhum, e o `OutboxProcessor` envia um a um. O recusado fica marcado no próprio item. Evento novo de item que já tem outro na fila entra atrás dele, para as etapas não chegarem fora de ordem.
- **Room versão 2:** `MIGRATION_1_2` só acrescenta colunas a `products`. Mudança de schema nunca pode apagar a fila (`MigrationInstrumentedTest`).
- **QR code do produto:** `domain/ProductQr.kt` (endereço e matriz do QR, puro, com zxing) e `core/ProductLabel.kt` (`ProductLabels`: imagem da etiqueta, compartilhar por `FileProvider` restrito a `cache/etiquetas`, com o link público no texto (`shareText`), imprimir com `PrintHelper`); tela em `ui/products/ProductQrScreen.kt`. O domínio vem de `appLinkHost` (`BuildConfig.QR_HOST`), o mesmo do App Link. `ProductRepository.product` usa a cópia do aparelho primeiro, porque o cadastro não muda. Sair ou trocar de conta apaga as etiquetas do cache.
- **Marca no app:** `res/drawable/ic_brand.xml` (também foreground do ícone adaptativo, fundo branco) e `res/font/space_grotesk_bold.ttf` (OFL em `mobile/licenses`), copiados de `frontend/public/favicon.svg`.
- **UI:** componentes em `ui/common` (ícones próprios, sem `icons-extended`). Antes de codificar, conferir o desenho aprovado (protótipo em `docs/prototipo/` e, para telas novas, o desenho aprovado no Open-Pencil ou em mockup HTML, `AGENTS.md`) e depois conferir no aparelho.
- **Lições que só apareceram no aparelho:** o Keystore recusa IV do chamador; `body.string()` na thread principal dá `NetworkOnMainThreadException` (o `HttpExecutor` usa `Dispatchers.IO`); `PreviewView` como `SurfaceView` vazava (usar modo `COMPATIBLE`). Com a tela de borda a borda, o Android não a encolhe para o teclado: quem reserva o espaço é o `imePadding`, no `NavHost` (todas as abas) e no login. `adb reverse --remove` não derruba conexões já abertas (keep-alive): espere mais de 60 s antes de testar offline. Aparelho por cabo usa `http://localhost:8080/` (`127.0.0.1` é bloqueado pela network security config). Testes instrumentais desinstalam o app ao terminar.
- Roteiro de fumaça manual em `mobile/README.md`.
