# Runbook de operação

Duas instâncias no Coolify, cada uma com a própria app (compose `docker-compose.coolify.yml`) e o próprio PostgreSQL:

| Ambiente | Projeto Coolify | Branch | Rede Ethereum (decisão redes-ethereum-por-ambiente) |
|---|---|---|---|
| hml | `tracknode-hml` | `hml` | Sepolia (`ETH_CHAIN_ID=11155111`) |
| prod | `tracknode` | `main` | Mainnet (`ETH_CHAIN_ID=1`) |

Segredos e endereços de infraestrutura nunca entram no repositório. Tudo abaixo usa variáveis do Coolify.

## 1. Deploy

1. Rode os testes na sua máquina antes de enviar: `make db-up && make test`. O GitHub Actions (`ci.yml`, decisão ci-por-parte) roda no PR para a `hml` ou a `main` e no push da `hml` (o Gitleaks sempre; os testes só nas partes cuja pasta mudou: backend, frontend, contratos, app Android; as imagens do `docker-compose.coolify.yml` quando mudam Dockerfile, nginx, dependências ou o compose). Testes de emulador (Maestro) e E2E ficam fora do Actions.
2. O trabalho é commitado e enviado direto na `hml` (`AGENTS.md`, "Fluxo de branches"), e cada push publica em hml. O Coolify não espera o CI: com o `CI ok` vermelho no push, a versão quebrada já está em hml, e a correção vai no push seguinte (ou rollback, seção 2). O hook `pre-push` (`mise run hooks`) recusa push direto na `main`, force push na `hml` e remoção das duas onde foi instalado.
3. Abra o PR `hml` → `main` só quando o responsável pedir, com o `CI ok` verde. O merge publica em prod. O ruleset recomendado (GitHub, Settings → Rules) está em `docs/harness.md`.

Variáveis obrigatórias por app: `DB_DSN`, `AUTH_JWT_SECRET` (≥ 32 bytes, **diferente** entre hml e prod). Opcionais: `ADMIN_EMAIL`/`ADMIN_PASSWORD` (só no primeiro boot), `PLATFORM_EMAIL`/`PLATFORM_PASSWORD` (conta que cadastra as empresas, com e-mail diferente do administrador; criada na partida se o e-mail não existe; para trocar a senha, mude `PLATFORM_PASSWORD` e reinicie, o que também encerra as sessões; depois do boot as duas podem sair das variáveis), `ETH_*`, `ANDROID_CERT_SHA256`, `HSTS_MAX_AGE`, `TRUSTED_PROXIES`, `SMTP_*` e `MAIL_FROM`. Modelo: `backend/.env.example`.

**E-mail das contas de cliente:** defina `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD` (marcada como secreta) e `MAIL_FROM`, e faça redeploy. Sem `SMTP_HOST`, cadastro e recuperação de senha respondem 503 e o resto funciona. Em hml, o Brevo: `smtp-relay.brevo.com`, porta 587, o login SMTP em `SMTP_USERNAME`, a chave SMTP (não a de API) em `SMTP_PASSWORD` e, em `MAIL_FROM`, um remetente confirmado lá. O Brevo só aceita envios de IPs autorizados: libere o do servidor na segurança da conta dele, senão o log mostra `525 Unauthorized IP address`. Se o código não chega, procure "e-mail não enviado" no log da API: tempo esgotado costuma ser porta de saída bloqueada no servidor. "Limite diário de e-mails de código atingido" é o teto de 200 por dia (`codeSendsTotal` em `cmd/api/routes.go`): reveja-o ao trocar de serviço. Antes de produção, reveja o plano e use um remetente em domínio próprio.

## 2. Rollback

No Coolify, abra a app → *Rollback* e escolha a imagem anterior (ou use a ferramenta `rollback_application`). As migrations são só para frente: um rollback de código que dependa de coluna removida exige uma nova migration, não voltar o banco.

Atenção, prova v2 (decisão prova-v2-encadeada, migration `0005`): uma imagem anterior a ela não conhece `proofs.canonical_version` e recalcula toda prova como v1, então a página pública mostra como **Adulterado** todo evento criado na v2. Os dados não mudam: voltar para a imagem atual devolve o selo certo. Só faça esse rollback se for indispensável e por pouco tempo.

