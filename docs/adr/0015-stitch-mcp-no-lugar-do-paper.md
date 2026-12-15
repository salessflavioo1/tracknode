# 0015. Stitch MCP no lugar do Paper, com `.mcp.json` versionado

- Status: aprovada (pedido do responsável em 2026-12-15)
- Data: 2026-12-15

## Contexto
O desenho de telas era alinhado no Paper MCP. Ele é um servidor local, em `http://127.0.0.1:29979/mcp`, que só existe na máquina do responsável. As sessões na nuvem não o alcançam.

O responsável decidiu trocá-lo pelo Stitch, do Google, que é um servidor MCP remoto:
- endereço: `https://stitch.googleapis.com/mcp`;
- autenticação: chave de API no cabeçalho `X-Goog-Api-Key`.

O formato foi conferido no SDK oficial `@google/stitch-sdk` 0.3.5 (`dist/src/auth.js` envia `X-Goog-Api-Key`, e a URL padrão é `https://stitch.googleapis.com/mcp`) e numa chamada `initialize` ao próprio servidor. A página de documentação em stitch.withgoogle.com não abriu da rede da sessão.

Até aqui o `.mcp.json` era só local: ficava no `.gitignore`, e o pre-commit o barrava, desde que o commit `23465ad` versionou o IP do Coolify. Com isso, uma sessão na nuvem, que só tem o clone, não carrega nenhum MCP do projeto.

## Opções consideradas
1. **Stitch só no `.mcp.json.example`.** O Stitch não chega à nuvem.
2. **O `preparo-nuvem.sh` gera o `.mcp.json` na nuvem.** O Claude Code pode ler o `.mcp.json` antes de o hook rodar, e aí o servidor só apareceria depois de reiniciar a sessão (não verificado).
3. **Versionar o `.mcp.json` só com servidores sem segredo literal, conferido por máquina.** Os MCPs locais saem do arquivo e vão para o escopo local do Claude Code.

## Decisão
Opção 3, escolhida pelo responsável:
- O `.mcp.json` versionado tem só o `stitch` (`type: http`), com `X-Goog-Api-Key: ${STITCH_API_KEY}`.
- `scripts/hooks/confere-mcp-json.js` define o que pode entrar no arquivo:
  - URL só `https`, com nome de host, sem IP, credencial ou parâmetros, ou então só `${VARIAVEL}`;
  - todo valor de `headers` e `env` é `${VARIAVEL}`.
- Quem usa o conferidor:
  - o pre-commit, que barra o commit;
  - o `SessionStart`, que avisa;
  - o `testa-hooks`, no grupo `60-mcp-json.sh`.

  O Gitleaks continua rodando por cima.
- `.claude/settings.json` traz `enabledMcpjsonServers: ["stitch"]`, porque a nuvem não tem como aprovar o servidor de forma interativa. A lista `allow` libera só as ferramentas de leitura: `list_projects`, `get_project`, `list_screens`, `get_screen` e `list_design_systems`. As que geram, editam ou apagam continuam pedindo confirmação.
- O Paper sai de toda a configuração: `.mcp.json.example`, `settings.local.json.example`, `AGENTS.md` e as regras de design. Ficam as menções históricas, como "protótipo aprovado no Paper" nos ADRs 0001 e 0007, no `frontend/README.md` e em comentários de código. Elas registram onde o desenho foi aprovado, não mandam usar o Paper.
- **Prioridade (acrescentada em 2026-12-15, a pedido do responsável):** o Stitch é a ferramenta de design padrão. O open-pencil continua no `.mcp.json.example` e liberado no `settings.json` (`mcp__open-pencil__*`), mas só como alternativa, quando:
  - o Stitch não está disponível: sem `STITCH_API_KEY` ou com o serviço fora do ar;
  - o trabalho pede um arquivo de design local.

  Por ser `stdio` local, o open-pencil não existe nas sessões na nuvem. Quem usar a alternativa avisa o responsável. O `testa-hooks` confere essa ordem no `AGENTS.md` (grupo `60-mcp-json.sh`).
- Os MCPs locais (memory, playwright, open-pencil e coolify) ficam no `.mcp.json.example`. Cada pessoa os adiciona com `claude mcp add-json -s local <nome> '<json>'`, e eles nunca entram no `.mcp.json`.

## Consequências
- A chave é do responsável e nunca vai para o Git. Ela fica em `STITCH_API_KEY`: no shell, na máquina local; no ambiente da sessão, na nuvem.
- Sem a chave, o servidor aparece com erro, e o resto da sessão funciona.
- O `initialize` e o `tools/list` do Stitch responderam sem chave. As demais chamadas não foram testadas, porque a sessão não tinha `STITCH_API_KEY`.
- O pre-commit mudou: quem já tem o hook instalado precisa rodar `mise run hooks` de novo. Até lá, o hook antigo barra qualquer commit que traga o `.mcp.json`.
- Quem tem um `.mcp.json` local fora do Git vai ver o `git pull` recusar a atualização, porque o arquivo não versionado seria sobrescrito. Nesse caso:
  1. mova o arquivo local para outro nome;
  2. atualize a branch;
  3. adicione os servidores locais de novo com `claude mcp add-json -s local`.
- Os quadros feitos no Paper não ficam acessíveis pelo MCP. O desenho aprovado continua em `docs/prototipo/`, e telas novas passam a ser desenhadas no Stitch.
