#!/usr/bin/env bash
# Trava de revisão (ADR 0018, corrigida no ADR 0019): commit ou abertura de PR que leva migration ou contrato
# entre módulos só passa se o conteúdo exato de cada um desses arquivos foi revisado pelo subagente
# arquiteto-revisor nesta sessão. A marca guarda o hash git (blob) de cada arquivo sensível no momento da
# revisão; mudou depois, ou nunca foi revisado, a trava recusa de novo.
# Este script nunca falha a sessão nem pede confirmação: só lê o JSON do hook, grava a marca por session_id
# (fora do repositório) e lista arquivos. Quem recusa é o pre-edicao.sh.
#
#   marca            PostToolUse de Agent/Task com subagent_type arquiteto-revisor: acrescenta à marca da sessão
#                    o conteúdo atual (árvore de trabalho e índice) de todo arquivo sensível, e as remoções de
#                    arquivos sensíveis do HEAD. Não imprime nada.
#   pendentes <sessão> commit <comando>
#                    imprime os arquivos sensíveis que o commit leva com conteúdo não revisado. O commit leva os
#                    do índice e, se o comando também faz git add ou commit -a/--all, os alterados e os novos da
#                    árvore (na versão da árvore).
#   pendentes <sessão> pr <base> [head]
#                    o mesmo para o PR: diferença de <base>...<head> (origin/<ref> se existir, senão <ref>), na
#                    versão do head. Sem head, vale o HEAD local. "dono:ramo" vira "ramo". Sem base ou head
#                    conhecidos, imprime "? <motivo>" (não há como listar os arquivos).
set -uo pipefail

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BASE="${TRACKNODE_REVISAO_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/tracknode-revisao}"
g() { git -C "$RAIZ" "$@" 2>/dev/null; }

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
sensiveis() { while IFS= read -r p; do [ -n "$p" ] && e_sensivel "$p" && echo "$p"; done; }

