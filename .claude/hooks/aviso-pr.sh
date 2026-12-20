#!/usr/bin/env bash
# PreToolUse de Bash e *create_pull_request (docs/harness.md). Só avisa, nunca recusa, e só na abertura de PR:
#   - PR que leva migration, query ou repository (multi-SGBD), contrato entre módulos, proof, autorização ou o
#     contrato Solidity: lembra de
#     passar a versão final pelo arquiteto-revisor ([REVISAO DE ARQUITETURA]);
#   - PR que leva código do frontend: lembra do teste de tela leve ([TESTE DE TELA]).
# Bash que não tem "gh pr create" nem "gh api" sai na hora, sem abrir node.
set -uo pipefail

INPUT=$(cat)
if [[ $INPUT =~ \"tool_name\"[[:space:]]*:[[:space:]]*\"Bash\" ]] &&
  [[ $INPUT != *"gh pr create"* && $INPUT != *"gh api"* ]]; then
  exit 0
fi

# Um node lê o JSON e devolve os campos separados por NUL (o comando pode ter quebras de linha).
TOOL="" BASE="" HEAD="" CMD=""
{ IFS= read -r -d '' TOOL; IFS= read -r -d '' BASE; IFS= read -r -d '' HEAD; IFS= read -r -d '' CMD; } < <(
  printf '%s' "$INPUT" | node -e '
    let d = ""; process.stdin.on("data", c => d += c); process.stdin.on("end", () => {
      let j = {}; try { j = JSON.parse(d) } catch {}
      const ti = j.tool_input || {};
      process.stdout.write([j.tool_name, ti.base, ti.head, ti.command].map(v => String(v || "")).join("\0") + "\0");
    })' 2>/dev/null) || true

if [ "$TOOL" = "Bash" ]; then
  # Abertura de PR: gh pr create, ou gh api .../pulls com campos (listar ou comentar não conta).
  if ! printf '%s' "$CMD" | grep -Eq '(^|[;&|[:space:]])gh pr create' &&
    ! { printf '%s' "$CMD" | grep -Eq '(^|[;&|[:space:]])gh api ' &&
      printf '%s' "$CMD" | grep -Eq "repos/[^ ]+/pulls([ '\"?]|$)" &&
      printf '%s' "$CMD" | grep -Eq '(^| )(-f|-F|--field|--raw-field|--input|-X POST|--method POST)( |=|$)'; }; then
    exit 0
  fi
  # base= / head= (gh api -f) e --base / --head (gh pr create); só o argumento solto, não o texto do corpo.
  BASE=$(printf '%s' "$CMD" | grep -oE "(^|[ '\"])(base=|--base[ =])[^ '\"\`]+" | head -1 | sed -E "s/^[ '\"]?(base=|--base[ =])//" || true)
  HEAD=$(printf '%s' "$CMD" | grep -oE "(^|[ '\"])(head=|--head[ =])[^ '\"\`]+" | head -1 | sed -E "s/^[ '\"]?(head=|--head[ =])//" || true)
elif [[ $TOOL != *create_pull_request ]]; then
  exit 0
fi

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
g() { git -C "$RAIZ" "$@" 2>/dev/null; }
ref_de() {  # origin/<ramo> se existir, senão <ramo>
  local r
  for r in "origin/$1" "$1"; do g rev-parse --verify -q "$r^{commit}" >/dev/null && { echo "$r"; return 0; }; done
  return 1
}
HEAD=${HEAD##*:}  # "dono:ramo" vira "ramo"
bref=$(ref_de "${BASE:-hml}") || exit 0
if [ -z "$HEAD" ]; then href=HEAD; else href=$(ref_de "$HEAD") || exit 0; fi
ARQS=$(g diff --name-only --no-renames "$bref...$href" || true)

REVISAR=$(printf '%s\n' "$ARQS" | awk '
  /_test\.go$/ { next }
  /^backend\/db\/(migrations|queries)\// || /^backend\/internal\/[^\/]+\/repository_[^\/]*\.go$/ || /^backend\/cmd\/api\/.*\.go$/ || /^backend\/internal\/(proof|auth)\/.*\.go$/ || /^contracts\/src\// { print }' |
  head -5 | paste -sd, - | sed 's/,/, /g')
FRONT=$(printf '%s\n' "$ARQS" | awk '/^frontend\/src\// && !/\.test\.tsx?$/ { print; exit }')

AVISOS=""
[ -n "$REVISAR" ] && AVISOS+="[REVISAO DE ARQUITETURA] Este PR mexe em $REVISAR: confirme que o arquiteto-revisor revisou a versao final antes de abri-lo (CLAUDE.md).
"
[ -n "$FRONT" ] && AVISOS+="[TESTE DE TELA] Este PR mexe no frontend: rode pnpm tela na pasta frontend/ e diga o resultado ao responsavel.
"
[ -n "$AVISOS" ] || exit 0

AVISOS=${AVISOS//\\/\\\\}; AVISOS=${AVISOS//\"/\\\"}; AVISOS=${AVISOS//$'\n'/\\n}
printf '{"hookSpecificOutput":{"hookEventName":"PreToolUse","additionalContext":"%s"}}\n' "$AVISOS"
exit 0
