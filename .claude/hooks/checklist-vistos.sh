#!/usr/bin/env bash
# Checklist uma vez por arquivo e sessão (pre-edicao.sh). Este script só apaga a lista de arquivos já vistos
# da sessão, no SessionStart "compact": a compactação tira o checklist do contexto, então ele volta a aparecer.
# Nunca falha a sessão nem pede confirmação. Uso: checklist-vistos.sh limpa  (JSON do hook na entrada).
set -uo pipefail

BASE="${TRACKNODE_CHECKLIST_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/tracknode-checklist}"

case "${1:-}" in
  limpa)
    sessao=$(node -e '
      let d = "";
      process.stdin.on("data", c => d += c);
      process.stdin.on("end", () => {
        try { console.log(String(JSON.parse(d).session_id || "")); } catch { console.log(""); }
      });' 2>/dev/null) || exit 0
    sessao=$(printf '%s' "$sessao" | tr -cd 'A-Za-z0-9_-')
    [ -n "$sessao" ] || exit 0
    rm -f "$BASE/$sessao/vistos" 2>/dev/null
    exit 0 ;;
esac
exit 0
