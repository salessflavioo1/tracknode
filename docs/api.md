# API HTTP (v1)

Base: `/api/v1`. JSON em UTF-8. Timestamps em UTC com microssegundos (`2026-12-05T14:32:10.123456Z`).
Erros: `{"error":{"code":"...","message":"..."}}`, inclusive rota inexistente (`404 not_found`) e método errado (`405 method_not_allowed`, com `Allow`). Rotas autenticadas usam `Authorization: Bearer <accessToken>` (decisão sessao-jwt-e-refresh).

| Método e rota | Acesso | Resposta |
|---|---|---|
| `POST /auth/login` `{email,password}` | público | 200 sessão · 401 `invalid_credentials` |
| `POST /auth/refresh` `{refreshToken}` | público | 200 sessão nova (o refresh é de uso único) · 401 `invalid_refresh_token` |
| `POST /auth/logout` `{refreshToken}` | público | 204 (idempotente) |
| `GET /auth/me` | qualquer perfil | 200 usuário |
| `GET /users` · `POST /users` · `PATCH /users/{id}` | ADMIN, **conferido no banco a cada pedido** (decisão perfil-conferido-no-banco) | 200/201 · 409 `email_conflict` · 422 · 401 se a conta foi desativada · 403 `forbidden` se já não é ADMIN, mesmo com token emitido antes da mudança. O `PATCH` `{role?, active?, password?}` grava tudo ou nada; 422 ao desativar ou rebaixar a própria conta ou o último ADMIN ativo |
| `GET /products?lot=&limit=&cursor=` · `GET /products/{id}` · `GET /lookup/sku/{sku}` | qualquer perfil | 200 · 404 · 400 `bad_request` (limit/cursor). A lista é paginada (ver "Paginação"), do mais recente para o mais antigo |
| `POST /products` | ADMIN, OPERATOR, **conferido no banco a cada pedido** (decisão perfil-conferido-no-banco) | 201 · 409 `sku_conflict` · 422 · 401 se a conta foi desativada · 403 se o perfil já não grava |
| `GET /products/{id}/events?limit=&cursor=` | qualquer perfil | 200, mais recente primeiro, com `transactionHash` e `onChainTxHash` (`null` = pendente), paginado (ver "Paginação") · 400 `bad_request` (limit/cursor) |
| `POST /products/{id}/events` | ADMIN, OPERATOR, **conferido no banco a cada pedido** (decisão perfil-conferido-no-banco) | 201 · 404 · 409 `client_event_conflict` · 409 `proof_chain_broken` (o último evento do produto está sem prova legível no banco; nada é gravado, decisão prova-v2-encadeada) · 422 · 401 se a conta foi desativada · 403 se o perfil já não grava. Idempotente por `clientEventId` (UUID): repetir no mesmo produto devolve o mesmo evento; o mesmo `clientEventId` já usado em outro produto devolve 409 e não grava nada |
| `GET /blockchain/status` | qualquer perfil | 200 `{enabled, reachable, contractVerified, currentBlock, totalProofs, registeredProofs, pendingProofs, registrationFailures, chainId}`. `chainId` é a rede das provas (`ETH_CHAIN_ID`; `null` com a blockchain desligada), para o app ligar cada `onChainTxHash` ao Etherscan. `reachable:false` e `currentBlock:null` com a rede fora do ar (continua 200: o banco responde). `registrationFailures` conta TENTATIVAS de registro que falharam (cada rodada do reenvio com a rede fora conta uma, então cresce com o tempo sem que sejam mais provas) desde que o processo subiu. A consulta à rede tem limite de 3 s |
| `GET /.well-known/assetlinks.json` | **público** | 200 com o pacote e as impressões digitais do app (`ANDROID_CERT_SHA256`); 404 se não configurado. O proxy do domínio do QR precisa encaminhar este caminho à API, sem redirecionar |
| `GET /public/verifications/{productId}` | **público**, sem dados de usuários | 200 relatório com `seal` (`INTACT`, `PENDING`, `TAMPERED`, `NONE`), o selo de cada evento e `chainId` (a rede das provas, de `ETH_CHAIN_ID`; `null` com a blockchain desligada), para a página levar cada `onChainTxHash` a um explorador da Ethereum · 404 |

Sessão: `{accessToken, accessExpiresAt, refreshToken, refreshExpiresAt, user:{id,email,role,active}}`.
Evento (entrada): `{status, location?, description?, latitude?, longitude?, accuracyMeters?, clientEventId, recordedAt}` (`recordedAt` em RFC 3339).

## Paginação (decisão paginacao-por-cursor)

As listas de produtos e de eventos aceitam `?limit=` (1 a 500; padrão 100; acima de 500 vale 500) e `?cursor=`. O corpo continua um array JSON. Se há mais itens, a resposta traz `X-Next-Cursor`: repita a chamada com `?cursor=<valor>` até o cabeçalho sumir. O cursor é opaco (não o monte nem o interprete). `limit` ou `cursor` inválido devolve `400 bad_request`.

## Prova do evento (`transactionHash`)

SHA-256 em hexadecimal da forma canônica do evento: JSON compacto, UTF-8, sem escape de HTML, campos na ordem abaixo, opcionais ausentes como `""` (coordenadas como `null`), `occurredAt` em UTC com 6 casas e coordenadas em graus×1e5 inteiros. Provas novas usam a versão 2 (decisão prova-v2-encadeada); provas antigas seguem verificadas na versão 1.

- v1: `v, eventId, productId, status, location, description, occurredAt, latitudeE5, longitudeE5`.
- v2: `v, eventId, productId, productName, productSku, productOrigin, productLotCode, productDescription, status, location, description, occurredAt, latitudeE5, longitudeE5, prevHash` (`prevHash` = `transactionHash` do evento anterior do mesmo produto, em minúsculas, ou `""` no primeiro).

## Limites de abuso

Resposta `429` com `Retry-After` (segundos) e `{"error":{"code":"rate_limited",...}}`. Por IP do cliente (balde de fichas em memória, uma instância da API):

| Rota | Limite |
|---|---|
| `POST /auth/login` | 10 por minuto por IP **e** 10 senhas erradas por 15 min por par (IP, e-mail sem diferenciar maiúsculas). Login certo não conta, e quem erra de outro IP não trava o dono da conta |
| `POST /auth/refresh` e `POST /auth/logout` | 30 por minuto por IP, somados (um balde só para as duas rotas) |
| `GET /public/verifications/{id}` | 60 por minuto por IP (mais o cache de 10 s por produto) |

O IP vem de `RemoteAddr`; IPv6 conta por bloco /64. `X-Forwarded-For` só é considerado quando a conexão chega de um proxy listado em `TRUSTED_PROXIES`; fora disso o cabeçalho é ignorado, porque qualquer cliente poderia forjá-lo para escapar do limite.

## CORS

Desligado por padrão (o app Android não usa CORS). `CORS_ALLOWED_ORIGINS` libera origens exatas, sem curinga e sem cookies (a autenticação é por `Authorization`). Cabeçalhos expostos ao navegador: `Retry-After`, `WWW-Authenticate` e `X-Next-Cursor`.

Pendência conhecida: o limite é em memória, então com várias instâncias da API cada uma conta separado; nesse caso o limite deve passar para o proxy ou para um armazenamento compartilhado.
