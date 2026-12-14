#!/usr/bin/env bash
# Simula entradas do PreToolUse no hook pre-edicao.sh e confere que ele nunca bloqueia
# e que o checklist (JSON additionalContext) aparece só em Edit, Write e git commit.
# Também confere que o protocolo de sessão roda sem falhar e o comportamento do preparo da nuvem.
# Rode da raiz do projeto: bash scripts/testa-hooks.sh (sai com 1 se algum caso falhar).
RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
H="$RAIZ/.claude/hooks/pre-edicao.sh"
P="$RAIZ/.claude/hooks/protocolo-sessao.sh"
falhas=0
# t <nome> <com|sem checklist> <json de entrada>
t() {
  local nome=$1 esperado=$2 json=$3 saida rc tem
  saida=$(printf '%s' "$json" | bash "$H" 2>/dev/null)
  rc=$?
  if printf '%s' "$saida" | grep -q '"additionalContext"'; then tem=com; else tem=sem; fi
  if [ "$rc" = 0 ] && [ "$tem" = "$esperado" ]; then
    echo "ok    [$nome] exit=$rc $tem checklist"
  else
    echo "FALHA [$nome] exit=$rc $tem checklist (esperado exit=0 $esperado checklist)"
    falhas=$((falhas+1))
  fi
}
bash_json() { CMD="$1" node -e 'console.log(JSON.stringify({tool_name:"Bash",tool_input:{command:process.env.CMD}}))'; }

