# 0006. Verificação pública resiliente à blockchain: prazos, disjuntor e cache

- Status: aprovada (registro retroativo de decisão implementada em `46c902c`; aprovada com o merge do PR #12 em 2026-12-13)
- Data: 2026-12-13

## Contexto
A rota pública `GET /api/v1/public/verifications/{productId}` não tem login e consulta a blockchain. Uma rede que aceita a conexão e não responde prendia a verificação por mais de 60 s (medido), e uma rajada de acessos podia empilhar consultas lentas. O AGENTS.md já manda que serviço externo nunca bloqueie nem minta; faltava dizer como.

## Decisão
1. **Prazo em toda chamada à rede** (`proof/service.go`, `proof/status.go`): `Verify` e `Status` com prazo curto, `RetryPending` com prazo maior (registrar minera). Valores exatos ficam nas constantes do código.
2. **Disjuntor de leitura** só em `Service.Verify` (`proof/breaker.go`), em três estados:
   - fechado: consulta a rede, mas novas consultas desistem na hora (`PENDING`) se alguma em andamento já passou do limiar de lentidão ou se há consultas demais em voo;
   - aberto: depois de falha **ou** resposta lenta, pula a rede por um período de espera;
   - meio-aberto: passada a espera, uma única consulta de teste decide se fecha ou reabre.
3. **Nunca mentir:** sem conseguir consultar, o resultado é `PENDING`, jamais `INTACT` nem `TAMPERED`. Contrato desconhecido (`ErrUnknownContract`) também vira `PENDING`.
4. **Cache de 10 s por produto** na rota pública (`verification`, limite de entradas) e verificação dos eventos de um produto em paralelo, mantendo a ordem da linha do tempo; o primeiro erro cancela os demais e não entra no cache.
5. **`Status` e `RetryPending` não usam o disjuntor:** são operação, não leitura pública.
6. **Reenvio de provas** (`RetryPending`): se o registro falha, sonda a rede. Rede fora → para sem adiar ninguém; rede no ar → adia só aquela prova com backoff exponencial limitado (`on_chain_attempts`, `on_chain_next_at`) e segue o lote.
7. **Transação enviada e não minerada** é guardada em memória (`inflight`, TTL curto) para a próxima tentativa esperar a mesma transação em vez de reenviar; reenviar faria o contrato reverter com `AlreadyRegistered` e gastaria gás.

## Consequências
- Em lentidão da rede, o usuário vê `Prova pendente` rápido em vez de esperar; o selo converge quando a rede volta.
- O disjuntor e o `inflight` são em memória, por instância (mesma limitação do limite de taxa em `docs/api.md`).
- Mudar limiares é ajuste de constante; mudar o princípio do item 3 exige novo ADR.
