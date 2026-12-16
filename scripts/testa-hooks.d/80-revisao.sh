# Grupo do testa-hooks.sh: trava de revisão (ADR 0018, corrigida no ADR 0019). Commit ou abertura de PR que
# leva migration ou contrato entre módulos (backend/db/migrations, backend/cmd/api fora testes) é recusado se
# o conteúdo exato de algum desses arquivos não foi revisado pelo subagente arquiteto-revisor nesta sessão.
# No PR, os arquivos vêm da diferença base...head do próprio PR, não do HEAD local.
# TRACKNODE_REVISAO_MODO=aviso ou sem session_id: só avisa. Roda num repositório git temporário com cópia
# dos hooks, para encenar commit e PR sem tocar no repositório real.
# Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
export TRACKNODE_REVISAO_DIR TRACKNODE_DOCS_MODO=aviso
TRACKNODE_REVISAO_DIR=$(mktemp -d)
unset TRACKNODE_REVISAO_MODO
T=$(mktemp -d)
rv() {  # rv <nome> <condição> : registra ok/FALHA
  if eval "$2"; then echo "ok    [revisao: $1]"; else echo "FALHA [revisao: $1]"; falhas=$((falhas+1)); fi
}
g() { git -C "$T" -c user.name=teste -c user.email=teste@exemplo.invalid "$@" >/dev/null 2>&1; }
pastas() { mkdir -p "$T/backend/db/migrations/postgres" "$T/backend/cmd/api" "$T/backend/internal/auth"; }
mkdir -p "$T/.claude"; pastas
cp -r "$RAIZ/.claude/hooks" "$T/.claude/hooks"
HT="$T/.claude/hooks/pre-edicao.sh"
R="$T/.claude/hooks/revisao.sh"
MIG=backend/db/migrations/postgres/0099_x.up.sql
VELHA=backend/db/migrations/postgres/0001_base.up.sql
echo base > "$T/LEIAME"; echo 'package main' > "$T/backend/cmd/api/wire.go"; echo 'CREATE TABLE a (id INT);' > "$T/$VELHA"
g init -q -b hml; g add -A; g commit -qm base; g checkout -qb trabalho
# roda <json> [VAR=valor...] : "RECUSOU: <motivo>", o additionalContext, ou vazio (hook saiu sem nada)
roda() { local j=$1; shift
  printf '%s' "$j" | env "$@" bash "$HT" 2>/dev/null |
    node -e 'let d=require("fs").readFileSync(0,"utf8"); if (!d.trim()) process.exit(0);
      try { const o = JSON.parse(d).hookSpecificOutput;
        if (o.permissionDecision === "deny") console.log("RECUSOU: " + o.permissionDecisionReason);
        else if (o.permissionDecision) console.log("DECISAO INESPERADA: " + o.permissionDecision);
        else console.log(o.additionalContext) } catch { console.log("JSON INVALIDO") }'
}
bashj() { node -e 'console.log(JSON.stringify({session_id: process.argv[1], tool_name: "Bash", tool_input: {command: process.argv[2]}}))' "$1" "$2"; }
semsess() { node -e 'console.log(JSON.stringify({tool_name: "Bash", tool_input: {command: process.argv[1]}}))' "$1"; }
recusou() { printf '%s' "$1" | grep -q '^RECUSOU: \[REVISAO DE ARQUITETURA\]'; }
passou() { ! printf '%s' "$1" | grep -qE '^(RECUSOU|DECISAO|JSON)' && printf '%s' "$1" | grep -q 'CHECKLIST PRE-EDICAO'; }
aviso() { printf '%s' "$1" | grep -q '^\[REVISAO DE ARQUITETURA\]'; }
agente() { printf '{"session_id":"%s","tool_name":"%s","tool_input":{"subagent_type":"%s","prompt":"x"}}' "$1" "$2" "$3" | bash "$R" marca; }
limpa() { g reset -q; g checkout -q -- .; git -C "$T" clean -fdq -e .claude >/dev/null 2>&1; pastas; }

