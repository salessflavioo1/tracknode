# 0017. Trava de design até consultar o MCP, e tela só com desenho aprovado

- Status: aprovada (pedido do responsável em 2026-12-15)
- Data: 2026-12-15
- Corrige o ADR 0016 na regra da recusa; o resto do ADR 0016 (o que é tela, marcadores, válvulas) continua valendo.
- Desde o ADR 0020, a recusa só vale com `TRACKNODE_DESIGN_MODO=trava`; por padrão o hook só avisa. A aprovação de design continua valendo.

## Contexto
O ADR 0016 recusava só a primeira edição de tela de cada sessão que ainda não tinha chamado o Stitch ou o Open-Pencil. Num teste na nuvem em 2026-12-15, a sessão foi recusada na tela do frontend e, logo depois, editou uma tela do app Android só com um aviso, sem ter consultado nenhum MCP de design. A trava valia uma vez e depois virava texto, que era o problema que o ADR 0016 queria resolver.

Além disso, o `AGENTS.md` dizia "obter aprovação" do desenho, mas não dizia como: a sessão podia codificar uma tela nova sem o responsável ver o desenho.

## Opções consideradas
Para a trava:
1. **Manter a recusa única do ADR 0016.** Deixa a brecha.
2. **Recusar toda edição de tela até a sessão chamar `mcp__stitch__*` ou `mcp__open-pencil__*`.** Fecha a brecha. Custo: uma sessão com chave, mas com o Stitch fora do ar e sem Open-Pencil, fica travada nas telas até o responsável ligar `TRACKNODE_DESIGN_MODO=aviso`.
3. **Exigir no hook também a aprovação do desenho.** O hook não tem como saber que o responsável aprovou (a aprovação é uma mensagem na conversa), então só daria para fingir.

Para a aprovação:
- Escrever o passo a passo no `AGENTS.md`, com o que a sessão manda na conversa e o que espera de volta.

## Decisão
Opção 2 para a trava, e a aprovação como regra de conduta.

**Trava (hook):**
- `pre-edicao.sh` recusa (`permissionDecision: deny`, `[MCP DE DESIGN]`) toda edição de tela enquanto a sessão não tiver a marca de consulta do `design-mcp.sh`. A recusa não grava estado; o subcomando `recusa` e o marcador `recusou` saíram.
- As válvulas continuam: sem `STITCH_API_KEY` ou com `TRACKNODE_DESIGN_MODO=aviso`, só avisa. Sem `session_id`, também só avisa, porque não há como saber se a sessão consultou o MCP, e recusar seria travar para sempre.
- Depois da compactação, o `SessionStart` apaga a marca de consulta (como no ADR 0016) e, agora, as edições de tela voltam a ser recusadas até uma nova consulta: o desenho que a sessão viu saiu do contexto.
- Se a skill do domínio também faltar, a primeira tentativa é recusada pela skill (ADR 0012), e as seguintes pelo design, até a consulta.

**Aprovação do desenho (conduta, no `AGENTS.md`):** antes de implementar uma tela nova ou mudada (layout, estrutura, estados ou fluxo que o usuário vê), a sessão:
1. gera ou edita o desenho no Stitch (`generate_screen_from_text`, `edit_screens`), sem dado real ou pessoal no prompt;
2. manda na conversa o link do projeto no Stitch (`stitch.withgoogle.com`) e uma imagem da tela: o `screenshot.name` do `get_screen`, baixado com `download_file` e enviado como arquivo;
3. só codifica depois de o responsável responder "aprovado". Pedido de ajuste volta ao passo 1.

Mudança que não altera o que se vê (lógica, teste, ajuste de acessibilidade sem mudança visual) não precisa de aprovação, mas continua passando pela trava do hook, que só confere a consulta. Com o Open-Pencil no lugar do Stitch (ADR 0015), o mesmo vale com o arquivo local e uma imagem dele.

## Consequências
- Nenhuma tela é editada, com chave e sessão identificada, sem a sessão ter consultado o MCP de design.
- Gerar e editar no Stitch continuam pedindo confirmação de permissão (o `settings.json` só libera as ferramentas de leitura); apagar continua só a pedido do responsável.
- O hook não confere a aprovação. Ela depende da regra no `AGENTS.md` e de o responsável só aprovar o que viu.
- O `scripts/testa-hooks.d/70-design-mcp.sh` cobre:
  - a recusa repetida no mesmo arquivo e em outro;
  - a tela Android, antes e depois de uma tela do frontend;
  - o fim da recusa depois do Stitch e do Open-Pencil;
  - a falta da chave, o modo aviso e a falta de `session_id`, em mais de uma tentativa;
  - a ausência de marcador de recusa;
  - a recusa de novo depois da compactação, até nova consulta;
  - a ordem skill → design → passa.

  Contra o `pre-edicao.sh` do ADR 0016, 8 desses casos falham.
