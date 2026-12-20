# 0023. Paginação por cursor nas listas de produtos e de eventos

- Status: aprovada (pedido do responsável em 2026-12-20: corrigir "listas sem paginação" da vistoria)
- Data: 2026-12-20

## Contexto
`GET /products` e `GET /products/{id}/events` devolviam a tabela inteira. Com o volume crescendo, a resposta, a memória da API e o app Android crescem sem limite (vistoria de 2026-12-20, seção E).

## Opções consideradas
1. **`limit`/`offset`.** Simples, mas a página muda quando entram registros novos, e o `OFFSET` fica caro em tabelas grandes.
2. **Cursor opaco por `(data, id)` num cabeçalho, com o corpo ainda um array JSON.** Os clientes atuais continuam lendo o corpo igual; só passam a receber no máximo uma página.
3. **Envelope `{items, nextCursor}`.** Quebra todo cliente existente de uma vez.

## Decisão
Opção 2.

- Parâmetros: `?limit=` (1 a 500, padrão 100; acima de 500 vira 500) e `?cursor=` (o valor recebido).
- Se há próxima página, a resposta traz o cabeçalho `X-Next-Cursor`. Sem o cabeçalho, a lista acabou.
- O cursor é base64url de `RFC3339Nano|id`. É opaco para o cliente e pode mudar de formato sem aviso.
- Cursor ou `limit` inválido: `400 bad_request`.
- Ordem estável:
  - produtos: `created_at DESC, id DESC`;
  - eventos: `occurred_at DESC, id DESC`.
- O código fica em `httpx.ParsePage`/`SetNextCursor`, e os limites em `product.DefaultPageLimit`/`MaxPageLimit` e em `event.DefaultPageLimit`/`MaxPageLimit`.
- O CORS expõe `X-Next-Cursor`.
- A verificação pública continua lendo todos os eventos do produto, porque precisa da corrente inteira (ADR 0022).

## Consequências
- Cliente que não lê o cabeçalho vê só os 100 primeiros. O app Android precisa seguir `X-Next-Cursor`.
- Não há contagem total. Quem precisar dela pede outra rota.
