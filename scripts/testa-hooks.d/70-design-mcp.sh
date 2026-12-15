# Grupo do testa-hooks.sh: MCP de design antes de editar tela (ADR 0016). Com STITCH_API_KEY, a 1a edição
# de tela numa sessão que não chamou mcp__stitch__* nem mcp__open-pencil__* é recusada uma vez; depois,
# só aviso. Sem a chave, ou com TRACKNODE_DESIGN_MODO=aviso, nunca recusa. Backend, contratos e testes não
# entram. Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
D="$RAIZ/.claude/hooks/design-mcp.sh"
S="$RAIZ/.claude/hooks/skills-dominio.sh"
export TRACKNODE_DESIGN_DIR TRACKNODE_SKILLS_DIR
TRACKNODE_DESIGN_DIR=$(mktemp -d); TRACKNODE_SKILLS_DIR=$(mktemp -d)
unset TRACKNODE_DESIGN_MODO TRACKNODE_SKILL_MODO
dm() {  # dm <nome> <condição> : registra ok/FALHA
  if eval "$2"; then echo "ok    [design: $1]"; else echo "FALHA [design: $1]"; falhas=$((falhas+1)); fi
}
# Skills já carregadas em todas as sessões do teste, para isolar a regra do design da regra das skills.
skills() { for k in frontend-fsd go-idiomatico testes-pragmaticos arquitetura-modular; do
  printf '{"session_id":"%s","tool_name":"Skill","tool_input":{"skill":"%s"}}' "$1" "$k" | bash "$S" marca; done; }
edita() {  # edita <sessão> <caminho relativo> [VAR=valor...] : "RECUSOU: <motivo>" ou o additionalContext
  local s=$1 p=$2; shift 2
  printf '{"session_id":"%s","tool_name":"Edit","tool_input":{"file_path":"%s/%s"}}' "$s" "$RAIZ" "$p" |
    env "$@" bash "$H" 2>/dev/null |
    node -e 'try { const o = JSON.parse(require("fs").readFileSync(0, "utf8")).hookSpecificOutput;
      if (o.permissionDecision === "deny") console.log("RECUSOU: " + o.permissionDecisionReason);
      else if (o.permissionDecision) console.log("DECISAO INESPERADA: " + o.permissionDecision);
      else console.log(o.additionalContext) } catch {}'
}
recusou() { printf '%s' "$1" | grep -q '^RECUSOU: \[MCP DE DESIGN\]'; }
passou() { ! printf '%s' "$1" | grep -qE '^(RECUSOU|DECISAO)' && printf '%s' "$1" | grep -q 'CHECKLIST PRE-EDICAO'; }
aviso() { printf '%s' "$1" | grep -q '^\[MCP DE DESIGN\]'; }
usa() { printf '{"session_id":"%s","tool_name":"%s","tool_input":{}}' "$1" "$2" | bash "$D" marca; }
COM=STITCH_API_KEY=ficticia
for s in d1 d2 d3 d4 d5 d6; do skills $s; done
c=$(edita d1 frontend/src/pages/verify/ui/VerifyPage.tsx $COM)
dm "1a edicao em pages com chave e recusada" 'recusou "$c"'
c=$(edita d1 frontend/src/pages/verify/ui/VerifyPage.tsx $COM)
dm "2a tentativa passa so com aviso" 'passou "$c" && aviso "$c"'
c=$(edita d1 frontend/src/widgets/x/ui/X.tsx $COM)
dm "nao recusa de novo em outro arquivo de tela da sessao" 'passou "$c" && aviso "$c"'
usa d1 mcp__stitch__list_projects
c=$(edita d1 frontend/src/pages/verify/ui/VerifyPage.tsx $COM)
dm "depois de mcp__stitch__*, nem recusa nem aviso" 'passou "$c" && ! aviso "$c"'
c=$(edita d2 mobile/app/src/main/java/com/tracknode/app/ui/home/HomeScreen.kt $COM)
dm "tela do app Android e recusada" 'recusou "$c"'
usa d3 mcp__open-pencil__get_document
c=$(edita d3 frontend/src/widgets/x/ui/X.tsx $COM)
dm "mcp__open-pencil__* tambem conta" 'passou "$c" && ! aviso "$c"'
c=$(edita d4 frontend/src/pages/verify/ui/VerifyPage.tsx STITCH_API_KEY=)
dm "sem STITCH_API_KEY so avisa, sem recusa nem marca" 'passou "$c" && aviso "$c" && printf "%s" "$c" | grep -q "STITCH_API_KEY ausente" && [ ! -e "$TRACKNODE_DESIGN_DIR/d4/recusou" ]'
c=$(edita d5 frontend/src/pages/verify/ui/VerifyPage.tsx $COM TRACKNODE_DESIGN_MODO=aviso)
dm "TRACKNODE_DESIGN_MODO=aviso nao recusa, so avisa" 'passou "$c" && aviso "$c" && [ ! -e "$TRACKNODE_DESIGN_DIR/d5/recusou" ]'
fora=1
for p in backend/internal/auth/handler.go contracts/src/ProofRegistry.sol frontend/src/pages/verify/ui/VerifyPage.test.tsx \
  frontend/src/entities/product/api.ts frontend/src/shared/ui/Button.tsx mobile/app/src/main/java/com/tracknode/app/ui/ViewModels.kt \
  mobile/app/src/main/java/com/tracknode/app/data/Repo.kt docs/api.md; do
  c=$(edita d6 "$p" $COM); { passou "$c" && ! aviso "$c"; } || { fora=0; echo "  (recusou ou avisou: $p)"; }
