# 0027. Gestão de usuários confere o perfil no banco, não no token

- Status: aprovada (pedido do responsável em 2026-12-20: corrigir o problema N1 antes do PR)
- Data: 2026-12-20
- Substitui: ADR 0003, só na gestão de usuários (o perfil do access token deixa de bastar para as rotas `/users`); ADR 0024, só na concorrência (os ADMINs ativos são travados em todo `PATCH`, e quem perde uma corrida de rebaixamento recebe 403, não 422) e no limite conhecido do perfil no token.

## Contexto
O access token guarda o perfil por até 15 minutos (ADR 0003). A revisão de arquitetura das correções da vistoria de 2026-12-20 achou o problema N1: a guarda de admin (`RequireAdmin`) confiava só no perfil do token. Um ADMIN desativado ou rebaixado continuava, nesse intervalo, podendo reativar ou promover a si mesmo e criar outro ADMIN, desfazendo a decisão de quem o tirou. Um teste HTTP mostrou o `PATCH` de reativação respondendo 200 com o token antigo.

## Opções consideradas
1. **Access token mais curto.** Só encolhe a janela, e aumenta os refreshes do app.
2. **Lista de tokens revogados.** Resolve para todas as rotas, mas é estado novo e consulta em todo pedido.
3. **Conferir no banco só na gestão de usuários (escolhida).** As rotas `/users` são poucas e de baixo volume. É onde um perfil atrasado deixa alguém se perpetuar no poder.

## Decisão
- **Guarda:** `Service.RequireActiveAdmin` substitui `RequireAdmin` nas rotas `/users`. Ela relê o usuário no banco a cada pedido: conta inexistente ou inativa dá 401, perfil diferente de ADMIN dá 403, e as claims seguem com o perfil atual.
- **Service:** `UpdateUser` sempre trava os ADMINs ativos (`LockActiveAdmins`) e exige que quem edita esteja entre eles; senão, `ErrForbidden` (403). Isso fecha a corrida em que o ator é rebaixado enquanto o pedido dele já passou pela guarda. A ordem das travas continua a mesma: ADMINs, depois o usuário editado.
- Leitura e escrita de produtos e eventos continuam confiando no perfil do token (o E4.5 da vistoria segue aberto).

## Consequências
- Uma leitura a mais no banco por pedido de gestão de usuários, e todo `PATCH /users/{id}` trava as linhas dos ADMINs ativos (poucas), então os PATCH ficam em fila uns dos outros. No MySQL/MariaDB, enquanto um PATCH dura, o login e o refresh de um ADMIN esperam (a chave estrangeira de `refresh_tokens` pede trava compartilhada na linha do usuário); a transação é curta, e o bcrypt fica fora dela.
- No PostgreSQL, um ADMIN promovido por uma transação confirmada no meio do comando pode não aparecer na trava, e o pedido dele recebe um 403 passageiro. A falha é sempre para o lado seguro.
- A regra do último ADMIN vira defesa: com o ator travado entre os ADMINs e sem poder rebaixar a si mesmo, sobram ao menos dois sempre que alguém rebaixa um ADMIN.
- `CreateUser` não confere o ator dentro da transação: um rebaixamento que aconteça entre a guarda e a gravação, na mesma fração de segundo, ainda deixa o pedido passar.
- Um OPERATOR rebaixado a AUDITOR ainda escreve por até 15 minutos (E4.5).
- Testes: `TestRequireActiveAdminConfereNoBanco` e `TestUpdateUserExigeAdministradorAtivoNoBanco` (unitários) e `TestAdminDesativadoOuRebaixadoNaoUsaTokenAntigo` (HTTP, nos quatro bancos), que falha sem a correção.
