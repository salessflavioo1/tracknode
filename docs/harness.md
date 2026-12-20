# Harness

Como o repositório prepara e confere o trabalho dos agentes. É o estado atual: mudou o harness, atualize esta página no mesmo PR (sem ADR).

## Peças

| Peça | Onde | O que faz |
|---|---|---|
| Regras | `AGENTS.md`, `CLAUDE.md` | Projeto no `AGENTS.md`; só o que é do Claude Code no `CLAUDE.md`. |
| Skills | `.claude/skills/` | Lista e escopo no `CLAUDE.md`. O Claude Code as carrega pela descrição. |
| Subagente | `.claude/agents/arquiteto-revisor.md` | Revisão de arquitetura (Opus, só leitura). Quando usar: `CLAUDE.md`. |
| Permissões | `.claude/settings.json` | Lista `allow` de leitura e testes, `acceptEdits`, sem `ask` nem `deny`. Plugins sincronizados que falham na nuvem ficam desligados. Ajustes locais em `.claude/settings.local.json` (fora do Git). |
| SessionStart | `.claude/hooks/protocolo-sessao.sh` | Na nuvem, chama o preparo. Depois só avisa (`[HARNESS — AVISOS]`): hooks do git ou gitleaks faltando, branch `main`. Nunca falha. |
| PreToolUse | `.claude/hooks/aviso-pr.sh` | Só na abertura de PR, só avisa: `[REVISAO DE ARQUITETURA]` se o PR leva migration, query ou `repository_*.go`, `cmd/api`, `proof`, `auth` ou `contracts/src`; `[TESTE DE TELA]` se leva `frontend/src`. Bash comum sai sem abrir `node`. |
| pre-commit | `scripts/hooks/pre-commit` | Gitleaks no que está staged, com o `.gitleaks.toml`. |
| pre-push | `scripts/hooks/pre-push` | Recusa push direto (ou remoção) de `hml` e `main`. |
| Preparo da nuvem | `scripts/preparo-nuvem.sh` | Só com `CLAUDE_CODE_REMOTE=true`: instala os hooks do git e grava PATH e espelho de imagens na hora; liga o `dockerd` e instala o gitleaks (`go install`, versão do `mise.toml`) em segundo plano. Estado e log em `~/.local/share/tracknode-preparo/`. |
| CI | `.github/workflows/ci.yml`, `cache.yml` | Só em PR para `hml`/`main`; Gitleaks sempre, cada parte só se mudou; `CI ok` é o check do merge (ADR 0009). `cache.yml` grava na `hml` os caches de Go e Gradle. Sem gatilho em outras branches (limite de minutos do plano gratuito); E2E e emulador ficam fora do Actions. |
| Testes do harness | `scripts/testa-hooks.sh` | Roda `scripts/testa-hooks.d/*.sh`; o job `harness` do CI o roda quando mudam `.claude/`, `.mcp.json`, `scripts/`, `docs/adr/` ou o config do `pnpm tela`. |

## Instalar

- **Local:** `mise install` (ferramentas do `mise.toml`) e `mise run hooks` (copia o pre-commit e o pre-push para `.git/hooks`). Mudou um hook do git: rode `mise run hooks` de novo.
- **Nuvem:** automático no início da sessão. Para rodar em primeiro plano: `bash scripts/preparo-nuvem.sh --agora`. Node e pnpm vêm da imagem (o pnpm troca sozinho para a versão do `packageManager`). O `forge` não é instalado: para mexer em `contracts/` na nuvem, instale o Foundry da versão do `mise.toml` à mão.

## MCPs

O `.mcp.json` é versionado e vale em qualquer clone, worktree ou sessão na nuvem; o `settings.json` já aprova os servidores dele (vale depois de você confiar na pasta). Só entra servidor sem segredo. Para ver se estão conectados: `/mcp` dentro do Claude Code, ou `claude mcp list`.

| Servidor | O que precisa na sua máquina | Na nuvem |
|---|---|---|
| `playwright` | Node 20+ e um navegador instalado; abre uma janela visível (`--browser` nos `args` escolhe chrome, msedge, firefox ou webkit). Versão fixa no `.mcp.json`, para não consultar o npm a cada partida. | Sem Chrome; use `pnpm tela`/`pnpm e2e`. |
| `open-pencil` | Node e o app OpenPencil aberto com um documento carregado: o servidor só conversa com o app. `@latest` acompanha as atualizações do app. | Não funciona (não há o app). |

O Coolify continua só local, porque leva URL e token. Uma vez por máquina, na raiz do clone, com `COOLIFY_MCP_URL` e `COOLIFY_TOKEN` no ambiente (as aspas simples guardam os nomes, não os valores):

```sh
claude mcp add-json -s local coolify '{"type":"http","url":"${COOLIFY_MCP_URL}","headers":{"Authorization":"Bearer ${COOLIFY_TOKEN}"}}'
```

O escopo local fica preso ao caminho da pasta: num worktree ou noutro clone, rode de novo. O Coolify é só leitura (`AGENTS.md`, "Segurança e segredos").

## Regras do harness

- Hook só avisa; a única recusa técnica é o `pre-push`. O resto é conduta, escrita uma vez no `AGENTS.md` ou no `CLAUDE.md`.
- Teste de harness confere comportamento, não texto de documento.
- O índice de ADRs usa `merge=union` no `.gitattributes`: duas linhas novas se juntam sem conflito. Depois de um merge, confira se nenhuma linha ficou duplicada (o grupo `15-adr-indice.sh` acusa).