done
dm "backend, contratos, testes, entities, shared, ViewModels e docs nao entram" '[ "$fora" = 1 ]'
c=$(printf '{"tool_name":"Edit","tool_input":{"file_path":"%s/frontend/src/pages/x/ui/X.tsx"}}' "$RAIZ" | STITCH_API_KEY=ficticia bash "$H" 2>/dev/null)
dm "sem session_id nao recusa (nao teria onde gravar)" '! printf "%s" "$c" | grep -q "\"deny\"" && printf "%s" "$c" | grep -q "MCP DE DESIGN"'
usa d2 Bash; usa ../fora mcp__stitch__list_projects
dm "so marca ferramentas do Stitch/Open-Pencil, dentro da pasta de marcadores" '[ ! -e "$TRACKNODE_DESIGN_DIR/d2/usou" ] && [ -z "$(find "$TRACKNODE_DESIGN_DIR" -name usou | grep -vE "/d[1-6]/|/fora/")" ] && [ ! -e "$(dirname "$TRACKNODE_DESIGN_DIR")/fora/usou" ]'
printf '{"session_id":"d1","source":"compact"}' | bash "$D" limpa
c=$(edita d1 frontend/src/pages/verify/ui/VerifyPage.tsx $COM)
dm "depois de compactar, avisa de novo mas nao recusa outra vez" 'passou "$c" && aviso "$c"'
dm "settings.json liga PostToolUse dos MCPs de design e SessionStart compact" 'RAIZ="$RAIZ" node -e "
  const h = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.claude/settings.json\", \"utf8\")).hooks;
  const usa = (ev, ok) => (h[ev] || []).some(e => ok(e.matcher || \"\") && e.hooks.some(k => k.command.includes(\"design-mcp.sh\")));
  const r = m => [\"mcp__stitch__list_projects\", \"mcp__open-pencil__x\"].every(t => new RegExp(\"^(\" + m + \")$\").test(t));
  process.exit(usa(\"PostToolUse\", r) && usa(\"SessionStart\", m => m === \"compact\") ? 0 : 1)"'
rm -rf "$TRACKNODE_DESIGN_DIR" "$TRACKNODE_SKILLS_DIR"
exit "$falhas"
