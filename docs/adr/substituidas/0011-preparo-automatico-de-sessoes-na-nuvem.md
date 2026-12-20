# 0011. Preparo automático de sessões do Claude Code na nuvem

- Status: aprovada (pedido do responsável em 2026-12-14)
- Data: 2026-12-14

## Contexto
Cada sessão do Claude Code na nuvem começa num contêiner novo, e o contêiner pode ser recriado no meio da sessão. Nele faltavam os hooks do git (`mise run hooks`), o `gitleaks` (sem ele o pre-commit recusa todo commit), o `dockerd` ligado, Node 24 e pnpm 11.19 do `mise.toml` (a imagem traz Node 22 e pnpm 10) e o `forge` com o `solc`. O `mise install` não funciona lá: a rede do ambiente bloqueia `mise-versions.jdx.dev` e `mise-java.jdx.dev`, e o forge não baixa o `solc` de `binaries.soliditylang.org`. Tudo isso era feito à mão a cada sessão.

## Opções consideradas
1. **Continuar à mão.** Custo: tempo em toda sessão, e commits travados até alguém instalar o gitleaks.
2. **Setup script do ambiente na nuvem (configuração da conta).** Ganho: roda antes da sessão. Custo: fica fora do repositório, não é revisado em PR e não roda de novo quando o contêiner é recriado.
3. **Script versionado chamado pelo hook `SessionStart` que já existe**, ativo só na nuvem. Ganho: revisado em PR, roda no início e em toda retomada, e não muda nada no omarchy. Custo: o script é nosso e precisa de teste.

## Decisão
Opção 3: `scripts/preparo-nuvem.sh`, chamado por `.claude/hooks/protocolo-sessao.sh`.

- Só age com `CLAUDE_CODE_REMOTE=true` (variável que o Claude Code define na nuvem); fora dela sai sem fazer nada.
- Na hora: instala os hooks do git e grava em `CLAUDE_ENV_FILE` o `PATH` com `~/.local/bin` e, se o `docker-compose.test.yml` aceitar, `TEST_DB_IMAGE_PREFIX=mirror.gcr.io/library/`.
- Em segundo plano, com log e arquivo de estado em `~/.local/share/tracknode-preparo/`: liga o `dockerd`, deixa Node e pnpm nas versões do `mise.toml`, instala `gitleaks`, `forge` e o `solc` do `contracts/foundry.toml`. Tenta o `mise` quando a rede deixa e cai para fontes oficiais: nodejs.org com checksum, npm, releases do GitHub (Foundry e Solidity) e `go install` (gitleaks).
- Cada passo confere se já está pronto (idempotente) e falha vira aviso no log; o hook nunca falha a sessão.
- MCPs e `.mcp.json` ficam fora desta decisão.

## Consequências
- Sessão nova na nuvem fica pronta sozinha em cerca de um minuto; enquanto isso o protocolo avisa que o gitleaks está "em preparo".
- `scripts/testa-hooks.sh` cobre o script num repositório temporário (fora da nuvem não faz nada; na nuvem instala hooks, grava o `PATH` e só define o espelho quando o compose o aceita).
- Com a rede do ambiente liberando `mise-versions.jdx.dev`, `mise-java.jdx.dev`, `binaries.soliditylang.org` e `mirror.gcr.io`, o caminho do `mise` passa a valer e os desvios ficam como reserva. O caminho do `mise` não pôde ser testado enquanto a rede o bloqueia.
- Ferramentas instaladas pelo script valem só para o contêiner; a cada recriação o hook refaz o que faltar.
