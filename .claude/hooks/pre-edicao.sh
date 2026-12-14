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
  # Dispara o checklist apenas se o comando parecer escrever ou alterar arquivos. Sem lista de comandos
  # "de leitura" liberados antes: `cat > arquivo` ou `find -delete` começam como leitura e escrevem.
  # (2>&1 e redirecionamentos para /dev/null nao escrevem arquivos)
  if ! printf '%s' "$CMD" | sed -E 's#[0-9&]?>>? ?/dev/null##g; s#[0-9]?>&[0-9]##g' | grep -Eq '(>|>>|sed -i|perl -i|tee |mv |cp |rm |mkdir |chmod |touch |ln |truncate |-delete|python3? |node -e|git (rm|mv|checkout --|restore|clean|apply|am|commit|push))'; then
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
1. Skill correspondente carregada (.claude/skills/*)?
2. docs/arquitetura.md, docs/regras-operacionais.md e as ADRs (docs/adr/) consultados para o modulo afetado? (grafo local so se existir, como pista)
3. Se mexer em contratos, migrations, repositorios multi-SGBD ou decisao critica: acionou o subagente arquiteto-revisor e avaliou o Plan Mode?
4. Ao concluir mudanca estrutural: atualizar o documento em docs/ (e ADR se for decisao), seguir as regras de conduta do CLAUDE.md (o settings.json nao trava nada) e nao versionar segredos/IPs nem usar --no-verify.
5. Esta mudanca esta no escopo do pedido? (nada de remover testes/CI/hooks, criar deploy ou mexer no harness sem pedido; push direto na hml/main e merge so quando pedirem)
EOF
