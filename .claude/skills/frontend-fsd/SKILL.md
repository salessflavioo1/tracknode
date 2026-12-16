---
name: frontend-fsd
description: TypeScript funcional, Feature-Sliced Design (FSD), React, Vite e TanStack Query. Use antes de criar ou editar qualquer .ts ou .tsx em frontend/src (telas, componentes, hooks de dados, estado, tipos), inclusive os testes dele. Não se aplica a nginx, Dockerfile ou package.json.
---

# Front-end Funcional & Feature-Sliced Design (FSD)

## 0. Quando pedir o desenho (Stitch)
- Tela nova, layout, componente novo ou fluxo novo: desenho no Stitch e "aprovado" do responsável antes de codificar (AGENTS.md, "Aprovação de design").
- Lógica sem mudança visual (esconder botão por permissão, corrigir bug, trocar texto): implemente direto, sem Stitch. O aviso `[MCP DE DESIGN]` do hook, nesse caso, pode ser ignorado.

## 1. Hierarquia Estrita do FSD
As importações seguem **estritamente** a direção de cima para baixo:

`app` → `pages` → `widgets` → `features` → `entities` → `shared`

- **Regra de ouro:** Uma camada só pode importar de camadas **abaixo** dela.
- **Isolamento horizontal:** Uma fatia (ex.: `entities/usuario`) **nunca** importa de outra fatia da mesma camada (ex.: `entities/pedido`). Se precisar combinar ambas, faça isso em uma camada superior (`features`, `widgets` ou `pages`).
- Exponha apenas a API pública de cada fatia através de seu arquivo `index.ts` (evite imports profundos em arquivos internos de outra fatia).

## 2. TypeScript Funcional & Imutabilidade
- Evite mutação direta de arrays e objetos; utilize `readonly`, `ReadonlyArray<T>` e operações puras (`map`, `filter`, `reduce`, spread).
- Modele estados e falhas com **uniões discriminadas** em vez de múltiplos booleans soltos:
  ```ts
  export type Result<T, E = string> =
    | { readonly ok: true; readonly value: T }
    | { readonly ok: false; readonly error: E };
  ```
- Separe **funções puras** (formatação para exibição, validações, mapeamento de DTO da API para modelo de domínio) dos componentes React para facilitar testes unitários sem DOM.

## 3. React & Composição
- Prefira componentes funcionais pequenos e declarativos, recebendo dados tipados via props `readonly`.
- Mantenha estado local mínimo (`useState`) apenas para controles efêmeros de interface (ex.: modal aberto, texto digitado antes de enviar). Estado vindo do servidor pertence ao **TanStack Query**.

## 4. TanStack Query (Estado de Servidor)
- Centralize **query keys**, funções de fetch e hooks `useQuery` em `entities/<dominio>/api/`.
- Coloque `useMutation` de ações de negócio em `features/<acao>/api/` (ou `entities/<dominio>/api/` para CRUD básico), invalidando explicitamente as `queryKey` afetadas no `onSuccess`.
- Nunca duplique dados retornados pelo `useQuery` dentro de `useState` ou stores globais.
- Use o cliente HTTP base tipado de `shared/api/` com tratamento padronizado de erros HTTP.