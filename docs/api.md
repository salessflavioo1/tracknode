# API HTTP (v1)

Base: `/api/v1`. JSON em UTF-8. Timestamps em UTC com microssegundos (`2026-12-05T14:32:10.123456Z`).
Erros: `{"error":{"code":"...","message":"..."}}`, inclusive rota inexistente (`404 not_found`) e método errado (`405 method_not_allowed`, com `Allow`). Rotas autenticadas usam `Authorization: Bearer <accessToken>` (decisão sessao-jwt-e-refresh).

**Empresa (decisão empresas-isoladas):** "qualquer perfil" é ADMIN, OPERATOR ou AUDITOR, sempre dentro da própria empresa. O que é de outra empresa responde como inexistente (404, ou fora da lista). A conta PLATFORM só acessa `/auth/me` e `/companies`; nas demais, 403. A conta de cliente (CUSTOMER, decisão contas-de-cliente) só acessa `/auth/me`, `/account`, `/my/items` e `/transfers`.

| Método e rota | Acesso | Resposta |
|---|---|---|
| `POST /auth/login` `{email,password}` | público | 200 sessão · 401 `invalid_credentials` |
| `POST /auth/refresh` `{refreshToken}` | público | 200 sessão nova (o refresh é de uso único) · 401 `invalid_refresh_token` |
| `POST /auth/logout` `{refreshToken}` | público | 204 (idempotente) |
| `POST /auth/panel/login` `{email,password}` · `POST /auth/panel/refresh` · `POST /auth/panel/logout` | público, só da mesma origem | Sessão do painel web (decisão sessao-do-painel): 200 `{accessToken, accessExpiresAt, user}`, com o refresh só no cookie `tracknode_painel`; o logout responde 204 e apaga o cookie. Erros como nas rotas acima, mais 403 `cross_origin` e 403 `customer_account` (conta de cliente só entra no app) |
| `POST /auth/signup` `{email}` · `POST /auth/password-reset` `{email}` | público | 204 haja ou não conta com o e-mail · 422 · 429 com `Retry-After` (60 s entre envios, 10 por dia) · 503 `email_unavailable`. Envia um código de 6 números, válido por 15 min e 5 tentativas (decisão contas-de-cliente) |
| `POST /auth/signup/confirm` `{email, code, password, acceptedPrivacy}` · `POST /auth/password-reset/confirm` `{email, code, password}` | público | 201 · 200 sessão nova · 422 `invalid_code` ou `invalid`. O primeiro cria a conta de cliente; o segundo troca a senha dela e encerra as outras sessões |
| `POST /account/password` `{currentPassword, newPassword}` · `POST /account/delete` `{password}` | CUSTOMER, conferido no banco | 200 sessão nova · 204 · 422 `wrong_password`. Excluir apaga a conta e deixa os itens sem dono |
| `GET /my/items` · `GET /my/items/{id}` | CUSTOMER, conferido no banco | 200 item(ns) da pessoa · 404 |
| `POST /my/items` `{productId, secretCode}` | CUSTOMER, conferido no banco | 201 o item, agora da pessoa · 422 `invalid_code` · 409 `item_owned`, `item_cancelled` ou `proof_chain_broken` · 404 · 429. Repetir depois do sucesso devolve o mesmo item |
| `POST /my/items/{id}/release` · `PUT /my/items/{id}/notice` `{notice}` · `DELETE /my/items/{id}/notice` | CUSTOMER, dono | 204 · 404. `notice` é `LOST` ou `STOLEN`; publicar o aviso cancela o convite aberto |
| `POST /my/items/{id}/transfer` · `DELETE /my/items/{id}/transfer` | CUSTOMER, dono | 201 convite `{code, expiresAt}`, válido por 48 h; o código só aparece aqui, e um convite novo substitui o anterior · 409 `item_notice` · 404. O `DELETE` cancela: 204 |
| `POST /transfers/preview` `{code}` · `POST /transfers/accept` `{code}` | CUSTOMER, conferido no banco | 200 o item do convite · 200 o item, agora da pessoa · 422 `invalid_code` · 409 `own_transfer`, `item_cancelled` ou `proof_chain_broken` · 429 |
| `GET /products/{id}/ownership` | qualquer perfil da equipe | 200 `{hasOwner, since, notice, noticeAt}`, nunca quem é o dono · 404 |
| `GET /auth/me` | qualquer perfil | 200 usuário |
| `GET /users` · `POST /users` · `PATCH /users/{id}` | ADMIN, **conferido no banco a cada pedido** (decisão perfil-conferido-no-banco) | 200/201 · 409 `email_conflict` · 422 · 401 se a conta foi desativada · 403 `forbidden` se já não é ADMIN, mesmo com token emitido antes da mudança. O `PATCH` `{role?, active?, password?}` grava tudo ou nada; 422 ao desativar ou rebaixar a própria conta ou o último ADMIN ativo |
| `GET /company` · `PATCH /company` `{collectionLabel?, itemLabel?, collectionLabelPlural?, itemLabelPlural?, steps?}` | qualquer perfil · ADMIN | 200 a própria empresa · 422. O nome só a plataforma muda. `steps` é `[{status, label}]`, as etapas que as telas oferecem (vazio = todas); a API aceita qualquer status conhecido |
| `GET /companies` · `POST /companies` `{name, adminEmail, adminPassword}` · `PATCH /companies/{id}` `{name?, active?}` | PLATFORM, **conferido no banco a cada pedido** | 200/201 · 409 `company_conflict` ou `email_conflict` · 422 · 404. Criar grava a empresa e o primeiro ADMIN dela, os dois ou nenhum |
| `GET /collections` · `GET /collections/{id}` | qualquer perfil | 200 · 404 |
| `POST /collections` `{name, description?}` · `PATCH /collections/{id}` `{name?, description?, archived?}` | ADMIN, OPERATOR, conferido no banco | 201/200 · 409 `collection_conflict` · 409 `locked` (mudar o nome com itens gerados) · 422 · 404 |
| `GET /models?collection=` · `GET /models/{id}` | qualquer perfil | 200 · 404. `editionSize: null` = sem limite; `generatedCount` acima de zero = cadastro travado |
| `POST /models` `{collectionId, name, code, origin?, description?, editionSize?, attributes?}` · `PATCH /models/{id}` | ADMIN, OPERATOR, conferido no banco | 201/200 · 409 `model_code_conflict` · 409 `collection_archived` · 409 `locked` (já há itens) · 422 · 404. `attributes` é `[{name, value}]`, até 20 por item |
| `PUT /models/{id}/photo` (corpo = o arquivo JPG ou PNG, sem JSON) · `DELETE /models/{id}/photo` | ADMIN, OPERATOR, conferido no banco | 200 com o modelo · 404 · 413 `photo_too_large` (mais de 1 MB) · 422 (não é JPG nem PNG, ou passa de 2400 pixels de lado) · 503 `photos_unavailable` (servidor sem pasta de fotos). Vale com o cadastro travado, porque a foto não entra na prova (decisão foto-do-modelo). O modelo traz `photoUrl` (`null` sem foto), um endereço novo a cada troca |
| `POST /models/{id}/items` `{quantity, clientBatchId, attributes?}` | ADMIN, OPERATOR, conferido no banco | 201 `{batchId, modelId, firstSerial, quantity, createdAt, items:[{id, sku, serialNumber, secretCode}]}` · 409 `edition_exceeded` · 409 `collection_archived` · 409 `client_batch_conflict` · 409 `sku_conflict` · 422 · 404. De 1 a 500 itens, todos ou nenhum, cada um com o evento Criado. Repetir o `clientBatchId` com o mesmo pedido devolve os mesmos itens, com `secretCode: null`: o código só aparece na primeira resposta (decisão codigo-secreto) |
| `POST /item-codes` `{productIds}` | ADMIN, OPERATOR, conferido no banco | 201 `{codes:[{productId, sku, secretCode}]}`, na ordem pedida · 404 · 409 `item_cancelled` · 409 `item_owned` (o dono precisa devolver antes) · 422. De 1 a 500 itens, todos ou nenhum; o código anterior de cada um deixa de valer |
| `POST /events/batch` `{status, location?, description?, recordedAt, items:[{productId, clientEventId}]}` | ADMIN, OPERATOR, conferido no banco | 200 `{results:[{productId, event, error}]}`, na ordem pedida · 422 (dado comum inválido: nada é gravado). De 1 a 100 itens; cada um é gravado sozinho, e o recusado vem com `event: null` e `error: {code, message}` (os códigos de `POST /products/{id}/events`, ou `internal` numa falha passageira do servidor: repita com o mesmo `clientEventId`), sem desfazer os outros. Repetir com os mesmos `clientEventId` não duplica |
| `GET /products/summary?q=&model=&collection=&status=&lot=` | qualquer perfil | 200 `{total, byStatus:{STATUS: n}}` com os filtros da lista · 422 status desconhecido |
| `GET /products?q=&model=&collection=&status=&lot=&limit=&cursor=` · `GET /products/{id}` · `GET /lookup/sku/{sku}` | qualquer perfil | 200 · 404 · 400 `bad_request` (limit/cursor). A lista é paginada (ver "Paginação"), do mais recente para o mais antigo |
| `POST /products` | ADMIN, OPERATOR, **conferido no banco a cada pedido** (decisão perfil-conferido-no-banco) | 201 · 409 `sku_conflict` · 422 · 401 se a conta foi desativada · 403 se o perfil já não grava |
| `GET /products/{id}/events?limit=&cursor=` | qualquer perfil | 200, mais recente primeiro, com `transactionHash` e `onChainTxHash` (`null` = pendente), paginado (ver "Paginação") · 400 `bad_request` (limit/cursor) · 404 produto inexistente ou de outra empresa |
| `POST /products/{id}/events` | ADMIN, OPERATOR, **conferido no banco a cada pedido** (decisão perfil-conferido-no-banco) | 201 · 404 · 409 `client_event_conflict` · 409 `event_out_of_order` (decisão ordem-das-etapas) · 409 `proof_chain_broken` (o último evento do produto está sem prova legível no banco; nada é gravado, decisão prova-v2-encadeada) · 422 · 401 se a conta foi desativada · 403 se o perfil já não grava. Idempotente por `clientEventId` (UUID): repetir no mesmo produto devolve o mesmo evento; o mesmo `clientEventId` já usado em outro produto devolve 409 e não grava nada |
| `GET /blockchain/status` | qualquer perfil | 200 Contagens só das provas da própria empresa. `{enabled, reachable, contractVerified, currentBlock, totalProofs, registeredProofs, pendingProofs, registrationFailures, chainId}`. `chainId` é a rede das provas (`ETH_CHAIN_ID`; `null` com a blockchain desligada), para o app ligar cada `onChainTxHash` ao Etherscan. `reachable:false` e `currentBlock:null` com a rede fora do ar (continua 200: o banco responde). `registrationFailures` é do servidor inteiro, não da empresa: conta TENTATIVAS de registro que falharam (cada rodada do reenvio com a rede fora conta uma, então cresce com o tempo sem que sejam mais provas) desde que o processo subiu. A consulta à rede tem limite de 3 s |
| `GET /.well-known/assetlinks.json` | **público** | 200 com o pacote e as impressões digitais do app (`ANDROID_CERT_SHA256`); 404 se não configurado. O proxy do domínio do QR precisa encaminhar este caminho à API, sem redirecionar |
| `GET /public/verifications/{productId}` | **público**, sem dados de usuários | 200 relatório com `seal` (`INTACT`, `PENDING`, `TAMPERED`, `NONE`), o selo de cada evento e `chainId` (a rede das provas, de `ETH_CHAIN_ID`; `null` com a blockchain desligada), para a página levar cada `onChainTxHash` a um explorador da Ethereum · 404. `product` traz também `companyName`, `collection`, `serialNumber`, `editionSize`, `attributes` (`[]` se não houver), `photoUrl` e `ownership` `{hasOwner, notice, noticeAt}` (`null` se não foi possível consultar; nunca diz quem é o dono, decisão posse-dos-itens); o que não existe vem `null` |
| `GET /public/photos/{id}` | **público** | 200 `image/jpeg`, guardável por um ano · 404. O endereço vem em `photoUrl` |

