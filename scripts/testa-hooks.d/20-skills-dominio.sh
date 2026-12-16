# Grupo do testa-hooks.sh: skills por domínio (ADR 0012). A 1a edição de um arquivo do domínio de uma
# skill ainda não carregada é recusada uma vez, com o nome da skill; a próxima passa, com ou sem a skill
# (uma recusa por skill por sessão). Carregada a skill (PostToolUse da Skill ou "/skill" no prompt), nem
# recusa nem aviso. TRACKNODE_SKILL_MODO=aviso: só avisa no contexto, nunca recusa.
# Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
# A trava de docs (ADR 0018) tem grupo próprio (90); aqui fica em modo aviso, para isolar a regra das skills.
export TRACKNODE_DOCS_MODO=aviso
S="$RAIZ/.claude/hooks/skills-dominio.sh"
export TRACKNODE_SKILLS_DIR; TRACKNODE_SKILLS_DIR=$(mktemp -d)
sk() {  # sk <nome> <condição> : registra ok/FALHA
  if eval "$2"; then echo "ok    [skills: $1]"; else echo "FALHA [skills: $1]"; falhas=$((falhas+1)); fi
}
edita() {  # edita <sessão> <caminho relativo> : "RECUSOU: <motivo>" ou o additionalContext do pre-edicao.sh
  printf '{"session_id":"%s","tool_name":"Edit","tool_input":{"file_path":"%s/%s"}}' "$1" "$RAIZ" "$2" | bash "$H" 2>/dev/null |
    node -e 'try { const o = JSON.parse(require("fs").readFileSync(0, "utf8")).hookSpecificOutput;
      if (o.permissionDecision === "deny") console.log("RECUSOU: " + o.permissionDecisionReason);
      else if (o.permissionDecision) console.log("DECISAO INESPERADA: " + o.permissionDecision);
      else console.log(o.additionalContext) } catch {}'
}
recusou() { printf '%s' "$1" | grep -q "^RECUSOU: .*skill $2, que ainda nao foi carregada"; }
passou() { ! printf '%s' "$1" | grep -qE '^(RECUSOU|DECISAO)' ; }  # sem recusa; o checklist pode faltar (ja visto neste arquivo e sessao), so ficam os avisos
aviso() { printf '%s' "$1" | grep '^\[SKILL DO DOMINIO\]'; }
carrega() { printf '{"session_id":"%s","tool_name":"Skill","tool_input":{"skill":"%s"}}' "$1" "$2" | bash "$S" marca; }
c=$(edita s1 backend/internal/auth/handler.go)
sk "1a edicao em Go e recusada, dizendo para chamar go-idiomatico" 'recusou "$c" go-idiomatico'
c=$(edita s1 backend/internal/auth/handler.go)
sk "2a tentativa passa sem a skill, so com aviso" 'passou "$c" && aviso "$c" | grep -q go-idiomatico'
c=$(edita s1 backend/internal/event/service.go)
sk "nao recusa de novo em outro arquivo Go da sessao" 'passou "$c"'
carrega s1 go-idiomatico
c=$(edita s1 backend/internal/auth/handler.go)
sk "depois da Skill go-idiomatico, nem recusa nem aviso" 'passou "$c" && ! aviso "$c"'
c=$(edita s2 backend/internal/auth/handler.go)
sk "outra sessao e recusada uma vez tambem" 'recusou "$c" go-idiomatico'
c=$(edita s1 backend/internal/auth/service_test.go)
sk "teste Go recusa so por testes-pragmaticos (go-idiomatico ja carregada)" 'recusou "$c" testes-pragmaticos'
c=$(edita s1 frontend/src/app/App.tsx)
sk "TSX recusa por frontend-fsd" 'recusou "$c" frontend-fsd'
c=$(edita s1 backend/internal/proof/service.go)
sk "proof recusa por arquitetura-modular" 'recusou "$c" arquitetura-modular'
c=$(edita s1 backend/internal/modulo-novo/service.go)
sk "modulo novo: arquitetura-modular ja recusada, passa com aviso" 'passou "$c" && aviso "$c" | grep -q arquitetura-modular'
c=$(edita s1 docs/api.md)
sk "arquivo fora dos dominios nem recusa nem avisa" 'passou "$c" && ! aviso "$c"'
printf '{"session_id":"s3","prompt":"/frontend-fsd ajuste a tela"}' | bash "$S" marca
c=$(edita s3 frontend/src/app/App.tsx)
sk "/frontend-fsd no prompt conta como carregada" 'passou "$c" && ! aviso "$c"'
c=$(TRACKNODE_SKILL_MODO=aviso edita s4 backend/internal/auth/handler.go)
sk "TRACKNODE_SKILL_MODO=aviso nao recusa, so avisa" 'passou "$c" && aviso "$c" | grep -q go-idiomatico && [ ! -e "$TRACKNODE_SKILLS_DIR/s4/recusou.go-idiomatico" ]'
c=$(printf '{"tool_name":"Edit","tool_input":{"file_path":"%s/backend/x.go"}}' "$RAIZ" | bash "$H" 2>/dev/null)
sk "sem session_id nao recusa (nao teria onde gravar)" '! printf "%s" "$c" | grep -q permissionDecision && printf "%s" "$c" | grep -q "SKILL DO DOMINIO"'
carrega s1 ../../fora; carrega s1 nao-existe; printf '{"session_id":"../s1","tool_name":"Skill","tool_input":{"skill":"go-idiomatico"}}' | bash "$S" marca
sk "so marca skill do projeto, dentro da pasta de marcadores" '[ ! -e "$TRACKNODE_SKILLS_DIR/s1/nao-existe" ] && [ ! -e "$TRACKNODE_SKILLS_DIR/fora" ] && [ -z "$(find "$TRACKNODE_SKILLS_DIR" -type f | grep -vE "/s[1-4]/")" ]'
printf '{"session_id":"s1","source":"compact"}' | bash "$S" limpa
c=$(edita s1 backend/internal/auth/handler.go)
sk "depois de compactar, avisa de novo mas nao recusa outra vez" 'passou "$c" && aviso "$c" | grep -q go-idiomatico'
sk "a recusa nunca pede confirmacao (so deny, nunca ask)" '! grep -q "\"ask\"" "$H"'
sk "settings.json liga PostToolUse Skill, UserPromptSubmit e SessionStart compact" 'RAIZ="$RAIZ" node -e "
  const h = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.claude/settings.json\", \"utf8\")).hooks;
  const usa = (ev, m) => (h[ev] || []).some(e => (m === undefined || e.matcher === m) && e.hooks.some(k => k.command.includes(\"skills-dominio.sh\")));
  process.exit(usa(\"PostToolUse\", \"Skill\") && usa(\"UserPromptSubmit\") && usa(\"SessionStart\", \"compact\") ? 0 : 1)"'
rm -rf "$TRACKNODE_SKILLS_DIR"
exit "$falhas"
