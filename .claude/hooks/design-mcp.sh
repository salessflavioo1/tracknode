#!/usr/bin/env bash
# MCP de design antes de editar tela (ADR 0016, corrigido no ADR 0017).
# Este script nunca falha a sessão nem pede confirmação: só lê o JSON do hook e grava ou apaga a marca de
# consulta por session_id, fora do repositório. Quem recusa a edição é o pre-edicao.sh: toda edição de tela,
# até a sessão consultar o MCP de design.
#
#   marca            PostToolUse de mcp__stitch__* ou mcp__open-pencil__*: grava que a sessão consultou o
#                    MCP de design. Não imprime nada.
#   limpa            SessionStart "compact": a compactação tira do contexto o que o MCP mostrou; apaga a marca
#                    de consulta, e as edições de tela voltam a ser recusadas até uma nova consulta.
#   falta <sessão> <arquivo>   usado pelo pre-edicao.sh: imprime "tela" se o arquivo é de tela e a sessão
#                    ainda não consultou o MCP de design.
set -uo pipefail

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BASE="${TRACKNODE_DESIGN_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/tracknode-design}"

pasta_sessao() {
  local s
  s=$(printf '%s' "$1" | tr -cd 'A-Za-z0-9_-')
  [ -n "$s" ] && printf '%s/%s' "$BASE" "$s"
}

# Arquivos de tela, por caminho relativo à raiz (tabela no ADR 0016). Testes, backend e contratos não entram.
e_tela() {
  case "$1" in
    *.test.ts|*.test.tsx|*/__tests__/*) return 1 ;;
    frontend/src/pages/*|frontend/src/widgets/*) return 0 ;;
    mobile/app/src/main/java/com/tracknode/app/ui/*ViewModel*.kt) return 1 ;;
    mobile/app/src/main/java/com/tracknode/app/ui/*.kt) return 0 ;;
  esac
  return 1
}

# Lê o JSON do hook na entrada e devolve "sessão<TAB>ferramenta".
le_hook() {
  node -e '
    let d = "";
    process.stdin.on("data", c => d += c);
    process.stdin.on("end", () => {
      try { const j = JSON.parse(d); console.log((j.session_id || "") + "\t" + (j.tool_name || "")); }
      catch { console.log("\t"); }
    });
  ' 2>/dev/null
}

case "${1:-}" in
  marca)
    IFS=$'\t' read -r sessao ferramenta < <(le_hook) || exit 0
    case "${ferramenta:-}" in mcp__stitch__*|mcp__open-pencil__*) ;; *) exit 0 ;; esac
    dir=$(pasta_sessao "${sessao:-}") || exit 0
    mkdir -p "$dir" 2>/dev/null && : > "$dir/usou" 2>/dev/null
    exit 0 ;;
  limpa)
    IFS=$'\t' read -r sessao _ < <(le_hook) || exit 0
    dir=$(pasta_sessao "${sessao:-}") || exit 0
    rm -f "$dir/usou" 2>/dev/null
    exit 0 ;;
  falta)
    sessao=${2:-}; arq=${3:-}
    [ -n "$arq" ] || exit 0
    arq=${arq#"$RAIZ"/}
    e_tela "$arq" || exit 0
    dir=$(pasta_sessao "$sessao") || dir=""
    [ -n "$dir" ] && [ -e "$dir/usou" ] && exit 0
    echo tela
    exit 0 ;;
esac
exit 0
