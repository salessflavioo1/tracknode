# Regras operacionais do TrackNode

Regras que valem para qualquer sessão (local ou na nuvem) e que não cabem no `AGENTS.md` nem no runbook. Procedimentos passo a passo estão em `docs/runbook.md`; decisões e alternativas, em `docs/adr/`. Origem: migrado do knowledge-graph em 2026-12-13 (ADR 0005).

## 1. Coolify e infraestrutura

- O Coolify publica sozinho a cada push: na branch `hml` para o ambiente hml e na `main` para prod (`docs/runbook.md`). Portanto **entrar na `hml` já é publicar**.
- A regra de uso do MCP `coolify` e de outras APIs de infraestrutura está no `AGENTS.md` ("Produção").
- Nunca copiar URL, IP ou token do Coolify para arquivos versionados, documentação, mensagem de commit ou descrição de PR. O MCP do Coolify é local (`claude mcp add-json -s local`, a partir do `.mcp.json.example`) e nunca entra no `.mcp.json` versionado (ADR 0015); URL e token vêm de `${COOLIFY_MCP_URL}` e `${COOLIFY_TOKEN}`.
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
- Mudar o desenho de telas: segue a "Aprovação de design" do `AGENTS.md` (ADR 0026), depois codificar, depois conferir no aparelho. Capturas de tela só com dados fictícios, em `artifacts/screenshots/`.
- Mais regras e lições do app: `docs/arquitetura.md`, seção "App Android".

## 5. Harness do Claude Code

- `.claude/settings.json` é versionado: uma lista `allow` de comandos de leitura e teste e os hooks. Não há regras `ask` nem `deny`, e `defaultMode` é `acceptEdits` (ADR 0010): nenhum comando ou edição pede confirmação por permissão. As proibições valem como regra de conduta no `CLAUDE.md`/`AGENTS.md`; as únicas travas técnicas são o `pre-push` local e o pre-commit com Gitleaks. `settings.local.json` e o grafo são locais e fora do Git; o pre-commit barra os dois. O `.mcp.json` versionado não tem servidores (ADR 0026); MCPs locais (open-pencil, playwright, coolify) entram com `claude mcp add-json -s local` a partir do `.mcp.json.example`. Se alguém voltar a pôr servidor nele, o pre-commit o confere com `scripts/hooks/confere-mcp-json.js`, e o `SessionStart` avisa se tiver chave ou endereço literal (ADR 0015).
  Mudou o hook `pre-commit`: rode `mise run hooks` de novo para copiar a versão nova para `.git/hooks`.
- Hook `SessionStart` (`protocolo-sessao.sh`) só avisa (as regras já vêm do `CLAUDE.md`/`AGENTS.md`): pre-commit/pre-push/gitleaks ausentes, harness com mudança não commitada e branch `main`. Nunca corrige; a exceção é o preparo da nuvem (abaixo), que instala ferramentas só quando `CLAUDE_CODE_REMOTE=true`.
- Hook `PreToolUse` (`pre-edicao.sh`, ADR 0025): Bash que não tem `commit`, `gh pr create` nem `gh api` sai em bash puro, sem abrir `node`; o resto abre um único `node` para ler o JSON. Faz só três coisas:
  - **Trava de revisão** no commit e na abertura de PR (abaixo).
  - **Avisos no PR:** `[REVISAO DE ARQUITETURA]` para PR que leva `backend/internal/auth` (fora testes) sem revisão do `arquiteto-revisor` (`revisao.sh auth-pr`); `[TESTE DE TELA]` para PR que leva `frontend/src`. Nenhum dos dois recusa.
  - **Aviso de skill** em `Edit`/`Write` de arquivo de domínio cuja skill não foi carregada: `[SKILL DO DOMINIO]`, nunca recusa. Os marcadores ficam em `~/.cache/tracknode-skills/`; quem os grava é `skills-dominio.sh`, no PostToolUse da `Skill`, no `UserPromptSubmit` (`/skill`); o `SessionStart` de compactação os apaga.
- **Teste de tela leve (ADR 0020):**
  - **O que é:** `frontend/tela/verificacao.tela.spec.ts`, com configuração em `frontend/playwright.tela.config.ts`. Abre a página pública de verificação num Pixel 7 emulado, com a API simulada (`page.route`): selos Íntegro, Prova pendente e Adulterado, 404 e servidor fora do ar, sem rolagem lateral.
  - **Como rodar:** na pasta `frontend/`, `pnpm install` e depois `pnpm tela`. O Vite sobe sozinho; não precisa de back-end, banco nem credencial.
  - **Navegador:** na nuvem, usa o Chromium já instalado (`/opt/pw-browsers/chromium`). Fora dela, defina `PW_CHROMIUM_PATH` ou rode `pnpm exec playwright install chromium`.
  - **Quando:** antes de PR que leva `frontend/src` (fora testes unitários). Na abertura do PR, o `pre-edicao.sh` lembra com `[TESTE DE TELA]`, sem recusar. Não roda no CI; só o `tsc` do CI o confere.
