# Grupo do testa-hooks.sh: preparo da nuvem (docs/harness.md), num repositório temporário. Fora da nuvem não faz
# nada; na nuvem instala os hooks do git, grava o PATH no CLAUDE_ENV_FILE, só define o espelho se o compose o
# aceitar e troca para a hml quando a sessão começa numa branch sem trabalho. Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
pn() {  # pn <nome> <condição> : registra ok/FALHA
  if eval "$2"; then echo "ok    [preparo nuvem: $1]"; else echo "FALHA [preparo nuvem: $1]"; falhas=$((falhas+1)); fi
}
tmp=$(mktemp -d)
mkdir -p "$tmp/repo/scripts/hooks" "$tmp/home"
cp "$RAIZ/scripts/preparo-nuvem.sh" "$tmp/repo/scripts/"
cp "$RAIZ/scripts/hooks/pre-commit" "$RAIZ/scripts/hooks/pre-push" "$tmp/repo/scripts/hooks/"
cp "$RAIZ/mise.toml" "$tmp/repo/"
printf 'services:\n  pg:\n    image: postgres:18\n' > "$tmp/repo/docker-compose.test.yml"
git -C "$tmp/repo" init -q
roda_pn() { (cd "$tmp/repo" && env -u CLAUDE_CODE_REMOTE HOME="$tmp/home" XDG_DATA_HOME="$tmp/home/dados" "$@" bash scripts/preparo-nuvem.sh 2>&1); }
saida=$(roda_pn CLAUDE_ENV_FILE="$tmp/env"); rc=$?
pn "fora da nuvem nao faz nada" '[ "$rc" = 0 ] && [ -z "$saida" ] && [ ! -e "$tmp/repo/.git/hooks/pre-commit" ] && [ ! -e "$tmp/env" ]'
saida=$(roda_pn CLAUDE_CODE_REMOTE=true PREPARO_NUVEM_SEM_FUNDO=1 CLAUDE_ENV_FILE="$tmp/env"); rc=$?
pn "na nuvem instala hooks do git" '[ "$rc" = 0 ] && [ -x "$tmp/repo/.git/hooks/pre-commit" ] && [ -x "$tmp/repo/.git/hooks/pre-push" ]'
pn "grava PATH no CLAUDE_ENV_FILE" 'grep -q "export PATH=\"$tmp/home/.local/bin:" "$tmp/env"'
pn "sem espelho se o compose nao o aceita" '! grep -q TEST_DB_IMAGE_PREFIX "$tmp/env"'
printf 'services:\n  pg:\n    image: ${TEST_DB_IMAGE_PREFIX:-}postgres:18\n' > "$tmp/repo/docker-compose.test.yml"
: > "$tmp/env"
roda_pn CLAUDE_CODE_REMOTE=true PREPARO_NUVEM_SEM_FUNDO=1 CLAUDE_ENV_FILE="$tmp/env" >/dev/null
pn "espelho quando o compose o aceita" 'grep -q "TEST_DB_IMAGE_PREFIX=\"\${TEST_DB_IMAGE_PREFIX:-mirror.gcr.io/library/}\"" "$tmp/env"'
# Troca para a hml: sessão numa branch sem trabalho troca; com commit próprio ou mudança, fica onde está.
rr="$tmp/remoto.git"; cl="$tmp/clone"
gq() { git -c user.name=teste -c user.email=teste@exemplo.invalid -c core.hooksPath=/dev/null "$@" >/dev/null 2>&1; }
gq init -q --bare -b hml "$rr"; gq clone -q "$rr" "$tmp/semente"; echo a > "$tmp/semente/a"
gq -C "$tmp/semente" add -A; gq -C "$tmp/semente" commit -qm a; gq -C "$tmp/semente" push -q origin HEAD:hml
gq clone -q -b hml "$rr" "$cl"; cp -r "$tmp/repo/scripts" "$cl/"
echo scripts/ > "$cl/.git/info/exclude"; gq -C "$cl" switch -qc claude/tarefa; gq -C "$cl" branch -qD hml
nuvem_cl() { (cd "$cl" && env HOME="$tmp/home" XDG_DATA_HOME="$tmp/home/dados" CLAUDE_CODE_REMOTE=true PREPARO_NUVEM_SEM_FUNDO=1 bash scripts/preparo-nuvem.sh 2>&1); }
saida=$(nuvem_cl); rc=$?
pn "nuvem troca branch sem trabalho para a hml" '[ "$rc" = 0 ] && [ "$(git -C "$cl" branch --show-current)" = hml ] && [ "$(git -C "$cl" rev-parse --abbrev-ref "hml@{upstream}")" = origin/hml ] && printf "%s" "$saida" | grep -q "troquei para a hml"'
gq -C "$cl" switch -qc claude/com-commit; echo b > "$cl/b"; gq -C "$cl" add b; gq -C "$cl" commit -qm b
saida=$(nuvem_cl)
pn "branch com commit proprio fica" '[ "$(git -C "$cl" branch --show-current)" = claude/com-commit ] && [ -z "$saida" ]'
gq -C "$cl" switch -q hml; gq -C "$cl" switch -qc claude/com-mudanca; echo c > "$cl/a"
nuvem_cl >/dev/null
pn "branch com mudanca sem commit fica" '[ "$(git -C "$cl" branch --show-current)" = claude/com-mudanca ] && grep -q c "$cl/a"'
# Passos isolados: o script carregado com `source` só define as funções. Stubs em $tmp/stub, sem rede.
mkdir -p "$tmp/stub"
fn_pn() {  # fn_pn <comandos> : roda num subshell com o script carregado, HOME temporário e stubs no PATH
  (cd "$tmp/repo" && export HOME="$tmp/home" XDG_DATA_HOME="$tmp/home/dados" PREPARO_NUVEM_FORCAR=1 \
    PATH="$tmp/stub:$PATH" && source scripts/preparo-nuvem.sh && eval "$1") 2>&1
}
# dockerd em segundo plano não pode herdar a trava: com ela, toda execução seguinte desistiria.
printf '#!/bin/sh\n[ -e "%s/docker-no-ar" ]\n' "$tmp" > "$tmp/stub/docker"
printf '#!/bin/sh\necho $$ > "%s/dockerd.pid"; touch "%s/docker-no-ar"; exec sleep 30\n' "$tmp" "$tmp" > "$tmp/stub/dockerd"
chmod +x "$tmp/stub/docker" "$tmp/stub/dockerd"
fn_pn 'mkdir -p "$DADOS"; exec 9>"$DADOS/lock"; flock -n 9 && docker_ligado' >/dev/null
flock -n "$tmp/home/dados/tracknode-preparo/lock" true; rc=$?
[ -s "$tmp/dockerd.pid" ] && kill "$(cat "$tmp/dockerd.pid")" 2>/dev/null
pn "dockerd nao segura a trava" '[ "$rc" = 0 ]'
# Chromium do Playwright: com o binário já extraído, não chama o npm de novo.
mkdir -p "$tmp/home/dados/tracknode-preparo/navegador"
printf '#!/bin/sh\n' > "$tmp/home/dados/tracknode-preparo/navegador/chromium"; chmod +x "$tmp/home/dados/tracknode-preparo/navegador/chromium"
printf '#!/bin/sh\ntouch "%s/npm-chamado"\n' "$tmp" > "$tmp/stub/npm"; chmod +x "$tmp/stub/npm"
fn_pn 'navegador_playwright' >/dev/null; rc=$?
pn "chromium ja extraido nao baixa de novo" '[ "$rc" = 0 ] && [ ! -e "$tmp/npm-chamado" ]'
rm "$tmp/home/dados/tracknode-preparo/navegador/chromium"
printf '#!/bin/sh\nexit 1\n' > "$tmp/stub/npm"
saida=$(fn_pn 'navegador_playwright'); rc=$?
pn "falha do npm vira aviso com a versao fixa" '[ "$rc" != 0 ] && printf "%s" "$saida" | grep -q "npm install @sparticuz/chromium@[0-9]"'
rm -rf "$tmp"
exit "$falhas"
