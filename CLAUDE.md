@AGENTS.md

## Roteamento de Skills (`.claude/skills/`)

Carregue e siga a skill correspondente à tarefa antes de escrever código:

- `arquitetura-modular`: Ao criar novos módulos, portas, contratos entre domínios ou alterar estrutura de pastas e seleção de SGBD.
- `go-idiomatico`: Ao criar ou modificar handlers, services, repositories, migrations, queries `sqlc`/SQL ou modelos em Go.
- `frontend-fsd`: Ao criar ou modificar fatias FSD, componentes React, hooks TanStack Query ou tipos TypeScript.
- `testes-pragmaticos`: Ao escrever ou revisar testes unitários, de integração (multi-SGBD / HTTP) ou E2E.
- Sem skill dedicada (seguir o AGENTS.md e o ADR `docs/adr/0001-stack-mobile-blockchain-e-prova.md`): `contracts/` (Solidity/Foundry) e `mobile/` (Kotlin/Compose). Ao mexer em `proof` ou no contrato, consulte também `arquitetura-modular` e acione `arquiteto-revisor`.

## Fatos, Evidências e Escopo (anti-alucinação)

- **Conferir antes de afirmar:** nomes de arquivos, funções, flags, variáveis, versões e comandos só entram numa resposta ou num código depois de conferidos (Read, Grep ou execução). O que não foi conferido é dito como "não verificado".
- **Achados de subagentes são hipóteses:** confirme no arquivo (`caminho:linha`) antes de agir ou de relatar. Subagentes não têm acesso ao knowledge-graph.
- **Código é a verdade:** se uma skill ou um documento divergir do código ou de um ADR, confira no código, siga o ADR e corrija a fonte desatualizada na mesma mudança. O grafo local, se existir, é só pista e não é atualizado (ADR 0005).
- **Depois de compactar o contexto:** releia os arquivos antes de editá-los e confira `git status`/`git log`; o resumo não substitui o código.
- **Escopo:** faça só o que foi pedido. Problemas fora do escopo são relatados e perguntados, não corrigidos por conta própria. Nunca remova ou desative testes, CI, hooks ou checagens, nem crie workflows de deploy ou integrações com produção, sem pedido explícito.
- **Arquivos do harness** (`CLAUDE.md`, `AGENTS.md`, `.claude/**`, `scripts/hooks/**`, `.github/workflows/**`, `.gitleaks.toml`, `.gitignore`): só mude com pedido explícito, e nunca para contornar uma checagem. O `settings.json` não trava essas edições: a regra é de conduta.
- **Aprovação no merge, não no commit (ADR 0009):** cada sessão trabalha numa branch própria (`claude/<tema>`, criada a partir da `hml`) e faz commit e push livres nela. O responsável aprova só o PR para a `hml`. Nunca fazer push direto na `hml` ou na `main`, nem merge de PR, sem pedido explícito (regra de conduta; a trava técnica é só o hook `pre-push` local). Abrir o PR para a `hml` é o fim normal do trabalho; só o merge espera o responsável e o `CI ok` verde.
- **Concluir é provar:** antes de dizer que terminou, rode os testes/lint relevantes e mostre o resultado; diga o que não rodou e por quê. Correção de bug vem com teste que falha sem a correção.
- **Avisos do hook de sessão** (`[HARNESS — AVISOS]`): relate ao responsável no início da conversa.

## Memória do projeto e `knowledge-graph` (ADR 0005)

- **Fonte de verdade:** `docs/` (`arquitetura.md`, `regras-operacionais.md`, `api.md`, `runbook.md`) e as ADRs em `docs/adr/`. Consulte esses arquivos antes de mexer em módulos, portas ou contratos. Sessões na nuvem só têm isso.
- **Ao concluir mudanças estruturais:** atualize o documento correspondente em `docs/` e, se for decisão, registre ADR. Não registre segredos, tokens nem IPs.
- **Grafo (`@modelcontextprotocol/server-memory`):** opcional, local (`.claude/knowledge-graph.jsonl`, fora do Git). Se existir, `search_nodes` pode ajudar a localizar o módulo, mas confirme em `docs/` e no código. **Não atualize o grafo** (decisão do responsável, por algumas semanas) e não avise nem pare por ele ou o servidor `knowledge-graph` não existirem.

