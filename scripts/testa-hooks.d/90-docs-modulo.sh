# Grupo do testa-hooks.sh: trava de docs (ADR 0018). Edição num módulo é recusada até a sessão ler, com a
# ferramenta Read, o documento dele em docs/ (docs/arquitetura.md; migrations: docs/regras-operacionais.md).
# Módulo sem documento, TRACKNODE_DOCS_MODO=aviso ou sem session_id: só avisa. Depois da compactação, recusa
# de novo até nova leitura. Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
DC="$RAIZ/.claude/hooks/docs-modulo.sh"
S="$RAIZ/.claude/hooks/skills-dominio.sh"
export TRACKNODE_DOCS_DIR TRACKNODE_SKILLS_DIR
TRACKNODE_DOCS_DIR=$(mktemp -d); TRACKNODE_SKILLS_DIR=$(mktemp -d)
unset TRACKNODE_DOCS_MODO TRACKNODE_SKILL_MODO TRACKNODE_DESIGN_MODO
dc() {  # dc <nome> <condição> : registra ok/FALHA
  if eval "$2"; then echo "ok    [docs: $1]"; else echo "FALHA [docs: $1]"; falhas=$((falhas+1)); fi
}
# Skills já carregadas e Stitch sem chave (design só avisa), para isolar a regra dos docs.
skills() { for k in frontend-fsd go-idiomatico testes-pragmaticos arquitetura-modular; do
  printf '{"session_id":"%s","tool_name":"Skill","tool_input":{"skill":"%s"}}' "$1" "$k" | bash "$S" marca; done; }
edita() {  # edita <sessão> <caminho relativo> [VAR=valor...] : "RECUSOU: <motivo>" ou o additionalContext
  local s=$1 p=$2; shift 2
  printf '{"session_id":"%s","tool_name":"Edit","tool_input":{"file_path":"%s/%s"}}' "$s" "$RAIZ" "$p" |
    env STITCH_API_KEY= "$@" bash "$H" 2>/dev/null |
    node -e 'try { const o = JSON.parse(require("fs").readFileSync(0, "utf8")).hookSpecificOutput;
      if (o.permissionDecision === "deny") console.log("RECUSOU: " + o.permissionDecisionReason);
      else if (o.permissionDecision) console.log("DECISAO INESPERADA: " + o.permissionDecision);
      else console.log(o.additionalContext) } catch {}'
}
le() { printf '{"session_id":"%s","tool_name":"Read","tool_input":{"file_path":"%s"}}' "$1" "$2" | bash "$DC" marca; }
recusou() { printf '%s' "$1" | grep -q '^RECUSOU: \[DOCS DO MODULO\]'; }
passou() { ! printf '%s' "$1" | grep -qE '^(RECUSOU|DECISAO)' ; }  # sem recusa; o checklist pode faltar (ja visto neste arquivo e sessao), so ficam os avisos
aviso() { printf '%s' "$1" | grep -q '^\[DOCS DO MODULO\]'; }
for s in m1 m2 m3 m4 m5 m6; do skills $s; done
EV=backend/internal/event/service.go

c=$(edita m1 $EV)
dc "1a edicao em modulo sem ler o documento e recusada, citando o documento" 'recusou "$c" && printf "%s" "$c" | grep -q "docs/arquitetura.md" && printf "%s" "$c" | grep -q "modulo event"'
c=$(edita m1 $EV)
dc "2a tentativa tambem e recusada" 'recusou "$c"'
le m1 "$RAIZ/docs/api.md"
c=$(edita m1 $EV)
dc "ler outro documento nao conta" 'recusou "$c"'
le m1 "$RAIZ/AGENTS.md"
c=$(edita m1 $EV)
dc "ler arquivo fora de docs/ nao conta" 'recusou "$c"'
le m1 "$RAIZ/docs/arquitetura.md"
c=$(edita m1 $EV)
dc "depois de ler docs/arquitetura.md, passa sem aviso" 'passou "$c" && ! aviso "$c"'
ok=1
for p in backend/cmd/api/wire.go backend/internal/proof/service.go frontend/src/entities/product/api.ts \
  mobile/app/src/main/java/com/tracknode/app/data/Repo.kt contracts/src/ProofRegistry.sol backend/internal/platform/db/tx.go; do
  c=$(edita m1 "$p"); { passou "$c" && ! aviso "$c"; } || { ok=0; echo "  (recusou ou avisou: $p)"; }
done
dc "o mesmo documento vale para cmd/api, outros modulos, frontend, mobile, contracts e platform/db" '[ "$ok" = 1 ]'
c=$(edita m1 backend/db/migrations/postgres/0099_x.up.sql)
dc "migration pede docs/regras-operacionais.md" 'recusou "$c" && printf "%s" "$c" | grep -q "docs/regras-operacionais.md"'
le m1 docs/regras-operacionais.md
c=$(edita m1 backend/db/migrations/postgres/0099_x.up.sql)
dc "caminho relativo de docs/ tambem marca; depois a migration passa" 'passou "$c" && ! aviso "$c"'