O mesmo vale para a prova v3 (decisão prova-v3-itens): uma imagem anterior a ela mostra como **Adulterado** os eventos criados na v3. E, com mais de uma empresa cadastrada, **não** volte para uma imagem anterior à migration `0007`: ela não separa empresas e mostraria os dados de todas para todas (`docs/regras-operacionais.md`, seção 2).

## 3. Backup e restauração

- Cada banco tem um backup agendado **diário às 03:00**, gravado no disco da própria VPS (retenção: hml 7 cópias/14 dias, prod 14 cópias/30 dias).
- Backup só na VPS não protege contra perda da máquina. Configure um destino externo (S3, SFTP ou WebDAV) em *Storages* do Coolify e ligue `save_s3` nos dois agendamentos.
- Antes de uma mudança arriscada, rode um backup manual (*Backup now* no Coolify).
- **Fotos dos modelos:** ficam no volume `photos` (`PHOTOS_DIR`), que **não** entra no backup do banco. Copie a pasta junto, no mesmo dia. Perder o volume não afeta provas nem selos: as páginas saem sem foto até alguém enviar outra no painel.
- **Restaurar:** crie um banco vazio descartável, restaure o arquivo `.dmp` com `pg_restore` (confira antes com `pg_restore -l arquivo.dmp`), aponte uma instância de teste para ele e só então substitua o banco real. Teste esta restauração em hml antes de precisar dela em prod.

## 4. Blockchain (ProofRegistry)

### Primeiro deploy do contrato (uma vez por rede)

A carteira que envia as provas **é** o `owner` do contrato (`register` só aceita o `owner`). Use uma carteira nova e dedicada por ambiente, só com saldo de gas.

```
cd contracts
OWNER_ADDRESS=<endereço da carteira do ambiente> \
  forge script script/Deploy.s.sol --rpc-url "$ETH_RPC_URL" --private-key "$DEPLOYER_KEY" --broadcast
```

Se a transação falhar com `status 0` e `gasUsed` igual ao limite, faltou gas: o `forge` 1.5.1 calcula pelas regras locais e subestimou a Sepolia em 2026-12-24 (300 mil contra 1,48 milhão). Repita com o limite calculado pela rede: `cast estimate --create` para saber o valor e `cast send --gas-limit <valor com folga> --create <bytecode + argumentos>` para publicar.

`ETH_RPC_URL` e `DEPLOYER_KEY` ficam só no seu shell, nunca em arquivo versionado. Anote o endereço impresso (`ProofRegistry: 0x...`).

### Configurar a app

No Coolify, defina `ETH_RPC_URL`, `ETH_CHAIN_ID`, `ETH_CONTRACT_ADDRESS` e `ETH_PRIVATE_KEY` (a chave da carteira `owner`) e faça redeploy. Sem `ETH_RPC_URL`, a API sobe com a blockchain desligada e as provas ficam pendentes.

`ETH_CHAIN_ID` não tem padrão: com `ETH_RPC_URL` definido e sem ele, a API não sobe. Na partida ela confere o valor com a rede do RPC e se recusa a subir se forem diferentes (ex.: RPC da mainnet em hml). Se o RPC estiver fora do ar nessa hora, a API sobe e as provas ficam pendentes.

### Acompanhar e reenviar

- `GET /api/v1/blockchain/status` (exige login) mostra `reachable`, `contractVerified`, `pendingProofs` e `registrationFailures`.
- O reenvio é automático a cada `PROOF_RETRY_INTERVAL` (padrão 30 s). Não há ação manual: quando a rede e o saldo voltam, as pendentes são registradas na ordem.
- Se o registro de uma prova falha com a rede no ar (transação revertida, log de registro inacessível), só ela é adiada, com espera crescente de 1 a 30 min (`proofs.on_chain_attempts` e `on_chain_next_at`), e as demais seguem. Com a rede fora, nada é adiado: o lote para e recomeça na próxima rodada.
- `pendingProofs` crescendo com `reachable: true` indica saldo de gas insuficiente ou chave diferente do `owner`. Confira o saldo da carteira, os logs da API e as provas com `on_chain_attempts` alto.

### Rotacionar chave ou RPC

- **RPC:** troque `ETH_RPC_URL` e faça redeploy. Nada mais muda.
- **Chave/carteira:** o `owner` é imutável no contrato. Trocar de carteira exige novo deploy do contrato (na **mesma rede**) e novo `ETH_CONTRACT_ADDRESS`. **Antes do redeploy, acrescente o endereço antigo a `ETH_LEGACY_CONTRACTS`** (lista separada por vírgula, nunca remova itens): as provas registradas nele continuam verificáveis só para leitura, com o "existia desde" original. Prova de um contrato que não está nem no atual nem nos legados aparece como **Prova pendente**, nunca como Adulterado. As provas não são re-registradas automaticamente no contrato novo.

