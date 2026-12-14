#!/usr/bin/env bash
# Preparo do ambiente em sessões do Claude Code na nuvem (ADR 0011). Fora da nuvem não faz nada.
#
# Chamado pelo hook SessionStart (.claude/hooks/protocolo-sessao.sh) a cada início ou retomada:
#   - parte rápida, na hora: hooks do git e variáveis da sessão (CLAUDE_ENV_FILE);
#   - parte demorada, em segundo plano: dockerd, Node e pnpm do mise.toml, gitleaks, forge e solc.
# Cada passo confere se já está pronto (idempotente). Usa o mise quando a rede deixa e cai para as
# fontes oficiais (nodejs.org com checksum, npm, releases do GitHub, go install) quando não deixa.
# Falha de um passo vira aviso no log; o script nunca falha a sessão.
#
# Uso: bash scripts/preparo-nuvem.sh           (hook: parte rápida + dispara o resto em segundo plano)
#      bash scripts/preparo-nuvem.sh --agora   (hooks do git e parte demorada em primeiro plano, com resumo)
#      (--fundo é o modo interno do processo em segundo plano)
# PREPARO_NUVEM_FORCAR=1 roda fora da nuvem (para teste).
set -uo pipefail

if [ "${CLAUDE_CODE_REMOTE:-}" != "true" ] && [ "${PREPARO_NUVEM_FORCAR:-}" != "1" ]; then
  exit 0
fi

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="$HOME/.local/bin"                                  # vem antes de /opt/node22/bin no PATH da nuvem
DADOS="${XDG_DATA_HOME:-$HOME/.local/share}/tracknode-preparo"
LOG="$DADOS/preparo.log"
mkdir -p "$BIN" "$DADOS" 2>/dev/null || true
export PATH="$BIN:$PATH"

# Versão pedida no mise.toml (node, pnpm, foundry, gitleaks) e no foundry.toml (solc_version).
versao_mise() { sed -n "s/^$1 *= *\"\([^\"]*\)\".*/\1/p" "$RAIZ/mise.toml" 2>/dev/null | head -1; }
versao_solc() { sed -n 's/^solc_version *= *"\([^"]*\)".*/\1/p' "$RAIZ/contracts/foundry.toml" 2>/dev/null | head -1; }
# Só confere se a conexão abre (qualquer status HTTP serve); o proxy da nuvem recusa host não liberado.
alcanca() { curl -s -o /dev/null --max-time 5 "https://$1/"; }
liga() { for b in "$@"; do [ -e "$b" ] && ln -sf "$b" "$BIN/$(basename "$b")"; done; }

# sha256 conhecido de cada download direto (versão fixa no mise.toml ou no foundry.toml).
# Mudou a versão: acrescente a linha nova; sem ela o download é recusado.
#   foundry: calculado sobre o release oficial no GitHub. solc: o mesmo publicado em
#   binaries.soliditylang.org/linux-amd64/list.json.
sha_de() {
  case "$1" in
    foundry_v1.5.1_linux_amd64.tar.gz) echo 73640b01bd9ed29fdb4965085099371f8cf0dbbec3e2086cf54564efc4dcfe88 ;;
    solc-static-linux-0.8.28)          echo 9a0fb7e0db2c0641dbae1c5cc645dc686820c83af516226abb1c0a2f76636f25 ;;
    *) return 1 ;;
  esac
}
# baixa_conferido <nome no sha_de> <url> <destino>: só grava o destino se o sha256 conferir.
baixa_conferido() {
  local sha
  sha=$(sha_de "$1") || { echo "sem sha256 conhecido para $1 (acrescente em sha_de)"; return 1; }
  curl -fsSL --max-time 300 -o "$3.tmp" "$2" || { rm -f "$3.tmp"; echo "download de $1 falhou"; return 1; }
  echo "$sha  $3.tmp" | sha256sum -c - >/dev/null 2>&1 || { rm -f "$3.tmp"; echo "checksum de $1 não confere"; return 1; }
  mv "$3.tmp" "$3"
}

