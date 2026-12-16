---
name: arquitetura-modular
description: Fronteiras entre módulos, portas e contratos, camadas handler → service → repository, isolamento multi-SGBD, hierarquia FSD e S/ID do SOLID. Use antes de editar backend/cmd/api (composição dos módulos), backend/internal/proof ou contracts/src, ao criar um módulo novo em backend/internal, ao criar ou mudar uma porta ou DTO entre módulos e ao mover pastas. Não se aplica a CI, docs ou harness.
---

# Arquitetura Modular & Fronteiras

## 1. Estrutura de Diretórios Base
Mantenha a separação clara entre back-end modular multi-SGBD e front-end FSD:

```text
projeto/
├── AGENTS.md
├── CLAUDE.md
├── backend/
│   ├── cmd/api/main.go             # Composição de dependências, escolha do SGBD ativo e servidor HTTP
│   ├── internal/
│   │   ├── platform/               # Infra compartilhada (conexão DB, tx, erros HTTP)
│   │   └── <dominio>/              # Módulo de negócio isolado
│   │       ├── handler.go          # Contrato HTTP (net/http)
│   │       ├── service.go          # Regras de negócio + interfaces pequenas (portas)
│   │       ├── repository_pg.go    # Persistência PostgreSQL (sqlc + pgx via database/sql)
│   │       ├── repository_mysql.go # Persistência MySQL 8.0/LTS e MariaDB LTS
│   │       └── model.go            # Entidades, DTOs e erros sentinela do domínio
│   └── db/
│       ├── migrations/
│       │   ├── postgres/
│       │   └── mysql/              # Compartilhado entre MySQL 8.0, MySQL LTS e MariaDB LTS
│       └── queries/
│           ├── postgres/
│           └── mysql/
└── frontend/
    └── src/
        ├── app/                    # Providers (QueryClientProvider), router, bootstrap
        ├── pages/                  # Composição de páginas completas
        ├── widgets/                # Blocos de UI compostos reutilizáveis
        ├── features/               # Casos de uso / ações disparadas pelo usuário
        ├── entities/               # Modelos de domínio, tipos readonly e queries base
        └── shared/                 # Cliente HTTP, Result/utilitários funcionais, UI primitiva
```

## 2. Regras de Dependência no Back-end
- **Fluxo interno estrito:** `handler` → `service` → `repository`. Nunca inverta essa direção.
- **Isolamento horizontal entre domínios:** Um módulo `internal/<dominioA>` **não** pode importar `internal/<dominioB>` diretamente para acessar structs internas ou repositórios.
- **Comunicação entre módulos:** Quando um caso de uso exigir dados ou ações de outro módulo:
  1. O módulo consumidor define uma **interface pequena** (porta) e seus próprios DTOs de entrada/saída em `service.go`.
  2. Um adaptador fino (no pacote de composição `cmd/api` ou em um caso de uso orquestrador explícito) conecta os dois módulos.
- **Isolamento Multi-SGBD:** O `service` conhece apenas a interface `Repository`. A seleção entre PostgreSQL LTS, MySQL 8.0, MySQL LTS ou MariaDB LTS acontece exclusivamente em `cmd/api` via configuração de ambiente.
- **Pacote `platform/`:** Contém apenas infraestrutura técnica genérica (pools de conexão, helpers de transação, resposta JSON). **Nunca** coloque regras de negócio em `platform/`.

## 3. SOLID Pragmático (Apenas S e ID)
- **S — Single Responsibility:**
  - `handler`: Faz parse da request HTTP, valida formato básico, chama o `service` e traduz erros de domínio para status HTTP. Zero regra de negócio.
  - `service`: Concentra invariantes, validações de negócio e orquestração do caso de uso. Zero detalhes de HTTP ou SQL.
  - `repository`: Traduz chamadas do `service` para queries do dialeto alvo (`postgres` ou `mysql`/`mariadb`) e mapeia linhas para `model.go`. Zero regra de negócio.
- **I & D — Interface Segregation & Dependency Inversion:**
  - Crie interfaces **somente** quando houver fronteira real a isolar (ex.: `Repository` persistente multi-SGBD, gateway externo ou comunicação entre módulos).
  - As interfaces pertencem ao **pacote consumidor** (`service.go`), nunca ao pacote produtor (`repository`), e devem ter apenas os métodos que aquele `service` realmente consome.

## 4. Checklist Antes de Concluir Mudanças Estruturais
- [ ] Nenhum módulo de domínio importa pacote interno de outro domínio diretamente?
- [ ] Todas as novas interfaces estão pequenas e declaradas no consumidor (`service`)?
- [ ] Nenhum detalhe de dialeto SQL vazou para fora da camada `repository`?
- [ ] Os documentos em `docs/` foram atualizados com os novos módulos, portas ou dependências? Se a mudança é uma decisão de verdade (arquitetura, contrato entre módulos, ferramenta, política), há ADR nova, e a que ela substitui está marcada em `docs/adr/indice.md` (ADR 0021)?
- [ ] Se o commit muda regra de negócio de um módulo, o `docs/` dele foi atualizado (mesmo sem ADR)?
- [ ] Se o PR mexe em autorização (perfis, guardas, checagem de autor), o `arquiteto-revisor` foi acionado?