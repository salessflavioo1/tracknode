# Grupo do testa-hooks.sh: o pre-edicao.sh enxuto (ADR 0025). Sem checklist; nunca recusa fora da trava de
# revisão (grupo 80); Bash que não é commit nem PR sai sem nada e sem abrir node. Recebe RAIZ, H e P do
# testa-hooks.sh; sai com o nº de falhas.
falhas=0
export TRACKNODE_REVISAO_MODO=aviso TRACKNODE_SKILLS_DIR; TRACKNODE_SKILLS_DIR=$(mktemp -d)
ok() { if eval "$2"; then echo "ok    [pre-edicao: $1]"; else echo "FALHA [pre-edicao: $1]"; falhas=$((falhas+1)); fi; }
roda() { printf '%s' "$1" | bash "$H" 2>/dev/null; }
bash_json() { CMD="$1" node -e 'console.log(JSON.stringify({session_id:"p1",tool_name:"Bash",tool_input:{command:process.env.CMD}}))'; }
valido() { [ -z "$1" ] || printf '%s' "$1" | node -e 'JSON.parse(require("fs").readFileSync(0,"utf8"))' 2>/dev/null; }

# Bash comum: nada, inclusive os que escrevem
for cmd in 'echo oi > arquivo.txt' 'sed -i s/a/b/ x.go' 'git push origin hml' 'git status' 'pnpm test' 'docker compose ps 2>&1'; do
  c=$(roda "$(bash_json "$cmd")"); ok "Bash comum sem saida: $cmd" '[ -z "$c" ]'
done
# o atalho nao abre node: com um node que falha no PATH, o Bash comum continua saindo limpo
fake=$(mktemp -d); printf '#!/bin/sh\nexit 99\n' > "$fake/node"; chmod +x "$fake/node"
c=$(printf '{"session_id":"p1","tool_name":"Bash","tool_input":{"command":"ls"}}' | PATH="$fake:$PATH" bash "$H" 2>/dev/null); rc=$?
ok "Bash comum nao chama node" '[ "$rc" = 0 ] && [ -z "$c" ]'
c=$(printf '{"session_id":"p1", "tool_name": "Bash", "tool_input": {"command": "ls"}}' | PATH="$fake:$PATH" bash "$H" 2>/dev/null); rc=$?
ok "atalho tambem com espacos no JSON" '[ "$rc" = 0 ] && [ -z "$c" ]'
rm -rf "$fake"
# git log --grep commit cai no caminho do node, mas nao e commit: nada
c=$(roda "$(bash_json 'git log --grep commit')"); ok "git log --grep commit nao e commit" '[ -z "$c" ]'

# Edit/Write: sem checklist; so o aviso da skill, quando falta
c=$(roda '{"session_id":"p1","tool_name":"Edit","tool_input":{"file_path":"docs/api.md"}}')
ok "Edit fora de dominio de skill: nada" '[ -z "$c" ]'
c=$(roda "{\"session_id\":\"p1\",\"tool_name\":\"Edit\",\"tool_input\":{\"file_path\":\"$RAIZ/backend/internal/auth/handler.go\"}}")
ok "Edit em Go sem a skill: so aviso, sem recusa" 'valido "$c" && printf "%s" "$c" | grep -q "SKILL DO DOMINIO" && ! printf "%s" "$c" | grep -q permissionDecision'
c=$(roda '{"session_id":"p1","tool_name":"Write","tool_input":{"file_path":"/tmp/rascunho.go"}}')
ok "arquivo fora do projeto: nada" '[ -z "$c" ]'
ok "sem checklist no hook" '! grep -q "CHECKLIST PRE-EDICAO" "$H"'

# Commit sem arquivo sensivel pendente: nada; a saida, quando ha, e JSON valido mesmo com aspas e quebras
c=$(roda "$(bash_json 'git commit -m "feat: x"')"); ok "commit sem pendencia: JSON valido ou vazio" 'valido "$c"'
c=$(roda "$(bash_json $'git commit -m "linha 1\nlinha \\"2\\""')"); ok "commit com aspas e quebra de linha" 'valido "$c"'
rm -rf "$TRACKNODE_SKILLS_DIR"
exit "$falhas"
