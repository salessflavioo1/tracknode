# AGENTS.md — Diretrizes do Projeto (Projeto Modular)

## Visão Geral e Stack

Monólito modular construído do zero com foco em simplicidade operacional, tipagem forte e baixo acoplamento.

- **Back-end:** Go idiomático (imperativo) · Arquitetura em Camadas Modular · `net/http` · `database/sql` nos quatro bancos, com `sqlc` por dialeto: `pgx` (via `pgx/v5/stdlib`) no PostgreSQL e `go-sql-driver/mysql` no MySQL/MariaDB (ADR 0002).
- **Bancos de Dados Suportados (Multi-SGBD):** PostgreSQL (LTS mais recente), MySQL 8.0, MySQL (LTS mais recente) e MariaDB (LTS mais recente). hml e produção rodam PostgreSQL, então os testes de integração usam só o PostgreSQL 18 por padrão. `TEST_DB_TODOS=1` inclui MySQL 8.0, MySQL 8.4 e MariaDB 11.8, e é obrigatório ao mexer em migration, query ou repository do dialeto MySQL (ADR 0013).
- **Front-end:** TypeScript (paradigma funcional) · Feature-Sliced Design (FSD) · React · Vite · TanStack Query.
- **Mobile (app de operação):** Android nativo · Kotlin · Jetpack Compose (Material 3) · Room (cache offline) · WorkManager (fila offline) · Android Keystore (tokens) · App Links (QR `/v/{id}`) · CameraX/ML Kit (QR e EAN-13). Fica em `mobile/`.
- **Blockchain:** Solidity · Foundry (`forge` testes/deploy, `anvil` Ethereum local) · bindings Go via `abigen` (go-ethereum). Contrato `ProofRegistry` em `contracts/`.
- **Produto:** Rastreabilidade e antifalsificação. Cada evento logístico gera uma prova SHA-256 registrada no `ProofRegistry` (Ethereum), verificável por QR code numa página pública (`frontend/`) com selo de integridade. O sistema continua operando se a blockchain cair.
- **Organização de Domínios:** Módulos de negócio isolados no back-end e fatias organizadas por domínio e funcionalidade no front-end.
- **Memória do projeto (ADR 0005):** o que o time sabe vive em arquivos versionados, para valer também em sessões na nuvem. Leia primeiro `docs/arquitetura.md` (módulos, portas, contratos), `docs/regras-operacionais.md` (Coolify, migrations e `AUTO_MIGRATE`, blockchain, app Android, harness), `docs/api.md` (contrato HTTP, limites de abuso, CORS), `docs/runbook.md` (deploy, rollback, backup, segredos, smoke) e o índice de decisões `docs/adr/indice.md` (veja "Decisões": não se leem as ADRs em geral). Ordem de verdade: código > ADR aprovado > documentos. Mudou módulo, porta, variável de ambiente, migration ou regra de operação: atualize o documento na mesma mudança. Armadilha ou regra de operação descoberta vai para `docs/regras-operacionais.md` (ou `docs/arquitetura.md`, se for de módulo), com a origem. Nenhum documento registra segredo, token, chave, IP de servidor ou URL de infraestrutura. O knowledge-graph está congelado: não se consulta nem se atualiza (ADR 0005).
- **Trava de docs (ADR 0018):** edição num módulo (`backend/internal/<mod>`, `backend/cmd/api`, `backend/db`, `contracts/`, `frontend/src`, `mobile/app/src`) é recusada pelo hook, com `[DOCS DO MODULO]`, até a sessão ler com a ferramenta `Read` o documento dele: `docs/arquitetura.md` (migration: `docs/regras-operacionais.md`). Módulo do backend sem seção em `docs/arquitetura.md` só recebe aviso, e a seção se cria na mesma mudança. Depois da compactação, a recusa volta até nova leitura. Escape do responsável: `TRACKNODE_DOCS_MODO=aviso`.
- **Decisões (ADR 0021):** ADRs numeradas em `docs/adr/`. Uma ADR que vale prevalece sobre texto antigo de skill ou documento; ao mudar uma decisão, atualize na mesma mudança o AGENTS.md e as skills que a citam.
  - **Leia o índice, não as ADRs:** `docs/adr/indice.md` tem uma linha por ADR com o estado (`vale`, `substituída`, `abandonada`, `proposta`) e por qual foi substituída, no todo ou em parte. Abra só a ADR que o assunto pede, e só as que valem.
  - **Substituir, não remendar:** decisão que muda vira ADR nova (próximo número, as mesmas seções), com a linha `- Substitui: ADR NNNN` e a parte, se for parcial. A ADR antiga não se edita; no mesmo PR, muda só a linha dela no índice.
  - **ADR só para decisão de verdade:** arquitetura, contrato entre módulos ou com a API, permissões (quem pode fazer o quê), modelo de dados, dependência nova, regra de negócio que vale para mais de uma tela, escolha de ferramenta ou política do processo. Ajuste pequeno de trava ou hook (mensagem, caso esquecido, bug) não vira ADR: o porquê fica no comentário do hook e na descrição do PR, com caso no testa-hooks.
  - **Índice e merge:** a linha nova entra no fim; o `merge=union` do `.gitattributes` junta duas linhas novas sem conflito. Marcar uma ADR antiga muda uma linha existente; depois do merge, confira se ela não ficou duplicada.
  - "Retroativa" (no cabeçalho das ADRs 0006 a 0008): a decisão já estava implementada quando a ADR foi escrita.

