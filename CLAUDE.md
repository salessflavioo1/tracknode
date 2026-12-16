@AGENTS.md

## Roteamento de Skills (`.claude/skills/`)

Carregue e siga a skill correspondente à tarefa antes de escrever código:

- `arquitetura-modular`: Ao criar novos módulos, portas, contratos entre domínios ou alterar estrutura de pastas e seleção de SGBD.
- `go-idiomatico`: Ao criar ou modificar handlers, services, repositories, migrations, queries `sqlc`/SQL ou modelos em Go.
- `frontend-fsd`: Ao criar ou modificar fatias FSD, componentes React, hooks TanStack Query ou tipos TypeScript.
- `testes-pragmaticos`: Ao escrever ou revisar testes unitários, de integração (multi-SGBD / HTTP) ou E2E.
- Sem skill dedicada (seguir o AGENTS.md e o ADR `docs/adr/0001-stack-mobile-blockchain-e-prova.md`): `contracts/` (Solidity/Foundry) e `mobile/` (Kotlin/Compose). Em `proof` ou no contrato, use também `arquitetura-modular`.
- O hook de edição recusa uma vez, com `[SKILL DO DOMINIO]`, a primeira edição de um arquivo cuja skill ainda não foi chamada na sessão, e diz qual skill é (ADR 0012). Chame-a com a ferramenta `Skill` e repita a edição. A recusa não se repete; o aviso some depois que a skill é carregada. `TRACKNODE_SKILL_MODO=aviso` deixa só o aviso.
- Em arquivo de tela (`frontend/src/pages`, `frontend/src/widgets`, `mobile/.../ui`), o hook avisa, com `[MCP DE DESIGN]`, até a sessão consultar o Stitch (ou o Open-Pencil): consulte o desenho antes de seguir. Só recusa com `TRACKNODE_DESIGN_MODO=trava` (ADR 0016, 0017 e 0020). Só o que muda o visual pede o desenho: tela nova, layout, componente novo ou fluxo novo só se codifica depois do "aprovado" do responsável ao link do projeto no Stitch e à imagem da tela mandados na conversa (AGENTS.md, "Aprovação de design"). Lógica sem mudança visual (esconder botão por permissão, corrigir bug, trocar texto) vai direto, sem Stitch nem aprovação; o aviso do hook, nesse caso, pode ser ignorado.
- Mexeu em `frontend/src`: rode `pnpm tela` na pasta `frontend/` antes de abrir o PR e diga o resultado. É o teste de tela leve, com API simulada e celular emulado, fora do CI (ADR 0020). O hook lembra na abertura do PR, com `[TESTE DE TELA]`.
- Em arquivo de módulo (`backend/internal/<mod>`, `backend/cmd/api`, `backend/db`, `contracts/`, `frontend/src`, `mobile/app/src`), o hook recusa, com `[DOCS DO MODULO]`, toda edição até a sessão ler com a ferramenta `Read` o documento do módulo (`docs/arquitetura.md`; migration: `docs/regras-operacionais.md`). Módulo sem seção em `docs/arquitetura.md` só avisa. Depois da compactação, leia de novo (ADR 0018). `TRACKNODE_DOCS_MODO=aviso` deixa só o aviso.

## Fatos, Evidências e Escopo (anti-alucinação)