### Trocar para o contrato com registro encadeado (decisão sucessora-no-proofregistry)

O contrato com `registerLinked`/`successorOf` é o que permite notar o último evento de um produto apagado do banco. Enquanto o contrato configurado for o antigo, a API funciona como antes (registra com `register` e não consulta sucessora) e esse limite continua. A troca é um deploy novo, feito por você, primeiro em hml:

1. Deploy na Sepolia, com o **mesmo** `owner` de hml (a carteira cuja chave está em `ETH_PRIVATE_KEY`):
   ```
   cd contracts
   OWNER_ADDRESS=<endereço da carteira de hml> \
     forge script script/Deploy.s.sol --rpc-url "$ETH_RPC_URL" --private-key "$DEPLOYER_KEY" --broadcast
   ```
   Anote o endereço impresso (`ProofRegistry: 0x...`).
2. No Coolify de hml, **acrescente o endereço atual a `ETH_LEGACY_CONTRACTS`** (sem tirar nenhum) e troque `ETH_CONTRACT_ADDRESS` pelo novo. Faça redeploy.
3. Confira: `GET /api/v1/blockchain/status` com `contractVerified: true`; crie dois eventos num produto de teste, espere o reenvio registrar os dois e abra a verificação pública (selo `Íntegro`).
4. Validado em hml, repita os passos 1 e 2 na mainnet, com a carteira de prod, depois do merge para a `main`.

Antes da troca, a migration `0006` grava o hash da prova anterior em `proofs.prev_hash`. As provas criadas antes dela, ou registradas no contrato antigo, não marcam a anterior: a detecção vale para eventos registrados depois da troca.

Depois da troca, restaurar um backup do banco que perdeu os últimos eventos de um produto mostra esse produto como **Adulterado**: a anotação on-chain da sucessora fica.

## 5. Rotação de segredos

- `AUTH_JWT_SECRET`: gere com `openssl rand -base64 48`. Trocar derruba os access tokens vigentes (15 min); os clientes renovam pelo refresh.
- `ADMIN_PASSWORD`: serve só ao primeiro boot. Depois do primeiro login, troque a senha do admin pela API e remova a variável.
- Suspeita de vazamento de refresh token: o reuso já revoga a família; desative o usuário para bloquear o próximo refresh.

## 6. Verificação pós-deploy (smoke)

1. `GET /healthz` na API e no domínio responde 200.
2. Login com o admin e `GET /api/v1/blockchain/status`: `enabled: true`, `reachable: true`, `contractVerified: true`.
3. Crie um produto e um evento; o evento volta com `onChainTxHash: null`.
4. Em até alguns intervalos de reenvio, `onChainTxHash` passa a ter valor e a página pública `/v/{id}` mostra **Íntegro**.
5. `GET /.well-known/assetlinks.json` responde 200 quando `ANDROID_CERT_SHA256` está definido.

6. Os ambientes não se misturam: com os dois no ar, repita 20 vezes uma rota pública cuja resposta difere entre eles (por exemplo `/.well-known/assetlinks.json`, com `ANDROID_CERT_SHA256` diferente em cada um). As 20 respostas de um domínio têm de ser iguais.

Automatizado (só leitura): `E2E_BASE_URL=https://<dominio> E2E_ADMIN_EMAIL=... E2E_ADMIN_PASSWORD=... pnpm e2e smoke` na pasta `frontend/`. Contra um `E2E_BASE_URL`, o teste que cria produto e evento se pula, a menos que `E2E_ALLOW_WRITES=1`; use isso só em hml, nunca em prod.

## 7. Monitoramento mínimo

- Healthcheck: o `HEALTHCHECK` do Dockerfile da API já usa `/healthz`; configure o alerta de app/banco indisponível nas notificações do Coolify.
- Alerta de negócio (a automatizar): `pendingProofs` crescendo por mais de uma hora e saldo da carteira abaixo do mínimo (ainda a definir na decisão redes-ethereum-por-ambiente).
- Logs: a API escreve em stdout (`slog`); a retenção é a do Docker no host. Nunca registre senha, token ou chave.
