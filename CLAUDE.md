@AGENTS.md

## Roteamento de Skills (`.claude/skills/`)

Carregue e siga a skill correspondente à tarefa antes de escrever código:

- `arquitetura-modular`: Ao criar novos módulos, portas, contratos entre domínios ou alterar estrutura de pastas e seleção de SGBD.
- `go-idiomatico`: Ao criar ou modificar handlers, services, repositories, migrations, queries `sqlc`/SQL ou modelos em Go.
- `frontend-fsd`: Ao criar ou modificar fatias FSD, componentes React, hooks TanStack Query ou tipos TypeScript.
- `testes-pragmaticos`: Ao escrever ou revisar testes unitários, de integração (multi-SGBD / HTTP) ou E2E.
- Sem skill dedicada (seguir o AGENTS.md e o ADR `docs/adr/0001-stack-mobile-blockchain-e-prova.md`): `contracts/` (Solidity/Foundry) e `mobile/` (Kotlin/Compose). Ao mexer em `proof` ou no contrato, consulte também `arquitetura-modular` e acione `arquiteto-revisor`.

## Protocolo MCP — `knowledge-graph` (`@modelcontextprotocol/server-memory`)

- **Antes de agir:** Consulte `search_nodes` para verificar regras de negócio, fronteiras e contratos existentes do módulo alvo antes de explorar arquivos de código.
- **Ao concluir mudanças estruturais:** Atualize o grafo (`create_entities`, `create_relations`, `add_observations`, `delete_observations`) sempre que criar ou alterar módulos, portas/interfaces, dependências entre domínios ou decisões arquiteturais. Não registre detalhes triviais de implementação.

## Protocolo MCP — `playwright` (`@playwright/mcp`)

- Utilize o MCP `playwright` sob demanda para validar fluxos críticos da interface local e inspecionar erros de console ou rede após alterações relevantes no front-end.
- **Economia de tokens:** Priorize sempre *accessibility snapshots* (árvore textual) para navegar e validar elementos; use *screenshots* apenas quando precisar verificar layout visual específico.

## Roteamento por Complexidade e Economia de Cota

- **Planejamento vs. Execução:** Operar com `opusplan` — usar raciocínio profundo apenas no *Plan Mode* para definir contratos, bordas e impacto antes de editar arquivos; executar a implementação em `sonnet`.
- **Exploração e Logs (`explorador-rapido`):** Delegar buscas amplas no repositório, leitura de logs de erro e mapeamento de arquivos antes de qualquer alteração.
- **Revisão Crítica (`arquiteto-revisor`):** Acionar apenas ao desenhar contratos entre módulos, migrations/repositórios multi-SGBD ou depurar falhas não triviais.
- **Artefatos Visuais:** Ao validar fluxos de interface via Playwright MCP, salvar capturas em `artifacts/screenshots/<fluxo>.png` na branch de trabalho.

## Fluxo Operacional com Paper MCP

- **Ordem em Novas Telas/Fluxos:** 1) Alinhar estrutura e estados visuais no **Paper** via MCP e obter aprovação; 2) Planejar/implementar na estrutura FSD (`pages`, `widgets`, `features`, `entities`, `shared`); 3) Validar no navegador via **Playwright MCP** com capturas em `artifacts/screenshots/<fluxo>.png` na branch atual.
- **Não Criar Skill para MCP:** Trate o Paper como ferramenta MCP guiada por estas regras, sem criar skills dedicadas apenas para invocar o MCP.
