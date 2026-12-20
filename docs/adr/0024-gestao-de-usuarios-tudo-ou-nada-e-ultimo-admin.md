# 0024. Gestão de usuários: PATCH tudo ou nada e o último ADMIN

- Status: aprovada (pedido do responsável em 2026-12-20: corrigir os achados E2.1, E2.2, E3.1, E3.2 e E4.3 da vistoria)
- Data: 2026-12-20

## Contexto
A vistoria de 2026-12-20 (`docs/vistoria/2026-12-20.md`, seção E) achou três problemas em `PATCH /users/{id}`:
- O handler chamava `SetRole`, `SetActive` e `SetPassword` em sequência, cada um com a sua escrita. Uma senha recusada depois do perfil já gravado devolvia 422, mas o perfil tinha mudado.
- A regra "o admin não desativa nem rebaixa a si mesmo" ficava no handler, não no service.
- Nada impedia que o sistema ficasse sem administrador: dois ADMINs que se rebaixassem ao mesmo tempo, ou um ADMIN que rebaixasse o último outro, deixavam o sistema sem ninguém para gerir usuários.

A mesma vistoria achou que o limite de login por e-mail (10 a cada 15 min, consumido antes de conferir a senha) deixava qualquer um travar a conta de outra pessoa.

## Decisão
- **`auth.Service.UpdateUser(ctx, actorID, id, UserPatch)`** aplica perfil, situação e senha numa só transação: grava tudo ou nada. A validação e o hash da senha acontecem antes de abrir a transação.
- **Regras no service:**
  - quem edita não desativa nem rebaixa a própria conta;
  - o último ADMIN ativo não pode ser desativado nem rebaixado;
  - desativar ou trocar a senha revoga todas as sessões do usuário.
- **Concorrência:** quando a mudança pode tirar um ADMIN (desativar, ou perfil diferente de ADMIN), a transação trava antes as linhas dos ADMINs ativos (`LockActiveAdmins`, em ordem de id) e depois a do usuário. Os rebaixamentos simultâneos ficam em fila, e o segundo vê que sobrou um só. No PostgreSQL as travas são `FOR NO KEY UPDATE`, para não esperarem a checagem de chave estrangeira de um refresh em andamento.
- **Limite de login:** 10 senhas erradas a cada 15 min por par (origem, e-mail). Só a falha consome; login certo não conta. A origem é o IP do cliente, com IPv6 agrupado por /64, e o e-mail entra na chave como SHA-256.

## Consequências
- `PATCH /users/{id}` responde 422 nos casos das regras, sem gravar nada.
- O dono da conta não é travado por quem erra a senha a partir de outro IP. Em troca, a adivinhação distribuída por muitos IPs fica limitada só pelo limite por IP (10/min) e pela senha de 12 caracteres com bcrypt. Atacante e vítima atrás do mesmo IP (NAT, ou API sem `TRUSTED_PROXIES` atrás do proxy) ainda dividem o contador.
- Limite conhecido, anterior a esta ADR: `RequireAdmin` confia no perfil gravado no access token (até 15 min). Um ADMIN desativado ou rebaixado ainda consegue, nesse intervalo, reativar ou promover a si mesmo. Fica para decisão própria.
