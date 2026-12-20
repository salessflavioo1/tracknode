# 0027. Gestão de usuários e gravações conferem o perfil no banco, não no token

- Status: aprovada (pedidos do responsável em 2026-12-20: corrigir o problema N1 antes do PR e, depois, as duas brechas que esta ADR deixava abertas: gravações de produto e evento e a criação de usuário)
- Data: 2026-12-20
- Substitui: ADR 0003, na autorização das gravações e da gestão de usuários (o perfil do access token deixa de bastar para gravar e para as rotas `/users`); ADR 0024, só na concorrência (os ADMINs ativos são travados em todo `PATCH` e `POST /users`, e quem perde uma corrida de rebaixamento recebe 403, não 422) e no limite conhecido do perfil no token.

## Contexto
O access token guarda o perfil por até 15 minutos (ADR 0003). A revisão de arquitetura das correções da vistoria de 2026-12-20 achou o problema N1: a guarda de admin (`RequireAdmin`) confiava só no perfil do token. Um ADMIN desativado ou rebaixado continuava, nesse intervalo, podendo reativar ou promover a si mesmo e criar outro ADMIN, desfazendo a decisão de quem o tirou. Um teste HTTP mostrou o `PATCH` de reativação respondendo 200 com o token antigo.

A mesma brecha valia para as gravações (E4.5 da vistoria): um OPERATOR rebaixado a AUDITOR ou desativado continuava cadastrando produto e evento, e o teste HTTP mostrou o `POST /products` respondendo 201. E a criação de usuário só conferia quem pede na entrada, então um rebaixamento no mesmo instante ainda deixava o cadastro passar.

## Opções consideradas
1. **Access token mais curto.** Só encolhe a janela, e aumenta os refreshes do app.
2. **Lista de tokens revogados.** Resolve para todas as rotas, mas é estado novo e consulta em todo pedido.
3. **Conferir no banco onde se grava (escolhida).** Gravações e gestão de usuários são onde um perfil atrasado muda dados ou perpetua alguém no poder. Leituras são a maior parte do tráfego e não mudam nada, então continuam no token.

## Decisão
- **Guardas:** `Service.RequireActiveWrite` (ADMIN e OPERATOR) protege `POST /products` e `POST /products/{id}/events`, e `Service.RequireActiveAdmin` protege as rotas `/users`. As duas releem o usuário no banco a cada pedido: conta inexistente ou inativa dá 401, perfil não permitido dá 403, e as claims seguem com o perfil atual. `RequireWrite` e `RequireAdmin`, que confiavam no token, saem. O `cmd/api` usa `Guards().Write` e `Guards().Admin`.
- **Leituras:** continuam valendo pelo token enquanto ele durar (até 15 min).
- **Service, edição:** `UpdateUser` sempre trava os ADMINs ativos (`LockActiveAdmins`) e exige que quem edita esteja entre eles; senão, `ErrForbidden` (403). A ordem das travas continua a mesma: ADMINs, depois o usuário editado.
- **Service, criação:** `CreateUserAs(ctx, actorID, …)` faz o mesmo dentro de uma transação: trava os ADMINs ativos, exige o ator entre eles e só então grava. A validação e o bcrypt ficam fora da transação. `CreateUser`, sem ator, fica só para o primeiro ADMIN (bootstrap) e para testes.

## Consequências
- Uma leitura a mais no banco por gravação e por pedido de gestão de usuários.
- Todo `PATCH` e `POST /users` trava as linhas dos ADMINs ativos (poucas), então esses pedidos ficam em fila uns dos outros. No MySQL/MariaDB, `users` não tem índice em `role`, e a trava percorre a tabela pela chave primária: ela espera qualquer linha de `users` com trava compartilhada (a chave estrangeira de `refresh_tokens` pede uma no login e no refresh de **qualquer** usuário), e o login e o refresh dos ADMINs esperam por ela. É espera, não ciclo; a transação é curta, e o bcrypt fica fora dela.
- Problema anterior a esta ADR, que ela não resolve: no MySQL/MariaDB, um `PATCH` que desativa ou troca a senha de um usuário, ao mesmo tempo que um refresh desse mesmo usuário, pode dar deadlock (o `PATCH` trava o usuário e depois os tokens; o refresh trava o token e depois o usuário, pela chave estrangeira). O InnoDB desfaz um dos dois (erro 1213), e o pedido escolhido recebe 500: se for o `PATCH`, a mudança não é gravada.
- No PostgreSQL, um ADMIN promovido por uma transação confirmada no meio do comando pode não aparecer na trava, e o pedido dele recebe um 403 passageiro. A falha é sempre para o lado seguro.
- A regra do último ADMIN vira defesa: com o ator travado entre os ADMINs e sem poder rebaixar a si mesmo, sobram ao menos dois sempre que alguém rebaixa um ADMIN.
- As gravações de produto e evento conferem o perfil na entrada, não na transação da gravação: um rebaixamento confirmado na mesma fração de segundo do pedido ainda deixa aquela gravação passar. Fechar isso exigiria a porta de usuários dentro dos módulos `product` e `event`.
- No app Android: 403 na fila offline deixa o evento visível como não enviado; 401 tenta o refresh, que falha para conta inativa e encerra a sessão, e a fila fica no aparelho esperando login. Se outra pessoa entrar no mesmo aparelho, o `LocalDataGuard` apaga essa fila sem aviso (regra da ADR 0007). Antes desta ADR, esses eventos ainda eram aceitos durante a vida do token; agora ficam presos e se perdem nesse caso.
- Testes: `TestRequireActiveAdminConfereNoBanco`, `TestRequireActiveWriteConfereNoBanco`, `TestUpdateUserExigeAdministradorAtivoNoBanco` e `TestCreateUserAsExigeAdministradorAtivoNoBanco` (unitários); `TestAdminDesativadoOuRebaixadoNaoUsaTokenAntigo` e `TestOperadorRebaixadoOuDesativadoNaoGravaComTokenAntigo` (HTTP, nos quatro bancos), que falham sem a correção.
