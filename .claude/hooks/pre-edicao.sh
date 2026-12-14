#!/usr/bin/env bash
set -euo pipefail

INPUT=$(cat)
INFO=$(printf '%s' "$INPUT" | node -e '
  let d = "";
  process.stdin.on("data", c => d += c);
  process.stdin.on("end", () => {
    try {
      const j = JSON.parse(d);
      const tool = j.tool_name || "";
      const ti = j.tool_input || {};
      const filePath = ti.file_path || ti.path || "";
      const cmd = ti.command || "";
      const sessao = j.session_id || "";
      console.log(JSON.stringify({ tool, filePath, cmd, sessao }));
    } catch {
      console.log(JSON.stringify({ tool: "", filePath: "", cmd: "", sessao: "" }));
    }
  });
' 2>/dev/null || echo '{"tool":"","filePath":"","cmd":"","sessao":""}')

TOOL=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.tool)')
FILE_PATH=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.filePath)')
CMD=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.cmd)')
SESSAO=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.sessao)')

if [ "$TOOL" = "Bash" ]; then
  # No Bash o checklist só aparece no commit; Edit e Write sempre o recebem.
  if ! printf '%s' "$CMD" | grep -Eq '(^|[;&|[:space:]])git( -C [^ ]+)? commit'; then
    exit 0
  fi
fi

LABEL="$FILE_PATH"
if [ -z "$LABEL" ] && [ -n "$CMD" ]; then
  LABEL="Bash: $CMD"
fi

# Skills do dominio do arquivo ainda nao carregadas nesta sessao (ADR 0012). O aviso se
# repete a cada edicao do dominio ate a skill ser carregada; depois, some.
AVISO_SKILL=""
if [ -n "$FILE_PATH" ]; then
  FALTAM=$(bash "$(dirname "${BASH_SOURCE[0]}")/skills-dominio.sh" faltam "$SESSAO" "$FILE_PATH" 2>/dev/null | paste -sd, - | sed 's/,/, /g' || true)
  if [ -n "$FALTAM" ]; then
    AVISO_SKILL="[SKILL DO DOMINIO] Antes de seguir editando, chame com a ferramenta Skill: $FALTAM. Este arquivo e do dominio dela(s) e ela(s) ainda nao foi(ram) carregada(s) nesta sessao. O aviso some depois de carregar.
"
  fi
fi

# No PreToolUse, texto puro em stdout nao chega ao agente: o checklist precisa
# ir em JSON (hookSpecificOutput.additionalContext). Nao define permissionDecision,
# entao as regras de permissao continuam valendo.
node -e 'console.log(JSON.stringify({ hookSpecificOutput: { hookEventName: "PreToolUse", additionalContext: require("fs").readFileSync(0, "utf8") } }))' << EOF
${AVISO_SKILL}[CHECKLIST PRE-EDICAO${LABEL:+ — $LABEL}]
1. Skill da tarefa carregada e docs/ + ADRs do modulo consultados?
2. Codigo de produto em contrato entre modulos, proof, migration ou repositorio multi-SGBD: passou pelo arquiteto-revisor? (CI, docs e harness: nao se aplica)
3. No escopo do pedido, editado so com Edit/Write, com docs/ atualizado se a mudanca for estrutural?
EOF
