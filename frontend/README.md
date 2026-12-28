# TrackNode · página pública de verificação e painel da equipe

React · Vite · TypeScript estrito · TanStack Query, em Feature-Sliced Design (`app → pages → widgets → features → entities → shared`). O desenho novo segue "Telas e design" do `AGENTS.md` (Open-Pencil ou mockup HTML).

```
pnpm dev          # http://127.0.0.1:5173 (proxy /api, /healthz e /.well-known/assetlinks.json -> http://127.0.0.1:8080; VITE_API_PROXY troca o destino)
pnpm typecheck && pnpm test && pnpm build
pnpm tela         # teste de tela leve: página pública num celular emulado, API simulada, sem back-end; rode antes do push que mexe em tela (fora do CI)
pnpm e2e          # Playwright; exige a API no ar. Para o teste com dados: E2E_ADMIN_EMAIL e E2E_ADMIN_PASSWORD (contra E2E_BASE_URL também E2E_ALLOW_WRITES=1; nunca em prod)
```

O QR impresso no produto aponta para `/v/{uuid}`. Em produção sirva `dist/` com *fallback* para `index.html` nesse caminho e a API na mesma origem (ou, só para a página pública, configure `CORS_ALLOWED_ORIGINS` no back-end). Fora de `/v/{uuid}` e `/painel`, nenhum caminho consulta o servidor. `/privacidade` é a política de privacidade, aberta também pelo app.

O painel fica em `/painel` (link "Acesso da empresa" no rodapé da página inicial, nunca na do QR), num pacote separado que a página pública não baixa. Ele exige a API na mesma origem, por causa do cookie de sessão (decisão sessao-do-painel). `e2e/painel.spec.ts` percorre criar, gerar, imprimir e registrar com a API no ar; `tela/painel.tela.spec.ts` confere as telas com a API simulada.

O selo sempre diz o resultado em texto (Íntegro, Prova pendente, Adulterado, Sem registro). Um evento antigo pendente ou adulterado nunca fica escondido atrás de "ver anteriores".
