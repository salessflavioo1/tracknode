#!/usr/bin/env bash
# MCP de design antes de editar tela (ADR 0016), no modelo das skills por domínio (ADR 0012).
# Este script nunca falha a sessão nem pede confirmação: só lê o JSON do hook e grava ou apaga marcadores
# por session_id, fora do repositório. Quem recusa a edição é o pre-edicao.sh (uma vez por sessão).
#
#   marca            PostToolUse de mcp__stitch__* ou mcp__open-pencil__*: grava que a sessão consultou o
#                    MCP de design. Não imprime nada.
#   limpa            SessionStart "compact": a compactação tira do contexto o que o MCP mostrou; apaga a marca
#                    de uso (a de recusa fica: a recusa é uma só por sessão).
#   falta <sessão> <arquivo>   usado pelo pre-edicao.sh: imprime "tela" se o arquivo é de tela e a sessão
#                    ainda não consultou o MCP de design.
#   recusa <sessão>  usado pelo pre-edicao.sh: imprime "recusa" se ainda não houve recusa nesta sessão e grava
#                    que agora houve. Sem sessão, não imprime nada (sem marcador, não recusa).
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
  recusa)
    dir=$(pasta_sessao "${2:-}") || exit 0
    mkdir -p "$dir" 2>/dev/null || exit 0
    [ -e "$dir/recusou" ] && exit 0
    : > "$dir/recusou" 2>/dev/null && echo recusa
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
