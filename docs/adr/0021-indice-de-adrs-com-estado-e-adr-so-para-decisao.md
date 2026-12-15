# 0021. Índice de ADRs com estado; substituir em vez de remendar; ADR só para decisão

- Status: aprovada (pedido do responsável em 2026-12-15)
- Data: 2026-12-15
- Substitui: ADR 0014, só as regras do índice de ADRs (o `merge=union`, os grupos do testa-hooks e um PR de harness por vez continuam).

## Contexto
Em poucos dias, as ADRs 0016 a 0020 se corrigiram em cadeia, e cada correção foi remendada no cabeçalho da anterior ("a recusa foi substituída pelo ADR 0017…", "desde o ADR 0020…"). Para saber o que vale, a sessão tinha de abrir várias ADRs e juntar os remendos. O índice dizia só "aprovada" para todas. Além disso, ajustes pequenos de trava viraram ADR inteira.

## Opções consideradas
1. **Manter os remendos nos cabeçalhos.** O estado fica espalhado, e cada mudança mexe em ADR antiga.
2. **Índice com estado e "substituída por", e ADRs imutáveis depois de aprovadas.** O índice diz o que vale; a ADR nova diz o que substitui; a antiga não muda.
3. **Apagar ADRs substituídas.** Perde o histórico do porquê.

## Decisão
Opção 2.
- **Índice curto (`docs/adr/indice.md`):** uma linha por ADR, com tema, estado e, se for o caso, por qual foi substituída.
  - Estados: `vale`, `substituída` (por inteiro), `abandonada` (nunca valeu ou deixou de valer sem substituta) e `proposta` (ainda não decidida).
  - Substituição parcial: o estado continua `vale`, e a coluna "Substituída por" diz que parte foi para qual ADR.
  - As sessões leem o índice e só abrem a ADR que o assunto pede.
- **Substituir, não remendar:** decisão que muda vira ADR nova, com a linha `- Substitui: ADR NNNN` (e a parte, se for parcial). A ADR antiga não é editada: só a linha dela no índice muda, no mesmo PR. As notas de status que remendavam as ADRs 0009, 0016, 0017 e 0018 saíram e viraram entradas do índice. Nenhuma ADR foi apagada.
- **ADR só para decisão de verdade:** arquitetura, contrato entre módulos, escolha de ferramenta ou política do processo. Ajuste pequeno de trava ou hook (mensagem, caso esquecido, correção de bug) fica no comentário do hook e na descrição do PR, com caso no testa-hooks.
- **Índice e `merge=union` (muda o ADR 0014):** a ADR nova acrescenta a linha dela no fim, como antes. Marcar a antiga muda uma linha existente no mesmo PR, o que o ADR 0014 mandava para um PR à parte. Com um PR de harness por vez, o risco é pequeno; depois do merge, confira se nenhuma linha ficou duplicada.

## Consequências
- O índice é a fonte do estado. Uma ADR aprovada é um registro: não se corrige o texto dela para refletir decisão posterior.
- A ADR 0009 ainda tem uma seção "Revisão de 2026-12-14", escrita antes desta regra; ela fica como está.
- O grupo `scripts/testa-hooks.d/15-adr-indice.sh` confere o índice: uma linha por arquivo de ADR, estado conhecido, "substituída" sempre com a substituta e substituta que existe.
