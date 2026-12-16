# Grupo do testa-hooks.sh: MCP de design antes de editar tela (ADR 0016 e 0017; só aviso por padrão desde o
# ADR 0020). Por padrão, edição de tela numa sessão que não chamou mcp__stitch__* nem mcp__open-pencil__* só
# recebe o aviso. Com TRACKNODE_DESIGN_MODO=trava e STITCH_API_KEY, ela é recusada até a sessão chamar um
# deles; sem a chave ou sem session_id, nunca recusa. Backend, contratos e testes não entram. Recebe RAIZ, H
# e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
D="$RAIZ/.claude/hooks/design-mcp.sh"
S="$RAIZ/.claude/hooks/skills-dominio.sh"
export TRACKNODE_DESIGN_DIR TRACKNODE_SKILLS_DIR
TRACKNODE_DESIGN_DIR=$(mktemp -d); TRACKNODE_SKILLS_DIR=$(mktemp -d)
unset TRACKNODE_DESIGN_MODO TRACKNODE_SKILL_MODO
# A trava de docs (ADR 0018) tem grupo próprio (90); aqui fica em modo aviso, para isolar a regra do design.
export TRACKNODE_DOCS_MODO=aviso
dm() {  # dm <nome> <condição> : registra ok/FALHA
  if eval "$2"; then echo "ok    [design: $1]"; else echo "FALHA [design: $1]"; falhas=$((falhas+1)); fi
}
# Skills já carregadas nas sessões d1 a d6, para isolar a regra do design da regra das skills.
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
passou() { ! printf '%s' "$1" | grep -qE '^(RECUSOU|DECISAO)' ; }  # sem recusa; o checklist pode faltar (ja visto neste arquivo e sessao), so ficam os avisos
aviso() { printf '%s' "$1" | grep -q '^\[MCP DE DESIGN\]'; }
usa() { printf '{"session_id":"%s","tool_name":"%s","tool_input":{}}' "$1" "$2" | bash "$D" marca; }
# Os casos de recusa ligam a trava (opt-in desde o ADR 0020); o padrão sem a variável está nos casos d8.
COM="STITCH_API_KEY=ficticia TRACKNODE_DESIGN_MODO=trava"
PAGE=frontend/src/pages/verify/ui/VerifyPage.tsx
WIDGET=frontend/src/widgets/x/ui/X.tsx
TELA_APP=mobile/app/src/main/java/com/tracknode/app/ui/home/HomeScreen.kt
for s in d1 d2 d3 d4 d5 d6 d8; do skills $s; done

# shellcheck disable=SC2086
c1=$(edita d8 $PAGE STITCH_API_KEY=ficticia); c2=$(edita d8 $TELA_APP STITCH_API_KEY=ficticia)
dm "padrao (sem TRACKNODE_DESIGN_MODO), mesmo com a chave: so avisa, em toda tentativa" 'passou "$c1" && aviso "$c1" && passou "$c2" && aviso "$c2"'
dm "o aviso lembra a aprovacao do desenho" 'printf "%s" "$c1" | grep -q "aprovado"'
usa d8 mcp__stitch__get_screen
c=$(edita d8 $PAGE STITCH_API_KEY=ficticia)
dm "padrao: depois de consultar o MCP, o aviso some" 'passou "$c" && ! aviso "$c"'

c=$(edita d1 $PAGE $COM)
dm "1a edicao em pages com chave e recusada" 'recusou "$c"'
c=$(edita d1 $PAGE $COM)
dm "2a tentativa no mesmo arquivo tambem e recusada" 'recusou "$c"'
c=$(edita d1 $WIDGET $COM)
dm "outro arquivo de tela da sessao tambem e recusado" 'recusou "$c"'
c=$(edita d1 $PAGE $COM)
dm "a recusa diz que se repete ate consultar o MCP" 'recusou "$c" && printf "%s" "$c" | grep -q "ate a sessao consultar" && ! printf "%s" "$c" | grep -q "nao se repete"'
usa d1 mcp__stitch__list_projects
c=$(edita d1 $PAGE $COM)
dm "depois de mcp__stitch__*, nem recusa nem aviso" 'passou "$c" && ! aviso "$c"'
c=$(edita d1 $WIDGET $COM)
dm "depois de mcp__stitch__*, outro arquivo de tela tambem passa" 'passou "$c" && ! aviso "$c"'

c=$(edita d2 $TELA_APP $COM)
dm "tela do app Android e recusada" 'recusou "$c"'
c=$(edita d2 $PAGE $COM)
dm "tela do frontend depois da do app tambem e recusada" 'recusou "$c"'
c=$(edita d2 $TELA_APP $COM)
dm "2a tentativa na tela do app tambem e recusada" 'recusou "$c"'

