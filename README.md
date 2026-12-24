# TrackNode

Rastreabilidade e antifalsificação. Cada evento logístico de um produto gera uma prova SHA-256 que cobre o evento, o cadastro do produto e a prova do evento anterior. A prova é registrada no contrato `ProofRegistry` (Ethereum) e pode ser conferida por QR code numa página pública com selo de integridade: **Íntegro**, **Prova pendente** ou **Adulterado**. Se a blockchain cair, o sistema continua operando, e as provas ficam pendentes até a rede voltar.

| Pasta | O que é |
|---|---|
| `backend/` | API em Go (`net/http`, `database/sql` + `sqlc`), PostgreSQL ou MySQL/MariaDB |
| `frontend/` | Página pública de verificação `/v/{id}` (React, Vite, TanStack Query) |
| `mobile/` | App Android de operação (Kotlin, Compose, fila offline) |
| `contracts/` | Contrato `ProofRegistry` (Solidity, Foundry) |
| `docs/` | Arquitetura, API, operação, runbook e decisões (knowledge-graph) |

## Subir localmente

Pré-requisitos: Go (versão em `backend/go.mod`), Docker, Node e pnpm (versões em `mise.toml`).

```sh
cp backend/.env.example backend/.env
# Preencha em backend/.env:
#   DB_DSN=postgres://tracknode:tracknode@127.0.0.1:15432/tracknode?sslmode=disable
#   AUTH_JWT_SECRET=<openssl rand -base64 48>
#   ADMIN_EMAIL / ADMIN_PASSWORD (12+ caracteres), o primeiro administrador
make dev
```

`make dev` faz três coisas:
- sobe um PostgreSQL descartável, com os dados em memória;
- sobe a API em `http://localhost:8080`, com as variáveis de `backend/.env`;
- sobe a página pública em `http://localhost:5173/v/{id-do-produto}`.

Ctrl+C derruba a API e a página, e `make db-down` apaga o banco. Para subir só a API, use `make api`.

Sem `ETH_RPC_URL`, a blockchain fica desligada e todo selo fica em **Prova pendente**. Para ver o selo **Íntegro**, suba um `anvil` local e faça o deploy do contrato como em `docs/runbook.md`, seção 4.

O app Android aponta para `http://10.0.2.2:8080/` no emulador. Como compilar e instalar está em `mobile/README.md`.

## Testes

```sh
make db-up          # PostgreSQL de testes; TEST_DB_TODOS=1 inclui MySQL 8.0, 8.4 e MariaDB 11.8
make backend-test   # go vet + testes (unitários e integração); falha sem o "make db-up"
make frontend-test  # typecheck, vitest e build
make contracts-test # forge test
make mobile-test    # testes JVM do app
```

## Onde ler mais

- `docs/arquitetura.md`: módulos, portas e regras de cada um.
- `docs/api.md`: contrato HTTP, paginação, forma canônica da prova e limites de abuso.
- `docs/regras-operacionais.md` e `docs/runbook.md`: migrations, deploy, rollback, backup.
- `docs/knowledge-graph.jsonl`: decisões e o estado de cada uma (MCP `knowledge-graph`).
- `AGENTS.md`: regras para quem contribui, gente ou agente.
