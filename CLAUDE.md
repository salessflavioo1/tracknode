@AGENTS.md

O que vale para o projeto está no `AGENTS.md`. Aqui fica só o que é do Claude Code; como os hooks funcionam está em `docs/harness.md`.

## Skills (`.claude/skills/`)

- `go-idiomatico`: código, SQL e migrations em `backend/`.
- `frontend-fsd`: `.ts`/`.tsx` em `frontend/src`.
- `testes-pragmaticos`: ao escrever ou revisar testes.
- `contracts/` e `mobile/` não têm skill: siga o `AGENTS.md` e a decisão stack-mobile-blockchain-prova.

## Subagente `arquiteto-revisor`

Passe a versão final por ele antes do push na `hml` quando a mudança tocar migration, contrato entre módulos (`backend/cmd/api`), `proof`, `ProofRegistry`, autorização (`backend/internal/auth`) ou repositories multi-SGBD. O hook lembra antes do `git push`, sem recusar. Achados dele são hipóteses: confirme em `caminho:linha` antes de agir.

## Conduta

- **Conferir antes de afirmar:** arquivos, funções, flags, versões e comandos só entram numa resposta ou num código depois de conferidos. O que não foi conferido é dito como "não verificado". Depois de compactar o contexto, releia os arquivos antes de editá-los.
- **Escopo:** faça só o que foi pedido; problema fora do escopo é relatado, não corrigido por conta própria. Harness (`CLAUDE.md`, `AGENTS.md`, `.claude/**`, `scripts/**`, `.github/workflows/**`, `.gitleaks.toml`, `.gitignore`) só muda com pedido explícito, nunca para contornar uma checagem.
- **Concluir é provar:** rode os testes relevantes e mostre o resultado; diga o que não rodou e por quê. Correção de bug vem com teste que falha sem ela. Ao concluir, diga se pulou alguma etapa obrigatória e por quê.
- **Avisos do `[HARNESS — AVISOS]`:** relate ao responsável no início da conversa.