# mise install de uma ferramenta e liga os binários em $BIN. Falha (rede, versão) devolve 1.
via_mise() {
  local tool=$1 dir
  command -v mise >/dev/null 2>&1 && alcanca mise-versions.jdx.dev || return 1
  (cd "$RAIZ" && timeout 300 mise install "$tool" >/dev/null 2>&1) || return 1
  dir=$(cd "$RAIZ" && mise where "$tool" 2>/dev/null) || return 1
  [ -d "$dir/bin" ] && dir="$dir/bin"
  for b in "$dir"/*; do [ -f "$b" ] && [ -x "$b" ] && liga "$b"; done
  return 0
}

# ---------------------------------------------------------------------------------------------------
# Parte rápida

hooks_git() {
  local d
  d=$(git -C "$RAIZ" rev-parse --git-path hooks 2>/dev/null) || return 1
  [[ "$d" = /* ]] || d="$RAIZ/$d"
  if cmp -s "$RAIZ/scripts/hooks/pre-commit" "$d/pre-commit" && cmp -s "$RAIZ/scripts/hooks/pre-push" "$d/pre-push"; then
    return 0
  fi
  if command -v mise >/dev/null 2>&1; then
    # A tarefa só copia arquivos; desliga a resolução das ferramentas, que precisa de rede.
    (cd "$RAIZ" && MISE_DISABLE_TOOLS="$(sed -n 's/^\([a-z][a-z0-9-]*\) *=.*/\1/p' mise.toml | paste -sd, -)" \
      mise run hooks >/dev/null 2>&1) && return 0
  fi
  # Sem mise: o mesmo que a tarefa "hooks" do mise.toml.
  mkdir -p "$d" && cp "$RAIZ/scripts/hooks/pre-commit" "$RAIZ/scripts/hooks/pre-push" "$d/" &&
    chmod +x "$d/pre-commit" "$d/pre-push"
}

variaveis_sessao() {
  [ -n "${CLAUDE_ENV_FILE:-}" ] || return 0
  {
    echo "export PATH=\"$BIN:\$PATH\""
    # Espelho das imagens dos bancos de teste (docs/regras-operacionais.md), quando o compose o aceita.
    if grep -q 'TEST_DB_IMAGE_PREFIX' "$RAIZ/docker-compose.test.yml" 2>/dev/null; then
      echo 'export TEST_DB_IMAGE_PREFIX="${TEST_DB_IMAGE_PREFIX:-mirror.gcr.io/library/}"'
    fi
  } >> "$CLAUDE_ENV_FILE"
}

# ---------------------------------------------------------------------------------------------------
# Parte demorada

docker_ligado() {
  docker info >/dev/null 2>&1 && return 0
  command -v dockerd >/dev/null 2>&1 || { echo "dockerd não instalado"; return 1; }
  # 9>&-: o dockerd (e o containerd que ele abre) não herda a trava do preparo; senão a seguraria
  # enquanto roda e toda execução seguinte sairia com "outro preparo em andamento".
  nohup dockerd >"$DADOS/dockerd.log" 2>&1 9>&- &
  for _ in $(seq 1 30); do docker info >/dev/null 2>&1 && return 0; sleep 1; done
  echo "dockerd não respondeu em 30 s (ver $DADOS/dockerd.log)"; return 1
}

node_certo() {
  local quer atual arq ver base
  quer=$(versao_mise node); [ -n "$quer" ] || return 0
  atual=$(node -v 2>/dev/null | sed 's/^v//')
  [[ "$atual" == "$quer" || "$atual" == "$quer".* ]] && return 0
  via_mise node && [[ "$(node -v 2>/dev/null)" == v"$quer"* ]] && return 0
  base="https://nodejs.org/dist/latest-v$quer.x"
  arq=$(curl -fsSL --max-time 30 "$base/SHASUMS256.txt" | grep -o "node-v$quer[0-9.]*-linux-x64.tar.gz" | head -1) ||
    { echo "nodejs.org inacessível"; return 1; }
  ver=${arq%-linux-x64.tar.gz}
  if [ ! -x "$DADOS/$ver-linux-x64/bin/node" ]; then
    (cd "$DADOS" && curl -fsSLO --max-time 300 "$base/$arq" &&
      curl -fsSL "$base/SHASUMS256.txt" | grep " $arq\$" | sha256sum -c - >/dev/null &&
      tar -xzf "$arq" && rm -f "$arq") || { echo "download ou checksum do $arq falhou"; return 1; }
  fi
  # Só liga se o binário roda nesta máquina (ex.: falta de biblioteca do sistema); um node quebrado
  # no $BIN esconderia o da imagem e derrubaria os hooks, que usam node.
  "$DADOS/$ver-linux-x64/bin/node" -v >/dev/null 2>&1 ||
    { echo "$ver baixado não executa: $("$DADOS/$ver-linux-x64/bin/node" -v 2>&1 | head -1)"; return 1; }
  liga "$DADOS/$ver-linux-x64/bin/"*
}

pnpm_certo() {
  local quer
  quer=$(versao_mise pnpm); [ -n "$quer" ] || return 0
  [ "$(pnpm -v 2>/dev/null)" = "$quer" ] && return 0
  via_mise pnpm && [ "$(pnpm -v 2>/dev/null)" = "$quer" ] && return 0
  # npm do Node certo instala no prefixo dele; o link em $BIN vence o pnpm da imagem.
  npm install -g "pnpm@$quer" >/dev/null 2>&1 || { echo "npm install pnpm@$quer falhou"; return 1; }
  liga "$(npm prefix -g)/bin/pnpm" "$(npm prefix -g)/bin/pnpx"
  [ "$(pnpm -v 2>/dev/null)" = "$quer" ] || { echo "pnpm $(pnpm -v 2>/dev/null) no PATH, quero $quer"; return 1; }
}

