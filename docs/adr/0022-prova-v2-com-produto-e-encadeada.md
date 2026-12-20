# 0022. Prova v2: dados do produto e encadeamento por produto

- Status: aprovada (pedido do responsável em 2026-12-20, opção "v2 encadeada")
- Data: 2026-12-20

## Contexto
A vistoria de 2026-12-20 (`docs/vistoria/2026-12-20.md`, seção E) achou dois buracos na prova SHA-256 da versão 1:
- A forma canônica v1 cobre só os campos do evento. Nome, SKU, origem, lote e descrição do produto, que a página pública mostra ao lado do selo, podiam ser trocados direto no banco, e o selo continuava `Íntegro`.
- As provas não se ligavam entre si. Apagar do banco um evento junto com a prova dele não deixava rastro, e o selo seguia `Íntegro` com um evento a menos na linha do tempo.

## Opções consideradas
1. **Manter a v1** e documentar o limite. Não custa nada, mas a página pública continua atestando dados que a prova não cobre.
2. **v2 só com os dados do produto.** Fecha o primeiro buraco, mas não o segundo.
3. **v2 com os dados do produto e o hash da prova anterior do mesmo produto** (corrente por produto). Fecha os dois buracos, com um limite: apagar só o último evento não é detectado, porque nenhum evento posterior aponta para ele.

## Decisão
Opção 3.

- **Forma canônica v2.** JSON compacto, nesta ordem fixa: `v` (=2), `eventId`, `productId`, `productName`, `productSku`, `productOrigin`, `productLotCode`, `productDescription`, `status`, `location`, `description`, `occurredAt`, `latitudeE5`, `longitudeE5`, `prevHash`.
  - `productName` e `productSku` são obrigatórios.
  - Campo opcional ausente vira string vazia.
  - `prevHash` é o hash hexadecimal, em minúsculas, da prova do evento anterior do mesmo produto, ou vazio no primeiro evento.
  - O vetor fixo da v2 está em `backend/internal/proof/canonical_test.go`.
- **Versão gravada por prova.** Coluna `proofs.canonical_version` (migration `0005`, padrão 1): as provas antigas ficam na v1 e continuam sendo verificadas pela v1. As provas novas nascem na v2. Versão desconhecida vira `Adulterado`.
- **Ordem da corrente.** É a ordem `occurred_at DESC, id DESC`.
  - Ao criar um evento, `event` trava o último evento do produto (`SELECT ... FOR UPDATE`) dentro da transação de criação, depois de `ApplyStatus`, cujo `UPDATE products` já trava a linha do produto até o fim da transação (isso cobre também o primeiro evento, quando não há linha de evento para travar).
  - O `OccurredAt` novo nunca é igual nem anterior ao do evento anterior: se o relógio voltar, ele vira o anterior + 1 µs.
  - Assim dois eventos simultâneos do mesmo produto não apontam para o mesmo anterior.
  - Toda transação roda em READ COMMITTED (`platform/db.Manager.WithinTx`), o padrão do PostgreSQL. No MySQL/MariaDB, em REPEATABLE READ, a busca da prova anterior (leitura comum, depois de esperar a trava) enxergava a foto do início da transação e gravava o elo vazio; a MariaDB 11.8 ainda recusava o `UPDATE products` com o erro 1020. O teste `TestFluxoEventosSimultaneosFormamCorrenteValida` cobre os quatro bancos.
- **Portas.**
  - `event.Products.ApplyStatus` passa a devolver o retrato do produto (`ProductSnapshot`), e `event.ProofInput` leva `Product` e `PrevHash`.
  - `verification.Verifier.Verify` recebe também o hash da prova do evento anterior, tal como está hoje no banco.
  - `cmd/api` tem uma única função, `proofData`, que monta o `proof.EventData` para criar e para verificar.
- **Status do produto fica fora.** `current_status` muda a cada evento e não entra no hash; os dados cadastrais do produto não têm rota de edição.

## Consequências
- Ficam `Adulterado`:
  - editar no banco o nome, o SKU, a origem, o lote ou a descrição de um produto marca todos os eventos v2 dele;
  - apagar ou trocar um evento do meio (com ou sem a prova) marca o evento seguinte;
  - um hash de prova ilegível no banco (que não é um SHA-256 em hexadecimal) marca o evento dele e o seguinte. O repository não falha com ele: devolve a prova marcada (`HashUnreadable`); a verificação dá `Adulterado` em vez de erro 500, a leitura da linha do tempo trata essa prova como ausente (sem hash para mostrar nem para encadear) e o reenvio nunca a registra on-chain, só a adia.
- Criar um evento quando o último evento do produto não tem prova legível (apagada ou ilegível) é recusado (`event.ErrBrokenChain`, resposta 409 `proof_chain_broken`) e nada é gravado. É 4xx de propósito: a recusa é permanente, e o app trata 5xx como falha passageira e pararia a fila offline inteira; com 409, o evento fica visível como não enviado e o resto da fila segue. Antes, a prova apagada fazia o evento novo recomeçar a corrente com `prevHash` vazio: quem apagasse depois os eventos anteriores deixaria o selo `Íntegro` só com o evento novo.
- Testes: `TestProvaComHashIlegivel` e `TestCreateRecusaCorrenteQuebrada` (unitários), o caso "hash ilegível" do `TestRepositoryContrato` de `proof` e o de `TestContratoVerificacaoPublica` (HTTP), nos quatro bancos.
- Limite conhecido: apagar só o último evento (e sua prova) não é detectado. Para fechar isso seria preciso ancorar a cabeça da corrente fora do banco (por exemplo, no `ProofRegistry`), o que fica para outra decisão. Fechado pela ADR 0028 (sucessora marcada no contrato), a partir do deploy do contrato novo em cada rede.
- Produtos com provas v1 e v2 misturadas: o primeiro evento v2 aponta para a prova v1 anterior, então a corrente começa ali. Os eventos v1 continuam sem cobrir o produto.
- Uma futura rota de edição de produto precisa de decisão própria: com esta ADR, editar o cadastro invalida as provas v2.
- Voltar o código para antes desta ADR (sem voltar o banco) mostra como Adulterado os eventos v2 enquanto a imagem antiga estiver no ar (`docs/runbook.md`, seção 2).
- Criar evento faz uma leitura a mais (o último evento, com trava) e uma busca de prova, dentro da mesma transação.
