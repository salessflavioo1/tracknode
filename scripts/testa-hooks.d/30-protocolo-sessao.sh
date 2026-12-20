# Grupo do testa-hooks.sh: protocolo de sessão (SessionStart). Sai com 0, mesmo num diretório sem git, e só
# avisa. Recebe RAIZ, H e P; sai com o nº de falhas.
falhas=0
ok() { if eval "$2"; then echo "ok    [protocolo: $1]"; else echo "FALHA [protocolo: $1]"; falhas=$((falhas+1)); fi; }
# Sem CLAUDE_CODE_REMOTE: o preparo não pode instalar hooks no repositório de quem roda o teste.
saida=$(env -u CLAUDE_CODE_REMOTE bash "$P" 2>/dev/null); rc=$?
ok "sai com 0 no repositorio" '[ "$rc" = 0 ]'
vazio=$(mktemp -d); saida=$(cd "$vazio" && env -u CLAUDE_CODE_REMOTE CLAUDE_PROJECT_DIR="$vazio" bash "$P" 2>/dev/null); rc=$?; rm -rf "$vazio"
ok "sai com 0 e calado fora de um repositorio" '[ "$rc" = 0 ] && [ -z "$saida" ]'
exit "$falhas"