## Arquitetura e Fronteiras

### Back-end (`backend/internal/<dominio>/`)

- **Fluxo interno unidirecional:** `handler` (HTTP) → `service` (regras de negócio) → `repository` (persistência SQL).
- **SOLID pragmático (apenas S e ID):**
  - **S (Single Responsibility):** Cada camada e pacote tem responsabilidade única. `handler` não contém regra de negócio; `repository` não decide regra de domínio.
  - **I & D (Interface Segregation & Dependency Inversion):** Somente o `service` (consumidor) define interfaces pequenas para suas dependências externas (Repository ou portas entre módulos). Não crie interfaces genéricas ou desnecessárias.
- **Isolamento entre módulos:** Os módulos de domínio não podem importar pacotes internos uns dos outros livremente. Integrações entre domínios ocorrem via contratos explícitos (interfaces/DTOs) compostos na camada de composição/entrada (ex.: `cmd/api`).
- **Isolamento Multi-SGBD:** Detalhes de driver e dialeto SQL (PostgreSQL, MySQL 8.0/LTS, MariaDB LTS) ficam restritos à camada `repository` e `db/`. O `service` nunca depende de sintaxe ou comportamento específico de um banco.
- **Serviços externos nunca bloqueiam nem mentem:** chamadas externas têm prazo; a falha de um serviço externo não derruba a operação principal nem vira veredito falso para o usuário (use estado "pendente/indisponível").
- **Trava de revisão (ADR 0018 e 0019):** commit ou abertura de PR que leve migration (`backend/db/migrations/**`) ou contrato entre módulos (`.go` de `backend/cmd/api`, fora testes) é recusado pelo hook, com `[REVISAO DE ARQUITETURA]`, se o conteúdo exato desses arquivos não foi revisado pelo subagente `arquiteto-revisor` na sessão. Mudou depois da revisão, revise de novo. No PR, contam os arquivos da diferença `base...head` do próprio PR; para PR de outra branch, faça checkout dela antes de revisar. Escape do responsável: `TRACKNODE_REVISAO_MODO=aviso`. Autorização (`backend/internal/auth`, fora testes) só ganha aviso, e só na abertura do PR: nunca recusa, nem no commit. Quando o `arquiteto-revisor` é obrigatório (inclusive `proof` e repositórios, sem trava) está no `CLAUDE.md`.

#### Módulos de domínio e prova on-chain

