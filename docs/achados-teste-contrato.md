# Achados dos testes de contrato (sessão de testes técnicos)

Origem: sessão de testes técnicos de 2026-12-13, que conferiu o backend contra `docs/api.md` e o `ProofRegistry` no forge. Cada achado vira tarefa para a sessão de desenvolvimento; a sessão de testes não alterou código de produção.

Os testes ficam em `backend/cmd/api/contrato_api_test.go`, `backend/internal/platform/ethereum/proofregistry/abi_contrato_test.go` e `contracts/test/ProofRegistryContrato.t.sol`. Os testes dos defeitos abaixo estão protegidos por `bugConhecido(t, "TC-nn")`: sem `CONTRATO_BUGS=1` eles **pulam** (para o CI ficar verde) e, com a variável, falham mostrando o defeito. **Quem corrige remove a chamada `bugConhecido` do teste na mesma mudança**, para ele passar a valer sempre, e apaga o item daqui.

## TC-02 · `clientEventId` repetido em outro produto devolve 201 sem gravar nada (severidade: média)

`POST /api/v1/products/{id}/events` procura o `clientEventId` no banco inteiro, sem filtrar por produto (`event.Service.Create` → `repo.FindByClientEventID`). Um `clientEventId` já usado em outro produto devolve **201 com o evento do outro produto**; o evento do produto pedido não é gravado, o status dele não muda e nenhuma prova é criada. O app (fila offline do WorkManager) acredita que o evento foi enviado e descarta o item da fila: o evento some em silêncio.

Reproduzir (API real, qualquer banco; conferido em PostgreSQL com a API compilada e sem blockchain):

```
TOK=<access token de ADMIN ou OPERATOR>
A=<id de um produto>   B=<id de outro produto>
EV='{"status":"STORED","clientEventId":"11111111-1111-4111-a111-111111111111","recordedAt":"2026-12-05T14:32:10Z"}'
curl -X POST $API/api/v1/products/$A/events -H "Authorization: Bearer $TOK" -d "$EV"   # 201, evento do produto A
curl -X POST $API/api/v1/products/$B/events -H "Authorization: Bearer $TOK" -d "$EV"   # 201 com productId = A  (errado)
curl $API/api/v1/products/$B/events -H "Authorization: Bearer $TOK"                    # []  (nada gravado)
curl $API/api/v1/products/$B -H "Authorization: Bearer $TOK"                           # currentStatus continua CREATED
```

Pelos testes: `cd backend && CONTRATO_BUGS=1 go test -count=1 -run TestContratoEventos ./cmd/api/` (falha nos 4 SGBDs).

Esperado: o `docs/api.md` promete que repetir o `clientEventId` "devolve o mesmo evento", o que vale para a **mesma** requisição. Para outro produto, a resposta tem de ser um erro claro (por exemplo 409 `client_event_conflict`) ou a chave deve ser única por produto; devolver 201 com `productId` diferente do pedido não pode. A decisão entre as duas é da sessão de desenvolvimento (e, se mudar a chave de idempotência, vira ADR e atualiza `docs/api.md` e a fila do app). Se virar 409, o app precisa tratar esse código (hoje só o 403 da fila é tratado).

Critério de pronto: o subteste "o mesmo clientEventId em OUTRO produto nunca vira sucesso silencioso" passa sem a chamada `bugConhecido`.

## TC-01 · Rota inexistente e método errado respondem texto puro, não o envelope de erro (severidade: baixa)

O `docs/api.md` diz "Erros: `{"error":{"code","message"}}`". `GET /api/v1/nao-existe` responde `404` com `Content-Type: text/plain` e corpo `404 page not found`; `DELETE /api/v1/products/{id}` e `PUT /api/v1/auth/login` respondem `405` com `Method Not Allowed` em texto (vem do `http.ServeMux`, sem passar por `httpx.Error`). Um cliente que sempre faz `json.parse` do corpo de erro quebra nesses casos.

Reproduzir:

```
curl -i $API/api/v1/nao-existe            # 404, text/plain, "404 page not found"
curl -i -X DELETE $API/api/v1/products/x  # 405, text/plain, "Method Not Allowed"
```

Pelos testes: `cd backend && CONTRATO_BUGS=1 go test -count=1 -run TestContratoRotaInexistenteUsaEnvelope ./cmd/api/`.

Esperado: envelope JSON com `code` (`not_found` / `method_not_allowed`). Alternativa legítima: documentar no `docs/api.md` que 404/405 de rota inexistente vêm em texto puro e apagar o teste. Atenção: `GET /.well-known/assetlinks.json` não configurado também responde `404` em texto puro; o `docs/api.md` só promete "404 se não configurado", então isso não é defeito e o teste não o cobre.

## Observações sem tarefa (conferidas, não são defeito hoje)

- **`block.timestamp == 0` no `ProofRegistry`.** O contrato usa `registeredAt == 0` como "não registrado". Em uma rede cujo bloco tenha timestamp 0 (só no genesis de uma rede de teste mal configurada; o `anvil` e redes públicas usam a data real), `register` aceitaria o hash mas `exists` daria `false`, e o mesmo hash poderia ser registrado de novo. Não é alcançável nas redes do ADR 0004; fica registrado caso alguma rede de teste use genesis com timestamp 0. Não há teste para isso de propósito.
- **Verificação por mutação do contrato não foi feita.** Eu quis confirmar que os testes novos do forge falham quando o contrato é quebrado de propósito (remover o `AlreadyRegistered`, tornar `registrar` não indexado etc., em uma cópia fora do repositório), mas o ambiente negou os comandos que alteram o `.sol` e não contornei a negativa. Os testes foram escritos para essas quebras, mas **não foi provado** que as pegam; vale rodar na sessão de desenvolvimento ou numa próxima de testes.
- **Invariante do forge reduzido para caber no CI.** `ProofRegistryInvarianteTest` roda 24 sequências de 60 chamadas (≈0,5 s) em vez do padrão do forge (256×500, ≈110 s).
- **Teste de 3 s.** `TestContratoStatusDaBlockchainTemLimiteDe3s` espera o prazo real da consulta à rede (≈3 s) e por isso roda só no PostgreSQL.
