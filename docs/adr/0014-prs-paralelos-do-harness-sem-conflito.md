# 0014. PRs paralelos do harness sem conflito de merge

- Status: aprovada (pedido do responsável em 2026-12-15)
- Data: 2026-12-15

## Contexto
Em 2026-12-14, os PRs #26 (skills por domínio, ADR 0012) e #27 (testes só no PostgreSQL, ADR 0013) foram abertos em paralelo, e os dois acrescentaram uma linha no mesmo ponto da tabela de ADRs do `docs/README.md`. O segundo PR a entrar ficou com conflito e teve de ser atualizado à mão.

O `scripts/testa-hooks.sh` era um arquivo só. Todo PR que acrescenta casos de hooks mexe no fim dele, o que repete o mesmo risco.

## Opções consideradas
Para o índice de ADRs:
1. **Índice gerado a partir da pasta `docs/adr/`, com checagem no CI de que está atualizado.** Custo: um script e um passo de CI novos. O arquivo gerado continuaria versionado, e dois PRs que o regeneram ainda conflitariam nas mesmas linhas.
2. **`merge=union` no `.gitattributes` para o `docs/README.md` inteiro.** Custo: o union vale para o arquivo todo, e uma mudança de texto feita pelos dois lados em qualquer parágrafo viraria linhas duplicadas, sem aviso.
3. **Mover o índice para um arquivo só dele, `docs/adr/indice.md`, com `merge=union` só nesse arquivo.** O git junta sozinho as linhas que cada lado acrescentou, sem script nem CI novos. O risco do union (uma linha mudada pelos dois lados fica duplicada) fica restrito a uma tabela de uma linha por ADR, fácil de conferir no diff.

Para o `testa-hooks.sh`:
- Separar os casos em grupos (`scripts/testa-hooks.d/NN-assunto.sh`) que o `testa-hooks.sh` roda e soma. Um assunto novo é um arquivo novo, que não conflita com nada.

## Decisão
- **Índice de ADRs:** opção 3. É a mais simples (uma linha no `.gitattributes`) e a mais segura (o union só alcança a tabela). O `AGENTS.md` aponta para `docs/adr/indice.md`. Até 2026-12-15, quem apontava era o `docs/README.md`, que saiu a pedido do responsável porque o GitHub o exibia na página inicial; o que só existia nele foi para o `AGENTS.md`. A regra é só acrescentar linhas no fim; corrigir uma linha existente vai num PR à parte. Numa junção, a ordem das linhas novas pode ficar trocada, o que é só cosmético.
- **`testa-hooks.sh`:** vira um executor que roda cada `scripts/testa-hooks.d/*.sh`, em ordem de nome e num bash próprio, e soma as falhas. Cada grupo:
  - recebe `RAIZ`, `H` e `P`;
  - imprime `ok    [...]` ou `FALHA [...]` por caso;
  - sai com o nº de falhas.

  Se um grupo sai com um código diferente do nº de `FALHA` que imprimiu, quebrou no meio, e isso conta como falha. Os casos e a saída são os mesmos de antes: 43 `ok` e `falhas=0`.
- **Um PR de harness por vez:** quando dois trabalhos mexem no harness, o segundo PR só abre depois do merge do primeiro, numa branch criada da `hml` atualizada. A regra está em `docs/regras-operacionais.md`, seção 5.

## Consequências
- Dois PRs que só acrescentam ADRs ou grupos de teste se juntam sem conflito num merge feito pelo git, como o que atualiza uma branch com a `hml`.
- Não foi verificado se o botão de merge do GitHub aplica o `merge=union`. Se ele acusar conflito, atualize a branch localmente (`git merge origin/hml`), e o git resolve.
- Dois PRs paralelos podem escolher o mesmo número de ADR. O union junta as duas linhas sem avisar, então é preciso conferir a numeração depois do merge. A regra de um PR de harness por vez reduz esse caso.
- Mudar ou apagar uma linha do índice continua sendo uma edição comum, mas, se os dois lados mudarem a mesma linha, o union guarda as duas versões. Por isso a correção vai num PR à parte.
