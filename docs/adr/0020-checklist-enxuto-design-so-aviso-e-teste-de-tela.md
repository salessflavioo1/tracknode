# 0020. Checklist só onde decide, trava de design só avisando e teste de tela leve

- Status: aprovada (pedido do responsável em 2026-12-15)
- Data: 2026-12-15
- Muda a regra da recusa dos ADRs 0016 e 0017: a trava de design passa a só avisar por padrão. Continuam valendo o que é tela, os marcadores e a aprovação de design (ADR 0017), que é regra de conduta.

## Contexto
Um retorno sobre o harness de outro projeto do responsável apontou três ajustes, que ele aprovou para o tracknode também. Antes de aplicar, conferimos se cada problema existia aqui:

1. **Checklist e plugins.**
   - No Bash, o checklist do `pre-edicao.sh` já aparecia só no `git commit` e na abertura de PR. Comandos de leitura já não o recebiam (grupo 10 do testa-hooks).
   - No `Edit`/`Write`, porém, ele aparecia em qualquer arquivo, inclusive na pasta temporária e no scratchpad da sessão, onde não há o que decidir.
   - Na nuvem, os plugins sincronizados da conta `engineering` e `productivity` sobem servidores MCP que sempre falham: o proxy recusa os hosts (Slack, Notion, Asana, Linear, Atlassian, Monday, ClickUp, GitHub Copilot, PagerDuty), e o Datadog pede login. É ruído a cada sessão.
2. **Trava de design.** A recusa do ADR 0017 travava toda edição de tela até a sessão consultar o Stitch, inclusive em ajuste pequeno. O modo aviso já existia (`TRACKNODE_DESIGN_MODO=aviso`), mas era preciso ligá-lo à mão.
3. **Teste de tela.** O único teste de navegador era o E2E (`pnpm e2e`), que exige o back-end no ar e, para o caso com dados, credenciais. Na prática, nenhuma sessão o rodava antes de um PR que mexe em tela.

## Opções consideradas
- **Plugins:**
  1. pedir ao responsável que os desligue na conta;
  2. desligá-los no `.claude/settings.json` do projeto com `enabledPlugins`.

  Testamos a opção 2 com o `claude plugin list` e o `claude mcp list` do próprio CLI: a chave `"<plugin>@synced": false` desliga o plugin sincronizado, e os servidores dele somem.
- **Checklist no `git push`:** não entrou. O commit já recebe o checklist, e o push não tem nada novo a decidir: seria só mais ruído, que é o que o ajuste quer tirar.
- **Teste de tela no CI:** não entrou, por pedido do responsável. O CI fica como está, e o teste é leve e local.

## Decisão
1. **Checklist só onde decide.** `Edit`/`Write` com caminho absoluto fora da raiz do projeto saem do `pre-edicao.sh` sem nada: sem checklist e sem as travas. Caminho relativo conta como do projeto. No Bash, nada muda: checklist no commit e na abertura de PR.
2. **Plugins:** `enabledPlugins` no `.claude/settings.json` desliga `engineering@synced` e `productivity@synced`.
   - O `@synced` é o nome que os plugins sincronizados da conta têm nas sessões na nuvem.
   - Não verificamos o nome que eles têm numa máquina local; lá a chave pode não valer.
   - O `playwright@synced` fica: o servidor dele funciona.
   - Os plugins somem por inteiro neste repositório, com as skills deles (como `engineering:code-review`). O projeto tem as próprias skills, e quem quiser os plugins de volta liga em `.claude/settings.local.json`.
3. **Trava de design só avisa por padrão.**
   - Edição de tela sem consulta ao Stitch recebe o aviso `[MCP DE DESIGN]`, que lembra também a aprovação do desenho (ADR 0017).
   - A recusa só volta com `TRACKNODE_DESIGN_MODO=trava` (e `STITCH_API_KEY` e `session_id`).
   - `TRACKNODE_DESIGN_MODO=aviso` continua aceito e é igual ao padrão.
4. **Teste de tela leve, fora do CI.**
   - O teste fica em `frontend/tela/verificacao.tela.spec.ts`, com configuração própria em `frontend/playwright.tela.config.ts`, e roda com `pnpm tela` na pasta `frontend/`.
   - Ele abre a página pública de verificação num celular emulado (Pixel 7), com a API simulada no navegador (`page.route`) a partir das fixtures da entidade. Cobre os selos Íntegro, Prova pendente e Adulterado, o 404 ("Sem registro") e o servidor fora do ar, e confere que nada fica mais largo que a tela.
   - O Vite sobe sozinho. Não precisa de back-end, banco nem credencial.
   - Na nuvem, usa o Chromium já instalado (`/opt/pw-browsers/chromium`), que pode ser de outra versão do Playwright. Fora dela, vale `PW_CHROMIUM_PATH` ou o navegador do `pnpm exec playwright install chromium`.
   - O teste é verificado pelo `tsc` do CI (`tsconfig.json`), mas não roda lá.
5. **O harness pede o teste.** Na abertura de PR cuja diferença `base...head` leva `frontend/src` (fora `*.test.ts(x)`), o `pre-edicao.sh` acrescenta `[TESTE DE TELA]`: rodar `pnpm tela` antes do PR e dizer o resultado. Nunca recusa. A lista de arquivos usa a mesma resolução de refs da trava de revisão (`revisao.sh arquivos-pr`).

## Consequências
- Menos ruído: nada de checklist em rascunho e nada de MCP quebrado a cada sessão na nuvem.
- A trava de design deixa de garantir a consulta ao Stitch. Fica a regra de conduta da aprovação (ADR 0017) e o aviso.
- O teste de tela pega regressão visível na página pública (selo, estados, largura no celular) sem infraestrutura, mas depende de a sessão rodá-lo. O hook só lembra.
- O aviso de PR cobre só o frontend. Telas do app Android (`mobile/.../ui`) não têm teste de tela leve.
- Testes: grupos 10, 70 e 95 do testa-hooks. Contra os hooks anteriores, 9 casos falham.
