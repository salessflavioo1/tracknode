# Grupo do testa-hooks.sh: hook do git pre-push, num clone temporário com remoto. Push normal na hml e em
# outras branches passa; push direto na main, remoção de hml ou main e force push na hml são recusados.
# Recebe RAIZ, H e P; sai com o nº de falhas.
falhas=0
ok() { if eval "$2"; then echo "ok    [pre-push: $1]"; else echo "FALHA [pre-push: $1]"; falhas=$((falhas+1)); fi; }
tmp=$(mktemp -d); T="$tmp/clone"; mkdir -p "$tmp/hooks"; cp "$RAIZ/scripts/hooks/pre-push" "$tmp/hooks/"
git init -q --bare -b hml "$tmp/remoto.git"; git clone -q "$tmp/remoto.git" "$T" 2>/dev/null
g() { git -C "$T" -c user.name=teste -c user.email=teste@exemplo.invalid -c core.hooksPath="$tmp/hooks" "$@" >/dev/null 2>&1; }
commit() { echo "$1" > "$T/$1"; g add -A; g commit -qm "$1"; }
remoto() { git -C "$tmp/remoto.git" rev-parse --verify -q "refs/heads/$1" 2>/dev/null; }
g switch -qc hml; commit a
g push -q origin hml; ok "push na hml passa" '[ -n "$(remoto hml)" ]'
commit b; g push -q origin hml; ok "push seguinte na hml passa" '[ "$(remoto hml)" = "$(git -C "$T" rev-parse HEAD)" ]'
g push -q origin hml:main; ok "push direto na main e recusado" '[ -z "$(remoto main)" ]'
git -C "$tmp/remoto.git" branch -q main hml
g push -q origin :main; ok "remocao da main e recusada" '[ -n "$(remoto main)" ]'
g push -q origin :hml; ok "remocao da hml e recusada" '[ -n "$(remoto hml)" ]'
antes=$(remoto hml); g reset -q --hard HEAD~1; commit c
g push -q --force origin hml; ok "force push na hml e recusado" '[ "$(remoto hml)" = "$antes" ]'
g switch -qc tema; g push -q origin tema; ok "push em outra branch passa" '[ -n "$(remoto tema)" ]'
g push -q origin :tema; ok "remocao de outra branch passa" '[ -z "$(remoto tema)" ]'
rm -rf "$tmp"
exit "$falhas"
