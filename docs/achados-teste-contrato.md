# Achados dos testes de contrato (sessão de testes técnicos)

Origem: sessão de testes técnicos de 2026-12-13, que conferiu o backend contra `docs/api.md` e o `ProofRegistry` no forge. Cada achado vira tarefa para a sessão de desenvolvimento; a sessão de testes não alterou código de produção.

Os testes ficam em `backend/cmd/api/contrato_api_test.go`, `backend/internal/platform/ethereum/proofregistry/abi_contrato_test.go` e `contracts/test/ProofRegistryContrato.t.sol`. Os testes dos defeitos abaixo estão protegidos por `bugConhecido(t, "TC-nn")`: sem `CONTRATO_BUGS=1` eles **pulam** (para o CI ficar verde) e, com a variável, falham mostrando o defeito. **Quem corrige remove a chamada `bugConhecido` do teste na mesma mudança**, para ele passar a valer sempre, e apaga o item daqui.

## Defeitos abertos

Nenhum. TC-01 e TC-02 foram corrigidos em 2026-12-14 (os testes não usam mais `bugConhecido`):

- **TC-02:** `clientEventId` já usado em **outro** produto responde `409 client_event_conflict` e não grava nada; no mesmo produto, repetir continua devolvendo o evento original. A chave de idempotência continua global (sem ADR). O app já trata 409 como recusa definitiva (fica "não enviado", `OutboxProcessor.kt`).
- **TC-01:** rota inexistente responde `404 not_found` e método errado `405 method_not_allowed` (com `Allow`), no envelope JSON (`httpx.RouteErrorsAsJSON`, ligado em `cmd/api/routes.go`). `GET /.well-known/assetlinks.json` não configurado continua 404 em texto puro, como o `docs/api.md` permite.

## Observações sem tarefa (conferidas, não são defeito hoje)

- **`block.timestamp == 0` no `ProofRegistry`.** O contrato usa `registeredAt == 0` como "não registrado". Em uma rede cujo bloco tenha timestamp 0 (só no genesis de uma rede de teste mal configurada; o `anvil` e redes públicas usam a data real), `register` aceitaria o hash mas `exists` daria `false`, e o mesmo hash poderia ser registrado de novo. Não é alcançável nas redes do ADR 0004; fica registrado caso alguma rede de teste use genesis com timestamp 0. Não há teste para isso de propósito.
- **Verificação por mutação do contrato não foi feita.** Eu quis confirmar que os testes novos do forge falham quando o contrato é quebrado de propósito (remover o `AlreadyRegistered`, tornar `registrar` não indexado etc., em uma cópia fora do repositório), mas o ambiente negou os comandos que alteram o `.sol` e não contornei a negativa. Os testes foram escritos para essas quebras, mas **não foi provado** que as pegam; vale rodar na sessão de desenvolvimento ou numa próxima de testes.
- **Invariante do forge reduzido para caber no CI.** `ProofRegistryInvarianteTest` roda 24 sequências de 60 chamadas (≈0,5 s) em vez do padrão do forge (256×500, ≈110 s).
- **Teste de 3 s.** `TestContratoStatusDaBlockchainTemLimiteDe3s` espera o prazo real da consulta à rede (≈3 s) e por isso roda só no PostgreSQL.