Sessão: `{accessToken, accessExpiresAt, refreshToken, refreshExpiresAt, user:{id,email,role,active,companyId}}` (`companyId` é `null` na conta da plataforma).
Produto: além do cadastro, `modelId`, `modelCode`, `collection`, `serialNumber`, `editionSize` (todos `null` no produto avulso) e `attributes` (lista). Só em `GET /products`, cada um traz também `lastEvent` `{status, location, timestamp, onChainTxHash}`, ou `null` sem eventos; não é um veredito, o selo só sai da verificação.
Filtros de `GET /products`: `q` procura um trecho do código ou do nome sem diferenciar maiúsculas; `collection` é o nome do agrupador; `status` é o status do produto. Os preenchidos se somam.
Eventos de posse (`CLAIMED` e `TRANSFERRED`, etapa `OWNERSHIP`) aparecem na linha do tempo, mas só as rotas de posse os criam.
Evento (entrada): `{status, location?, description?, latitude?, longitude?, accuracyMeters?, clientEventId, recordedAt}` (`recordedAt` em RFC 3339).

## Paginação (decisão paginacao-por-cursor)

As listas de produtos e de eventos aceitam `?limit=` (1 a 500; padrão 100; acima de 500 vale 500) e `?cursor=`. O corpo continua um array JSON. Se há mais itens, a resposta traz `X-Next-Cursor`: repita a chamada com `?cursor=<valor>` até o cabeçalho sumir. O cursor é opaco (não o monte nem o interprete). `limit` ou `cursor` inválido devolve `400 bad_request`.

