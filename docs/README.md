# Memória do projeto

Tudo o que uma sessão precisa saber para trabalhar no TrackNode está **versionado aqui**, para valer também em sessões na nuvem (ADR 0005).

Ordem de verdade: **código > ADR aprovado > estes documentos**.

| Onde | O que guarda |
|---|---|
| `AGENTS.md` | Stack, fronteiras, invariantes de código e domínio, fluxo de branches |
| `docs/arquitetura.md` | Módulos, portas, contratos, app Android, lições de aparelho |
| `docs/regras-operacionais.md` | Coolify, migrations e `AUTO_MIGRATE`, blockchain, app Android, harness, incidente de segredo |
| `docs/adr/` | Decisões numeradas, com contexto, opções e consequências |
| `docs/api.md` | Contrato HTTP, limites de abuso, CORS |
| `docs/runbook.md` | Deploy, rollback, backup, blockchain, segredos, smoke |
| `docs/prototipo/` | Protótipo de referência do app |

## ADRs

| Nº | Tema | Status |
|---|---|---|
| 0001 | Stack mobile, blockchain e prova | aprovada |
| 0002 | `database/sql` + `sqlc` por dialeto | aprovada |
| 0003 | Sessão: JWT curto + refresh opaco | aprovada |
| 0004 | Redes Ethereum por ambiente | proposta |
| 0005 | Memória do projeto versionada no repositório | aprovada |
| 0006 | Verificação pública resiliente à rede | aprovada (retroativa) |
| 0007 | Mobile: sessão, fila e dono dos dados | aprovada (retroativa) |
| 0008 | Repositories MySQL derivados e colação binária | aprovada (retroativa) |
| 0009 | CI no GitHub Actions por parte | aprovada; sem trava de branch (opção 4) |
| 0010 | Permissões do Claude Code sem ask e deny, com acceptEdits | aprovada |
| 0011 | Preparo automático de sessões na nuvem pelo `SessionStart` | aprovada |
| 0012 | Skills chamadas pelo domínio do arquivo editado | aprovada |
| 0013 | Testes de integração só no PostgreSQL por padrão | aprovada |

"Retroativa" registra decisão que já estava implementada quando o ADR foi escrito; os ADRs 0006 a 0008 foram aprovados com o merge do PR #12.

## Como manter

- Decisão nova ou mudada → ADR novo em `docs/adr/` (próximo número, mesmas seções dos existentes) e linha na tabela acima, atualizando na mesma mudança AGENTS.md e as skills que a citam.
- Armadilha ou regra de operação descoberta → `docs/regras-operacionais.md` (ou `docs/arquitetura.md`, se for de módulo), com a origem.
- Nunca registrar segredo, token, chave, IP de servidor ou URL de infraestrutura.