ok=1
for p in frontend/src/pages/verify/ui/VerifyPage.tsx mobile/app/src/main/java/com/tracknode/app/ui/home/HomeScreen.kt \
  contracts/test/ProofRegistry.t.sol backend/internal/auth/handler_test.go backend/internal/platform/db/tx.go; do
  c=$(edita m2 "$p"); recusou "$c" || { ok=0; echo "  (nao recusou: $p)"; }
done
dc "frontend, tela do app, teste de contrato, teste Go e platform/db tambem entram" '[ "$ok" = 1 ]'

c=$(edita m3 backend/internal/modulonovo/service.go)
dc "modulo sem secao em docs/arquitetura.md so avisa" 'passou "$c" && aviso "$c" && printf "%s" "$c" | grep -q "modulonovo ainda nao tem documento"'
c=$(edita m3 backend/internal/platform/dbgen/pg/db.go)
dc "pacote da plataforma sem secao so avisa" 'passou "$c" && aviso "$c"'
ok=1
for p in docs/api.md AGENTS.md scripts/testa-hooks.sh .claude/hooks/pre-edicao.sh backend/go.mod frontend/package.json mobile/build.gradle.kts; do
  c=$(edita m3 "$p"); { passou "$c" && ! aviso "$c"; } || { ok=0; echo "  (recusou ou avisou: $p)"; }
done
dc "docs, harness e arquivos fora de modulo nao entram" '[ "$ok" = 1 ]'

c1=$(edita m4 $EV TRACKNODE_DOCS_MODO=aviso); c2=$(edita m4 $EV TRACKNODE_DOCS_MODO=aviso)
dc "TRACKNODE_DOCS_MODO=aviso nao recusa, so avisa, em toda tentativa" 'passou "$c1" && aviso "$c1" && passou "$c2" && aviso "$c2"'
c=$(printf '{"tool_name":"Edit","tool_input":{"file_path":"%s/%s"}}' "$RAIZ" "$EV" | STITCH_API_KEY= bash "$H" 2>/dev/null)
dc "sem session_id nao recusa, so avisa" '! printf "%s" "$c" | grep -q "\"deny\"" && printf "%s" "$c" | grep -q "DOCS DO MODULO"'

le m5 "$RAIZ/docs/arquitetura.md"
printf '{"session_id":"m5","source":"compact"}' | bash "$DC" limpa
c=$(edita m5 $EV)
dc "depois de compactar, recusa de novo ate ler outra vez" 'recusou "$c"'
le m5 "$RAIZ/docs/arquitetura.md"
c=$(edita m5 $EV)
dc "depois de compactar e ler, passa" 'passou "$c" && ! aviso "$c"'

# Sessão sem a skill: a skill recusa uma vez; depois, os docs recusam até a leitura; depois, passa.
c1=$(edita m7 $EV); c2=$(edita m7 $EV); le m7 "$RAIZ/docs/arquitetura.md"; c3=$(edita m7 $EV)
dc "sem a skill: recusa pela skill, depois pelos docs, depois passa (com aviso da skill)" 'printf "%s" "$c1" | grep -q "^RECUSOU: \[SKILL DO DOMINIO\]" && recusou "$c2" && passou "$c3" && ! aviso "$c3"'

le ../fora "$RAIZ/docs/arquitetura.md"; le m6 "$RAIZ/docs/nao-existe.md"
dc "so marca docs existentes, dentro da pasta de marcadores" '[ ! -e "$(dirname "$TRACKNODE_DOCS_DIR")/fora/leu.arquitetura" ] && [ ! -e "$TRACKNODE_DOCS_DIR/m6/leu.nao-existe" ] && [ -z "$(find "$TRACKNODE_DOCS_DIR" -name "leu.*" | grep -vE "/m[1-7]/|/fora/")" ]'
dc "settings.json liga PostToolUse Read e SessionStart compact ao docs-modulo.sh" 'RAIZ="$RAIZ" node -e "
  const h = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.claude/settings.json\", \"utf8\")).hooks;
  const liga = (ev, ok, cmd) => (h[ev] || []).some(e => ok(e.matcher || \"\") && e.hooks.some(k => k.command.includes(cmd)));
  process.exit(liga(\"PostToolUse\", m => new RegExp(\"^(\" + m + \")$\").test(\"Read\"), \"docs-modulo.sh marca\") &&
    liga(\"SessionStart\", m => m === \"compact\", \"docs-modulo.sh limpa\") ? 0 : 1)"'
rm -rf "$TRACKNODE_DOCS_DIR" "$TRACKNODE_SKILLS_DIR"
exit "$falhas"