## Prova do evento (`transactionHash`)

SHA-256 em hexadecimal da forma canônica do evento: JSON compacto, UTF-8, sem escape de HTML, campos na ordem abaixo, opcionais ausentes como `""` (coordenadas como `null`), `occurredAt` em UTC com 6 casas e coordenadas em graus×1e5 inteiros. Provas novas usam a versão 3 (decisão prova-v3-itens); as antigas seguem verificadas na versão em que nasceram.

- v1: `v, eventId, productId, status, location, description, occurredAt, latitudeE5, longitudeE5`.
- v2: `v, eventId, productId, productName, productSku, productOrigin, productLotCode, productDescription, status, location, description, occurredAt, latitudeE5, longitudeE5, prevHash` (`prevHash` = `transactionHash` do evento anterior do mesmo produto, em minúsculas, ou `""` no primeiro).
- v3: `v, eventId, companyId, productId, productName, productSku, productOrigin, productLotCode, productDescription, productCollection, productModelCode, productSerial, productEditionSize, productAttributes, status, location, description, occurredAt, latitudeE5, longitudeE5, prevHash`. No produto avulso, coleção, modelo e atributos são `""`, e número e tiragem são `0`. `productAttributes` é o JSON gravado, como texto.

## Limites de abuso

Resposta `429` com `Retry-After` (segundos) e `{"error":{"code":"rate_limited",...}}`. Por IP do cliente (balde de fichas em memória, uma instância da API):

