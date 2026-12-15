# 0016. MCP de design consultado antes de editar tela

- Status: aprovada (pedido do responsável em 2026-12-15); a recusa única foi substituída pelo ADR 0017, que recusa toda edição de tela até a sessão consultar o MCP de design. O resto deste ADR continua valendo.
- Data: 2026-12-15

## Contexto
O `AGENTS.md` manda alinhar telas novas no MCP de design antes de codificar: o Stitch é o padrão, e o Open-Pencil é a alternativa (ADR 0015). Mas essa regra é só texto, e uma sessão pode editar uma página ou uma tela do app sem ter olhado o desenho aprovado. O ADR 0012 resolveu o mesmo problema para as skills: o hook recusa a primeira edição uma vez e depois só avisa, sem nunca pedir confirmação a ninguém.

## Opções consideradas
1. **Só o texto do `AGENTS.md`.** Continua dependendo de a sessão lembrar.
2. **Aviso no contexto em toda edição de tela.** Não trava nada, mas a primeira edição sai antes de alguém olhar o desenho.
3. **Recusar a primeira edição de tela uma vez por sessão, até ela chamar `mcp__stitch__*` ou `mcp__open-pencil__*`, e depois só avisar.** É o mesmo modelo do ADR 0012.

## Decisão
Opção 3, com duas válvulas:
- **Sem `STITCH_API_KEY`:** o hook só avisa. Sem a chave, o Stitch não está disponível, e o Open-Pencil é local, então talvez não exista na sessão. Recusar seria travar uma sessão que não tem como cumprir a regra.
- **`TRACKNODE_DESIGN_MODO=aviso`:** só avisa. É para ajustes pequenos de estilo, como o `TRACKNODE_SKILL_MODO=aviso` do ADR 0012.

Como funciona:
- `.claude/hooks/design-mcp.sh` tem a lista de arquivos de tela e os marcadores por sessão, em `~/.cache/tracknode-design/<sessão>/`:

  | Entra | Não entra |
  |---|---|
  | `frontend/src/pages/**`, `frontend/src/widgets/**` | testes (`*.test.ts(x)`, `__tests__/`), `entities`, `features`, `shared`, `app` |
  | `mobile/app/src/main/java/com/tracknode/app/ui/**.kt` | `*ViewModel*.kt`, `data`, `domain`, `core`, backend e contratos |

- O `PostToolUse` com matcher `mcp__stitch__.*|mcp__open-pencil__.*` grava que a sessão consultou o MCP de design.
- O `SessionStart` de compactação apaga essa marca e mantém a de recusa: depois de compactar, o hook volta a avisar, mas não recusa de novo.
- O `pre-edicao.sh` faz a conferência depois da das skills. A recusa é `permissionDecision: deny`, com a mensagem `[MCP DE DESIGN]`. O motivo diz quais ferramentas chamar (`list_projects`, `list_screens`, `get_screen`) e como mudar para o modo aviso. A próxima tentativa passa, com ou sem o MCP.
- Sem `session_id`, não há onde gravar a marca: o hook só avisa.

## Consequências
- Uma tentativa de edição perdida por sessão, na primeira tela, quando há chave e o MCP ainda não foi chamado. Se a skill do domínio também faltar, a primeira tentativa é recusada pela skill e a segunda pelo design; a terceira passa.
- O `scripts/testa-hooks.d/70-design-mcp.sh` cobre:
  - a recusa única e o aviso depois;
  - o fim do aviso depois do Stitch e do Open-Pencil;
  - a tela Android;
  - a falta da chave;
  - o modo aviso;
  - os caminhos que não entram;
  - a falta de `session_id`;
  - os marcadores só dentro da pasta;
  - a compactação;
  - a ligação no `settings.json`.

  Contra o `pre-edicao.sh` anterior, 8 desses casos falham.
- Pasta nova de tela, por exemplo outra camada de UI no app, entra na função `e_tela` do `design-mcp.sh`, neste ADR e num caso do grupo 70.