- **Plugins sincronizados na nuvem (ADR 0020):** o `.claude/settings.json` desliga `engineering@synced` e `productivity@synced` (`enabledPlugins`). Os servidores MCP deles (Slack, Notion, Asana, Linear, Atlassian, Monday, ClickUp, GitHub Copilot, PagerDuty, Datadog) sempre falham no proxy da nuvem. Para tê-los de volta neste repositório, ligue-os em `.claude/settings.local.json`.
- **Trava de revisão (ADR 0018, corrigida no ADR 0019):** o `pre-edicao.sh` recusa, com `[REVISAO DE ARQUITETURA]`, `git commit` e abertura de PR (`gh pr create`, `gh api …/pulls` com campos, ferramenta MCP `*create_pull_request`) que levem `backend/db/migrations/**` ou `.go` de `backend/cmd/api` (fora testes) com conteúdo que o subagente `arquiteto-revisor` não revisou nesta sessão. A revisão vale só para o conteúdo exato revisado.
  - **Arquivos conferidos:**
    - no commit: os do índice; com `git add` ou `commit -a` no mesmo comando, os alterados e novos na versão da árvore;
    - no PR: a diferença `base...head` do próprio PR, na versão do head. A branch de origem vem de `head=`, `--head` ou do campo `head` do MCP; sem ela, vale o `HEAD` local. A base padrão é `hml`. Vale `origin/<ramo>` se existir.
  - **Marca:** `~/.cache/tracknode-revisao/<sessão>/revisado`, com uma linha `caminho<TAB>hash` por arquivo sensível. Entram as versões da árvore e do índice e `deleted` para remoções. Quem a grava é o `revisao.sh`, no PostToolUse de `Agent`/`Task` com `subagent_type: arquiteto-revisor`. As revisões se somam, e a compactação não apaga a marca.
  - **PR de outra branch:** faça checkout dela e rode o `arquiteto-revisor` ali. A trava usa refs locais: rode `git fetch` antes.
  - **Sem recusa:** `TRACKNODE_REVISAO_MODO=aviso`, sem `session_id`, ou com base ou head de PR desconhecidos (nesse caso, só avisa).
- **Testes do harness:** `bash scripts/testa-hooks.sh` roda todos os grupos de `scripts/testa-hooks.d/`; o job `harness` do CI o roda em todo PR (ADR 0025).
- Subagentes `explorador-rapido` e `arquiteto-revisor`: quando cada um é obrigatório está no `CLAUDE.md` (o explorador nunca é); achados são hipóteses até conferidos em `caminho:linha`.
- Para instalar os hooks Git locais: `mise run hooks` (pre-commit com Gitleaks e pre-push contra push direto em `hml`/`main`). Gitleaks usa o `.gitleaks.toml` do projeto.
- Sessões na nuvem (ADR 0011): o `SessionStart` chama `scripts/preparo-nuvem.sh`, que só age com `CLAUDE_CODE_REMOTE=true`. Ele instala os hooks do git na hora e, em segundo plano, liga o `dockerd` e deixa Node/pnpm do `mise.toml`, `gitleaks`, `forge` e `solc` prontos (mise quando a rede deixa; senão nodejs.org, npm, releases do GitHub e `go install`). As versões vêm fixas do `mise.toml` e do `contracts/foundry.toml`; os downloads diretos do Foundry e do `solc` só valem se o sha256 bater com o da função `sha_de` do script (mudou a versão: acrescente o sha256 novo lá). Estado e log em `~/.local/share/tracknode-preparo/`; para rodar de novo em primeiro plano: `bash scripts/preparo-nuvem.sh --agora`. No omarchy não faz nada.
- **Um PR de harness por vez (ADR 0014).** Harness aqui é `CLAUDE.md`, `AGENTS.md`, `.claude/**`, `scripts/hooks/**`, `scripts/testa-hooks*`, `.github/workflows/**`, `.gitleaks.toml` e `.gitignore`. Se dois trabalhos mexem nele, o segundo PR só abre depois do merge do primeiro, numa branch criada da `hml` já atualizada. Se um PR de harness já está aberto, o outro trabalho espera, ou entra como commit nesse PR, a pedido do responsável. PR que não toca o harness segue em paralelo normalmente.
- **Onde os PRs paralelos não conflitam (ADR 0014):**
  - ADR nova: acrescente uma linha no fim de `docs/adr/indice.md`. Esse arquivo tem `merge=union`, então duas linhas novas se juntam sozinhas. Se ela substitui outra, mude no mesmo PR a linha da antiga (ADR 0021): no union, uma linha mudada pelos dois lados fica duplicada, sem aviso. Depois de um merge, confira se o número não repetiu e se nenhuma linha ficou duplicada; o grupo `15-adr-indice.sh` do testa-hooks acusa os dois casos.
  - Caso novo de teste dos hooks: entra no grupo do assunto em `scripts/testa-hooks.d/`. Um assunto novo ganha arquivo novo (`NN-assunto.sh`). Cada grupo imprime `ok`/`FALHA` por caso e sai com o nº de falhas. O `testa-hooks.sh` roda todos, soma e acusa grupo que quebrou no meio.

## 6. Documentação como memória

- Esta pasta `docs/` é a memória do projeto (ADR 0005). Quem muda módulo, porta, variável de ambiente, migration ou regra de operação atualiza o documento correspondente na mesma mudança.
- Ao encontrar documento que diverge do código, corrija o documento (e, se for ADR que vale, siga a ADR e avise o responsável sobre a divergência).
- ADRs (ADR 0021): o índice `docs/adr/indice.md` diz qual vale; ADR aprovada não se edita, é substituída por uma nova. Ajuste pequeno de trava ou hook não vira ADR.
