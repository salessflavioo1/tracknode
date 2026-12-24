# Harness

Como o repositório prepara e confere o trabalho dos agentes. É o estado atual: mudou o harness, atualize esta página no mesmo commit (sem decisão no knowledge-graph).

## Peças

| Peça | Onde | O que faz |
|---|---|---|
| Regras | `AGENTS.md`, `CLAUDE.md` | Projeto no `AGENTS.md`; só o que é do Claude Code no `CLAUDE.md`. |
| Skills | `.claude/skills/` | Lista e escopo no `CLAUDE.md`. O Claude Code as carrega pela descrição. |
| Subagente | `.claude/agents/arquiteto-revisor.md` | Revisão de arquitetura (Opus, só leitura). Quando usar: `CLAUDE.md`. |
| Permissões | `.claude/settings.json` | Lista `allow` de leitura e testes, `acceptEdits`, sem `ask` nem `deny`. Plugins sincronizados que falham na nuvem ficam desligados. Ajustes locais em `.claude/settings.local.json` (fora do Git). |
| SessionStart | `.claude/hooks/protocolo-sessao.sh` | Na nuvem, chama o preparo. Depois só avisa (`[HARNESS — AVISOS]`): hooks do git ou gitleaks faltando, branch diferente da `hml`. Nunca falha. |
| PreToolUse | `.claude/hooks/aviso-push.sh` | Só antes de `git push`, só avisa, olhando os commits que ainda não estão no remoto: `[REVISAO DE ARQUITETURA]` se levam migration, query ou `repository_*.go`, `cmd/api`, `proof`, `auth` ou `contracts/src`; `[TESTE DE TELA]` se levam `frontend/src`. Bash sem `git push` sai sem abrir `node` nem `git`. |
| pre-commit | `scripts/hooks/pre-commit` | Gitleaks no que está staged, com o `.gitleaks.toml`. |
| pre-push | `scripts/hooks/pre-push` | Recusa push direto na `main`, force push na `hml` e remoção das duas. Push normal na `hml` passa. |
| Preparo da nuvem | `scripts/preparo-nuvem.sh` | Só com `CLAUDE_CODE_REMOTE=true`: instala os hooks do git, grava PATH e espelho de imagens e, se a sessão começou numa branch sem commit nem mudança, troca para a `hml`, tudo na hora; liga o `dockerd`, instala o gitleaks (`go install`, versão do `mise.toml`) e o Chromium do MCP do Playwright em segundo plano. Estado e log em `~/.local/share/tracknode-preparo/`. |
| CI | `.github/workflows/ci.yml`, `.github/dependabot.yml` | No push da `hml` (cada push roda até o fim, depois do deploy) e em PR para `hml`/`main` (promoção para a `main` e Dependabot); Gitleaks sempre, cada parte só se mudou (o back-end com golangci-lint e a conferência de que o código gerado por `make sqlc` está versionado; o front com oxlint), imagens do Coolify montadas quando mudam Dockerfile, nginx, dependências ou o compose; `CI ok` é o check do merge na `main` (decisão ci-por-parte). O Dependabot abre um PR por mês com as actions atualizadas. E2E e emulador ficam fora do Actions. |
| Testes do harness | `scripts/testa-hooks.sh` | Roda `scripts/testa-hooks.d/*.sh`; o job `harness` do CI o roda quando mudam `.claude/`, `.mcp.json`, `scripts/`, `docs/knowledge-graph.jsonl` ou o config do `pnpm tela`. |

## Instalar

- **Local:** `mise install` (ferramentas do `mise.toml`, inclusive `golangci-lint` e o `abigen` do `make bindings`) e `mise run hooks` (copia o pre-commit e o pre-push para `.git/hooks`). Mudou um hook do git: rode `mise run hooks` de novo.
- **Nuvem:** automático no início da sessão. Para rodar em primeiro plano: `bash scripts/preparo-nuvem.sh --agora`. Node e pnpm vêm da imagem (o pnpm troca sozinho para a versão do `packageManager`). O `forge` não é instalado: para mexer em `contracts/` na nuvem, instale o Foundry da versão do `mise.toml` à mão.
- **`forge-std`:** é um submódulo fixado num commit (`contracts/lib/forge-std`), não uma cópia no repositório. `make contracts-test` e `make bindings` o baixam na primeira vez (`make forge-std`); o job `contracts` do CI faz o checkout com submódulos. Atualizar: `git -C contracts/lib/forge-std checkout <commit>` e versionar o novo ponteiro.

