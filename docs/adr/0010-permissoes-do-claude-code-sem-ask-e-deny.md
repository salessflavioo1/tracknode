# 0010. Permissões do Claude Code sem `ask` e sem `deny`

- Status: aprovada (2026-12-14, pelo responsável)
- Data: 2026-12-14
- Substitui: as regras de permissão do `.claude/settings.json` citadas em `docs/regras-operacionais.md` (seção 5) e nas Consequências da ADR 0009

## Contexto
Na vistoria de 2026-12-12 o harness foi endurecido: o `.claude/settings.json` (criado em 5e73411; antes disso as permissões ficavam só no `settings.local.json`, fora do Git) ganhou lista `deny` de comandos proibidos e regras `ask` para commit, push, merge, rebase, exclusão de branch, PR, edição de arquivos do harness e ações de escrita do Coolify. Em 2026-12-13 o commit, o push e o `gh pr create` já tinham sido liberados (ADR 0009). Na prática o restante travava sessões em paralelo. A ADR 0009 já moveu a vigilância para o CI e a aprovação humana para o merge do PR.

## Decisão
- O `.claude/settings.json` mantém `permissions.allow` e `hooks`, e **não tem** `ask` nem `deny`. Define `permissions.defaultMode: "acceptEdits"` (decidido em 2026-12-14, para igualar ao Grifo): `Edit` e `Write` não pedem confirmação. O histórico do Git não mostra nenhum `defaultMode` antes da vistoria; este é um acréscimo.
- Commit, push, merge, rebase, PR, exclusão de branch, edição de arquivos do harness e ações de escrita do MCP `coolify` deixam de passar por confirmação do Claude Code.
- Seguem valendo, sem mudança: docs/ e ADRs como fonte de verdade, CI (ADR 0009), hooks de Git (`pre-commit` com Gitleaks e `pre-push`), entrega por PR para `hml` e a aprovação do responsável no merge.
- As regras em texto (não usar `git add -f` nem pular hooks, não versionar segredos, não dar push direto em `hml`/`main`, Coolify só leitura sem pedido, mexer no harness só com pedido) continuam como orientação, agora sem trava no `settings.json`.

## Consequências
- Quem protege `hml` e `main` é o hook `pre-push` (só onde instalado), o CI e a disciplina de só fazer o merge com `CI ok` verde (o plano atual não tem proteção de branch no GitHub).
- Push forçado, `reset --hard`, `rm -rf`, `--no-verify` e a leitura de `.env` deixam de ser barrados pelo harness; dependem de disciplina e do hook `pre-commit`. Ações de escrita no Coolify dependem só da regra de conduta.
- O teste `scripts/testa-hooks.sh` confere que o `settings.json` não volta a ter `ask` nem `deny` e que o `defaultMode` é `acceptEdits`.