# Autorização (perfis, guardas, checagem de autor): código do módulo auth, fora testes. Só o PR cobra a revisão
# e só avisa (modo auth-pr); commit nunca é recusado por isso. A marca guarda estes arquivos junto dos sensíveis.
e_autorizacao() {
  case "$1" in
    backend/internal/auth/*_test.go) return 1 ;;
    backend/internal/auth/*.go) return 0 ;;
  esac
  return 1
}
e_marcavel() { e_sensivel "$1" || e_autorizacao "$1"; }
marcaveis() { while IFS= read -r p; do [ -n "$p" ] && e_marcavel "$p" && echo "$p"; done; }

# "caminho<TAB>hash" da versão da árvore de trabalho (ou "deleted" se o arquivo não existe).
da_arvore() {
  local p
  while IFS= read -r p; do
    if [ -f "$RAIZ/$p" ]; then printf '%s\t%s\n' "$p" "$(g hash-object -- "$p")"; else printf '%s\tdeleted\n' "$p"; fi
  done
}

# Ref local que representa um ramo: origin/<ramo> se existir, senão <ramo>. Sem nenhum, falha.
ref_de() {
  local r
  for r in "origin/$1" "$1"; do g rev-parse --verify -q "$r^{commit}" >/dev/null && { echo "$r"; return 0; }; done
  return 1
}

# Conteúdo que o commit leva: "caminho<TAB>hash" dos sensíveis.
do_commit() {
  local cmd=$1 st p
  declare -A h=()
  while IFS=$'\t' read -r st p; do
    [ -n "${p:-}" ] && e_sensivel "$p" || continue
    if [ "$st" = D ]; then h[$p]=deleted; else h[$p]=$(g rev-parse ":$p"); fi
  done < <(g diff --cached --name-status --no-renames)
  if printf '%s' "$cmd" | grep -Eq '(^|[;&|[:space:]])git( -C [^ ]+)? add|commit( [^;&|]*)? (-[a-zA-Z]*a[a-zA-Z]*|--all)( |$)'; then
    while IFS=$'\t' read -r p st; do h[$p]=$st; done < <({ g diff --name-only --no-renames; g ls-files --others --exclude-standard; } | sensiveis | sort -u | da_arvore)
  fi
  for p in "${!h[@]}"; do printf '%s\t%s\n' "$p" "${h[$p]}"; done
}

# Conteúdo que o PR leva: "caminho<TAB>hash" dos sensíveis, na versão do head.
do_pr() {
  local base=$1 head=${2:-} bref href st p pred=${PRED:-e_sensivel}
  head=${head##*:}
  bref=$(ref_de "$base") || { echo "? base $base desconhecida"; return 0; }
  if [ -z "$head" ]; then href=HEAD; else href=$(ref_de "$head") || { echo "? head $head desconhecido"; return 0; }; fi
  while IFS=$'\t' read -r st p; do
    [ -n "${p:-}" ] && "$pred" "$p" || continue
    if [ "$st" = D ]; then printf '%s\tdeleted\n' "$p"; else printf '%s\t%s\n' "$p" "$(g rev-parse "$href:$p")"; fi
  done < <(g diff --name-status --no-renames "$bref...$href")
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
    mkdir -p "$dir" 2>/dev/null || exit 0
    {
      # Árvore de trabalho; os sensíveis do HEAD que sumiram da árvore entram como "deleted".
      { g ls-files; g ls-files --others --exclude-standard; g ls-tree -r --name-only HEAD; } | marcaveis | sort -u | da_arvore
      g ls-files -s | while read -r _ hash _ p; do e_marcavel "$p" && printf '%s\t%s\n' "$p" "$hash"; done
      if [ -f "$dir/revisado" ]; then cat "$dir/revisado"; fi
    } | sort -u > "$dir/revisado.novo" 2>/dev/null && mv "$dir/revisado.novo" "$dir/revisado"
    exit 0 ;;
  pendentes)
    sessao=${2:-}; modo=${3:-}
    case "$modo" in
      commit) itens=$(do_commit "${4:-}") ;;
      pr) itens=$(do_pr "${4:-hml}" "${5:-}") ;;
      *) exit 0 ;;
    esac
    [ -n "$itens" ] || exit 0
    if [ "${itens:0:1}" = "?" ]; then echo "$itens"; exit 0; fi
    dir=$(pasta_sessao "$sessao") || dir=""
    revisado=/dev/null
    [ -n "$dir" ] && [ -f "$dir/revisado" ] && revisado="$dir/revisado"
    printf '%s\n' "$itens" | grep -vFxf "$revisado" | cut -f1 | sort -u
    exit 0 ;;
  auth-pr)
    # Arquivos de autorização do PR (base...head) cujo conteúdo o arquiteto-revisor não revisou na sessão.
    # Só lista; quem usa (pre-edicao.sh) apenas avisa, nunca recusa. Base ou head desconhecidos: nada.
    itens=$(PRED=e_autorizacao do_pr "${3:-hml}" "${4:-}")
    [ -n "$itens" ] && [ "${itens:0:1}" != "?" ] || exit 0
    dir=$(pasta_sessao "${2:-}") || dir=""
    revisado=/dev/null
    [ -n "$dir" ] && [ -f "$dir/revisado" ] && revisado="$dir/revisado"
    printf '%s\n' "$itens" | grep -vFxf "$revisado" | cut -f1 | sort -u
    exit 0 ;;
  arquivos-pr)
    # Todos os arquivos da diferença base...head do PR, com a mesma resolução de refs da trava; usado pelo
    # aviso do teste de tela (ADR 0020). Base ou head desconhecidos: nada.
    head=${3:-}; head=${head##*:}
    bref=$(ref_de "${2:-hml}") || exit 0
    if [ -z "$head" ]; then href=HEAD; else href=$(ref_de "$head") || exit 0; fi
    g diff --name-only --no-renames "$bref...$href" || true
    exit 0 ;;
esac
exit 0
