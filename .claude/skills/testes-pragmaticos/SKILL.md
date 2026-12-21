---
name: testes-pragmaticos
description: Pirâmide de testes pragmática (70% unitários, 25% integração multi-SGBD e HTTP, 5% E2E com Playwright). Use antes de criar ou editar um teste — *_test.go em backend/, *.test.ts(x) em frontend/src, frontend/e2e, contracts/test ou mobile/app/src/test — e ao planejar ou revisar testes de uma mudança.
---

# Testes no TrackNode

A pirâmide (70/25/5) e o que cada nível cobre estão no `AGENTS.md` ("Testes"). Aqui fica como escrever cada um.

## Back-end (Go)
- `service`: table-driven com `t.Run` e fakes pequenos em memória no próprio `_test.go`, implementando as interfaces que o `service` declara. Sem biblioteca de mock.
- `repository`: contra banco real, pela suíte `dbtest.Each` (`backend/internal/platform/dbtest`). Sem o banco no ar, o teste pula; com `CI=true`, falha. Confira constraints, transação e datas UTC com microssegundos; isole cada teste.
- `handler`: `httptest.NewRequest` + `httptest.NewRecorder` com `service` fake; confira status, JSON e tradução de erro.
- Rodar: `make db-up backend-test` (`TEST_DB_TODOS=1` quando mexer no dialeto MySQL, `AGENTS.md`).

## Contrato e blockchain
- `ProofRegistry`: `forge test` em `contracts/test` (`make contracts-test`).
- Adaptador Go: EVM simulado do go-ethereum (`ethclient/simulated`); `service` de `proof` com fake da porta, incluindo "blockchain fora do ar". O `anvil` não entra nos testes automáticos.
- Vetores fixos de `proof/canonical_test.go` não se editam para fazer passar.

## Front-end
- Funções puras e `parse` com vitest, sem navegador; componente só quando a regra está na tela.
- E2E (`pnpm e2e`, back-end no ar) só para os fluxos críticos da página `/v/{uuid}`, com seletor por papel (`getByRole`, `getByLabel`, `getByText`).
- Mexeu em `frontend/src`: `pnpm tela` antes do push.

## Mobile
- Unitários JVM (`make mobile-test`) para regras puras, fila e dados; instrumentados só para Room, WorkManager e leitura de QR, em aparelho ou emulador (`mobile/README.md`).

## Concluir
- Regra nova no `service` tem teste unitário; query nova tem teste no `repository`; correção de bug vem com teste que falha sem ela.
- Rode os alvos da parte que mudou (`make backend-test`, `frontend-test`, `contracts-test` ou `mobile-test`) e diga o que não rodou.
