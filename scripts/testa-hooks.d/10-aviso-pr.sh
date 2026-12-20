# Grupo do testa-hooks.sh: aviso-pr.sh, num repositório git temporário com cópia do hook. Só avisa na abertura
# de PR, nunca recusa; Bash comum sai sem abrir node. Recebe RAIZ, H e P; sai com o nº de falhas.
falhas=0
ok() { if eval "$2"; then echo "ok    [aviso-pr: $1]"; else echo "FALHA [aviso-pr: $1]"; falhas=$((falhas+1)); fi; }
T=$(mktemp -d)
g() { git -C "$T" -c user.name=teste -c user.email=teste@exemplo.invalid "$@" >/dev/null 2>&1; }
mkdir -p "$T/.claude"; cp -r "$RAIZ/.claude/hooks" "$T/.claude/hooks"; HT="$T/.claude/hooks/aviso-pr.sh"
echo base > "$T/LEIAME"; g init -q -b hml; g add -A; g commit -qm base
ramo() {  # ramo <nome> <arquivo> : branch a partir da hml com um arquivo novo
  g checkout -q hml; g checkout -qb "$1"; mkdir -p "$T/$(dirname "$2")"; echo x > "$T/$2"; g add -A; g commit -qm "$1"
}
ramo front frontend/src/pages/x/X.tsx
ramo so-teste frontend/src/pages/x/X.test.tsx
ramo migr backend/db/migrations/postgres/0009_x.up.sql
ramo auth backend/internal/auth/service.go
ramo repo backend/internal/product/repository_pg.go
ramo query backend/db/queries/postgres/product.sql
ramo repo-teste backend/internal/product/repository_integration_test.go
ramo auth-teste backend/internal/auth/service_test.go
ramo docs docs/api.md
g checkout -q hml
roda() {  # roda <comando Bash> : imprime o additionalContext, "RECUSA" ou "JSON INVALIDO"
  node -e 'console.log(JSON.stringify({session_id:"t1",tool_name:"Bash",tool_input:{command:process.argv[1]}}))' "$1" | bash "$HT" 2>/dev/null |
    node -e 'const d=require("fs").readFileSync(0,"utf8"); if (!d.trim()) process.exit(0);
      try { const o=JSON.parse(d).hookSpecificOutput; console.log(o.permissionDecision ? "RECUSA" : o.additionalContext) } catch { console.log("JSON INVALIDO") }'
}
tem() { printf '%s' "$1" | grep -q "$2"; }

for cmd in 'ls -la' 'git commit -m x' 'git push origin hml' 'sed -i s/a/b/ x.go'; do
  c=$(roda "$cmd"); ok "Bash comum sem saida: $cmd" '[ -z "$c" ]'
done
fake=$(mktemp -d); printf '#!/bin/sh\nexit 99\n' > "$fake/node"; chmod +x "$fake/node"
c=$(printf '{"tool_name": "Bash", "tool_input": {"command": "ls"}}' | PATH="$fake:$PATH" bash "$HT" 2>/dev/null); rc=$?
ok "Bash comum nao chama node" '[ "$rc" = 0 ] && [ -z "$c" ]'; rm -rf "$fake"

c=$(roda 'gh pr create --base hml --head migr'); ok "PR com migration lembra o revisor" 'tem "$c" "REVISAO DE ARQUITETURA"'
c=$(roda 'gh api repos/o/r/pulls -f head=auth -f base=hml'); ok "PR de autorizacao por gh api lembra o revisor" 'tem "$c" "REVISAO DE ARQUITETURA"'
c=$(roda 'gh pr create --base hml --head auth-teste'); ok "PR so com teste de auth nao lembra" '[ -z "$c" ]'
c=$(roda 'gh pr create --base hml --head repo'); ok "PR com repository lembra o revisor" 'tem "$c" "REVISAO DE ARQUITETURA"'
c=$(roda 'gh pr create --base hml --head query'); ok "PR com query SQL lembra o revisor" 'tem "$c" "REVISAO DE ARQUITETURA"'
c=$(roda 'gh pr create --base hml --head repo-teste'); ok "PR so com teste de repository nao lembra" '[ -z "$c" ]'
c=$(roda 'gh pr create --base hml --head front'); ok "PR com frontend pede pnpm tela" 'tem "$c" "TESTE DE TELA"'
c=$(roda 'gh pr create --base hml --head so-teste'); ok "PR so com teste unitario do frontend nao pede" '[ -z "$c" ]'
c=$(roda 'gh pr create --base hml --head docs'); ok "PR so de docs: nada" '[ -z "$c" ]'
c=$(roda 'gh api repos/o/r/pulls?state=open'); ok "listar PRs nao e abrir PR" '[ -z "$c" ]'
c=$(roda 'gh pr create --base hml --head nao-existe'); ok "head desconhecido: nada" '[ -z "$c" ]'
c=$(roda 'gh pr create --base hml --head dono:migr --body "head=front"'); ok "dono:ramo vira ramo e head= no corpo nao vale" 'tem "$c" "REVISAO" && ! tem "$c" "TELA"'
g checkout -q front
c=$(roda 'gh pr create --base hml'); ok "sem --head usa o HEAD local" 'tem "$c" "TESTE DE TELA"'
c=$(printf '{"tool_name":"mcp__github__create_pull_request","tool_input":{"base":"hml","head":"migr"}}' | bash "$HT")
ok "ferramenta MCP create_pull_request tambem avisa, em JSON valido" 'printf "%s" "$c" | node -e "JSON.parse(require(\"fs\").readFileSync(0,\"utf8\"))" && tem "$c" REVISAO'
ok "nunca recusa" '! grep -q permissionDecision "$HT"'
rm -rf "$T"
exit "$falhas"
