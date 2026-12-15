#!/usr/bin/env bash
# Trava de revisão (ADR 0018): commit ou abertura de PR que mexe em migration ou em contrato entre módulos
# só passa depois de a sessão ter rodado o subagente arquiteto-revisor.
# Este script nunca falha a sessão nem pede confirmação: só lê o JSON do hook, grava a marca por session_id
# (fora do repositório) e lista arquivos. Quem recusa é o pre-edicao.sh.
#
#   marca            PostToolUse de Agent/Task: grava que a sessão rodou o arquiteto-revisor. Não imprime nada.
#   falta <sessão>   imprime "falta" se a sessão ainda não rodou o arquiteto-revisor.
#   sensiveis        lê caminhos relativos (um por linha) e imprime os que são migration ou contrato entre
#                    módulos.
#   do-commit <comando>       imprime os arquivos que o commit vai levar: os do índice e, se o comando também
#                    faz git add ou commit -a/--all, os alterados e os novos da árvore.
#   do-pr <base>     imprime os arquivos que o PR leva: diferença de origin/<base> (ou <base>) até HEAD.
#                    Sem base conhecida, sai com 1.
set -uo pipefail

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BASE="${TRACKNODE_REVISAO_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/tracknode-revisao}"

pasta_sessao() {
  local s
  s=$(printf '%s' "$1" | tr -cd 'A-Za-z0-9_-')
  [ -n "$s" ] && printf '%s/%s' "$BASE" "$s"
}

# Migration ou contrato entre módulos, por caminho relativo à raiz (tabela no ADR 0018). Toda porta entre
# módulos é ligada em backend/cmd/api (wire.go), então mudar uma porta obriga a mudar um arquivo de lá.
e_sensivel() {
  case "$1" in
    backend/db/migrations/*) return 0 ;;
    backend/cmd/api/*_test.go) return 1 ;;
    backend/cmd/api/*.go) return 0 ;;
  esac
  return 1
}

case "${1:-}" in
  marca)
    IFS=$'\t' read -r sessao tipo < <(node -e '
      let d = "";
      process.stdin.on("data", c => d += c);
      process.stdin.on("end", () => {
        try { const j = JSON.parse(d); console.log((j.session_id || "") + "\t" + String((j.tool_input || {}).subagent_type || "")); }
        catch { console.log("\t"); }
      });' 2>/dev/null) || exit 0
    [ "${tipo:-}" = "arquiteto-revisor" ] || exit 0
    dir=$(pasta_sessao "${sessao:-}") || exit 0
    mkdir -p "$dir" 2>/dev/null && : > "$dir/revisou" 2>/dev/null
    exit 0 ;;
  falta)
    dir=$(pasta_sessao "${2:-}") || { echo falta; exit 0; }
    [ -e "$dir/revisou" ] || echo falta
    exit 0 ;;
  sensiveis)
    while IFS= read -r p; do [ -n "$p" ] && e_sensivel "$p" && echo "$p"; done
    exit 0 ;;
  do-commit)
    cmd=${2:-}
    {
      git -C "$RAIZ" diff --cached --name-only 2>/dev/null
      if printf '%s' "$cmd" | grep -Eq '(^|[;&|[:space:]])git( -C [^ ]+)? add|commit( [^;&|]*)? (-[a-zA-Z]*a[a-zA-Z]*|--all)( |$)'; then
        git -C "$RAIZ" diff --name-only 2>/dev/null
        git -C "$RAIZ" ls-files --others --exclude-standard 2>/dev/null
      fi
    } | sort -u
    exit 0 ;;
  do-pr)
    base=${2:-hml}
    for ref in "origin/$base" "$base"; do
      if git -C "$RAIZ" rev-parse --verify -q "$ref" >/dev/null; then
        git -C "$RAIZ" diff --name-only "$ref...HEAD" 2>/dev/null
        exit 0
      fi
    done
    exit 1 ;;
esac
exit 0