## MCPs

O `.mcp.json` é versionado (Playwright, Open-Pencil e o knowledge-graph das decisões) e vale em qualquer clone, worktree ou sessão na nuvem; o `settings.json` já aprova os servidores dele (vale depois de você confiar na pasta). Só entra servidor sem segredo. Para ver se estão conectados: `/mcp` dentro do Claude Code, ou `claude mcp list`.

| Servidor | O que precisa na sua máquina | Na nuvem |
|---|---|---|
| `playwright` | Node 20+ e um navegador instalado; abre uma janela visível (padrão: Google Chrome; outro navegador, com `--browser` no lançador). Versão fixa no `.mcp.json`, para não consultar o npm a cada partida. | Sem janela, com o Chromium que o preparo baixa do npm (`@sparticuz/chromium`, versão fixa no script; a rede recusa os downloads do Playwright e do Chrome). O lançador do `.mcp.json` só acrescenta isso com `CLAUDE_CODE_REMOTE=true`. Testado em 2026-12-20: abre página e tira captura. `pnpm tela` na nuvem não foi testado. |
| `knowledge-graph` | Node 24 (o do `mise.toml`). Um lançador em Node aponta o `@modelcontextprotocol/server-memory` para o `docs/knowledge-graph.jsonl` do clone aberto (pelo `CLAUDE_PROJECT_DIR`): o servidor resolve caminho relativo na pasta dele, não na do projeto. Cada mudança no grafo aparece no `git diff`. | Funciona igual (testado em 2026-12-20 com Node 22: lê e grava o grafo). Sem o MCP, o arquivo se lê com `grep`. |
| `open-pencil` | Node e o app OpenPencil aberto com um documento carregado: o servidor só conversa com o app. Versão fixa no `.mcp.json`, igual à do app e à do pacote global `@open-pencil/mcp` (é dele o servidor que o app abre): versões diferentes podem recusar a conexão. Atualizou o app: atualize os três juntos. | Não funciona (não há o app): veja "Telas na nuvem". |

Saídas do Playwright sem nome vão para `.playwright-mcp/` (padrão do pacote) e capturas de tela para `artifacts/screenshots/` (`AGENTS.md`); as duas pastas ficam fora do Git.

**Telas na nuvem.** Sessão na nuvem é para trabalho pontual e não tem o app do Open-Pencil. Antes de codificar tela nova ou mudada (`AGENTS.md`, "Telas e design"), ela publica um mockup em HTML como página privada do Claude, com os tokens de `frontend/src/shared/styles/tokens.css` e sem dado real, manda o link e só codifica depois do "aprovado". O mockup não entra no repositório. No local, o desenho continua no Open-Pencil.

O Coolify continua só local, porque leva URL e token. Uma vez por máquina, na raiz do clone, com `COOLIFY_MCP_URL` e `COOLIFY_TOKEN` no ambiente (as aspas simples guardam os nomes, não os valores):

```sh
claude mcp add-json -s local coolify '{"type":"http","url":"${COOLIFY_MCP_URL}","headers":{"Authorization":"Bearer ${COOLIFY_TOKEN}"}}'
```

O escopo local fica preso ao caminho da pasta: num worktree ou noutro clone, rode de novo. O Coolify é só leitura (`AGENTS.md`, "Segurança e segredos").

## Fluxo e ruleset

O trabalho vai direto na `hml`, no local e na nuvem (`AGENTS.md`, "Fluxo de branches"); a `main` só recebe a `hml` por PR. Ruleset recomendado no GitHub (Settings → Rules), configurado pelo responsável:

- **`main`:** exigir PR com o check `CI ok` verde; bloquear force push e remoção.
- **`hml`:** só bloquear force push e remoção. Exigir PR ou check na `hml` recusaria o push direto.

## Regras do harness

- Hook só avisa; a única recusa técnica é o `pre-push`. O resto é conduta, escrita uma vez no `AGENTS.md` ou no `CLAUDE.md`.
- Teste de harness confere comportamento, não texto de documento.
- O grafo (`docs/knowledge-graph.jsonl`) é reescrito inteiro pelo servidor a cada mudança, uma linha por entidade. Conflito de merge nele se resolve como em código; o grupo `15-grafo.sh` acusa linha quebrada, nome repetido e relação para entidade que não existe.