- **Módulos:** `auth` (usuários e perfis `ADMIN`/`OPERATOR`/`AUDITOR`), `product` (produtos e lotes), `event` (eventos logísticos da cadeia), `proof` (prova SHA-256 e registro on-chain) e `verification` (relatório público de integridade por produto, com portas ligadas em `cmd/api`; detalhes em `docs/arquitetura.md`).
- **Porta `proof` → blockchain:** o `service` de `proof` declara uma interface pequena (ex.: `ChainRegistry` com registrar e consultar hash). O adaptador `go-ethereum` fica em `backend/internal/proof/chain_eth.go`, usa o binding gerado pelo `abigen` em `backend/internal/platform/ethereum/proofregistry` e é injetado em `cmd/api`. Nenhum `service` importa go-ethereum nem conhece detalhes de Ethereum.
- **Porta `event` → `proof`:** `event` define a porta de que precisa (calcular e registrar prova de um evento); `cmd/api` conecta os módulos. `event` nunca importa `proof` diretamente.
- **Blockchain nunca bloqueia o evento:** o evento e a prova SHA-256 local são gravados no banco na mesma transação. O registro on-chain é assíncrono; se falhar, o evento permanece com `onChainTxHash` nulo (prova pendente) e um reenviador tenta de novo quando a rede voltar. Falha de blockchain nunca retorna erro ao criador do evento.
- **Selo de integridade (verificação):** `Íntegro` só com prova local conferida **e** registro on-chain conferido; `Prova pendente` quando a prova local confere mas o on-chain não foi confirmado; `Adulterado` quando os dados atuais não batem com a prova ou com o registro on-chain.
- **Contrato (`contracts/`):** `ProofRegistry` guarda apenas o hash (nunca dados de negócio ou pessoais), é imutável por evento (registrar duas vezes o mesmo hash não sobrescreve) e emite evento Solidity no registro. Testes em `forge`; deploy local em `anvil`. Chaves e RPC vêm de ambiente, nunca do repositório.
- **Endpoint público de verificação:** rota somente leitura, sem autenticação, que devolve apenas dados de verificação (produto, linha do tempo, selo). Sem dados de usuários.

### Mobile (`mobile/`)

- **Cliente do mesmo back-end HTTP.** Regra de negócio e prova ficam no servidor; o app só valida formato.
- **Offline:** leituras vêm do Room; eventos criados sem rede entram na fila do WorkManager com `clientEventId` (UUID) idempotente e são reenviados quando a rede volta. Resposta 403 da fila deixa o item visível como não enviado.
- **Navegação:** quatro abas (Início, Produtos, Escanear, Perfil), cada uma com pilha própria. App Link `/v/{id}` abre o produto na aba Escanear (guarda o link até o login).
- **Segredos:** tokens no Android Keystore. Nunca em `SharedPreferences` em texto puro.
- **Protótipo de referência:** `docs/prototipo/tracknode-prototipo-app.html` (cenários de rede, blockchain, perfil e permissões).

### Front-end (`frontend/src/`)

- **Escopo:** página pública de verificação por QR (`/v/{id}`) e, se necessário, ferramentas web. O app de operação é o `mobile/`.

- **Hierarquia estrita FSD (de cima para baixo):** `app` → `pages` → `widgets` → `features` → `entities` → `shared`.
- Camadas inferiores nunca importam camadas superiores, e fatias da mesma camada não se importam diretamente.
- Priorize dados imutáveis (`readonly`), funções puras para regras/transformações e tipos discriminados / `Result` para falhas previsíveis.

## Invariantes de Código e Domínio

- **Go Idiomático:** Fluxo imperativo explícito com tratamento imediato de erros (`if err != nil`), contexto propagado (`context.Context`) e SQL explícito sem ORMs.
- **Persistência Portável:** Schema, migrations e queries devem respeitar os engines suportados (PostgreSQL LTS, MySQL 8.0, MySQL LTS e MariaDB LTS), com seleção do banco ativo feita exclusivamente na inicialização (`cmd/api`).
- **Prova SHA-256:** o hash é calculado sobre uma serialização canônica e determinística do evento (campos em ordem fixa, UTF-8, sem espaços variáveis). A mesma função de canonização é a única fonte para criar e para verificar a prova.
- **Timestamps:** UTC com precisão de microssegundos (ISO-8601 com `Z`), iguais em PostgreSQL, MySQL e MariaDB.
- **Idempotência:** criação de evento aceita `clientEventId` (UUID) e repetir o mesmo `clientEventId` não duplica o evento.
- **Senhas:** mínimo de 12 caracteres, armazenadas só com hash forte (argon2id ou bcrypt). Nunca registre senha, token ou chave privada em log.
- **Configuração segura:** configuração só por variáveis de ambiente. Nada que aponte para produção (URL, rede, chave, chain id) tem valor padrão; ausente, a aplicação falha na partida.
- **Sessão (ADR 0003):** access token JWT HS256 de 15 min + refresh token opaco de uso único com rotação, guardado só como SHA-256. Rotas de leitura exigem login, escrita exige `ADMIN`/`OPERATOR`, gestão de usuários só `ADMIN`; apenas login/refresh/logout e a verificação pública dispensam token. Contrato em `docs/api.md`.
- **TanStack Query:** Queries e mutations de domínio residem em `entities/<dominio>` (ou `features/<acao>` quando envolver fluxo composto), com invalidação explícita de cache.

