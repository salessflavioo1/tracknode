# Grupo do testa-hooks.sh: preparo da nuvem (ADR 0011), num repositório temporário. Fora da nuvem não faz
# nada; na nuvem instala os hooks do git, grava o PATH no CLAUDE_ENV_FILE e só define o espelho se o
# compose o aceitar. Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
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
# Node baixado que não executa (ex.: falta libatomic) é falha, não "ok", e não é ligado no $BIN.
printf '#!/bin/sh\ncase "$*" in *SHASUMS256*) echo "abc  node-v24.0.0-linux-x64.tar.gz";; *) exit 7;; esac\n' > "$tmp/stub/curl"
printf '#!/bin/sh\necho v22.0.0\n' > "$tmp/stub/node"
chmod +x "$tmp/stub/curl" "$tmp/stub/node"
quebrado="$tmp/home/dados/tracknode-preparo/node-v24.0.0-linux-x64/bin"
mkdir -p "$quebrado" && printf '#!/bin/sh\necho "libatomic.so.1: cannot open shared object file" >&2; exit 127\n' > "$quebrado/node" && chmod +x "$quebrado/node"
saida=$(fn_pn 'node_certo'); rc=$?
pn "node que nao executa nao passa" '[ "$rc" != 0 ] && printf "%s" "$saida" | grep -q "não executa" && [ ! -e "$tmp/home/.local/bin/node" ]'
# Download direto do Foundry com sha256 diferente do conhecido é recusado e não é ligado no $BIN.
printf '#!/bin/sh\nwhile [ $# -gt 0 ]; do [ "$1" = -o ] && { echo adulterado > "$2"; exit 0; }; shift; done; exit 7\n' > "$tmp/stub/curl"
saida=$(fn_pn 'PATH="$BIN:$tmp/stub:/usr/bin:/bin"; forge_certo'); rc=$?
pn "foundry com checksum errado nao passa" '[ "$rc" != 0 ] && printf "%s" "$saida" | grep -q "checksum de foundry_v.* não confere" && [ ! -e "$tmp/home/.local/bin/forge" ] && ! ls "$tmp/home/dados/tracknode-preparo/"*.tar.gz* >/dev/null 2>&1'
rm -rf "$tmp"
exit "$falhas"
