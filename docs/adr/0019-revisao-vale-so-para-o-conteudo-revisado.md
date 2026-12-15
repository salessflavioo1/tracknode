# 0019. Revisão de arquitetura vale só para o conteúdo revisado

- Status: aprovada (pedido do responsável em 2026-12-15)
- Data: 2026-12-15
- Corrige a trava de revisão do ADR 0018 (marca e lista de arquivos do PR). O resto do ADR 0018 continua valendo: arquivos sensíveis, gatilhos, escape e a trava de docs.

## Contexto
Ao abrir o PR #33 (`hml` → `main`), a trava de revisão do ADR 0018 deixou passar um PR que leva migrations e `backend/cmd/api`, por duas falhas:
1. **Marca reaproveitada:** a marca era um arquivo vazio, "a sessão rodou o `arquiteto-revisor`". A sessão tinha rodado o subagente antes, sobre um comentário fictício, e essa marca liberou um conteúdo que ele nunca viu.
2. **Lista de arquivos errada:** o PR era conferido pela diferença de `origin/<base>` até o `HEAD` local, mas o PR #33 sai da `hml`, não da branch da sessão. Um PR aberto a partir de outra branch era conferido com os arquivos errados, para mais ou para menos.

## Opções consideradas
Para a marca:
1. **Marca com prazo de validade.** Ainda libera conteúdo que o subagente não viu.
2. **Marca apagada a cada edição de arquivo sensível.** Não pega mudança feita fora do `Edit`/`Write`, como `git checkout`, `git pull` ou um commit novo na branch do PR.
3. **Marca com o conteúdo revisado:** guardar o hash git (blob) de cada arquivo sensível no momento da revisão e exigir, na saída, que cada arquivo sensível esteja com um desses conteúdos.

Para a lista do PR:
- Ler a branch de origem do PR (`head=`, `--head` ou o campo `head` da ferramenta MCP) e usar a diferença `base...head`. Sem branch de origem, vale o `HEAD` local, que é o que o `gh pr create` usa.

## Decisão
Opção 3 para a marca e diferença `base...head` para o PR.

- **Marca (`revisao.sh marca`, no PostToolUse de `Agent`/`Task` com `subagent_type: arquiteto-revisor`):** acrescenta a `~/.cache/tracknode-revisao/<sessão>/revisado` uma linha `caminho<TAB>hash` por arquivo sensível. Entram a versão da árvore de trabalho, a do índice e `deleted` para o sensível do `HEAD` que sumiu da árvore. As revisões se somam: cada uma acrescenta o estado do momento.
- **Commit:** cada arquivo sensível que o commit leva precisa estar na marca com o mesmo hash. Conta a versão do índice; com `git add` ou `commit -a` no mesmo comando, conta a da árvore.
- **PR:** a lista vem de `git diff base...head`, na versão do head (`git rev-parse head:caminho`). Para base e head vale `origin/<ramo>`, se existir, senão o ramo local. `dono:ramo` vira `ramo`. Sem `--head`/`head=`, vale o `HEAD` local.
- **Base ou head desconhecidos:** a trava não recusa, porque não há como listar os arquivos. Ela avisa para rodar `git fetch` e conferir.
- **Para liberar um PR de outra branch:** fazer checkout dela e rodar o `arquiteto-revisor` ali. A marca guarda aquele conteúdo, e o PR passa se a branch não mudar depois.
- **Atalhos `-B`/`-H` não são lidos:** no `gh api`, `-H` é cabeçalho HTTP.

## Consequências
- Mudou o conteúdo depois da revisão (edição, commit novo na branch, `git checkout` de outra versão)? A trava recusa de novo até uma nova revisão daquele conteúdo.
- A trava confere refs locais e não faz `fetch` sozinha. Com `origin/<ramo>` desatualizado, ela confere o conteúdo antigo.
- O hook continua conferindo que o subagente viu o conteúdo, não o que ele achou.
- O grupo `scripts/testa-hooks.d/80-revisao.sh` ganhou casos para:
  - conteúdo mudado depois da revisão, com e sem `git add` no comando;
  - a marca reaproveitada do PR #33;
  - a remoção de migration, com e sem revisão;
  - o PR de outra branch, nos dois sentidos;
  - `--head`, `dono:ramo` e a preferência por `origin/<ramo>`;
  - revisar com outra branch no checkout;
  - commit novo depois da revisão;
  - base e head desconhecidos;
  - o formato da marca.

  Contra o hook do ADR 0018, 14 casos do grupo falham.
