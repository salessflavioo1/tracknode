# Grupo do testa-hooks.sh: protocolo de sessão (SessionStart). Sai com 0, mesmo num diretório sem git, e só
# avisa (a branch fora da hml, entre outros). Recebe RAIZ, H e P; sai com o nº de falhas.
falhas=0
ok() { if eval "$2"; then echo "ok    [protocolo: $1]"; else echo "FALHA [protocolo: $1]"; falhas=$((falhas+1)); fi; }
# Sem CLAUDE_CODE_REMOTE: o preparo não pode instalar hooks no repositório de quem roda o teste.
saida=$(env -u CLAUDE_CODE_REMOTE bash "$P" 2>/dev/null); rc=$?
ok "sai com 0 no repositorio" '[ "$rc" = 0 ]'
vazio=$(mktemp -d); saida=$(cd "$vazio" && env -u CLAUDE_CODE_REMOTE CLAUDE_PROJECT_DIR="$vazio" bash "$P" 2>/dev/null); rc=$?; rm -rf "$vazio"
ok "sai com 0 e calado fora de um repositorio" '[ "$rc" = 0 ] && [ -z "$saida" ]'
r=$(mktemp -d); git -C "$r" init -q -b claude/tarefa
saida=$(cd "$r" && env -u CLAUDE_CODE_REMOTE CLAUDE_PROJECT_DIR="$r" bash "$P" 2>/dev/null)
ok "fora da hml avisa a branch" 'printf "%s" "$saida" | grep -q "branch .claude/tarefa.*direto na hml"'
git -C "$r" symbolic-ref HEAD refs/heads/hml
saida=$(cd "$r" && env -u CLAUDE_CODE_REMOTE CLAUDE_PROJECT_DIR="$r" bash "$P" 2>/dev/null); rm -rf "$r"
ok "na hml nao avisa a branch" '! printf "%s" "$saida" | grep -q "branch"'
exit "$falhas"
