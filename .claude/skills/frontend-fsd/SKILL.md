---
name: frontend-fsd
description: TypeScript funcional, Feature-Sliced Design (FSD), React, Vite e TanStack Query. Use antes de criar ou editar qualquer .ts ou .tsx em frontend/src (telas, componentes, hooks de dados, estado, tipos), inclusive os testes dele. Não se aplica a nginx, Dockerfile ou package.json.
---

# Front-end em Feature-Sliced Design

A hierarquia de camadas, a imutabilidade e onde ficam queries e mutations estão no `AGENTS.md` ("Front-end"); o desenho antes de codificar, em "Telas e design". Aqui fica como isso se aplica ao código que existe.

## Onde cada coisa mora
- `entities/verification`: `api/` (`fetchVerification`, `useVerification`), `model/` (`parse.ts` valida o JSON da API na borda, `labels.ts`, `types.ts`) e `ui/` (selo, resumo do produto, evento da linha do tempo).
- `features/recheck-verification`: a ação "Verificar novamente"; `widgets/verification-report` monta o relatório; `pages/verification` é a rota `/v/{uuid}`; `app/` tem as rotas e o provider do TanStack Query.
- `shared/api/http.ts` é o cliente HTTP tipado, com o tratamento de erro padrão; `shared/styles/tokens.css`, os tokens de cor e tipografia.
- Cada fatia expõe só o seu `index.ts`; nada importa arquivo interno de outra fatia.

## Como escrever
- Falha previsível vira união discriminada (`{ ok: true, value } | { ok: false, error }`), não vários booleans.
- Regra e formatação ficam em funções puras no `model/`, testáveis sem DOM; o componente só recebe props `readonly`.
- Estado do servidor é do TanStack Query: não copie o resultado do `useQuery` para `useState`. Mutation nova invalida as `queryKey` afetadas no `onSuccess`.
- `useState` só para controle efêmero da tela (diálogo aberto, texto antes de enviar).
- O selo sempre diz o resultado em texto, e evento `PENDING`/`TAMPERED` nunca fica escondido (`frontend/README.md`).