usa d3 mcp__open-pencil__get_document
c=$(edita d3 $WIDGET $COM)
dm "mcp__open-pencil__* tambem conta" 'passou "$c" && ! aviso "$c"'

c1=$(edita d4 $PAGE STITCH_API_KEY=); c2=$(edita d4 $PAGE STITCH_API_KEY=)
dm "sem STITCH_API_KEY so avisa, em toda tentativa" 'passou "$c1" && aviso "$c1" && passou "$c2" && aviso "$c2" && printf "%s" "$c2" | grep -q "STITCH_API_KEY ausente"'
c1=$(edita d5 $PAGE $COM TRACKNODE_DESIGN_MODO=aviso); c2=$(edita d5 $TELA_APP $COM TRACKNODE_DESIGN_MODO=aviso)
dm "TRACKNODE_DESIGN_MODO=aviso nao recusa, so avisa, em toda tentativa" 'passou "$c1" && aviso "$c1" && passou "$c2" && aviso "$c2"'

fora=1
for p in backend/internal/auth/handler.go contracts/src/ProofRegistry.sol frontend/src/pages/verify/ui/VerifyPage.test.tsx \
  frontend/src/entities/product/api.ts frontend/src/shared/ui/Button.tsx mobile/app/src/main/java/com/tracknode/app/ui/ViewModels.kt \
  mobile/app/src/main/java/com/tracknode/app/data/Repo.kt docs/api.md; do
  c=$(edita d6 "$p" $COM); { passou "$c" && ! aviso "$c"; } || { fora=0; echo "  (recusou ou avisou: $p)"; }
done
dm "backend, contratos, testes, entities, shared, ViewModels e docs nao entram" '[ "$fora" = 1 ]'

semsessao() { printf '{"tool_name":"Edit","tool_input":{"file_path":"%s/frontend/src/pages/x/ui/X.tsx"}}' "$RAIZ" | STITCH_API_KEY=ficticia bash "$H" 2>/dev/null; }
c1=$(semsessao); c2=$(semsessao)
dm "sem session_id nao recusa (nao teria como saber da consulta), so avisa" '! printf "%s%s" "$c1" "$c2" | grep -q "\"deny\"" && printf "%s" "$c2" | grep -q "MCP DE DESIGN"'

usa d2 Bash; usa ../fora mcp__stitch__list_projects
dm "so marca ferramentas do Stitch/Open-Pencil, dentro da pasta de marcadores" '[ ! -e "$TRACKNODE_DESIGN_DIR/d2/usou" ] && [ -z "$(find "$TRACKNODE_DESIGN_DIR" -name usou | grep -vE "/d[1-8]/|/fora/")" ] && [ ! -e "$(dirname "$TRACKNODE_DESIGN_DIR")/fora/usou" ]'
dm "nenhum marcador de recusa e gravado (a recusa nao depende de estado)" '[ -z "$(find "$TRACKNODE_DESIGN_DIR" -name "recusou*")" ]'

printf '{"session_id":"d1","source":"compact"}' | bash "$D" limpa
c=$(edita d1 $PAGE $COM)
dm "depois de compactar, recusa de novo ate consultar o MCP outra vez" 'recusou "$c"'
usa d1 mcp__stitch__get_screen
c=$(edita d1 $PAGE $COM)
dm "depois de compactar e consultar o MCP, passa" 'passou "$c" && ! aviso "$c"'

# Sessão sem a skill carregada: a skill recusa uma vez; depois, o design recusa até o MCP; depois, passa.
c1=$(edita d7 $PAGE $COM); c2=$(edita d7 $PAGE $COM); c3=$(edita d7 $PAGE $COM)
usa d7 mcp__stitch__list_screens
c4=$(edita d7 $PAGE $COM)
dm "sem a skill: recusa pela skill, depois pelo design ate o MCP, depois passa" 'printf "%s" "$c1" | grep -q "^RECUSOU: \[SKILL DO DOMINIO\]" && recusou "$c2" && recusou "$c3" && passou "$c4" && ! aviso "$c4"'

dm "settings.json liga PostToolUse dos MCPs de design e SessionStart compact" 'RAIZ="$RAIZ" node -e "
  const h = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.claude/settings.json\", \"utf8\")).hooks;
  const usa = (ev, ok) => (h[ev] || []).some(e => ok(e.matcher || \"\") && e.hooks.some(k => k.command.includes(\"design-mcp.sh\")));
  const r = m => [\"mcp__stitch__list_projects\", \"mcp__open-pencil__x\"].every(t => new RegExp(\"^(\" + m + \")$\").test(t));
  process.exit(usa(\"PostToolUse\", r) && usa(\"SessionStart\", m => m === \"compact\") ? 0 : 1)"'
rm -rf "$TRACKNODE_DESIGN_DIR" "$TRACKNODE_SKILLS_DIR"
exit "$falhas"
