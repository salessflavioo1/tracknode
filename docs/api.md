# API HTTP (v1)

Base: `/api/v1`. JSON em UTF-8. Timestamps em UTC com microssegundos (`2026-12-05T14:32:10.123456Z`).
Erros: `{"error":{"code":"...","message":"..."}}`, inclusive rota inexistente (`404 not_found`) e método errado (`405 method_not_allowed`, com `Allow`). Rotas autenticadas usam `Authorization: Bearer <accessToken>` (ADR 0003).

| Método e rota | Acesso | Resposta |
|---|---|---|
| `POST /auth/login` `{email,password}` | público | 200 sessão · 401 `invalid_credentials` |
| `POST /auth/refresh` `{refreshToken}` | público | 200 sessão nova (o refresh é de uso único) · 401 `invalid_refresh_token` |
| `POST /auth/logout` `{refreshToken}` | público | 204 (idempotente) |
| `GET /auth/me` | qualquer perfil | 200 usuário |
| `GET /users` · `POST /users` · `PATCH /users/{id}` | ADMIN | 200/201 · 409 `email_conflict` · 422 |
| `GET /products?lot=` · `GET /products/{id}` · `GET /lookup/sku/{sku}` | qualquer perfil | 200 · 404 |
| `POST /products` | ADMIN, OPERATOR | 201 · 409 `sku_conflict` · 422 |
| `GET /products/{id}/events` | qualquer perfil | 200, mais recente primeiro, com `transactionHash` e `onChainTxHash` (`null` = pendente) |
| `POST /products/{id}/events` | ADMIN, OPERATOR | 201 · 404 · 409 `client_event_conflict` · 422. Idempotente por `clientEventId` (UUID): repetir no mesmo produto devolve o mesmo evento; o mesmo `clientEventId` já usado em outro produto devolve 409 e não grava nada |
| `GET /blockchain/status` | qualquer perfil | 200 `{enabled, reachable, contractVerified, currentBlock, totalProofs, registeredProofs, pendingProofs, registrationFailures}`. `reachable:false` e `currentBlock:null` com a rede fora do ar (continua 200: o banco responde). `registrationFailures` conta TENTATIVAS de registro que falharam (cada rodada do reenvio com a rede fora conta uma, então cresce com o tempo sem que sejam mais provas) desde que o processo subiu. A consulta à rede tem limite de 3 s |
| `GET /.well-known/assetlinks.json` | **público** | 200 com o pacote e as impressões digitais do app (`ANDROID_CERT_SHA256`); 404 se não configurado. O proxy do domínio do QR precisa encaminhar este caminho à API, sem redirecionar |
| `GET /public/verifications/{productId}` | **público**, sem dados de usuários | 200 relatório com `seal` (`INTACT`, `PENDING`, `TAMPERED`, `NONE`) e o selo de cada evento · 404 |

Sessão: `{accessToken, accessExpiresAt, refreshToken, refreshExpiresAt, user:{id,email,role,active}}`.
Evento (entrada): `{status, location?, description?, latitude?, longitude?, accuracyMeters?, clientEventId, recordedAt}` (`recordedAt` em RFC 3339).

## Limites de abuso

Resposta `429` com `Retry-After` (segundos) e `{"error":{"code":"rate_limited",...}}`. Por IP do cliente (balde de fichas em memória, uma instância da API):

| Rota | Limite |
|---|---|
| `POST /auth/login` | 10 por minuto por IP **e** 10 por 15 min por e-mail (sem diferenciar maiúsculas) |
| `POST /auth/refresh` e `POST /auth/logout` | 30 por minuto por IP, somados (um balde só para as duas rotas) |
| `GET /public/verifications/{id}` | 60 por minuto por IP (mais o cache de 10 s por produto) |

O IP vem de `RemoteAddr`. `X-Forwarded-For` só é considerado quando a conexão chega de um proxy listado em `TRUSTED_PROXIES`; fora disso o cabeçalho é ignorado, porque qualquer cliente poderia forjá-lo para escapar do limite.

## CORS

Desligado por padrão (o app Android não usa CORS). `CORS_ALLOWED_ORIGINS` libera origens exatas, sem curinga e sem cookies (a autenticação é por `Authorization`).

Pendência conhecida: o limite é em memória, então com várias instâncias da API cada uma conta separado; nesse caso o limite deve passar para o proxy ou para um armazenamento compartilhado.
