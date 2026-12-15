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

O índice (número, tema e status) fica em [`docs/adr/indice.md`](adr/indice.md). Esse arquivo tem `merge=union` no `.gitattributes`: quando dois PRs acrescentam uma linha cada, o git junta as duas sem conflito (ADR 0014).

"Retroativa" registra decisão que já estava implementada quando o ADR foi escrito; os ADRs 0006 a 0008 foram aprovados com o merge do PR #12.

## Como manter

- Decisão nova ou mudada → ADR novo em `docs/adr/` (próximo número, mesmas seções dos existentes) e uma linha no fim de `docs/adr/indice.md` (só acrescentar; corrigir uma linha existente vai num PR à parte), atualizando na mesma mudança AGENTS.md e as skills que a citam.
- Armadilha ou regra de operação descoberta → `docs/regras-operacionais.md` (ou `docs/arquitetura.md`, se for de módulo), com a origem.
- Nunca registrar segredo, token, chave, IP de servidor ou URL de infraestrutura.
