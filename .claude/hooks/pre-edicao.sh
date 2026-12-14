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
      console.log(JSON.stringify({ tool, filePath, cmd }));
    } catch {
      console.log(JSON.stringify({ tool: "", filePath: "", cmd: "" }));
    }
  });
' 2>/dev/null || echo '{"tool":"","filePath":"","cmd":""}')

TOOL=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.tool)')
FILE_PATH=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.filePath)')
CMD=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.cmd)')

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

# No PreToolUse, texto puro em stdout nao chega ao agente: o checklist precisa
# ir em JSON (hookSpecificOutput.additionalContext). Nao define permissionDecision,
# entao as regras de permissao continuam valendo.
node -e 'console.log(JSON.stringify({ hookSpecificOutput: { hookEventName: "PreToolUse", additionalContext: require("fs").readFileSync(0, "utf8") } }))' << EOF
[CHECKLIST PRE-EDICAO${LABEL:+ — $LABEL}]
1. Skill da tarefa carregada e docs/ + ADRs do modulo consultados?
2. Codigo de produto em contrato entre modulos, proof, migration ou repositorio multi-SGBD: passou pelo arquiteto-revisor? (CI, docs e harness: nao se aplica)
3. No escopo do pedido, editado so com Edit/Write, com docs/ atualizado se a mudanca for estrutural?
EOF