gitleaks_certo() {
  command -v gitleaks >/dev/null 2>&1 && return 0
  via_mise gitleaks && return 0
  local v
  v=$(versao_mise gitleaks); [ -n "$v" ] || { echo "gitleaks sem versão no mise.toml"; return 1; }
  command -v go >/dev/null 2>&1 || { echo "sem mise e sem go para instalar o gitleaks"; return 1; }
  # Versão fixa: o go install confere o módulo no sumdb (sum.golang.org).
  GOBIN="$BIN" go install "github.com/zricethezav/gitleaks/v8@v$v" >/dev/null 2>&1 || { echo "go install gitleaks v$v falhou"; return 1; }
}

forge_certo() {
  local v arq
  command -v forge >/dev/null 2>&1 && return 0
  via_mise foundry && command -v forge >/dev/null 2>&1 && return 0
  v=$(versao_mise foundry); [ -n "$v" ] || { echo "foundry sem versão no mise.toml"; return 1; }
  arq="foundry_v${v}_linux_amd64.tar.gz"
  mkdir -p "$DADOS/foundry" &&
    baixa_conferido "$arq" "https://github.com/foundry-rs/foundry/releases/download/v$v/$arq" "$DADOS/$arq" &&
    tar -xzf "$DADOS/$arq" -C "$DADOS/foundry" && rm -f "$DADOS/$arq" || return 1
  liga "$DADOS/foundry/"{forge,cast,anvil,chisel}
}

solc_certo() {
  local v dest
  v=$(versao_solc); [ -n "$v" ] || return 0
  dest="$HOME/.svm/$v/solc-$v"
  [ -x "$dest" ] && return 0
  # Com binaries.soliditylang.org liberado o forge baixa sozinho; sem ele, o release oficial no GitHub.
  alcanca binaries.soliditylang.org && return 0
  mkdir -p "$(dirname "$dest")" &&
    baixa_conferido "solc-static-linux-$v" "https://github.com/ethereum/solidity/releases/download/v$v/solc-static-linux" "$dest.baixado" &&
    chmod +x "$dest.baixado" && "$dest.baixado" --version >/dev/null && mv "$dest.baixado" "$dest" ||
    { rm -f "$dest.baixado"; echo "solc $v (release do GitHub) não instalado"; return 1; }
}

# ---------------------------------------------------------------------------------------------------

# Carregado com `source` (scripts/testa-hooks.sh): só define as funções.
[ "${BASH_SOURCE[0]}" != "$0" ] && return 0

falhas=()
passo() {
  local nome=$1 msg; shift
  if msg=$("$@" 2>&1); then
    echo "ok     $nome"
  else
    echo "AVISO  $nome: ${msg:-falhou}"
    falhas+=("$nome")
  fi
}

demorado() {
  echo "== preparo $(date -u +%FT%TZ)"
  passo "docker"          docker_ligado
  passo "node $(versao_mise node)"   node_certo
  passo "pnpm $(versao_mise pnpm)"   pnpm_certo
  passo "gitleaks"        gitleaks_certo
  passo "forge"           forge_certo
  passo "solc $(versao_solc)"        solc_certo
  if [ ${#falhas[@]} -eq 0 ]; then echo "pronto" > "$DADOS/estado"; else echo "avisos: ${falhas[*]}" > "$DADOS/estado"; fi
  echo "== $(cat "$DADOS/estado")"
}

if [ "${1:-}" = "--agora" ] || [ "${1:-}" = "--fundo" ]; then
  if [ "$1" = "--agora" ]; then
    passo "hooks do git" hooks_git
  fi
  if command -v flock >/dev/null 2>&1; then
    exec 9>"$DADOS/lock"
    flock -n 9 || { echo "outro preparo em andamento (ver $LOG)"; exit 0; }
  fi
  demorado
  exit 0
fi

# Modo hook: o essencial agora, o resto em segundo plano, uma linha no contexto do agente.
hooks_git >/dev/null 2>&1 || echo "[PREPARO NUVEM] AVISO: hooks do git não instalados; rode 'mise run hooks'."
variaveis_sessao >/dev/null 2>&1 || true
# PREPARO_NUVEM_SEM_FUNDO=1: só a parte rápida (usado por scripts/testa-hooks.sh).
[ "${PREPARO_NUVEM_SEM_FUNDO:-}" = "1" ] && { echo "[PREPARO NUVEM] parte rápida feita (sem segundo plano)."; exit 0; }
echo "preparando" > "$DADOS/estado"
nohup setsid bash "$RAIZ/scripts/preparo-nuvem.sh" --fundo >>"$LOG" 2>&1 < /dev/null &
echo "[PREPARO NUVEM] ferramentas (dockerd, Node/pnpm, gitleaks, forge/solc) em preparo em segundo plano; estado em $DADOS/estado, log em $LOG."
exit 0
