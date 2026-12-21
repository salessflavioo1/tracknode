#!/usr/bin/env bash
# PreToolUse de Bash (docs/harness.md). Só avisa, nunca recusa, e só antes de um "git push": o push na hml
# publica no Coolify, então é a última hora de lembrar, olhando os commits que ainda não estão no remoto:
#   - migration, query ou repository (multi-SGBD), contrato entre módulos, proof, autorização ou o contrato
#     Solidity: passar a versão final pelo arquiteto-revisor ([REVISAO DE ARQUITETURA]);
#   - código do frontend: o teste de tela leve ([TESTE DE TELA]).
# Bash sem "git push" sai na hora, sem abrir node nem git.
set -uo pipefail

INPUT=$(cat)
[[ $INPUT =~ \"tool_name\"[[:space:]]*:[[:space:]]*\"Bash\" ]] || exit 0
# "git push" ou "git <opções> push" no comando (entre aspas do JSON ou depois de ; & |).
printf '%s' "$INPUT" | grep -Eq '(^|[;&|"[:space:]])git([[:space:]]+-[^;&|"]*)?[[:space:]]+push([[:space:]"]|$)' || exit 0

RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
g() { git -C "$RAIZ" "$@" 2>/dev/null; }
# Base: a branch remota que a atual acompanha; sem ela, origin/hml; sem nenhuma, não há o que comparar.
base=$(g rev-parse --abbrev-ref --symbolic-full-name '@{upstream}') || base=""
[ -n "$base" ] || { g rev-parse --verify -q 'origin/hml^{commit}' >/dev/null && base=origin/hml; } || exit 0
ARQS=$(g diff --name-only --no-renames "$base...HEAD" || true)

REVISAR=$(printf '%s\n' "$ARQS" | awk '
  /_test\.go$/ { next }
  /^backend\/db\/(migrations|queries)\// || /^backend\/internal\/[^\/]+\/repository_[^\/]*\.go$/ || /^backend\/cmd\/api\/.*\.go$/ || /^backend\/internal\/(proof|auth)\/.*\.go$/ || /^contracts\/src\// { print }' |
  head -5 | paste -sd, - | sed 's/,/, /g')
FRONT=$(printf '%s\n' "$ARQS" | awk '/^frontend\/src\// && !/\.test\.tsx?$/ { print; exit }')

AVISOS=""
[ -n "$REVISAR" ] && AVISOS+="[REVISAO DE ARQUITETURA] Este push leva $REVISAR e publica na hml: confirme que o arquiteto-revisor revisou a versao final antes de enviar (CLAUDE.md).
"
[ -n "$FRONT" ] && AVISOS+="[TESTE DE TELA] Este push mexe no frontend: rode pnpm tela na pasta frontend/ antes de enviar e diga o resultado ao responsavel.
"
[ -n "$AVISOS" ] || exit 0

AVISOS=${AVISOS//\\/\\\\}; AVISOS=${AVISOS//\"/\\\"}; AVISOS=${AVISOS//$'\n'/\\n}
printf '{"hookSpecificOutput":{"hookEventName":"PreToolUse","additionalContext":"%s"}}\n' "$AVISOS"
exit 0
