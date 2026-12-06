# 0003. Sessão: access token JWT curto e refresh token opaco com rotação

- Status: aprovada (escolha do responsável na conversa de 2026-12-05)
- Data: 2026-12-05

## Contexto
O app Android e a API precisam de sessão. O protótipo mostra "refresh token recusado" levando de volta ao login, o que pressupõe access e refresh tokens. As rotas de escrita (produto, evento, usuários) não podem existir sem autenticação, e o perfil `AUDITOR` só lê.

## Opções consideradas
1. **JWT de acesso curto + refresh opaco guardado como hash no banco, com rotação.** A maioria das requisições valida a assinatura sem consultar o banco. A sessão é revogada pelo refresh. Custo: uma chave de assinatura em variável de ambiente e uma tabela de refresh tokens.
2. **Dois tokens opacos no banco.** Revogação imediata e sem chave de assinatura. Custo: toda requisição consulta o banco.

## Decisão
Opção 1. Access token JWT HS256 de 15 minutos (somente `HS256` aceito; claims `sub`, `role`, `exp`), com chave de pelo menos 32 bytes vinda de `AUTH_JWT_SECRET`. Refresh token aleatório de 256 bits, enviado ao cliente uma vez e guardado só como SHA-256 no banco, válido por 30 dias, de uso único: cada uso emite um novo par. Reapresentar um refresh já usado revoga toda a família (sinal de roubo). Desativar o usuário bloqueia o próximo refresh; o access token restante vale até expirar (máx. 15 min).

## Consequências
- Migration 0002 cria `refresh_tokens` nos dois dialetos.
- Perfil e situação do usuário são relidos do banco a cada refresh, não só do JWT.
- A chave de assinatura nunca vai para o repositório; rotacioná-la derruba os access tokens vigentes (os clientes renovam pelo refresh).
- O app guarda o refresh token no Android Keystore (AGENTS.md).