| Rota | Limite |
|---|---|
| `POST /auth/login` e `POST /auth/panel/login` | 10 por minuto por IP **e** 10 senhas erradas por 15 min por par (IP, e-mail sem diferenciar maiúsculas). Login certo não conta, e quem erra de outro IP não trava o dono da conta |
| `POST /auth/refresh`, `POST /auth/logout` e as mesmas do painel | 30 por minuto por IP, somados (um balde só para as quatro rotas) |
| `POST /auth/signup`, `/auth/password-reset` e as duas de `/confirm` | 10 por minuto por IP, somados. Os envios também por dia: 5 por par (IP, e-mail) e 30 por IP (429), e 200 no total (503 `email_unavailable`) |
| `POST /account/password` e `POST /account/delete` | O limite por minuto do login, no mesmo balde, e 10 tentativas por conta a cada 15 min, certas ou erradas |
| `POST /my/items` e `POST /transfers/{preview,accept}` | Só o código errado conta, por 15 min: 10 por conta, 20 por IP e 50 por item |
| `GET /public/verifications/{id}` | 60 por minuto por IP (mais o cache de 10 s por produto) |
| `GET /public/photos/{id}` | 120 por minuto por IP, contados à parte da verificação |

O IP vem de `RemoteAddr`; IPv6 conta por bloco /64. `X-Forwarded-For` só é considerado quando a conexão chega de um proxy listado em `TRUSTED_PROXIES`; fora disso o cabeçalho é ignorado, porque qualquer cliente poderia forjá-lo para escapar do limite.

## CORS

Desligado por padrão (o app Android não usa CORS). `CORS_ALLOWED_ORIGINS` libera origens exatas, sem curinga e sem cookies (a autenticação é por `Authorization`). O painel só funciona na mesma origem da API: o cookie dele é `SameSite=Strict` e as rotas `/auth/panel` recusam outra origem. Cabeçalhos expostos ao navegador: `Retry-After`, `WWW-Authenticate` e `X-Next-Cursor`.

Pendência conhecida: o limite é em memória, então com várias instâncias da API cada uma conta separado; nesse caso o limite deve passar para o proxy ou para um armazenamento compartilhado.
