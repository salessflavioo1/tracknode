@AGENTS.md

As regras do projeto estão no `AGENTS.md`; aqui fica só o que é do Claude Code (skills, subagentes, conduta da sessão). Como os hooks funcionam está em `docs/regras-operacionais.md`, seção 5.

## Roteamento de Skills (`.claude/skills/`)

Carregue e siga a skill correspondente à tarefa antes de escrever código:

- `arquitetura-modular`: Ao criar novos módulos, portas, contratos entre domínios ou alterar estrutura de pastas e seleção de SGBD.
- `go-idiomatico`: Ao criar ou modificar handlers, services, repositories, migrations, queries `sqlc`/SQL ou modelos em Go.
- `frontend-fsd`: Ao criar ou modificar fatias FSD, componentes React, hooks TanStack Query ou tipos TypeScript.
- `testes-pragmaticos`: Ao escrever ou revisar testes unitários, de integração (multi-SGBD / HTTP) ou E2E.
- Sem skill dedicada (seguir o AGENTS.md e o ADR `docs/adr/0001-stack-mobile-blockchain-e-prova.md`): `contracts/` (Solidity/Foundry) e `mobile/` (Kotlin/Compose). Em `proof` ou no contrato, use também `arquitetura-modular`.
- O hook de edição avisa, com `[SKILL DO DOMINIO]`, qual skill falta para o arquivo editado; nunca recusa (ADR 0025). Chame-a com a ferramenta `Skill`.

## Fatos, Evidências e Escopo (anti-alucinação)

- **Conferir antes de afirmar:** nomes de arquivos, funções, flags, variáveis, versões e comandos só entram numa resposta ou num código depois de conferidos (Read, Grep ou execução). O que não foi conferido é dito como "não verificado".
- **Código é a verdade:** se uma skill ou um documento divergir do código ou de um ADR, confira no código, siga o ADR e corrija a fonte desatualizada na mesma mudança.
- **ADRs:** leia o índice `docs/adr/indice.md` e abra só a ADR que o assunto pede (regras em AGENTS.md, "Decisões").
- **Depois de compactar o contexto:** releia os arquivos antes de editá-los e confira `git status`/`git log`; o resumo não substitui o código.
- **Escopo:** faça só o que foi pedido. Problemas fora do escopo são relatados e perguntados, não corrigidos por conta própria. Nunca remova ou desative testes, CI, hooks ou checagens, nem crie workflows de deploy ou integrações com produção, sem pedido explícito.
- **Arquivos do harness** (`CLAUDE.md`, `AGENTS.md`, `.claude/**`, `scripts/hooks/**`, `.github/workflows/**`, `.gitleaks.toml`, `.gitignore`): só mude com pedido explícito, e nunca para contornar uma checagem. O `settings.json` não trava essas edições: a regra é de conduta.
- **Concluir é provar:** antes de dizer que terminou, rode os testes/lint relevantes e mostre o resultado; diga o que não rodou e por quê. Correção de bug vem com teste que falha sem a correção.
- **Avisos do hook de sessão** (`[HARNESS — AVISOS]`): relate ao responsável no início da conversa.

## Roteamento por Complexidade e Subagentes

- **Planejamento vs. Execução:** Operar com `opusplan` — raciocínio profundo só no *Plan Mode*, para definir contratos, bordas e impacto antes de editar; implementação em `sonnet`.
- **`arquiteto-revisor` (obrigatório só aqui):** mudança em código de produto que toque contrato entre módulos (portas/DTOs ligados em `cmd/api`), `proof` (canonização, `ChainRegistry`) ou o `ProofRegistry`, ou migrations/repositórios multi-SGBD. Também pode ser usado em falha não trivial. Para migration e `backend/cmd/api` (fora testes), o hook recusa commit e abertura de PR cujo conteúdo exato não foi revisado na sessão (`[REVISAO DE ARQUITETURA]`, ADR 0018 e 0019); para `proof`, `ProofRegistry` e repositórios, a regra vale sem trava.
- **`arquiteto-revisor` em autorização (aviso, sem recusa):** PR que mexe em `backend/internal/auth` (fora testes) também deve passar por ele: um erro ali abre ou fecha acesso para todos. O hook só avisa, na abertura do PR.
- **`explorador-rapido` (nunca obrigatório):** só para buscas amplas (vários módulos ou diretórios, logs longos) em que basta o resumo. Busca pontual se faz com Grep/Read.
- CI, docs, harness, scripts, configuração, leitura e correção dentro de um só módulo não precisam de subagente. Achados de subagente são hipóteses: confirme em `caminho:linha` antes de agir ou de relatar.
- **Edição:** arquivos só se editam com `Edit` e `Write`, inclusive em mudança pequena ou em lote. Editar com script (Python, `sed -i`, `awk`, `perl`, `echo`/heredoc com `>`) não é permitido. Exceções: arquivos gerados pelas ferramentas do projeto (`sqlc generate`, `make bindings`, `gofmt`) e `git rm`/`git mv`.
- **Registro de desvios:** ao concluir, diga se pulou alguma etapa obrigatória acima ou no AGENTS.md e por quê. Etapa que não se aplica à tarefa não é desvio.
