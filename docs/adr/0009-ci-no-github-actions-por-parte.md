# 0009. CI no GitHub Actions por parte, como barreira antes da `hml`

- Status: aprovada quanto à direção (pedido escrito do responsável em 2026-12-13); a proteção de branch no GitHub ainda precisa ser ligada (ver Consequências)
- Data: 2026-12-13

## Contexto
O Actions só rodava o Gitleaks. Em 2026-12-12 o responsável decidiu manter sem CI de testes; em 2026-12-13 pediu o contrário, por um motivo novo: o Coolify publica a cada push na `hml`, então a checagem precisa acontecer **antes** do merge na `hml`. O plano gratuito limita os minutos, e os testes no emulador Android (Maestro) são pesados demais para o Actions.

## Opções consideradas
1. **Um job único com tudo, sempre.** Simples. Custo: gasta minutos (inclusive Gradle e quatro bancos) em mudança só de documentação.
2. **Um workflow por parte, com `on.paths`.** Ganho: nativo. Custo: com proteção de branch, um check que nunca roda fica "pendente" e trava o merge, e não há um nome único para exigir.
3. **Um workflow, jobs por parte, filtrados por um job que compara arquivos, e um job agregador `CI ok`.** Ganho: cada parte só roda quando sua pasta muda; jobs pulados contam como sucesso; um único check a exigir. Custo: o script de detecção é nosso (sem ação de terceiros).

## Decisão
Opção 3, em `.github/workflows/ci.yml`:

- **Gatilhos:** `pull_request` para `hml` ou `main` e `push` na `hml`. Nada em outras branches. Execuções repetidas do mesmo ref cancelam a anterior.
- **Jobs e pastas:** `backend` (`backend/**` e `docker-compose.test.yml`): `make backend-test` contra PostgreSQL 18, MySQL 8.0, MySQL 8.4 e MariaDB 11.8. `frontend` (`frontend/**`): `pnpm typecheck`, `pnpm test`, `pnpm build`. `contracts` (`contracts/**`): `forge test`. `mobile` (`mobile/**`): `./gradlew :app:testDebugUnitTest :app:assembleDebug`. Mudou o próprio `ci.yml`, tudo roda; sem base de comparação confiável, tudo roda.
- **`CI ok`** falha se algum job falhou ou foi cancelado e é o único check a exigir.
- **Fora do Actions:** E2E Playwright (precisa de API e bancos no ar) e os testes em emulador com Maestro, que ficam na máquina do responsável (omarchy) por enquanto.
- O Gitleaks continua em `gitleaks.yml`, sem alteração nesta decisão.

## Consequências
- **A barreira só existe com proteção de branch.** O workflow sozinho não impede push direto na `hml`, que publica de qualquer jeito. Para valer, a `hml` precisa de regra no GitHub: exigir PR e o check `CI ok` antes de mesclar. Isso é configuração no GitHub, não em arquivo do repositório, e depende do responsável (ou de pedido explícito para aplicá-la por `gh`). Ao ligar, o commit/push livre nas branches de sessão e a aprovação só no PR da `hml` (item 3 do pedido) passam a ser a regra de trabalho.
- Primeira execução no GitHub é a prova: o workflow não pôde ser executado fora dele. Os pontos de risco conhecidos são o SDK do Android exigido pelo `compileSdk` do app e a versão do Go de `backend/go.mod`; se algum job falhar por ambiente, corrige-se o workflow, não se desliga o job.
- O E2E e o Maestro não barram merge. Fluxo crítico do app só é validado na máquina do responsável antes do PR.
- Este ADR substitui a decisão de 2026-12-12 de não ter CI de testes; `docs/runbook.md` foi atualizado.
- Mudar caminhos de pastas ou adicionar uma parte nova exige ajustar a lista de padrões em `ci.yml` (job `changes`) e o `needs` de `CI ok`.