## Segurança e Proteção de Segredos

- **Proibição de segredos e endereços sensíveis:** Nunca versione chaves privadas, tokens, senhas, arquivos `.env` reais, dumps de banco ou endereços/IPs de infraestrutura (como servidores Coolify) no repositório. No Git devem constar apenas arquivos `.env.example` e `.mcp.json.example` com valores vazios, `${VARIAVEL}` ou placeholders fictícios.
- **`.mcp.json` versionado só sem segredo (ADR 0015):** hoje tem só o Stitch, com a chave em `${STITCH_API_KEY}`. URL só `https` com nome de host; todo cabeçalho e `env` é `${VARIAVEL}`. O pre-commit barra o resto. MCPs locais (memory, playwright, open-pencil, coolify) entram com `claude mcp add-json -s local`, a partir do `.mcp.json.example`, e nunca no `.mcp.json`.
- **Integridade do Git e Hooks:** É estritamente proibido aos agentes usar `git add -f` para forçar a inclusão de arquivos ignorados ou pular hooks de segurança (`--no-verify`). Sempre revise `git status` e `git diff --staged` antes de commitar. O pre-commit roda o Gitleaks com o `.gitleaks.toml` do projeto.
- **Produção:** MCPs e APIs de infraestrutura (ex.: Coolify) são usados só para leitura (listar, status, logs, backups), salvo pedido explícito do responsável para deploy, variável de ambiente, restart, rollback ou ação no servidor; detalhes em `docs/regras-operacionais.md`, seção 1. Testes E2E/smoke contra ambiente remoto são somente leitura por padrão (`E2E_ALLOW_WRITES=1` libera a escrita).
- **Evidências visuais seguras:** Capturas de tela em `artifacts/screenshots/<fluxo>.png` devem conter exclusivamente dados de demonstração/fictícios (o Gitleaks não inspeciona texto dentro de imagens).

## Fluxo de Branches

- **`hml` (homologação):** branch padrão do repositório no GitHub e branch de integração; o Coolify publica a cada push nela. O código entra na `hml` só por PR, com o `CI ok` verde (ADR 0009).
- **`main` (produção):** só recebe o que já foi validado em `hml`, por PR `hml` → `main`, e somente quando o responsável pedir.
- **Branches de trabalho** (sessões `claude/<tema>`, PRs de dependências) nascem da `hml` e voltam para ela por PR. Commit e push nelas são livres; abrir o PR para a `hml` é o fim normal do trabalho.
- **Aprovação no merge:** o responsável aprova e mescla o PR. Push direto na `hml`/`main`, merge de PR, mudar a branch padrão ou criar, apagar ou forçar (`--force`) branches remotas só com pedido explícito. Não há proteção de branch no GitHub (plano gratuito): a única trava técnica é o hook `pre-push` local; o resto é regra de conduta.

## Pirâmide de Testes Pragmática

- **~70% Unitários:** Regras de negócio no `service` (usando fakes leves para as interfaces do domínio) e funções puras no front-end.
- **~25% Integração:** Camada `repository` contra instâncias reais dos SGBDs suportados e `handler` com `net/http/httptest`.
- **Contrato:** `forge test` cobre registro, imutabilidade e consulta do `ProofRegistry`. O adaptador Go roda em teste de integração contra o EVM simulado em processo do go-ethereum (`ethclient/simulated`, sem rede); o `anvil` serve ao ambiente local de desenvolvimento; `service` usa fake da porta da blockchain, incluindo o cenário "blockchain fora do ar".
- **Mobile:** unitários JVM para ViewModels e regras puras; instrumentados só para Room e WorkManager.
- **~5% E2E:** Apenas fluxos críticos ponta a ponta com Playwright (`pnpm e2e` na pasta `frontend/`, com o back-end no ar). O teste de tela leve (`pnpm tela`, API simulada) roda antes de PR que mexe no frontend, fora do CI (ADR 0020).
- **Testes e CI não se removem para "destravar" uma tarefa.** Teste falhando se corrige ou se reporta; remover/desativar teste, CI ou checagem exige pedido explícito.