# Edit/Write sempre recebem o checklist
t "Edit"                  com '{"tool_name":"Edit","tool_input":{"file_path":"x.go"}}'
t "Write"                 com '{"tool_name":"Write","tool_input":{"file_path":"x.go"}}'
# No Bash, só o commit recebe o checklist
t "git commit"            com "$(bash_json 'git commit -m "feat: x"')"
t "git add && commit"     com "$(bash_json 'git add x.go && git commit -m "feat: x"')"
t "git -C dir commit"     com "$(bash_json 'git -C backend commit -m "feat: x"')"
# Demais comandos, inclusive os que escrevem: nada (nunca bloqueia)
t "redirecionamento"      sem "$(bash_json 'echo oi > arquivo.txt')"
t "sed -i"                sem "$(bash_json 'sed -i s/a/b/ x.go')"
t "rm"                    sem "$(bash_json 'rm -r pasta')"
t "git push"              sem "$(bash_json 'git push origin hml')"
t "grep commit"           sem "$(bash_json 'git log --grep commit')"
t "git status"            sem "$(bash_json 'git status')"
t "cat de leitura"        sem "$(bash_json 'cat README.md')"
t "2>&1"                  sem "$(bash_json 'docker compose ps 2>&1')"
t ">/dev/null"            sem "$(bash_json 'go env GOPATH >/dev/null')"
t "pnpm test"             sem "$(bash_json 'pnpm test')"
# Skills por domínio (ADR 0012): a 1a edição de um arquivo do domínio de uma skill ainda não carregada é
# recusada uma vez, com o nome da skill; a próxima passa, com ou sem a skill (uma recusa por skill por
# sessão). Carregada a skill (PostToolUse da Skill ou "/skill" no prompt), nem recusa nem aviso.
# TRACKNODE_SKILL_MODO=aviso: só avisa no contexto, nunca recusa.
S="$RAIZ/.claude/hooks/skills-dominio.sh"
export TRACKNODE_SKILLS_DIR; TRACKNODE_SKILLS_DIR=$(mktemp -d)
sk() {  # sk <nome> <condição> : registra ok/FALHA
  if eval "$2"; then echo "ok    [skills: $1]"; else echo "FALHA [skills: $1]"; falhas=$((falhas+1)); fi
}
edita() {  # edita <sessão> <caminho relativo> : "RECUSOU: <motivo>" ou o additionalContext do pre-edicao.sh
  printf '{"session_id":"%s","tool_name":"Edit","tool_input":{"file_path":"%s/%s"}}' "$1" "$RAIZ" "$2" | bash "$H" 2>/dev/null |
    node -e 'try { const o = JSON.parse(require("fs").readFileSync(0, "utf8")).hookSpecificOutput;
      if (o.permissionDecision === "deny") console.log("RECUSOU: " + o.permissionDecisionReason);
      else if (o.permissionDecision) console.log("DECISAO INESPERADA: " + o.permissionDecision);
      else console.log(o.additionalContext) } catch {}'
}
recusou() { printf '%s' "$1" | grep -q "^RECUSOU: .*skill $2, que ainda nao foi carregada"; }
passou() { ! printf '%s' "$1" | grep -qE '^(RECUSOU|DECISAO)' && printf '%s' "$1" | grep -q 'CHECKLIST PRE-EDICAO'; }
aviso() { printf '%s' "$1" | grep '^\[SKILL DO DOMINIO\]'; }
carrega() { printf '{"session_id":"%s","tool_name":"Skill","tool_input":{"skill":"%s"}}' "$1" "$2" | bash "$S" marca; }
c=$(edita s1 backend/internal/auth/handler.go)
sk "1a edicao em Go e recusada, dizendo para chamar go-idiomatico" 'recusou "$c" go-idiomatico'
c=$(edita s1 backend/internal/auth/handler.go)
sk "2a tentativa passa sem a skill, so com aviso" 'passou "$c" && aviso "$c" | grep -q go-idiomatico'
c=$(edita s1 backend/internal/event/service.go)
sk "nao recusa de novo em outro arquivo Go da sessao" 'passou "$c"'
carrega s1 go-idiomatico
c=$(edita s1 backend/internal/auth/handler.go)
sk "depois da Skill go-idiomatico, nem recusa nem aviso" 'passou "$c" && ! aviso "$c"'
c=$(edita s2 backend/internal/auth/handler.go)
sk "outra sessao e recusada uma vez tambem" 'recusou "$c" go-idiomatico'
c=$(edita s1 backend/internal/auth/service_test.go)
sk "teste Go recusa so por testes-pragmaticos (go-idiomatico ja carregada)" 'recusou "$c" testes-pragmaticos'
c=$(edita s1 frontend/src/app/App.tsx)
sk "TSX recusa por frontend-fsd" 'recusou "$c" frontend-fsd'
c=$(edita s1 backend/internal/proof/service.go)
sk "proof recusa por arquitetura-modular" 'recusou "$c" arquitetura-modular'
c=$(edita s1 backend/internal/modulo-novo/service.go)
sk "modulo novo: arquitetura-modular ja recusada, passa com aviso" 'passou "$c" && aviso "$c" | grep -q arquitetura-modular'
c=$(edita s1 docs/api.md)
sk "arquivo fora dos dominios nem recusa nem avisa" 'passou "$c" && ! aviso "$c"'
printf '{"session_id":"s3","prompt":"/frontend-fsd ajuste a tela"}' | bash "$S" marca
c=$(edita s3 frontend/src/app/App.tsx)
sk "/frontend-fsd no prompt conta como carregada" 'passou "$c" && ! aviso "$c"'
c=$(TRACKNODE_SKILL_MODO=aviso edita s4 backend/internal/auth/handler.go)
sk "TRACKNODE_SKILL_MODO=aviso nao recusa, so avisa" 'passou "$c" && aviso "$c" | grep -q go-idiomatico && [ ! -e "$TRACKNODE_SKILLS_DIR/s4/recusou.go-idiomatico" ]'
c=$(printf '{"tool_name":"Edit","tool_input":{"file_path":"%s/backend/x.go"}}' "$RAIZ" | bash "$H" 2>/dev/null)
sk "sem session_id nao recusa (nao teria onde gravar)" '! printf "%s" "$c" | grep -q permissionDecision && printf "%s" "$c" | grep -q "SKILL DO DOMINIO"'
carrega s1 ../../fora; carrega s1 nao-existe; printf '{"session_id":"../s1","tool_name":"Skill","tool_input":{"skill":"go-idiomatico"}}' | bash "$S" marca
sk "so marca skill do projeto, dentro da pasta de marcadores" '[ ! -e "$TRACKNODE_SKILLS_DIR/s1/nao-existe" ] && [ ! -e "$TRACKNODE_SKILLS_DIR/fora" ] && [ -z "$(find "$TRACKNODE_SKILLS_DIR" -type f | grep -vE "/s[1-4]/")" ]'
printf '{"session_id":"s1","source":"compact"}' | bash "$S" limpa
c=$(edita s1 backend/internal/auth/handler.go)
sk "depois de compactar, avisa de novo mas nao recusa outra vez" 'passou "$c" && aviso "$c" | grep -q go-idiomatico'
sk "a recusa nunca pede confirmacao (so deny, nunca ask)" '! grep -q "\"ask\"" "$H"'
sk "settings.json liga PostToolUse Skill, UserPromptSubmit e SessionStart compact" 'RAIZ="$RAIZ" node -e "
  const h = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.claude/settings.json\", \"utf8\")).hooks;
  const usa = (ev, m) => (h[ev] || []).some(e => (m === undefined || e.matcher === m) && e.hooks.some(k => k.command.includes(\"skills-dominio.sh\")));
  process.exit(usa(\"PostToolUse\", \"Skill\") && usa(\"UserPromptSubmit\") && usa(\"SessionStart\", \"compact\") ? 0 : 1)"'
rm -rf "$TRACKNODE_SKILLS_DIR"; unset TRACKNODE_SKILLS_DIR
# O protocolo não manda consultar o knowledge-graph, que está congelado (ADR 0005): só o AGENTS.md o cita, para dizer isso.
if ! grep -rliE 'grafo|knowledge.graph' "$RAIZ/CLAUDE.md" "$RAIZ/.claude/skills" "$RAIZ/.claude/agents" "$H" >/dev/null 2>&1 &&
  [ "$(grep -ciE 'grafo|knowledge.graph' "$RAIZ/AGENTS.md")" = 1 ] && grep -qi 'knowledge-graph está congelado' "$RAIZ/AGENTS.md"; then
  echo "ok    [protocolo sem passo de consulta ao knowledge-graph]"
else
  echo "FALHA [protocolo sem passo de consulta ao knowledge-graph]"; falhas=$((falhas+1))
fi
# Protocolo de sessão: sai com 0 e só imprime avisos (sem disparar o preparo em segundo plano)
saida=$(PREPARO_NUVEM_SEM_FUNDO=1 bash "$P" 2>/dev/null); rc=$?
if [ "$rc" = 0 ] && ! printf '%s' "$saida" | grep -q 'PROTOCOLO OBRIGATORIO'; then
  echo "ok    [protocolo de sessao] exit=0"
else
  echo "FALHA [protocolo de sessao] exit=$rc"; falhas=$((falhas+1))
fi
# Preparo da nuvem (ADR 0011), num repositório temporário: fora da nuvem não faz nada; na nuvem
# instala os hooks do git, grava o PATH no CLAUDE_ENV_FILE e só define o espelho se o compose o aceitar.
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
# Permissões (ADR 0005): o settings.json é JSON válido, sem regras ask nem deny e com defaultMode acceptEdits
if RAIZ="$RAIZ" node -e '
const p = JSON.parse(require("fs").readFileSync(process.env.RAIZ + "/.claude/settings.json", "utf8")).permissions || {};
process.exit(p.ask === undefined && p.deny === undefined && Array.isArray(p.allow) && p.defaultMode === "acceptEdits" ? 0 : 1);
'; then
  echo "ok    [settings.json sem ask nem deny, com acceptEdits]"
else
  echo "FALHA [settings.json sem ask nem deny, com acceptEdits]"; falhas=$((falhas+1))
fi
echo "falhas=$falhas"
[ "$falhas" -eq 0 ]