# --- Commit: o que leva arquivo sensível
echo 'CREATE TABLE x (id INT);' > "$T/$MIG"; g add "$MIG"
c=$(roda "$(bashj r1 'git commit -m x')")
rv "commit com migration no indice e recusado" 'recusou "$c" && printf "%s" "$c" | grep -q "0099_x.up.sql"'
c=$(roda "$(bashj r1 'git commit -m x')")
rv "2a tentativa tambem e recusada" 'recusou "$c"'
limpa
echo 'package main // mudou' > "$T/backend/cmd/api/wire.go"; g add -A
c=$(roda "$(bashj r1 'git commit -m x')")
rv "commit com backend/cmd/api/wire.go e recusado" 'recusou "$c"'
limpa
echo 'package main' > "$T/backend/cmd/api/wire_test.go"; echo 'package auth' > "$T/backend/internal/auth/service.go"; g add -A
c=$(roda "$(bashj r1 'git commit -m x')")
rv "commit so com teste de cmd/api e outro modulo passa, sem aviso" 'passou "$c" && ! aviso "$c"'
limpa
echo 'CREATE TABLE y (id INT);' > "$T/$MIG"
c=$(roda "$(bashj r1 "git add $MIG && git commit -m x")")
rv "git add && git commit na mesma linha tambem e conferido" 'recusou "$c"'
limpa
echo 'package main // -a' > "$T/backend/cmd/api/wire.go"
c=$(roda "$(bashj r1 'git commit -am x')")
rv "git commit -am leva o alterado e e recusado" 'recusou "$c"'
c=$(roda "$(bashj r1 'git commit -m x')")
rv "sem -a nem add, alterado fora do indice nao conta" 'passou "$c" && ! aviso "$c"'
limpa

# --- Commit: a revisão vale só para o conteúdo revisado (falha 1 do ADR 0018)
echo 'CREATE TABLE r (id INT);' > "$T/$MIG"; g add "$MIG"
agente r5 Agent arquiteto-revisor
c=$(roda "$(bashj r5 'git commit -m x')")
rv "depois do arquiteto-revisor sobre o conteudo staged, o commit passa sem aviso" 'passou "$c" && ! aviso "$c"'
echo 'CREATE TABLE r (id INT, nome TEXT);' > "$T/$MIG"; g add "$MIG"
c=$(roda "$(bashj r5 'git commit -m x')")
rv "arquivo mudado depois da revisao e recusado de novo" 'recusou "$c" && printf "%s" "$c" | grep -q "mudou depois"'
echo 'CREATE TABLE r (id INT, nome TEXT, mais INT);' > "$T/$MIG"
c=$(roda "$(bashj r5 "git add $MIG && git commit -m x")")
rv "mudado na arvore depois da revisao, com git add no comando, tambem e recusado" 'recusou "$c"'
agente r5 Agent arquiteto-revisor
c=$(roda "$(bashj r5 "git add $MIG && git commit -m x")")
rv "nova revisao sobre a versao final libera" 'passou "$c" && ! aviso "$c"'
limpa
# Marca reaproveitada: revisão de um conteúdo fictício não vale para o conteúdo real depois.
echo 'package main // teste ficticio' > "$T/backend/cmd/api/wire.go"
agente r6 Agent arquiteto-revisor
echo 'package main // mudanca real de porta' > "$T/backend/cmd/api/wire.go"; g add -A
c=$(roda "$(bashj r6 'git commit -m x')")
rv "marca de uma revisao de outro conteudo nao vale (caso do PR #33)" 'recusou "$c"'
limpa
g rm -q "$VELHA"
c=$(roda "$(bashj r7 'git commit -m x')")
rv "remover migration sem revisao e recusado" 'recusou "$c"'
agente r7 Agent arquiteto-revisor
c=$(roda "$(bashj r7 'git commit -m x')")
rv "remocao revisada passa" 'passou "$c" && ! aviso "$c"'
limpa