- **Conferir antes de afirmar:** nomes de arquivos, funções, flags, variáveis, versões e comandos só entram numa resposta ou num código depois de conferidos (Read, Grep ou execução). O que não foi conferido é dito como "não verificado".
- **Código é a verdade:** se uma skill ou um documento divergir do código ou de um ADR, confira no código, siga o ADR e corrija a fonte desatualizada na mesma mudança.
- **ADRs:** leia o índice `docs/adr/indice.md` e abra só a ADR que o assunto pede, entre as que valem. Decisão que muda vira ADR nova que diz qual substitui; a antiga só é marcada no índice. ADR é só para decisão de verdade: permissões (quem pode fazer o quê), modelo de dados, contrato entre módulos ou com a API, dependência nova, regra de negócio que vale para mais de uma tela, escolha de ferramenta e política do processo. O resto fica sem ADR; ajuste pequeno de trava ou hook fica no comentário do hook e na descrição do PR (AGENTS.md, "Decisões"; ADR 0021).
- **Depois de compactar o contexto:** releia os arquivos antes de editá-los e confira `git status`/`git log`; o resumo não substitui o código.
- **Escopo:** faça só o que foi pedido. Problemas fora do escopo são relatados e perguntados, não corrigidos por conta própria. Nunca remova ou desative testes, CI, hooks ou checagens, nem crie workflows de deploy ou integrações com produção, sem pedido explícito.
- **Arquivos do harness** (`CLAUDE.md`, `AGENTS.md`, `.claude/**`, `scripts/hooks/**`, `.github/workflows/**`, `.gitleaks.toml`, `.gitignore`): só mude com pedido explícito, e nunca para contornar uma checagem. O `settings.json` não trava essas edições: a regra é de conduta.
- **Concluir é provar:** antes de dizer que terminou, rode os testes/lint relevantes e mostre o resultado; diga o que não rodou e por quê. Correção de bug vem com teste que falha sem a correção.
- **Avisos do hook de sessão** (`[HARNESS — AVISOS]`): relate ao responsável no início da conversa.

## Roteamento por Complexidade e Subagentes

- **Planejamento vs. Execução:** Operar com `opusplan` — raciocínio profundo só no *Plan Mode*, para definir contratos, bordas e impacto antes de editar; implementação em `sonnet`.
- **`arquiteto-revisor` (obrigatório só aqui):** mudança em código de produto que toque contrato entre módulos (portas/DTOs ligados em `cmd/api`), `proof` (canonização, `ChainRegistry`) ou o `ProofRegistry`, ou migrations/repositórios multi-SGBD. Também pode ser usado em falha não trivial. O hook recusa, com `[REVISAO DE ARQUITETURA]`, commit ou abertura de PR que leve migration (`backend/db/migrations`) ou contrato entre módulos (`backend/cmd/api`, fora testes) com conteúdo que o `arquiteto-revisor` não revisou na sessão: a revisão vale só para o conteúdo exato revisado, e no PR contam os arquivos de `base...head` (ADR 0018 e 0019); `TRACKNODE_REVISAO_MODO=aviso` deixa só o aviso. `proof`, `ProofRegistry` e repositórios seguem obrigatórios pela regra, sem trava.
- **`arquiteto-revisor` em autorização (aviso, sem recusa):** PR que mexe em autorização (`backend/internal/auth`, fora testes; as guardas das rotas já estão em `backend/cmd/api`, coberto pela trava de contrato) também deve passar por ele: um erro ali abre ou fecha acesso para todos. O hook avisa, com `[REVISAO DE ARQUITETURA]`, só na abertura do PR, nunca no commit, e nunca recusa.
- **Regra de negócio de um módulo mudou:** no mesmo commit, atualize o `docs/` do módulo (`docs/arquitetura.md`, `docs/api.md` ou `docs/regras-operacionais.md`), mesmo quando não vira ADR.
- **`explorador-rapido` (nunca obrigatório):** só para buscas amplas (vários módulos ou diretórios, logs longos) em que basta o resumo. Busca pontual se faz com Grep/Read.
- CI, docs, harness, scripts, configuração, leitura e correção dentro de um só módulo não precisam de subagente. Achados de subagente são hipóteses: confirme em `caminho:linha` antes de agir ou de relatar.
- **Edição:** arquivos só se editam com `Edit` e `Write`, inclusive em mudança pequena ou em lote. Editar com script (Python, `sed -i`, `awk`, `perl`, `echo`/heredoc com `>`) não é permitido. Exceções: arquivos gerados pelas ferramentas do projeto (`sqlc generate`, `make bindings`, `gofmt`) e `git rm`/`git mv`.
- **Registro de desvios:** ao concluir, diga se pulou alguma etapa obrigatória acima e por quê. Etapa que não se aplica à tarefa não é desvio.
