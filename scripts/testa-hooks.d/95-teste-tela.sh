# Grupo do testa-hooks.sh: teste de tela leve e plugins da nuvem (ADR 0020).
# - PR que leva código do frontend (frontend/src, fora testes unitários) recebe o pedido de rodar `pnpm tela`;
#   nunca recusa. Roda num repositório git temporário com cópia dos hooks.
# - O teste de tela existe, tem comando próprio e fica fora do CI.
# - Os plugins sincronizados que sempre falham na nuvem ficam desligados no settings.json.
# Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
export TRACKNODE_REVISAO_DIR TRACKNODE_REVISAO_MODO=aviso TRACKNODE_DOCS_MODO=aviso
TRACKNODE_REVISAO_DIR=$(mktemp -d)
T=$(mktemp -d)
tt() {  # tt <nome> <condição> : registra ok/FALHA
  if eval "$2"; then echo "ok    [tela: $1]"; else echo "FALHA [tela: $1]"; falhas=$((falhas+1)); fi
}
g() { git -C "$T" -c user.name=teste -c user.email=teste@exemplo.invalid "$@" >/dev/null 2>&1; }
mkdir -p "$T/.claude" "$T/frontend/src/pages/x" "$T/backend/internal/auth"
cp -r "$RAIZ/.claude/hooks" "$T/.claude/hooks"
HT="$T/.claude/hooks/pre-edicao.sh"
echo base > "$T/LEIAME"; g init -q -b hml; g add -A; g commit -qm base
ramo() {  # ramo <nome> <arquivo> : branch a partir da hml com um arquivo novo
  g checkout -q hml; g checkout -qb "$1"; mkdir -p "$T/$(dirname "$2")"; echo x > "$T/$2"; g add -A; g commit -qm "$1"
}
ramo front frontend/src/pages/x/X.tsx
ramo so-teste frontend/src/pages/x/X.test.tsx
ramo back backend/internal/auth/service.go
g checkout -q hml
roda() {
  node -e 'console.log(JSON.stringify({session_id: "t1", tool_name: "Bash", tool_input: {command: process.argv[1]}}))' "$1" |
    bash "$HT" 2>/dev/null |
    node -e 'let d=require("fs").readFileSync(0,"utf8"); if (!d.trim()) process.exit(0);
      try { const o = JSON.parse(d).hookSpecificOutput;
        if (o.permissionDecision) console.log("DECISAO: " + o.permissionDecision); else console.log(o.additionalContext) } catch { console.log("JSON INVALIDO") }'
}
pede() { printf '%s' "$1" | grep -q '^\[TESTE DE TELA\].*pnpm tela'; }
passou() { ! printf '%s' "$1" | grep -qE '^(DECISAO|JSON)' && printf '%s' "$1" | grep -q 'CHECKLIST PRE-EDICAO'; }

c=$(roda 'gh api repos/o/r/pulls -f head=front -f base=hml')
tt "PR com codigo do frontend pede pnpm tela, sem recusar" 'passou "$c" && pede "$c"'
c=$(roda 'gh pr create --base hml --head front')
tt "gh pr create --head tambem pede" 'passou "$c" && pede "$c"'
c=$(roda 'gh api repos/o/r/pulls -f head=so-teste -f base=hml')
tt "PR so com teste unitario do frontend nao pede" 'passou "$c" && ! pede "$c"'
c=$(roda 'gh api repos/o/r/pulls -f head=back -f base=hml')
tt "PR so de backend nao pede" 'passou "$c" && ! pede "$c"'
c=$(roda 'gh api repos/o/r/pulls -f head=nao-existe -f base=hml')
tt "head desconhecido nao pede nem recusa" '! pede "$c" && ! printf "%s" "$c" | grep -q "^DECISAO"'
g checkout -q front
c=$(roda 'git commit -m x')
tt "commit nao pede (o pedido e antes do PR)" 'passou "$c" && ! pede "$c"'
c=$(roda 'gh pr create --base hml')
tt "sem --head usa o HEAD local" 'passou "$c" && pede "$c"'

tt "pnpm tela roda o config proprio, com celular emulado e API simulada" '
  grep -q "\"tela\": \"playwright test -c playwright.tela.config.ts\"" "$RAIZ/frontend/package.json" &&
  grep -q "Pixel 7" "$RAIZ/frontend/playwright.tela.config.ts" && grep -q "page.route" "$RAIZ/frontend/tela/"*.spec.ts'
tt "o teste de tela fica fora do CI" '! grep -qE "pnpm (tela|e2e)|playwright" "$RAIZ/.github/workflows/"*.yml'
tt "settings.json desliga os plugins sincronizados que falham na nuvem" 'RAIZ="$RAIZ" node -e "
  const p = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.claude/settings.json\", \"utf8\")).enabledPlugins || {};
  process.exit(p[\"engineering@synced\"] === false && p[\"productivity@synced\"] === false ? 0 : 1)"'
rm -rf "$T" "$TRACKNODE_REVISAO_DIR"
exit "$falhas"
