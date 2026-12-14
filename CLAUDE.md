@AGENTS.md

## Roteamento de Skills (`.claude/skills/`)

Carregue e siga a skill correspondente à tarefa antes de escrever código:

- `arquitetura-modular`: Ao criar novos módulos, portas, contratos entre domínios ou alterar estrutura de pastas e seleção de SGBD.
- `go-idiomatico`: Ao criar ou modificar handlers, services, repositories, migrations, queries `sqlc`/SQL ou modelos em Go.
- `frontend-fsd`: Ao criar ou modificar fatias FSD, componentes React, hooks TanStack Query ou tipos TypeScript.
- `testes-pragmaticos`: Ao escrever ou revisar testes unitários, de integração (multi-SGBD / HTTP) ou E2E.
- Sem skill dedicada (seguir o AGENTS.md e o ADR `docs/adr/0001-stack-mobile-blockchain-e-prova.md`): `contracts/` (Solidity/Foundry) e `mobile/` (Kotlin/Compose). Em `proof` ou no contrato, use também `arquitetura-modular`.

## Fatos, Evidências e Escopo (anti-alucinação)

- **Conferir antes de afirmar:** nomes de arquivos, funções, flags, variáveis, versões e comandos só entram numa resposta ou num código depois de conferidos (Read, Grep ou execução). O que não foi conferido é dito como "não verificado".
- **Código é a verdade:** se uma skill ou um documento divergir do código ou de um ADR, confira no código, siga o ADR e corrija a fonte desatualizada na mesma mudança.
- **Depois de compactar o contexto:** releia os arquivos antes de editá-los e confira `git status`/`git log`; o resumo não substitui o código.
- **Escopo:** faça só o que foi pedido. Problemas fora do escopo são relatados e perguntados, não corrigidos por conta própria. Nunca remova ou desative testes, CI, hooks ou checagens, nem crie workflows de deploy ou integrações com produção, sem pedido explícito.
- **Arquivos do harness** (`CLAUDE.md`, `AGENTS.md`, `.claude/**`, `scripts/hooks/**`, `.github/workflows/**`, `.gitleaks.toml`, `.gitignore`): só mude com pedido explícito, e nunca para contornar uma checagem. O `settings.json` não trava essas edições: a regra é de conduta.
- **Concluir é provar:** antes de dizer que terminou, rode os testes/lint relevantes e mostre o resultado; diga o que não rodou e por quê. Correção de bug vem com teste que falha sem a correção.
- **Avisos do hook de sessão** (`[HARNESS — AVISOS]`): relate ao responsável no início da conversa.

## Roteamento por Complexidade e Subagentes

- **Planejamento vs. Execução:** Operar com `opusplan` — raciocínio profundo só no *Plan Mode*, para definir contratos, bordas e impacto antes de editar; implementação em `sonnet`.
- **`explorador-rapido`:** buscas amplas no repositório, leitura de logs e mapeamento de arquivos antes de alterar.
- **`arquiteto-revisor`:** só para contratos entre módulos, `proof`/contrato, migrations/repositórios multi-SGBD ou falhas não triviais.
- Os dois estão pré-autorizados nesses cenários. Seus achados são hipóteses: confirme no arquivo (`caminho:linha`) antes de agir ou de relatar.
- **Edição:** prefira `Edit` e `Write`; não use scripts ou `Bash` para editar em massa ou contornar checagens.
- **Registro de desvios:** ao concluir, inclua um item curto dizendo se alguma etapa do protocolo foi pulada e por quê.
