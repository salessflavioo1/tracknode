#!/usr/bin/env bash
# PreToolUse de Edit, Write, Bash e *create_pull_request. Harness enxuto (ADR 0025):
#   - commit ou PR que leva migration ou contrato entre módulos com conteúdo que o arquiteto-revisor não
#     revisou nesta sessão: recusa (ADR 0018 e 0019). TRACKNODE_REVISAO_MODO=aviso ou sem session_id: só avisa;
#   - PR que mexe em autorização ou no frontend: aviso (revisão de autorização; pnpm tela, ADR 0020);
#   - Edit/Write num arquivo do domínio de uma skill ainda não carregada: aviso, nunca recusa (ADR 0012/0025).
# Custo: um Bash que não é commit nem PR sai sem abrir node; os demais abrem um node só, para ler o JSON.
set -uo pipefail

INPUT=$(cat)
if [[ $INPUT =~ \"tool_name\"[[:space:]]*:[[:space:]]*\"Bash\" ]] &&
  [[ $INPUT != *commit* && $INPUT != *"gh pr create"* && $INPUT != *"gh api"* ]]; then
  exit 0
fi

# Um node lê o JSON e devolve os campos separados por NUL (o comando pode ter quebras de linha).
TOOL="" FILE_PATH="" SESSAO="" PR_BASE="" PR_HEAD="" CMD=""
{
  IFS= read -r -d '' TOOL; IFS= read -r -d '' FILE_PATH; IFS= read -r -d '' SESSAO
  IFS= read -r -d '' PR_BASE; IFS= read -r -d '' PR_HEAD; IFS= read -r -d '' CMD
} < <(printf '%s' "$INPUT" | node -e '
  let d = ""; process.stdin.on("data", c => d += c); process.stdin.on("end", () => {
    let j = {}; try { j = JSON.parse(d) } catch {}
    const ti = j.tool_input || {};
    const f = [j.tool_name, ti.file_path || ti.path, j.session_id, ti.base, ti.head, ti.command];
    process.stdout.write(f.map(v => String(v || "")).join("\0") + "\0");
  })' 2>/dev/null) || true

json_str() {  # texto -> string JSON
  local s=$1
  s=${s//\\/\\\\}; s=${s//\"/\\\"}; s=${s//$'\n'/\\n}; s=${s//$'\r'/\\r}; s=${s//$'\t'/\\t}
  printf '"%s"' "$s"
}
recusa() { printf '{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":%s}}\n' "$(json_str "$1")"; exit 0; }
avisa() { printf '{"hookSpecificOutput":{"hookEventName":"PreToolUse","additionalContext":%s}}\n' "$(json_str "$1")"; exit 0; }

DIR="$(dirname "${BASH_SOURCE[0]}")"

# Commit e abertura de PR (gh pr create, gh api .../pulls com campos, ferramenta MCP *create_pull_request).
COMMIT="" PR=""
if [ "$TOOL" = "Bash" ]; then
  printf '%s' "$CMD" | grep -Eq '(^|[;&|[:space:]])git( -C [^ ]+)? commit' && COMMIT=1
  if printf '%s' "$CMD" | grep -Eq '(^|[;&|[:space:]])gh pr create' ||
    { printf '%s' "$CMD" | grep -Eq '(^|[;&|[:space:]])gh api ' &&
      printf '%s' "$CMD" | grep -Eq "repos/[^ ]+/pulls([ '\"?]|$)" &&
      printf '%s' "$CMD" | grep -Eq '(^| )(-f|-F|--field|--raw-field|--input|-X POST|--method POST)( |=|$)'; }; then
    PR=1
    # base= / head= (gh api -f) e --base / --head (gh pr create). Os atalhos -B/-H ficam de fora: no gh api, -H
    # é cabeçalho HTTP. Só vale o argumento solto (início, espaço ou aspas antes), para não ler `head=` citado no corpo do PR.
    PR_BASE=$(printf '%s' "$CMD" | grep -oE "(^|[ '\"])(base=|--base[ =])[^ '\"\`]+" | head -1 | sed -E "s/^[ '\"]?(base=|--base[ =])//" || true)
    PR_HEAD=$(printf '%s' "$CMD" | grep -oE "(^|[ '\"])(head=|--head[ =])[^ '\"\`]+" | head -1 | sed -E "s/^[ '\"]?(head=|--head[ =])//" || true)
  fi
  [ -n "$COMMIT$PR" ] || exit 0
elif [[ $TOOL == *create_pull_request ]]; then
  PR=1
fi

AVISOS=""
if [ -n "$COMMIT$PR" ]; then
  RV="$DIR/revisao.sh"
  if [ -n "$PR" ]; then
    PEND=$(bash "$RV" pendentes "$SESSAO" pr "${PR_BASE:-hml}" "$PR_HEAD" 2>/dev/null || true)
  else
    PEND=$(bash "$RV" pendentes "$SESSAO" commit "$CMD" 2>/dev/null || true)
  fi
  if [ "${PEND:0:1}" = "?" ]; then
    AVISOS+="[REVISAO DE ARQUITETURA] Nao deu para listar os arquivos do PR (${PEND#? }): rode git fetch e confira se ele leva migration ou contrato entre modulos sem revisao.
"
  elif [ -n "$PEND" ]; then
    SENS=$(printf '%s\n' "$PEND" | head -5 | paste -sd, - | sed 's/,/, /g')
    if [ "${TRACKNODE_REVISAO_MODO:-}" != "aviso" ] && [ -n "$SESSAO" ]; then
      recusa "[REVISAO DE ARQUITETURA] Recusado: este commit ou PR leva migration ou contrato entre modulos ($SENS) com conteudo que o subagente arquiteto-revisor nao revisou nesta sessao (nunca revisado, ou mudou depois da revisao). A revisao vale so para o conteudo exato revisado. Rode-o (ferramenta Agent, subagent_type arquiteto-revisor) sobre a versao final; para PR de outra branch, faca checkout dela antes. Escape do responsavel: TRACKNODE_REVISAO_MODO=aviso (ADR 0018 e 0019)."
    fi
    AVISOS+="[REVISAO DE ARQUITETURA] Este commit ou PR leva migration ou contrato entre modulos ($SENS) com conteudo nao revisado pelo arquiteto-revisor nesta sessao (CLAUDE.md).
"
  fi
  if [ -n "$PR" ]; then
    # Autorizacao (backend/internal/auth, fora testes): so aviso, so no PR (CLAUDE.md).
    AUTH=$(bash "$RV" auth-pr "$SESSAO" "${PR_BASE:-hml}" "$PR_HEAD" 2>/dev/null | head -5 | paste -sd, - | sed 's/,/, /g' || true)
    [ -n "$AUTH" ] && AVISOS+="[REVISAO DE ARQUITETURA] Este PR mexe em autorizacao ($AUTH) com conteudo nao revisado pelo arquiteto-revisor nesta sessao: um erro ali abre ou fecha acesso para todos. Aviso, nao recusa (CLAUDE.md).
"
    # Teste de tela leve antes do PR que leva codigo do frontend (ADR 0020). Sem pipe ate o awk: com
    # pipefail, o SIGPIPE de quem escreve faria o teste falhar mesmo com o arquivo.
    ARQS_PR=$(bash "$RV" arquivos-pr "${PR_BASE:-hml}" "$PR_HEAD" 2>/dev/null || true)
    if printf '%s\n' "$ARQS_PR" | awk '/^frontend\/src\// && !/\.test\.tsx?$/ { achou = 1 } END { exit !achou }'; then
      AVISOS+="[TESTE DE TELA] Este PR mexe no frontend: antes de abri-lo, rode o teste de tela leve (pasta frontend/: pnpm tela; API simulada, celular emulado, fora do CI) e diga o resultado ao responsavel (ADR 0020).
"
    fi
  fi
elif [ -n "$FILE_PATH" ]; then
  # Skill do dominio ainda nao carregada: so aviso (ADR 0025). Arquivo fora do projeto nao e de dominio nenhum.
  FALTAM=$(bash "$DIR/skills-dominio.sh" faltam "$SESSAO" "$FILE_PATH" 2>/dev/null || true)
  if [ -n "$FALTAM" ]; then
    LISTA=$(printf '%s\n' "$FALTAM" | paste -sd, - | sed 's/,/, /g')
    AVISOS+="[SKILL DO DOMINIO] Antes de seguir editando, chame com a ferramenta Skill: $LISTA. Este arquivo e do dominio dela(s) e ela(s) ainda nao foi(ram) carregada(s) nesta sessao. O aviso some depois de carregar.
"
  fi
fi

[ -n "$AVISOS" ] && avisa "$AVISOS"
exit 0
