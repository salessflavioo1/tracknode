# Grupo do testa-hooks.sh: aviso-push.sh, num clone temporário (com remoto) e cópia do hook. Só avisa antes de
# "git push", olhando os commits que ainda não estão no remoto, e nunca recusa; Bash sem "git push" sai sem
# abrir node nem git. Recebe RAIZ, H e P; sai com o nº de falhas.
falhas=0
ok() { if eval "$2"; then echo "ok    [aviso-push: $1]"; else echo "FALHA [aviso-push: $1]"; falhas=$((falhas+1)); fi; }
tmp=$(mktemp -d); T="$tmp/clone"
g() { git -C "$T" -c user.name=teste -c user.email=teste@exemplo.invalid -c core.hooksPath=/dev/null "$@" >/dev/null 2>&1; }
git init -q --bare -b hml "$tmp/remoto.git"; git clone -q "$tmp/remoto.git" "$T" 2>/dev/null
mkdir -p "$T/.claude"; cp -r "$RAIZ/.claude/hooks" "$T/.claude/hooks"; HT="$T/.claude/hooks/aviso-push.sh"
g switch -qc hml; g add -A; g commit -qm base; g push -q -u origin hml
local_com() {  # local_com <arquivo> : hml local = origin/hml + um commit com o arquivo
  g switch -q hml; g reset -q --hard origin/hml; mkdir -p "$T/$(dirname "$1")"; echo x > "$T/$1"; g add -A; g commit -qm "$1"
}
roda() {  # roda <comando Bash> : imprime o additionalContext, "RECUSA" ou "JSON INVALIDO"
  node -e 'console.log(JSON.stringify({session_id:"t1",tool_name:"Bash",tool_input:{command:process.argv[1]}}))' "$1" | bash "$HT" 2>/dev/null |
    node -e 'const d=require("fs").readFileSync(0,"utf8"); if (!d.trim()) process.exit(0);
      try { const o=JSON.parse(d).hookSpecificOutput; console.log(o.permissionDecision ? "RECUSA" : o.additionalContext) } catch { console.log("JSON INVALIDO") }'
}
tem() { printf '%s' "$1" | grep -q "$2"; }

local_com backend/db/migrations/postgres/0009_x.up.sql
for cmd in 'ls -la' 'git commit -m x' 'git status' 'gh pr create --base main --head hml' 'git commit -m "push"'; do
  c=$(roda "$cmd"); ok "sem git push, sem saida: $cmd" '[ -z "$c" ]'
done
fake=$(mktemp -d); printf '#!/bin/sh\nexit 99\n' > "$fake/node"; cp "$fake/node" "$fake/git"; chmod +x "$fake/node" "$fake/git"
c=$(printf '{"tool_name": "Bash", "tool_input": {"command": "ls"}}' | PATH="$fake:$PATH" bash "$HT" 2>/dev/null); rc=$?
ok "Bash sem git push nao chama node nem git" '[ "$rc" = 0 ] && [ -z "$c" ]'; rm -rf "$fake"

c=$(roda 'git push'); ok "push com migration lembra o revisor" 'tem "$c" "REVISAO DE ARQUITETURA" && tem "$c" "0009_x"'
c=$(roda 'cd backend && git push origin hml'); ok "git push depois de && tambem avisa" 'tem "$c" "REVISAO DE ARQUITETURA"'
c=$(roda "git -C $T push"); ok "git -C <pasta> push tambem avisa" 'tem "$c" "REVISAO DE ARQUITETURA"'
local_com backend/internal/auth/service.go; c=$(roda 'git push'); ok "push com autorizacao lembra o revisor" 'tem "$c" "REVISAO"'
local_com backend/internal/product/repository_pg.go; c=$(roda 'git push'); ok "push com repository lembra o revisor" 'tem "$c" "REVISAO"'
local_com backend/db/queries/postgres/product.sql; c=$(roda 'git push'); ok "push com query SQL lembra o revisor" 'tem "$c" "REVISAO"'
local_com backend/internal/auth/service_test.go; c=$(roda 'git push'); ok "push so com teste de auth nao lembra" '[ -z "$c" ]'
local_com frontend/src/pages/x/X.tsx; c=$(roda 'git push'); ok "push com frontend pede pnpm tela" 'tem "$c" "TESTE DE TELA" && ! tem "$c" REVISAO'
local_com frontend/src/pages/x/X.test.tsx; c=$(roda 'git push'); ok "push so com teste do frontend nao pede" '[ -z "$c" ]'
local_com docs/api.md; c=$(roda 'git push'); ok "push so de docs: nada" '[ -z "$c" ]'
g reset -q --hard origin/hml; c=$(roda 'git push'); ok "nada a enviar: nada" '[ -z "$c" ]'
g switch -q --no-track -c solta origin/hml; mkdir -p "$T/frontend/src"; echo x > "$T/frontend/src/a.ts"; g add -A; g commit -qm solta
c=$(roda 'git push -u origin solta'); ok "branch sem upstream compara com origin/hml" 'tem "$c" "TESTE DE TELA"'
local_com backend/cmd/api/main.go
c=$(node -e 'console.log(JSON.stringify({tool_name:"Bash",tool_input:{command:"git push"}}))' | bash "$HT")
ok "additionalContext em JSON valido" 'printf "%s" "$c" | node -e "JSON.parse(require(\"fs\").readFileSync(0,\"utf8\"))"'
ok "nunca recusa" '! grep -q permissionDecision "$HT"'
rm -rf "$tmp"
exit "$falhas"
