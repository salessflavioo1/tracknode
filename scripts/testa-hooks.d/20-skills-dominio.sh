# Grupo do testa-hooks.sh: skills por domínio (ADR 0012; só aviso desde a ADR 0025). Editar um arquivo do
# domínio de uma skill ainda não carregada traz um aviso com o nome dela, nunca uma recusa. Carregada a skill
# (PostToolUse da Skill ou "/skill" no prompt), o aviso some; a compactação o traz de volta.
# Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
S="$RAIZ/.claude/hooks/skills-dominio.sh"
export TRACKNODE_SKILLS_DIR; TRACKNODE_SKILLS_DIR=$(mktemp -d)
sk() {  # sk <nome> <condição> : registra ok/FALHA
  if eval "$2"; then echo "ok    [skills: $1]"; else echo "FALHA [skills: $1]"; falhas=$((falhas+1)); fi
}
edita() {  # edita <sessão> <caminho relativo> : "RECUSOU: ..." ou o additionalContext (vazio se nada)
  printf '{"session_id":"%s","tool_name":"Edit","tool_input":{"file_path":"%s/%s"}}' "$1" "$RAIZ" "$2" | bash "$H" 2>/dev/null |
    node -e 'const d = require("fs").readFileSync(0, "utf8"); if (!d.trim()) process.exit(0);
      try { const o = JSON.parse(d).hookSpecificOutput;
      if (o.permissionDecision) console.log("RECUSOU: " + o.permissionDecision);
      else console.log(o.additionalContext) } catch { console.log("JSON INVALIDO") }'
}
avisa() { printf '%s' "$1" | grep -q "^\[SKILL DO DOMINIO\].*$2" && ! printf '%s' "$1" | grep -qE '^(RECUSOU|JSON)'; }
nada() { [ -z "$1" ]; }
carrega() { printf '{"session_id":"%s","tool_name":"Skill","tool_input":{"skill":"%s"}}' "$1" "$2" | bash "$S" marca; }
c=$(edita s1 backend/internal/auth/handler.go)
sk "edicao em Go sem a skill avisa go-idiomatico, sem recusar" 'avisa "$c" go-idiomatico'
c=$(edita s1 backend/internal/auth/handler.go)
sk "a 2a edicao avisa de novo (nada de recusa uma vez)" 'avisa "$c" go-idiomatico'
carrega s1 go-idiomatico
c=$(edita s1 backend/internal/auth/handler.go)
sk "depois da Skill go-idiomatico, nada" 'nada "$c"'
c=$(edita s1 backend/internal/auth/service_test.go)
sk "teste Go avisa testes-pragmaticos" 'avisa "$c" testes-pragmaticos'
c=$(edita s1 frontend/src/app/App.tsx)
sk "TSX avisa frontend-fsd" 'avisa "$c" frontend-fsd'
c=$(edita s1 backend/internal/proof/service.go)
sk "proof avisa arquitetura-modular" 'avisa "$c" arquitetura-modular'
c=$(edita s1 backend/internal/modulo-novo/service.go)
sk "modulo novo avisa arquitetura-modular" 'avisa "$c" arquitetura-modular'
c=$(edita s1 docs/api.md)
sk "arquivo fora dos dominios: nada" 'nada "$c"'
printf '{"session_id":"s3","prompt":"/frontend-fsd ajuste a tela"}' | bash "$S" marca
c=$(edita s3 frontend/src/app/App.tsx)
sk "/frontend-fsd no prompt conta como carregada" 'nada "$c"'
carrega s1 ../../fora; carrega s1 nao-existe; printf '{"session_id":"../s1","tool_name":"Skill","tool_input":{"skill":"go-idiomatico"}}' | bash "$S" marca
sk "so marca skill do projeto, dentro da pasta de marcadores" '[ ! -e "$TRACKNODE_SKILLS_DIR/s1/nao-existe" ] && [ ! -e "$TRACKNODE_SKILLS_DIR/fora" ] && [ -z "$(find "$TRACKNODE_SKILLS_DIR" -type f | grep -vE "/s[1-4]/")" ]'
printf '{"session_id":"s1","source":"compact"}' | bash "$S" limpa
c=$(edita s1 backend/internal/auth/handler.go)
sk "depois de compactar, avisa de novo" 'avisa "$c" go-idiomatico'
sk "o hook nunca pede confirmacao (nunca ask)" '! grep -q "\"ask\"" "$H"'
sk "settings.json liga PostToolUse Skill, UserPromptSubmit e SessionStart compact" 'RAIZ="$RAIZ" node -e "
  const h = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.claude/settings.json\", \"utf8\")).hooks;
  const usa = (ev, m) => (h[ev] || []).some(e => (m === undefined || e.matcher === m) && e.hooks.some(k => k.command.includes(\"skills-dominio.sh\")));
  process.exit(usa(\"PostToolUse\", \"Skill\") && usa(\"UserPromptSubmit\") && usa(\"SessionStart\", \"compact\") ? 0 : 1)"'
sk "settings.json sem os hooks retirados (docs, design, checklist)" '! grep -qE "docs-modulo|design-mcp|checklist-vistos" "$RAIZ/.claude/settings.json"'
rm -rf "$TRACKNODE_SKILLS_DIR"
exit "$falhas"