## Protocolo MCP — `playwright` (`@playwright/mcp`)

- Utilize o MCP `playwright` sob demanda para validar fluxos críticos da interface local e inspecionar erros de console ou rede após alterações relevantes no front-end.
- **Economia de tokens:** Priorize sempre *accessibility snapshots* (árvore textual) para navegar e validar elementos; use *screenshots* apenas quando precisar verificar layout visual específico.

## Protocolo MCP — infraestrutura (`coolify`)

- Somente leitura (listar, consultar status, logs, backups) sem pedido explícito. Deploy, variáveis de ambiente, restart e qualquer ação no servidor exigem pedido do responsável (regra de conduta; o `settings.json` não pede confirmação).
- Nunca copie URL, IP ou token vindos desse MCP para arquivos versionados, para o grafo ou para mensagens de commit.

## Roteamento por Complexidade e Economia de Cota

- **Planejamento vs. Execução:** Operar com `opusplan` — usar raciocínio profundo apenas no *Plan Mode* para definir contratos, bordas e impacto antes de editar arquivos; executar a implementação em `sonnet`.
- **Exploração e Logs (`explorador-rapido`):** Delegar buscas amplas no repositório, leitura de logs de erro e mapeamento de arquivos antes de qualquer alteração.
- **Revisão Crítica (`arquiteto-revisor`):** Acionar ao desenhar contratos entre módulos, migrations/repositórios multi-SGBD ou depurar falhas não triviais. Também quando o PR mexe em autorização (quem pode fazer o quê: perfis, guardas de rota, checagem de autor/dono): um erro ali abre ou fecha acesso para todos. Aviso, não trava: vale no PR, não a cada commit.
- **O que é decisão de verdade (vai para ADR):** permissões (quem pode fazer o quê), modelo de dados, contrato entre módulos ou com a API, dependência nova e regra de negócio que vale para mais de uma tela. O resto (bug, ajuste local, texto) não pede ADR.
- **Regra de negócio de um módulo mudou:** no mesmo commit, atualize o `docs/` do módulo (`docs/arquitetura.md`, `docs/api.md` ou `docs/regras-operacionais.md`), mesmo quando não vira ADR.
- **Artefatos Visuais:** Ao validar fluxos de interface via Playwright MCP, salvar capturas em `artifacts/screenshots/<fluxo>.png` na branch de trabalho (sempre com dados fictícios).

## Fluxo Operacional de UI (Paper MCP ou Open-Pencil MCP)

- **Quando o desenho é necessário:** só quando o visual muda: tela nova, layout, componente novo ou fluxo novo. Lógica sem mudança visual (esconder botão por permissão, corrigir bug, trocar texto) vai direto para o código, sem desenho nem aprovação prévia.
- **Ordem em Novas Telas/Fluxos:** 1) Alinhar estrutura e estados visuais no **Paper MCP** ou no **Open-Pencil MCP** e obter aprovação; 2) Planejar/implementar na estrutura FSD (`pages`, `widgets`, `features`, `entities`, `shared`); 3) Validar no navegador via **Playwright MCP** com capturas em `artifacts/screenshots/<fluxo>.png` na branch atual.
- **Não Criar Skill para MCP:** Trate o Paper e o Open-Pencil como ferramentas MCP guiadas por estas regras, sem criar skills dedicadas apenas para invocar o MCP.

## Autorização de Subagentes e Transparência

- **Autorização prévia de subagentes:** Os subagentes `explorador-rapido` e `arquiteto-revisor` estão previamente autorizados a atuar nos cenários descritos neste arquivo sem necessidade de nova confirmação para invocá-los.
- **Edição preferencial por ferramentas dedicadas:** Prefira `Edit` e `Write` para criar ou alterar arquivos de código; evite modificar arquivos do projeto por scripts ou comandos `Bash` apenas para acelerar edições em massa ou contornar checagens.
- **Guardrails de Git e Segredos:** Nunca execute `git add -f`, `--no-verify` ou versione segredos/IPs de servidores.
- **Registro de desvios:** Ao concluir uma tarefa, inclua um item curto indicando se alguma etapa do protocolo foi pulada e o motivo objetivo.
