# 0012. Skills chamadas pelo domínio do arquivo editado

- Status: aprovada (pedido do responsável em 2026-12-14)
- Data: 2026-12-14

## Contexto
As skills de `.claude/skills/` são carregadas pela sessão só quando o modelo decide chamá-las, a partir do `description` de cada uma. Na prática, ele nem sempre chama: no grifo, uma mudança em Go saiu sem a skill de Go. O `CLAUDE.md` já manda carregar a skill do domínio antes de escrever código, mas é só texto; o checklist do `pre-edicao.sh` pergunta "skill da tarefa carregada?" em toda edição, sem dizer qual skill nem saber se ela já foi carregada.

O responsável não quer travas nem confirmações para ele: nada que peça uma decisão humana durante a sessão.

## Opções consideradas
1. **Só melhorar os `description`.** Ganho: nenhum código. Custo: continua dependendo de o modelo escolher chamar.
2. **Bloquear a edição (`permissionDecision: deny`) até a skill ser carregada.** Ganho: garantia. Custo: cada sessão perde uma edição por domínio, e um bloqueio por engano (tabela de caminhos errada) trava o trabalho.
3. **Aviso injetado no contexto (`additionalContext`) na edição de um arquivo do domínio, dizendo qual skill chamar, com marcador por sessão para parar de avisar depois que ela foi carregada.** Ganho: não bloqueia nem pede nada; o aviso é específico. Custo: a primeira edição passa antes de a skill ser lida, e o modelo ainda pode ignorar o aviso.

## Decisão
Opção 3, junto com a opção 1. Se o aviso se mostrar insuficiente, o próximo passo é bloquear só a primeira edição de cada domínio, com a mensagem dizendo qual skill chamar.

- `.claude/hooks/skills-dominio.sh` tem a tabela de domínios e os marcadores:

  | Arquivo editado | Skill |
  |---|---|
  | `backend/**.go`, `backend/**.sql`, `backend/sqlc*.yaml` | `go-idiomatico` |
  | `frontend/src/**.ts(x)` | `frontend-fsd` |
  | `backend/**_test.go`, `frontend/src/**.test.ts(x)`, `frontend/e2e/**`, `contracts/test/**` | `testes-pragmaticos` |
  | `backend/cmd/api/*.go` (fora os testes), `backend/internal/proof/**`, `contracts/src/**`, pasta nova em `backend/internal/` | `arquitetura-modular` |

- `pre-edicao.sh` (PreToolUse em `Edit`/`Write`) acrescenta ao checklist a linha `[SKILL DO DOMINIO]` com as skills do domínio do arquivo ainda não carregadas nesta sessão. Sem permissão negada nem pergunta.
- O marcador fica em `~/.cache/tracknode-skills/<session_id>/<skill>`, fora do repositório. É gravado pelo PostToolUse da ferramenta `Skill` e pelo `UserPromptSubmit` quando o prompt começa com `/<skill>`. Só vale para skill que existe em `.claude/skills/`.
- O aviso se repete a cada edição do domínio enquanto a skill não for carregada; depois, some para o resto da sessão.
- No `SessionStart` de compactação os marcadores da sessão são apagados, porque o texto das skills sai do contexto junto com o resto.
- O hook vale no terminal e na nuvem: não depende de `CLAUDE_CODE_REMOTE`. Usa `node`, como os outros hooks.

## Consequências
- `scripts/testa-hooks.sh` cobre:
  - o aviso por domínio, sem bloquear;
  - a repetição enquanto a skill não é carregada;
  - o fim do aviso depois da `Skill` e do `/skill`;
  - a separação por sessão;
  - a limpeza na compactação;
  - a recusa de nomes que não são skills do projeto;
  - a ligação dos hooks no `settings.json`.
- Skill nova ou domínio novo: atualizar a tabela em `skills-dominio.sh`, este ADR, o roteamento do `CLAUDE.md` e um caso no `testa-hooks.sh`.
- O PostToolUse da `Skill` e o `/skill` no prompt são as duas formas de carregar uma skill que o hook enxerga. Se o Claude Code passar a carregar skills de outro jeito, o aviso continua aparecendo até alguém chamar a `Skill`, o que é inofensivo.
