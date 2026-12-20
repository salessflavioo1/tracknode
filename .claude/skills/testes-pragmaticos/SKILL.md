---
name: testes-pragmaticos
description: Pirâmide de testes pragmática (70% unitários, 25% integração multi-SGBD e HTTP, 5% E2E com Playwright). Use antes de criar ou editar um teste — *_test.go em backend/, *.test.ts(x) em frontend/src, frontend/e2e ou contracts/test — e ao planejar ou revisar testes de uma mudança.
---

# Pirâmide de Testes Pragmática

Siga a distribuição **70 / 25 / 5** para maximizar confiança real com baixo custo de manutenção e execução rápida.

## 1. ~70% — Testes Unitários (Rápidos e Sem Infra)
- **Back-end (Go):**
  - Teste exaustivamente a camada `service` (regras de negócio, transições de estado, erros esperados).
  - Use **table-driven tests** idiomáticos do Go (`[]struct{ name string; ... }`) com `t.Run`.
  - Implemente **fakes simples em memória** (structs pequenas no próprio arquivo `_test.go`) para satisfazer as interfaces definidas pelo `service`. Evite bibliotecas pesadas de mocking.
- **Front-end (TypeScript):**
  - Teste funções puras de transformação, validações e lógica de `Result` em `shared/`, `entities/` e `features/` sem subir navegador.

## 2. ~25% — Testes de Integração (Fronteiras Reais)
- **Back-end — `repository` (Multi-SGBD):**
  - Teste contra instâncias reais dos bancos suportados (**PostgreSQL LTS**, **MySQL 8.0**, **MySQL LTS** e **MariaDB LTS**) — nunca simule SQL em memória.
  - Execute a mesma suíte contratual de repositório contra cada driver/dialeto configurado via variáveis de ambiente de teste (pulando com `t.Skip` apenas quando o banco alvo não estiver ativo no ambiente local; no CI, com `CI=true`, o `dbtest` falha em vez de pular).
  - Valide migrations, queries, constraints de unicidade/chave estrangeira, transações e tipos (datas UTC com microssegundos).
  - Isole cada teste com limpeza de tabelas ou transação revertida ao final.
- **Back-end — `handler`:**
  - Use `net/http/httptest` (`httptest.NewRequest` + `httptest.NewRecorder`) com um `service` fake/stub para validar códigos de status HTTP, serialização/desserialização JSON e tradução de erros de domínio.

## 3. ~5% — Testes End-to-End (Caminhos Críticos)
- **Playwright (`npx playwright test`):**
  - Cubra **apenas os fluxos de ouro** ponta a ponta da aplicação (ex.: criar registro principal → executar transição crítica → confirmar persistência na tela).
  - Não replique validações de campo ou bordas menores no E2E se já estiverem cobertas nos 70% unitários.
  - Selecione elementos por papel acessível (`getByRole`, `getByLabel`, `getByText`), evitando seletores frágeis de CSS.

## 4. Critério de Conclusão
- Toda nova regra de negócio no `service` exige seu teste unitário correspondente.
- Toda nova query SQL relevante exige teste de integração no `repository` cobrindo os dialetos suportados.
- Rode `go test ./...` no back-end e a suíte unitária no front-end antes de considerar a tarefa concluída.