# --- PR: diferença base...head do PR, não do HEAD local (falha 2 do ADR 0018)
echo 'CREATE TABLE z (id INT);' > "$T/$MIG"; g add -A; g commit -qm mig          # trabalho = hml + migration
g checkout -q hml; g checkout -qb limpa; echo outra > "$T/LEIAME"; g commit -qam leia  # limpa = hml + LEIAME
g checkout -q trabalho
c=$(roda "$(bashj r2 'gh api repos/o/r/pulls -f title=t -f head=trabalho -f base=hml')")
rv "PR por gh api .../pulls com campos e recusado" 'recusou "$c"'
c=$(roda "$(bashj r2 'gh pr create --base hml --title t --body b')")
rv "gh pr create sem --head usa o HEAD local e e recusado" 'recusou "$c"'
c=$(roda "{\"session_id\":\"r2\",\"tool_name\":\"mcp__github__create_pull_request\",\"tool_input\":{\"base\":\"hml\",\"head\":\"trabalho\"}}")
rv "PR pela ferramenta MCP *create_pull_request e recusado" 'recusou "$c"'
c=$(roda "$(bashj r2 "gh api 'repos/o/r/pulls?state=open' --jq '.[].number'")")
rv "listar PRs com gh api nao e abertura de PR (sem checklist)" '[ -z "$c" ]'
c=$(roda "$(bashj r2 'gh api repos/o/r/pulls/7/comments -f body=oi')")
rv "comentar num PR nao e abertura de PR" '[ -z "$c" ]'
c=$(roda "$(bashj r2 'gh api repos/o/r/pulls -f title=t -f head=limpa -f base=hml')")
rv "PR de outra branch sem sensivel passa, mesmo com o HEAD local levando migration" 'passou "$c" && ! aviso "$c"'
g checkout -q limpa
c=$(roda "$(bashj r2 'gh api repos/o/r/pulls -f title=t -f head=trabalho -f base=hml')")
rv "PR de outra branch com migration e recusado, mesmo com o HEAD local limpo" 'recusou "$c"'
c=$(roda "$(bashj r2 'gh pr create --base hml --head trabalho')")
rv "gh pr create --head le a branch indicada" 'recusou "$c"'
c=$(roda "$(bashj r2 'gh api repos/o/r/pulls -f head=o:trabalho -f base=hml')")
rv "head no formato dono:ramo vira ramo" 'recusou "$c"'
c=$(roda "$(bashj r2 "printf 'cita \`head=\`/\`--head\` e \`base=x\`' > c.md && gh api repos/o/r/pulls -F body=@c.md -f head=trabalho -f base=hml")")
rv "head= e base= citados no corpo do PR nao valem como argumento" 'recusou "$c"'
g update-ref refs/remotes/origin/espelho "$(git -C "$T" rev-parse trabalho)"; g branch espelho hml
c=$(roda "$(bashj r2 'gh api repos/o/r/pulls -f head=espelho -f base=hml')")
rv "origin/<ramo> vale mais que o ramo local" 'recusou "$c"'
agente r2 Agent arquiteto-revisor
c=$(roda "$(bashj r2 'gh api repos/o/r/pulls -f title=t -f head=trabalho -f base=hml')")
rv "revisar com outra branch no checkout nao libera o PR da branch com migration" 'recusou "$c"'
g checkout -q trabalho
agente r2 Agent Explore
c=$(roda "$(bashj r2 'gh pr create --base hml')")
rv "outro subagente nao conta" 'recusou "$c"'
agente r2 Agent arquiteto-revisor
c=$(roda "$(bashj r2 'gh pr create --base hml')")
rv "revisar com a branch do PR no checkout libera o PR" 'passou "$c" && ! aviso "$c"'
agente r3 Task arquiteto-revisor
c=$(roda "$(bashj r3 'gh api repos/o/r/pulls -f head=trabalho -f base=hml')")
rv "a ferramenta Task tambem conta" 'passou "$c" && ! aviso "$c"'
echo 'CREATE TABLE z (id INT, depois INT);' > "$T/$MIG"; g commit -qam depois
c=$(roda "$(bashj r2 'gh pr create --base hml')")
rv "commit novo na branch depois da revisao recusa o PR de novo" 'recusou "$c"'

