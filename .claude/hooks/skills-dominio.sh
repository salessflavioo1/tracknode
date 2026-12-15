#!/usr/bin/env bash
# Skills por domínio (ADR 0012): leva a sessão a carregar a skill do domínio do arquivo que ela edita.
# Este script nunca falha a sessão nem pede confirmação: só lê o JSON do hook e grava ou apaga marcadores
# por session_id, fora do repositório. Quem recusa a edição é o pre-edicao.sh (uma vez por skill por sessão).
#
#   marca            PostToolUse da ferramenta Skill e UserPromptSubmit ("/go-idiomatico"): grava a skill
#                    como carregada nesta sessão. Não imprime nada (no UserPromptSubmit, stdout iria ao contexto).
#   limpa            SessionStart "compact": a compactação tira o texto das skills do contexto; apaga as marcas
#                    de carregada (as de recusa ficam: a recusa é uma só por sessão).
#   faltam <sessão> <arquivo>   usado pelo pre-edicao.sh: imprime, uma por linha, as skills do domínio do
#                    arquivo ainda não carregadas nesta sessão.
#   recusa <sessão> <skill>...  usado pelo pre-edicao.sh: imprime as skills ainda não recusadas nesta sessão
#                    e grava que agora foram. Sem sessão, não imprime nada (sem marcador, não recusa).
set -uo pipefail

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BASE="${TRACKNODE_SKILLS_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/tracknode-skills}"

pasta_sessao() {
  local s
  s=$(printf '%s' "$1" | tr -cd 'A-Za-z0-9_-')
  [ -n "$s" ] && printf '%s/%s' "$BASE" "$s"
}

# Skills do domínio de um caminho relativo à raiz (a tabela está no ADR 0012 e no CLAUDE.md).
skills_de() {
  local p=$1 mod
  case "$p" in
    backend/*_test.go|frontend/src/*.test.ts|frontend/src/*.test.tsx|frontend/e2e/*|contracts/test/*)
      echo testes-pragmaticos ;;
  esac
  case "$p" in
    backend/*.go|backend/*.sql|backend/sqlc*.yaml) echo go-idiomatico ;;
    frontend/src/*.ts|frontend/src/*.tsx) echo frontend-fsd ;;
  esac
  case "$p" in
    backend/internal/proof/*|contracts/src/*) echo arquitetura-modular ;;
    backend/cmd/api/*_test.go) ;;
    backend/cmd/api/*.go) echo arquitetura-modular ;;
    backend/internal/*/*)
      # Módulo novo: pasta de domínio que ainda não existe.
      mod=${p#backend/internal/}; mod=${mod%%/*}
      [ -d "$RAIZ/backend/internal/$mod" ] || echo arquitetura-modular ;;
  esac
}

# Lê o JSON do hook na entrada e devolve "sessão<TAB>skill-ou-vazio".
le_hook() {
  node -e '
    let d = "";
    process.stdin.on("data", c => d += c);
    process.stdin.on("end", () => {
      try {
        const j = JSON.parse(d);
        let skill = "";
        if (j.tool_name === "Skill") skill = String((j.tool_input || {}).skill || "");
        else if (typeof j.prompt === "string") skill = (j.prompt.match(/^\s*\/([A-Za-z0-9:_-]+)/) || [])[1] || "";
        skill = skill.split(":").pop();
        console.log((j.session_id || "") + "\t" + skill);
      } catch { console.log("\t"); }
    });
  ' 2>/dev/null
}

case "${1:-}" in
  marca)
    IFS=$'\t' read -r sessao skill < <(le_hook) || exit 0
    dir=$(pasta_sessao "${sessao:-}") || exit 0
    # Só skills do projeto; o nome vira nome de arquivo, então só letras, dígitos e hífen.
    case "${skill:-}" in ''|*[!a-z0-9-]*) exit 0 ;; esac
    [ -f "$RAIZ/.claude/skills/$skill/SKILL.md" ] || exit 0
    mkdir -p "$dir" 2>/dev/null && : > "$dir/$skill" 2>/dev/null
    exit 0 ;;
  limpa)
    IFS=$'\t' read -r sessao _ < <(le_hook) || exit 0
    dir=$(pasta_sessao "${sessao:-}") || exit 0
    [ -d "$dir" ] && find "$dir" -maxdepth 1 -type f ! -name 'recusou.*' -delete 2>/dev/null
    exit 0 ;;
  recusa)
    dir=$(pasta_sessao "${2:-}") || exit 0
    shift 2
    mkdir -p "$dir" 2>/dev/null || exit 0
    for s in "$@"; do
      case "$s" in ''|*[!a-z0-9-]*) continue ;; esac
      [ -e "$dir/recusou.$s" ] && continue
      : > "$dir/recusou.$s" 2>/dev/null && echo "$s"
    done
    exit 0 ;;
  faltam)
    sessao=${2:-}; arq=${3:-}
    [ -n "$arq" ] || exit 0
    arq=${arq#"$RAIZ"/}
    dir=$(pasta_sessao "$sessao") || dir=""
    skills_de "$arq" | sort -u | while read -r s; do
      [ -n "$dir" ] && [ -e "$dir/$s" ] && continue
      echo "$s"
    done
    exit 0 ;;
esac
exit 0
