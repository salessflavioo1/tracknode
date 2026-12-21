#!/usr/bin/env bash
# Preparo de sessões do Claude Code na nuvem (docs/harness.md). Fora da nuvem não faz nada.
# Chamado pelo SessionStart a cada início ou retomada:
#   - na hora: hooks do git, PATH/espelho de imagens da sessão (CLAUDE_ENV_FILE) e troca para a hml;
#   - em segundo plano: dockerd (bancos de teste), gitleaks (pre-commit) e o Chromium do MCP do Playwright.
# Cada passo confere se já está pronto; falha vira aviso no log; o script nunca falha a sessão.
# Node e pnpm vêm da imagem (o pnpm troca sozinho para a versão do packageManager). forge/solc não são
# instalados: para mexer em contracts/ na nuvem, veja docs/harness.md.
#
# Uso: bash scripts/preparo-nuvem.sh           (hook: parte rápida + resto em segundo plano)
#      bash scripts/preparo-nuvem.sh --agora   (tudo em primeiro plano, com resumo)
# PREPARO_NUVEM_FORCAR=1 roda fora da nuvem; PREPARO_NUVEM_SEM_FUNDO=1 faz só a parte rápida (testes).
set -uo pipefail

if [ "${CLAUDE_CODE_REMOTE:-}" != "true" ] && [ "${PREPARO_NUVEM_FORCAR:-}" != "1" ]; then
  exit 0
fi

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="$HOME/.local/bin"
DADOS="${XDG_DATA_HOME:-$HOME/.local/share}/tracknode-preparo"
LOG="$DADOS/preparo.log"
mkdir -p "$BIN" "$DADOS" 2>/dev/null || true
export PATH="$BIN:$PATH"

