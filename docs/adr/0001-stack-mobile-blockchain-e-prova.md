# 0001. Stack mobile, blockchain e prova de integridade

- Status: aprovada (aprovação escrita do responsável na conversa de 2026-12-05)
- Data: 2026-12-05

## Contexto
O AGENTS.md original definia só Go (back-end) e React/FSD (front-end). A proposta do produto exige rastreabilidade com prova SHA-256 por evento, registrada no contrato `ProofRegistry` (Ethereum), verificável por QR numa página pública, e o sistema precisa seguir operando com a blockchain fora do ar. O protótipo (`docs/prototipo/tracknode-prototipo-app.html`) mostra um app Android nativo (Room, WorkManager, Keystore, App Links). O repositório não tem commits: tudo sai do zero.

## Opções consideradas
1. **Mobile em Android nativo (Kotlin + Compose).** Fiel ao protótipo e aos recursos do aparelho (fila offline, Keystore, câmera). Custo: toolchain Android e nenhum reuso do front React.
2. **Mobile em React + Capacitor.** Reaproveita TypeScript e TanStack Query. Custo: foge do protótipo e dá menos controle sobre fila offline e Keystore.
3. **Solidity com Foundry.** `forge` para testes, `anvil` como Ethereum local, `abigen` para o binding Go. Custo: instalar a toolchain.
4. **Solidity com Hardhat.** Roda sobre Node, testes em TypeScript. Custo: mais dependências npm e um segundo binding a manter.
5. **Registro on-chain síncrono na criação do evento.** Simples. Custo: a blockchain fora do ar bloquearia a operação.
6. **Registro on-chain assíncrono com reenvio.** O evento e a prova local gravam juntos no banco; o on-chain é confirmado depois. Custo: estado "prova pendente" e um reenviador.

## Decisão
Mobile em Android nativo (Kotlin + Compose); contrato em Solidity com Foundry e binding Go por `abigen`; registro on-chain assíncrono com reenvio. O módulo `proof` expõe ao `service` só uma porta pequena para a blockchain, e o módulo `event` depende de uma porta própria para a prova, ligada em `cmd/api`. O contrato guarda apenas o hash.

## Consequências
- O selo tem três estados (Íntegro, Prova pendente, Adulterado) e só marca Íntegro com conferência local e on-chain.
- O AGENTS.md ganha as seções de mobile, blockchain, módulo `proof` e invariantes de prova.
- Passam a existir `mobile/` e `contracts/`, além de `backend/` e `frontend/`.
- É preciso instalar `sqlc`, Foundry, `abigen`, Gradle e Android SDK.
- Falta protótipo da página pública de verificação; ele deve ser feito no Paper antes de implementar.
- Falta definir a canonização do evento que alimenta o SHA-256 (ver AGENTS.md); ela precisa de teste com vetores fixos.
