#!/usr/bin/env bash
# Trava de docs (ADR 0018): edição num módulo é recusada até a sessão ler, com a ferramenta Read, o documento
# dele em docs/. Módulo sem documento só recebe aviso.
# Este script nunca falha a sessão nem pede confirmação: só lê o JSON do hook e grava ou apaga marcas de
# leitura por session_id, fora do repositório. Quem recusa é o pre-edicao.sh.
#
#   marca            PostToolUse de Read: se o arquivo lido é um docs/*.md do projeto, grava que a sessão o leu.
#                    Não imprime nada.
#   limpa            SessionStart "compact": a compactação tira o documento do contexto; apaga as marcas de
#                    leitura, e as edições voltam a ser recusadas até uma nova leitura.
#   falta <sessão> <arquivo>   usado pelo pre-edicao.sh. Se o arquivo é de um módulo, imprime:
#                    "doc <docs/X.md> <módulo>" quando a sessão ainda não leu o documento do módulo;
#                    "sem <módulo>" quando o módulo não tem documento. Lido ou fora de módulo, não imprime nada.
set -uo pipefail

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BASE="${TRACKNODE_DOCS_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/tracknode-docs}"
ARQ="docs/arquitetura.md"

pasta_sessao() {
  local s
  s=$(printf '%s' "$1" | tr -cd 'A-Za-z0-9_-')
  [ -n "$s" ] && printf '%s/%s' "$BASE" "$s"
}

# O docs/arquitetura.md tem uma seção "### `<nome>`" por módulo do backend (e por pacote da plataforma).
tem_secao() { grep -Eq "^### .*\`$1\`" "$RAIZ/$ARQ" 2>/dev/null; }

# Módulo e documento de um caminho relativo à raiz (tabela no ADR 0018): imprime "<doc|-> <módulo>".
doc_de() {
  local p=$1 mod sub
  case "$p" in
    backend/db/migrations/*) echo "docs/regras-operacionais.md migrations" ;;
    backend/db/*) echo "$ARQ backend/db" ;;
    backend/cmd/api/*) echo "$ARQ cmd/api" ;;
    backend/internal/platform/*/*)
      sub=${p#backend/internal/platform/}; sub=${sub%%/*}
      if tem_secao "$sub"; then echo "$ARQ platform/$sub"; else echo "- platform/$sub"; fi ;;
    backend/internal/*/*)
      mod=${p#backend/internal/}; mod=${mod%%/*}
      if tem_secao "$mod"; then echo "$ARQ $mod"; else echo "- $mod"; fi ;;
    contracts/src/*|contracts/test/*|contracts/script/*) echo "$ARQ contracts" ;;
    frontend/src/*) echo "$ARQ frontend" ;;
    mobile/app/src/*) echo "$ARQ mobile" ;;
  esac
}

le_hook() {  # "sessão<TAB>arquivo lido"
  node -e '
    let d = "";
    process.stdin.on("data", c => d += c);
    process.stdin.on("end", () => {
      try { const j = JSON.parse(d); console.log((j.session_id || "") + "\t" + String((j.tool_input || {}).file_path || "")); }
      catch { console.log("\t"); }
    });' 2>/dev/null
}

case "${1:-}" in
  marca)
    IFS=$'\t' read -r sessao arq < <(le_hook) || exit 0
    arq=${arq#"$RAIZ"/}
    case "$arq" in docs/*.md) ;; *) exit 0 ;; esac
    nome=$(basename "$arq" .md | tr -cd 'A-Za-z0-9_-')
    [ -n "$nome" ] && [ -f "$RAIZ/$arq" ] || exit 0
    dir=$(pasta_sessao "${sessao:-}") || exit 0
    mkdir -p "$dir" 2>/dev/null && : > "$dir/leu.$nome" 2>/dev/null
    exit 0 ;;
  limpa)
    IFS=$'\t' read -r sessao _ < <(le_hook) || exit 0
    dir=$(pasta_sessao "${sessao:-}") || exit 0
    [ -d "$dir" ] && find "$dir" -maxdepth 1 -type f -name 'leu.*' -delete 2>/dev/null
    exit 0 ;;
  falta)
    sessao=${2:-}; arq=${3:-}
    [ -n "$arq" ] || exit 0
    arq=${arq#"$RAIZ"/}
    read -r doc mod < <(doc_de "$arq") || exit 0
    [ -n "${doc:-}" ] || exit 0
    if [ "$doc" = "-" ]; then echo "sem $mod"; exit 0; fi
    dir=$(pasta_sessao "$sessao") || dir=""
    [ -n "$dir" ] && [ -e "$dir/leu.$(basename "$doc" .md)" ] && exit 0
    echo "doc $doc $mod"
    exit 0 ;;
esac
exit 0
