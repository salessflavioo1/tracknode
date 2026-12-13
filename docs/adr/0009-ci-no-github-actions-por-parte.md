# 0009. CI no GitHub Actions por parte, como barreira antes da `hml`

- Status: aprovada (pedido escrito do responsável em 2026-12-13; barreira local por hook mais disciplina, ver Consequências)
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
- **A proteção de branch do GitHub não está disponível no plano atual** (repositório privado gratuito: proteção de branch e rulesets respondem 403, verificado em 2026-12-13). A barreira é a soma de duas coisas: o hook `pre-push` versionado (`scripts/hooks/pre-push`, instalado por `mise run hooks`), que recusa push direto e remoção de `hml` e `main` na máquina onde está instalado, e a disciplina de só fazer o merge do PR com `CI ok` verde. Os limites são reais: o hook é local e não vale em máquina onde não foi instalado, quem usa `git push --no-verify` o contorna (o responsável pode, por decisão consciente; agentes não, pelo AGENTS.md), e nada impede o merge de um PR com CI vermelho ou em andamento. O hook não substitui a proteção do GitHub Pro (PR obrigatório e check `CI ok` por `gh api`); se o plano mudar, aplica-se a proteção e o hook fica como segunda camada. A aprovação do responsável acontece no merge do PR para a `hml`; cada sessão commita e envia livremente na própria branch.
- Primeira execução no GitHub é a prova: o workflow não pôde ser executado fora dele. Os pontos de risco conhecidos são o SDK do Android exigido pelo `compileSdk` do app e a versão do Go de `backend/go.mod`; se algum job falhar por ambiente, corrige-se o workflow, não se desliga o job.
- O E2E e o Maestro não barram merge. Fluxo crítico do app só é validado na máquina do responsável antes do PR.
- Este ADR substitui a decisão de 2026-12-12 de não ter CI de testes; `docs/runbook.md` foi atualizado.
- Mudar caminhos de pastas ou adicionar uma parte nova exige ajustar a lista de padrões em `ci.yml` (job `changes`) e o `needs` de `CI ok`.