## Uso de MCPs (Design e Navegador)

- **Telas e fluxos novos:** 1) alinhar estrutura e estados no Stitch MCP, a ferramenta de design padrão, e obter aprovação como em "Aprovação de design" abaixo (o Open-Pencil MCP é só a alternativa, nos casos listados abaixo); 2) implementar em FSD; 3) rodar o teste de tela leve (`pnpm tela`, abaixo), validar em `localhost` com o Playwright MCP e salvar capturas em `artifacts/screenshots/<fluxo>.png`. Evite reabrir frames inteiros para microajustes que se resolvem no código. Não crie skill só para invocar um MCP.
- **Stitch MCP (ADR 0015):** servidor remoto do Google (`https://stitch.googleapis.com/mcp`), com a chave em `STITCH_API_KEY`, que funciona também na nuvem. Leitura (`list_projects`, `get_project`, `list_screens`, `get_screen`, `list_design_systems`) roda sem confirmação. Gerar, editar ou apagar (`generate_screen_from_text`, `edit_screens`, `delete_project`…) pede confirmação. Gerar e editar se fazem para a aprovação de design de uma tela nova ou mudada (abaixo) ou a pedido do responsável; apagar, só a pedido dele. Telas geradas no Stitch são referência de desenho: o código segue FSD e os tokens do projeto. Nada de dado real ou pessoal nos prompts.
- **Open-Pencil MCP (alternativa ao Stitch, ADR 0015):** MCP local (`stdio`), que só existe na máquina de quem o adicionou com `claude mcp add-json -s local`. Use só quando:
  - o Stitch não está disponível: sem `STITCH_API_KEY` ou com o serviço fora do ar;
  - o trabalho pede um arquivo de design local, editável fora do Stitch.

  Diga ao responsável que usou a alternativa e por quê; o desenho aprovado volta para o Stitch quando ele estiver disponível.
- **Aprovação de design (ADR 0017):** antes de implementar uma tela nova ou mudada (layout, estrutura, estados ou fluxo que o usuário vê), a sessão:
  1. gera ou edita o desenho no Stitch, sem dado real ou pessoal no prompt;
  2. manda na conversa o link do projeto no Stitch (`stitch.withgoogle.com`) e uma imagem da tela (o `screenshot.name` do `get_screen`, baixado com `download_file` e enviado como arquivo);
  3. só codifica depois do "aprovado" do responsável; pedido de ajuste volta ao passo 1.

  Mudança que não altera o que se vê (lógica, teste) não precisa de aprovação. Com o Open-Pencil, vale o mesmo, com o arquivo local e uma imagem dele. O hook não confere a aprovação: é regra de conduta.
- **Aviso do MCP de design (ADR 0016, 0017 e 0020):** edição de tela numa sessão que ainda não chamou `mcp__stitch__*` nem `mcp__open-pencil__*` recebe do hook o aviso `[MCP DE DESIGN]`, que some depois da consulta e volta depois da compactação. Tela é `frontend/src/pages`, `frontend/src/widgets` e `mobile/.../ui` (fora ViewModels e testes). Por padrão o hook só avisa; com `TRACKNODE_DESIGN_MODO=trava` (e `STITCH_API_KEY`), ele recusa a edição até a consulta. A aprovação de design acima vale nos dois casos.
- **Teste de tela leve (ADR 0020):** mexeu em `frontend/src`, rode `pnpm tela` na pasta `frontend/` antes de abrir o PR e diga o resultado. É um teste curto do Playwright, com celular emulado e API simulada, que cobre a página pública de verificação, sem back-end e fora do CI. Na abertura de PR, o hook lembra, com `[TESTE DE TELA]`, sem recusar.
- **Playwright MCP:** prefira *accessibility snapshots* (árvore textual); *screenshots* só para conferir layout.
- **Restrição de Contexto:** acione MCPs só quando a tarefa exigir contexto visual ou de navegador; para arquivos e logs, use ferramentas nativas.
