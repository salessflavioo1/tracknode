# 0004. Redes Ethereum por ambiente: Sepolia em hml e mainnet em prod

- Status: proposta
- Data: 2026-12-12

## Contexto
O `ProofRegistry` precisa existir em redes reais nos dois ambientes publicados na VPS (hml e prod). Sem `ETH_RPC_URL`, `ETH_CONTRACT_ADDRESS` e `ETH_PRIVATE_KEY`, toda prova fica em "Prova pendente" e o selo nunca chega a "Íntegro". O responsável prefere a rede Ethereum. O registro on-chain é assíncrono e nunca bloqueia o evento (AGENTS.md), o que limita o impacto de falha ou custo de gas, mas não o elimina: provas pendentes acumulam se a carteira ficar sem fundos.

## Opções consideradas
1. **Sepolia (hml) e Ethereum mainnet (prod).** Ganho: prod usa a rede de maior segurança e reconhecimento; hml reproduz o comportamento real sem custo. Custo: gas da mainnet em cada prova, que pode ser alto em picos.
2. **Sepolia (hml) e uma L2 compatível (prod).** Ganho: gas muito menor. Custo: foge da preferência do responsável por Ethereum e adiciona outra rede para operar.
3. **`anvil` na VPS em hml e mainnet em prod.** Ganho: sem dependência de RPC público em hml. Custo: hml não exercita latência, falhas nem reorganizações de uma rede real.

## Decisão
Opção 1. hml usa Sepolia (`ETH_CHAIN_ID=11155111`) e prod usa a mainnet (`ETH_CHAIN_ID=1`). Cada ambiente tem contrato, carteira e RPC próprios; nenhuma chave é compartilhada. Em prod, o `owner` do contrato e a carteira que envia as provas ficam em variáveis do Coolify, nunca no repositório.

## Consequências
- Executar `contracts/script/Deploy.s.sol` uma vez por rede e registrar o endereço em `ETH_CONTRACT_ADDRESS` de cada ambiente.
- O custo em prod escala com o volume de eventos. Falta definir, com o responsável, o orçamento de gas e o alerta de saldo mínimo da carteira.
- `register` só aceita o `owner` imutável, então a carteira que a API usa para enviar provas **é** o `owner`, e sua chave privada fica no servidor (`ETH_PRIVATE_KEY`). Por isso a carteira de cada ambiente deve ser dedicada ao TrackNode e conter apenas o saldo de gas, nunca outros fundos. Trocar de carteira exige novo contrato (e as provas antigas continuam no contrato antigo). Multisig não serve sem mudar o contrato.
- Troca de contrato (implementado em 2026-12-12): cada prova grava o contrato do registro (`proofs.on_chain_contract`), e contratos anteriores ficam em `ETH_LEGACY_CONTRACTS`, só para leitura, na **mesma rede** do RPC. A verificação consulta o contrato da prova; contrato não configurado dá "Prova pendente", nunca "Adulterado". Re-registrar provas no contrato novo não é automático (perderia o "existia desde" original e gastaria gas por prova); se um dia for preciso, será um comando administrativo explícito.
- Um provedor de RPC com chave de API entra como segredo do Coolify. O limite do plano precisa cobrir o reenviador (`PROOF_RETRY_INTERVAL`).
- O monitoramento deve alertar quando `/api/v1/blockchain/status` indicar provas pendentes crescendo ou saldo baixo.

Pergunta para aprovar: você confirma carteiras novas e dedicadas (uma para Sepolia, outra para a mainnet) e qual saldo mínimo de gas deve disparar alerta em prod?
