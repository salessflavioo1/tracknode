| Nº | Tema | Estado | Substituída por |
|---|---|---|---|
| 0001 | Stack mobile, blockchain e prova | vale | em parte: desenho no Paper → `AGENTS.md` (Telas e design) |
| 0002 | `database/sql` + `sqlc` por dialeto | vale | |
| 0003 | Sessão: JWT curto + refresh opaco | vale | em parte: autorização das gravações e da gestão de usuários → 0027 |
| 0004 | Redes Ethereum por ambiente | proposta | |
| 0005 | Memória do projeto versionada no repositório | vale | em parte: regras do harness → `docs/harness.md` |
| 0006 | Verificação pública resiliente à rede | vale | |
| 0007 | Mobile: sessão, fila e dono dos dados | vale | em parte: aviso antes de apagar a fila de outra conta → 0027; desenho no Paper → `AGENTS.md` (Telas e design) |
| 0008 | Repositories MySQL derivados e colação binária | vale | |
| 0009 | CI no GitHub Actions por parte | vale | em parte: permissões → `docs/harness.md`; bancos do job backend → 0013 |
| 0010 | Permissões do Claude Code sem ask e deny, com acceptEdits | substituída | `docs/harness.md` |
| 0011 | Preparo automático de sessões na nuvem pelo `SessionStart` | substituída | `docs/harness.md` |
| 0012 | Skills chamadas pelo domínio do arquivo editado | substituída | `docs/harness.md` |
| 0013 | Testes de integração só no PostgreSQL por padrão | vale | |
| 0014 | PRs paralelos do harness sem conflito de merge | substituída | `docs/harness.md` |
| 0015 | Stitch MCP no lugar do Paper, com `.mcp.json` versionado | substituída | `docs/harness.md` |
| 0016 | MCP de design consultado antes de editar tela | substituída | `docs/harness.md` e `AGENTS.md` (Telas e design) |
| 0017 | Trava de design até consultar o MCP, e tela só com desenho aprovado | substituída | `docs/harness.md` e `AGENTS.md` (Telas e design) |
| 0018 | Travas de revisão de arquitetura e de leitura dos docs do módulo | substituída | `docs/harness.md` |
| 0019 | Revisão de arquitetura vale só para o conteúdo revisado | substituída | `docs/harness.md` |
| 0020 | Checklist só onde decide, trava de design só avisando e teste de tela leve | substituída | `docs/harness.md` |
| 0021 | Índice de ADRs com estado; substituir em vez de remendar; ADR só para decisão | vale | em parte: mudança no harness não vira ADR → `docs/harness.md` |
| 0022 | Prova v2: dados do produto e encadeamento por produto | vale | em parte: limite do último evento apagado → 0028 |
| 0023 | Paginação por cursor nas listas de produtos e de eventos | vale | |
| 0024 | Gestão de usuários: PATCH tudo ou nada e o último ADMIN | vale | em parte: concorrência e perfil no token → 0027 |
| 0025 | Harness enxuto: só a trava de revisão recusa, hook leve e testes do harness no CI | substituída | `docs/harness.md` |
| 0026 | Design por Open-Pencil ou mockup HTML, sem o Stitch | substituída | `AGENTS.md` (Telas e design) e `docs/harness.md` (MCPs) |
| 0027 | Gestão de usuários e gravações conferem o perfil no banco, não no token | vale | |
| 0028 | Sucessora anotada no ProofRegistry: apagar o último evento vira Adulterado | vale | |

As ADRs substituídas ficam em `docs/adr/substituidas/`.
