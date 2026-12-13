# 0007. Mobile: sessão, fila offline e dono dos dados locais

- Status: aprovada (registro retroativo de decisões implementadas em `mobile/`; as duas de produto são do responsável, de 2026-12-07; aprovada com o merge do PR #12 em 2026-12-13)
- Data: 2026-12-13

## Contexto
O app opera sem rede e guarda cache e fila no aparelho. Três riscos apareceram na validação em aparelho: deslogar por falha de rede, duplicar evento ao reenviar e uma fila de um usuário sair com o token de outro.

## Decisão
1. **Erro de rede nunca desloga.** Só refresh recusado pelo servidor encerra a sessão. Renovação e logout rodam sob o mesmo `Mutex` no `SessionManager` (o refresh é de uso único; um refresh em andamento não grava sessão depois do logout).
2. **Tokens cifrados com chave do Android Keystore** (AES-GCM; o IV é gerado pelo provedor, o Keystore recusa IV do chamador). Nunca em `SharedPreferences` em texto puro.
3. **Falha passageira = enfileirar com o mesmo `clientEventId`.** `ApiError.isTransient()` (rede, resposta inválida, 5xx, 408, 429) é a regra única para a fila e para o registro online; devolver `Failed` faria o novo toque gerar outro id e duplicar o evento. Recusa 4xx fica visível como "não enviado".
4. **Dono dos dados locais.** `LocalDataGuard` guarda só o id do usuário dono do cache e da fila (nunca token). No login, antes de gravar a sessão, se o usuário difere do dono (ou o dono é desconhecido), cache e fila são apagados.
5. **Verde só depois de verificar** (decisão do responsável, 2026-12-07): na linha do tempo o marcador só fica verde depois de "Verificar integridade"; antes é cinza (registrado on-chain) ou âmbar (pendente). O veredito é descartado se a linha do tempo mudar (`timelineFingerprint`) ou a tela recarregar (`verifyGen`); relatório que não cobre todos os eventos exibidos vira "tente de novo". Selo `Adulterado` informa quantos eventos falharam.
6. **Telas seguem o desenho aprovado no Paper** (arquivo "TrackNode · App Android (proposta de telas)"); layouts se adaptam à fonte do sistema em vez de truncar. A marca vem de `frontend/public/favicon.svg` e nunca é redesenhada.

## Consequências
- Trocar de usuário no mesmo aparelho perde o que não foi enviado; aceito para não vazar identidade.
- Detalhes de execução (cargas numeradas, esperas da prova pendente) ficam no código e em `mobile/README.md`.
