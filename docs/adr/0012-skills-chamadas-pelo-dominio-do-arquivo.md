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
4. **Recusar só a primeira edição de cada skill que falta, uma vez por sessão, e depois seguir como na opção 3.** Ganho: a edição não acontece sem que o modelo tenha visto o nome da skill; a recusa vem do hook (`permissionDecision: deny`), sem pergunta a ninguém, e a próxima tentativa passa com ou sem a skill, então nunca trava. Custo: uma tentativa de edição perdida por skill por sessão.

## Decisão
Opção 4, junto com as opções 1 e 3 (aviso depois da recusa). Foi a mesma escolha do grifo (PR #57). A primeira versão deste ADR adotava só a opção 3; o responsável pediu a recusa em 2026-12-14. `TRACKNODE_SKILL_MODO=aviso` volta ao modo só aviso (opção 3), como o `GRIFO_SKILL_MODO=aviso` do grifo.

- `.claude/hooks/skills-dominio.sh` tem a tabela de domínios e os marcadores:

  | Arquivo editado | Skill |
  |---|---|
  | `backend/**.go`, `backend/**.sql`, `backend/sqlc*.yaml` | `go-idiomatico` |
  | `frontend/src/**.ts(x)` | `frontend-fsd` |
  | `backend/**_test.go`, `frontend/src/**.test.ts(x)`, `frontend/e2e/**`, `contracts/test/**` | `testes-pragmaticos` |
  | `backend/cmd/api/*.go` (fora os testes), `backend/internal/proof/**`, `contracts/src/**`, pasta nova em `backend/internal/` | `arquitetura-modular` |

- `pre-edicao.sh` (PreToolUse em `Edit`/`Write`) confere quais skills do domínio do arquivo ainda não foram carregadas nesta sessão.
  - Se alguma delas ainda não foi recusada na sessão, a edição é recusada com `permissionDecision: deny`. O motivo diz qual skill chamar, e a recusa fica gravada.
  - Caso contrário, a edição passa, e o checklist ganha a linha `[SKILL DO DOMINIO]` com as skills que faltam.
  - Nunca há `ask`: nada pede confirmação ao responsável, e o `settings.json` continua sem regras `ask` e `deny` (ADR 0010).
- Os marcadores ficam em `~/.cache/tracknode-skills/<session_id>/`, fora do repositório:
  - `<skill>`: a skill foi carregada. É gravado pelo PostToolUse da ferramenta `Skill` e pelo `UserPromptSubmit` quando o prompt começa com `/<skill>`. Só vale para skill que existe em `.claude/skills/`.
  - `recusou.<skill>`: a edição já foi recusada uma vez por essa skill.
- Depois da recusa, o aviso se repete a cada edição do domínio enquanto a skill não for carregada. Depois de carregada, some para o resto da sessão.
- Sem `session_id` não há onde gravar a recusa; nesse caso o hook só avisa.
- No `SessionStart` de compactação, as marcas de carregada são apagadas, porque o texto das skills sai do contexto junto com o resto. As de recusa ficam, já que a recusa é uma só por sessão. Depois de compactar, o modelo volta a receber o aviso, mas não outra recusa.
- O hook vale no terminal e na nuvem: não depende de `CLAUDE_CODE_REMOTE`. Usa `node`, como os outros hooks.

## Consequências
- `scripts/testa-hooks.sh` (grupo `scripts/testa-hooks.d/20-skills-dominio.sh`, ADR 0014) cobre:
  - a recusa da 1ª edição por domínio, com o nome da skill;
  - a 2ª tentativa passando sem a skill, só com aviso;
  - uma recusa por skill, e não por arquivo;
  - o fim do aviso depois da `Skill` e do `/skill`;
  - a separação por sessão;
  - o modo `TRACKNODE_SKILL_MODO=aviso`;
  - a falta de `session_id`;
  - a limpeza na compactação, sem nova recusa;
  - a ausência de `ask` no hook;
  - a recusa de nomes que não são skills do projeto;
  - a ligação dos hooks no `settings.json`.
- Skill nova ou domínio novo: atualizar a tabela em `skills-dominio.sh`, este ADR, o roteamento do `CLAUDE.md` e um caso em `scripts/testa-hooks.d/20-skills-dominio.sh`.
- O PostToolUse da `Skill` e o `/skill` no prompt são as duas formas de carregar uma skill que o hook enxerga. Se o Claude Code passar a carregar skills de outro jeito, a recusa (uma) e o aviso continuam até alguém chamar a `Skill`, o que é inofensivo.