hooks_git() {  # o mesmo que a tarefa "hooks" do mise.toml
  local d
  d=$(git -C "$RAIZ" rev-parse --git-path hooks 2>/dev/null) || return 1
  [[ "$d" = /* ]] || d="$RAIZ/$d"
  cmp -s "$RAIZ/scripts/hooks/pre-commit" "$d/pre-commit" && cmp -s "$RAIZ/scripts/hooks/pre-push" "$d/pre-push" && return 0
  mkdir -p "$d" && cp "$RAIZ/scripts/hooks/pre-commit" "$RAIZ/scripts/hooks/pre-push" "$d/" &&
    chmod +x "$d/pre-commit" "$d/pre-push"
}

variaveis_sessao() {
  [ -n "${CLAUDE_ENV_FILE:-}" ] || return 0
  {
    echo "export PATH=\"$BIN:\$PATH\""
    # Espelho das imagens dos bancos de teste (docs/arquitetura.md), quando o compose o aceita.
    if grep -q 'TEST_DB_IMAGE_PREFIX' "$RAIZ/docker-compose.test.yml" 2>/dev/null; then
      echo 'export TEST_DB_IMAGE_PREFIX="${TEST_DB_IMAGE_PREFIX:-mirror.gcr.io/library/}"'
    fi
  } >> "$CLAUDE_ENV_FILE"
}

# A nuvem trabalha direto na hml (AGENTS.md, "Fluxo de branches"), mas a sessão começa numa branch criada pelo
# ambiente. Sem commit próprio nem mudança nela, troca para a hml; com trabalho, não mexe (o SessionStart avisa).
vai_para_hml() {
  local ramo
  ramo=$(git -C "$RAIZ" branch --show-current 2>/dev/null) || return 0
  [ -n "$ramo" ] && [ "$ramo" != hml ] || return 0
  git -C "$RAIZ" rev-parse --verify -q 'origin/hml^{commit}' >/dev/null || git -C "$RAIZ" fetch -q origin hml || return 1
  [ -z "$(git -C "$RAIZ" status --porcelain)" ] || return 1
  git -C "$RAIZ" merge-base --is-ancestor HEAD origin/hml || return 1
  # A hml local, se existir, também não pode ter commit fora da origin/hml.
  if git -C "$RAIZ" rev-parse --verify -q 'refs/heads/hml' >/dev/null; then
    git -C "$RAIZ" merge-base --is-ancestor hml origin/hml || return 1
  fi
  git -C "$RAIZ" switch -q -C hml --track origin/hml || return 1
  echo "[PREPARO NUVEM] A sessao comecou na branch '$ramo', sem trabalho nela; troquei para a hml, onde o trabalho na nuvem acontece."
}

docker_ligado() {
  docker info >/dev/null 2>&1 && return 0
  command -v dockerd >/dev/null 2>&1 || { echo "dockerd não instalado"; return 1; }
  # 9>&-: o dockerd não herda a trava do preparo (senão a seguraria enquanto roda).
  nohup dockerd >"$DADOS/dockerd.log" 2>&1 9>&- &
  for _ in $(seq 1 30); do docker info >/dev/null 2>&1 && return 0; sleep 1; done
  echo "dockerd não respondeu em 30 s (ver $DADOS/dockerd.log)"; return 1
}

gitleaks_certo() {
  command -v gitleaks >/dev/null 2>&1 && return 0
  local v
  v=$(sed -n 's/^gitleaks *= *"\([^"]*\)".*/\1/p' "$RAIZ/mise.toml" | head -1)
  [ -n "$v" ] || { echo "gitleaks sem versão no mise.toml"; return 1; }
  command -v go >/dev/null 2>&1 || { echo "sem go para instalar o gitleaks"; return 1; }
  # Versão fixa: o go install confere o módulo no sumdb (sum.golang.org).
  GOBIN="$BIN" go install "github.com/zricethezav/gitleaks/v8@v$v" >/dev/null 2>&1 || { echo "go install gitleaks v$v falhou"; return 1; }
}

# Chromium sem janela para o MCP do Playwright (.mcp.json usa este caminho na nuvem). Vem do pacote npm
# @sparticuz/chromium, em versão fixa: a rede da nuvem recusa os sites de download do Playwright e do Chrome.
CHROMIUM_NPM="158.0.1"
navegador_playwright() {
  local dir="$DADOS/navegador"
  [ -x "$dir/chromium" ] && return 0
  command -v npm >/dev/null 2>&1 || { echo "sem npm para baixar o Chromium"; return 1; }
  mkdir -p "$dir/pacote" || return 1
  npm install --prefix "$dir/pacote" --no-audit --no-fund "@sparticuz/chromium@$CHROMIUM_NPM" >/dev/null 2>&1 ||
    { echo "npm install @sparticuz/chromium@$CHROMIUM_NPM falhou"; return 1; }
  # O pacote extrai o binário, as fontes e o SwiftShader em os.tmpdir(): TMPDIR o leva para $dir.
  (cd "$dir/pacote" && TMPDIR="$dir" node --input-type=module -e "await (await import('@sparticuz/chromium')).default.executablePath()") \
    >/dev/null 2>&1 || { echo "extrair o Chromium falhou"; return 1; }
  [ -x "$dir/chromium" ] || { echo "Chromium não ficou em $dir"; return 1; }
}

# Carregado com `source` (testes): só define as funções.
[ "${BASH_SOURCE[0]}" != "$0" ] && return 0

falhas=()
passo() {
  local nome=$1 msg; shift
  if msg=$("$@" 2>&1); then echo "ok     $nome"; else echo "AVISO  $nome: ${msg:-falhou}"; falhas+=("$nome"); fi
}
demorado() {
  echo "== preparo $(date -u +%FT%TZ)"
  passo docker docker_ligado
  passo gitleaks gitleaks_certo
  passo navegador navegador_playwright
  if [ ${#falhas[@]} -eq 0 ]; then echo pronto > "$DADOS/estado"; else echo "avisos: ${falhas[*]}" > "$DADOS/estado"; fi
  echo "== $(cat "$DADOS/estado")"
}

if [ "${1:-}" = "--agora" ] || [ "${1:-}" = "--fundo" ]; then
  [ "$1" = "--agora" ] && passo "hooks do git" hooks_git
  if command -v flock >/dev/null 2>&1; then
    exec 9>"$DADOS/lock"
    flock -n 9 || { echo "outro preparo em andamento (ver $LOG)"; exit 0; }
  fi
  demorado
  exit 0
fi

hooks_git >/dev/null 2>&1 || echo "[PREPARO NUVEM] AVISO: hooks do git não instalados; rode 'bash scripts/preparo-nuvem.sh --agora'."
variaveis_sessao >/dev/null 2>&1 || true
vai_para_hml 2>/dev/null || true
[ "${PREPARO_NUVEM_SEM_FUNDO:-}" = "1" ] && exit 0
echo preparando > "$DADOS/estado"
nohup setsid bash "$RAIZ/scripts/preparo-nuvem.sh" --fundo >>"$LOG" 2>&1 < /dev/null &
exit 0