# --- Autorização (backend/internal/auth, fora testes): só o PR, só aviso, nunca recusa
g checkout -q hml; g checkout -qb so-auth
echo 'package auth // guarda' > "$T/backend/internal/auth/middleware.go"; echo 'package auth' > "$T/backend/internal/auth/middleware_test.go"; g add -A; g commit -qm auth
avisoaut() { printf '%s' "$1" | grep -q '^\[REVISAO DE ARQUITETURA\] Este PR mexe em autorizacao (backend/internal/auth/middleware.go)'; }
c=$(roda "$(bashj a1 'gh pr create --base hml')")
rv "PR que mexe em autorizacao nao revisada so avisa, sem recusar" 'passou "$c" && avisoaut "$c" && ! printf "%s" "$c" | grep -q "middleware_test"'
echo 'package auth // 2' > "$T/backend/internal/auth/middleware.go"; g add -A
c=$(roda "$(bashj a1 'git commit -m x')")
rv "commit com autorizacao nao e recusado nem avisado" 'passou "$c" && ! aviso "$c"'
g commit -qm auth2
agente a1 Agent arquiteto-revisor
c=$(roda "$(bashj a1 'gh pr create --base hml')")
rv "depois do arquiteto-revisor o PR de autorizacao passa sem aviso" 'passou "$c" && ! aviso "$c"'
echo 'package auth // 3' > "$T/backend/internal/auth/middleware.go"; g commit -qam auth3
c=$(roda "$(bashj a1 'gh pr create --base hml')")
rv "autorizacao mudada depois da revisao volta a avisar" 'passou "$c" && avisoaut "$c"'
c=$(roda "$(semsess 'gh pr create --base hml')")
rv "sem session_id o PR de autorizacao tambem so avisa" 'passou "$c" && avisoaut "$c"'
g checkout -q trabalho

# --- Escapes
c1=$(roda "$(bashj r4 'gh pr create --base hml')" TRACKNODE_REVISAO_MODO=aviso)
c2=$(roda "$(bashj r4 'gh pr create --base hml')" TRACKNODE_REVISAO_MODO=aviso)
rv "TRACKNODE_REVISAO_MODO=aviso nao recusa, so avisa, em toda tentativa" 'passou "$c1" && aviso "$c1" && passou "$c2" && aviso "$c2"'
c=$(roda "$(semsess 'gh pr create --base hml')")
rv "sem session_id nao recusa, so avisa" 'passou "$c" && aviso "$c"'
c=$(roda "$(bashj r4 'gh pr create --base ramo-que-nao-existe')")
rv "base desconhecida nao recusa e avisa que nao deu para listar" 'passou "$c" && printf "%s" "$c" | grep -q "Nao deu para listar"'
c=$(roda "$(bashj r4 'gh api repos/o/r/pulls -f head=nao-existe -f base=hml')")
rv "head desconhecido nao recusa e avisa que nao deu para listar" 'passou "$c" && printf "%s" "$c" | grep -q "Nao deu para listar"'

agente ../fora Agent arquiteto-revisor
rv "so marca dentro da pasta de marcadores" '[ ! -e "$(dirname "$TRACKNODE_REVISAO_DIR")/fora/revisado" ] && [ -z "$(find "$TRACKNODE_REVISAO_DIR" -name revisado | grep -vE "/(r[1-7]|a1)/|/fora/")" ]'
rv "a marca guarda caminho e hash do conteudo revisado" 'grep -qE "^$MIG	[0-9a-f]{40}$" "$TRACKNODE_REVISAO_DIR/r2/revisado"'
rv "a recusa nunca pede confirmacao (so deny, nunca ask)" '! grep -q "\"ask\"" "$RAIZ/.claude/hooks/pre-edicao.sh"'
rv "settings.json liga PreToolUse em Bash e *create_pull_request e PostToolUse Agent/Task" 'RAIZ="$RAIZ" node -e "
  const h = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.claude/settings.json\", \"utf8\")).hooks;
  const liga = (ev, nomes, cmd) => (h[ev] || []).some(e => nomes.every(t => new RegExp(\"^(\" + (e.matcher || \"\") + \")$\").test(t)) && e.hooks.some(k => k.command.includes(cmd)));
  process.exit(liga(\"PreToolUse\", [\"Bash\", \"mcp__github__create_pull_request\", \"mcp__plugin_engineering_github__create_pull_request\"], \"pre-edicao.sh\") &&
    liga(\"PostToolUse\", [\"Agent\", \"Task\"], \"revisao.sh marca\") ? 0 : 1)"'
rm -rf "$T" "$TRACKNODE_REVISAO_DIR"
exit "$falhas"
