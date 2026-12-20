# 0028. Sucessora anotada no ProofRegistry: apagar o último evento vira Adulterado

- Status: aprovada (escolha do responsável em 2026-12-20: "contrato novo", entre contrato novo, contrato atual com duas transações por evento e âncora só no banco)
- Data: 2026-12-20
- Substitui: ADR 0022, em parte: o limite conhecido "apagar só o último evento não é detectado" (vale até o contrato novo estar publicado em cada rede).

## Contexto
A corrente da prova v2 (ADR 0022) liga cada evento ao anterior do mesmo produto. Apagar um evento do meio quebra o elo do seguinte, mas apagar só o último evento (com a prova) não deixa rastro: nenhum evento restante aponta para ele, e o selo continua `Íntegro`. A ADR 0022 já dizia que fechar isso exigia ancorar a cabeça da corrente fora do banco. Uma âncora no próprio banco não resolve, porque quem apaga o evento apaga a âncora junto.

## Opções consideradas
1. **Âncora só no banco** (por exemplo, o hash do último evento na linha do produto). Barata, mas só pega quem apaga o evento sem mexer na âncora.
2. **Contrato atual, com um segundo registro por evento** (um marcador "tem sucessora" derivado do hash anterior). Funciona sem deploy, mas cada evento passa a pagar duas transações, para sempre, também na mainnet.
3. **Contrato novo com registro encadeado (escolhida).** Uma transação por evento, que registra o hash e anota a sucessora do anterior. Custa um deploy por rede.

## Decisão
- **Contrato.** `ProofRegistry` ganha `registerLinked(hash, prev)`: registra `hash` como o `register` (mesmas regras e o mesmo evento `ProofRegistered`) e, com `prev` diferente de zero, anota `hash` como a sucessora de `prev` e emite `ProofLinked(hash, prev)`. A primeira sucessora anotada não é sobrescrita. `successorOf(hash)` a devolve (zero = nenhuma). `register` continua igual. O contrato segue guardando só hashes (nunca dado de negócio). `hash == prev` reverte (`SelfLink`).
  - Guardar o hash da sucessora, e não só "tem sucessora", é o que mantém a detecção depois que um evento novo, legítimo, aponta de novo para o evento que sobrou no topo (achado da revisão): a sucessora anotada continua sendo a do evento apagado, e a linha do tempo mostra outra.
- **Banco.** Migration `0006`: `proofs.prev_hash` (hash da prova anterior do mesmo produto, o mesmo `prevHash` da forma canônica v2; nulo no primeiro evento e nas provas antigas). `proof.Service.Record` o grava.
- **Registro.** Antes do `registerLinked`, o reenvio confere `prev_hash` com a linha do tempo de agora (porta `proof.Timeline`, ligada em `cmd/api` a `event.Service.PrevProofHash`): só anota o elo se ele for a prova do evento imediatamente anterior do mesmo produto. Senão, registra sem elo. Uma anotação on-chain não se desfaz, e um `prev_hash` trocado no banco marcaria para sempre a prova de outro evento, talvez de outro produto (achado da revisão).
- **Porta.** `ChainRegistry.Register(ctx, h, prev)` e `ChainRegistry.SuccessorsOf(ctx, h)`. O adaptador `EthRegistry` lê o bytecode do contrato e procura o seletor de `successorOf`: com ele, registra com `registerLinked`; sem ele (contrato antigo), com `register`, e `SuccessorsOf` devolve `ErrLinksUnsupported`. A consulta lê o contrato atual e cada legado que tem o registro encadeado e devolve todas as sucessoras anotadas: depois de uma troca de contrato, cada um pode ter a sua (a primeira só vence dentro do mesmo contrato), e uma divergente basta para acusar. Assim, a API pode ir para o ar antes do deploy do contrato novo sem mudar nada.
- **Prova órfã.** Prova pendente cujo evento sumiu do banco é registrada sem elo (`PrevProofHash` devolve vazio), para não travar o reenvio das demais.
- **Verificação.** `proof.Service.CheckSuccessor(eventID)` e a porta `verification.Verifier.CheckSuccessor`. Para cada evento cuja prova local confere (registrada on-chain ou ainda pendente), `verification.Service` compara a sucessora anotada on-chain com o hash da prova do evento seguinte da linha do tempo (nenhum, no mais recente):
  - nenhuma sucessora anotada → nada muda (o seguinte pode estar pendente);
  - outra sucessora anotada → o evento vira `Adulterado` (um evento posterior foi apagado, ou um galho foi criado no lugar dele). No mais recente, só depois de reler a linha do tempo: um evento criado e registrado entre a leitura e a consulta é a sucessora legítima;
  - rede fora ou lenta (mesmo disjuntor e prazo das consultas de `Exists`) → um selo `Íntegro` cai para `Prova pendente`, nunca `Adulterado`;
  - contrato sem registro encadeado → nada muda (limite antigo).
  - A consulta vale também para prova pendente: a sucessora anotada basta como prova, e assim tirar o recibo on-chain de uma prova no banco não esconde a remoção (achado da revisão).
- **Formato da prova.** Não muda: a forma canônica v2 já leva `prevHash`. Não há versão nova de canonização.

## Consequências
- Apagar o último evento (com ou sem a prova) vira `Adulterado`, desde que o evento apagado tenha sido registrado on-chain com o contrato novo; continua `Adulterado` depois de eventos novos. Enquanto o registro dele estava pendente (blockchain fora, fila do reenvio), a remoção não é detectada.
- Publicar o contrato novo em cada rede é um passo do responsável (`docs/runbook.md`, seção 4): deploy, endereço antigo para `ETH_LEGACY_CONTRACTS`, endereço novo em `ETH_CONTRACT_ADDRESS`. Provas registradas antes da troca não anotam sucessora.
- Restaurar um backup do banco que perdeu os últimos eventos de um produto mostra esse produto como `Adulterado`: a anotação on-chain fica.
- Duas consultas à blockchain por evento no relatório (`exists` e `successorOf`), dentro do mesmo disjuntor e prazo. O reenvio relê a linha do tempo do produto a cada prova com anterior: um acúmulo de N provas pendentes de um mesmo produto custa O(N²) linhas lidas. Se pesar (queda longa num produto com milhares de eventos), troca-se por uma consulta só do evento imediatamente anterior.
- O registro encadeado custa um pouco mais de gás que o `register` (uma escrita a mais no armazenamento do contrato, só quando há anterior).
- Testes: `test_RegistroEncadeadoMarcaAAnterior` e `test_RegistroEncadeadoSoDoOwnerSemRepetirNemApontarPraSi` (forge); `TestEthRegistryRegistroEncadeado` (EVM simulado); `TestCorrenteOnChainMarcaASucessora` (proof, inclui o `prev_hash` trocado) e `TestFimDaCorrenteConferidoNaBlockchain` (verification, inclui o galho no meio), unitários; `TestFluxoUltimoEventoApagadoViraAdulterado` (nos quatro bancos, inclui o evento novo depois da remoção; falha sem a correção); o caso "hash da prova anterior" do `TestRepositoryContrato` de `proof`.
