# Grupo do testa-hooks.sh: trava de revisão (ADR 0018). Commit ou abertura de PR que leva migration ou
# contrato entre módulos (backend/db/migrations, backend/cmd/api fora testes) é recusado até a sessão rodar o
# subagente arquiteto-revisor. TRACKNODE_REVISAO_MODO=aviso ou sem session_id: só avisa. Roda num repositório
# git temporário com cópia dos hooks, para encenar commit e PR sem tocar no repositório real.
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
mkdir -p "$T/.claude" "$T/backend/db/migrations/postgres" "$T/backend/cmd/api" "$T/backend/internal/auth"
cp -r "$RAIZ/.claude/hooks" "$T/.claude/hooks"
HT="$T/.claude/hooks/pre-edicao.sh"
R="$T/.claude/hooks/revisao.sh"
echo base > "$T/LEIAME"; echo 'package main' > "$T/backend/cmd/api/wire.go"
g init -q -b hml; g add -A; g commit -qm base; g checkout -qb trabalho
MIG=backend/db/migrations/postgres/0099_x.up.sql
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
limpa() { g reset -q; g checkout -q -- .; git -C "$T" clean -fdq -e .claude >/dev/null 2>&1
  mkdir -p "$T/backend/db/migrations/postgres" "$T/backend/internal/auth"; }

# Commit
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

# PR (branch "trabalho" com uma migration commitada sobre a hml)
echo 'CREATE TABLE z (id INT);' > "$T/$MIG"; g add -A; g commit -qm mig
c=$(roda "$(bashj r2 'gh api repos/o/r/pulls -f title=t -f head=trabalho -f base=hml')")
rv "PR por gh api .../pulls com campos e recusado" 'recusou "$c"'
c=$(roda "$(bashj r2 'gh pr create --base hml --title t --body b')")
rv "gh pr create e recusado" 'recusou "$c"'
c=$(roda "{\"session_id\":\"r2\",\"tool_name\":\"mcp__github__create_pull_request\",\"tool_input\":{\"base\":\"hml\",\"head\":\"trabalho\"}}")
rv "PR pela ferramenta MCP *create_pull_request e recusado" 'recusou "$c"'
c=$(roda "$(bashj r2 "gh api 'repos/o/r/pulls?state=open' --jq '.[].number'")")
rv "listar PRs com gh api nao e abertura de PR (sem checklist)" '[ -z "$c" ]'
c=$(roda "$(bashj r2 'gh api repos/o/r/pulls/7/comments -f body=oi')")
rv "comentar num PR nao e abertura de PR" '[ -z "$c" ]'
c=$(roda "$(bashj r2 'gh api repos/o/r/pulls -f title=t -f head=trabalho -f base=trabalho')")
rv "PR sem migration nem contrato na diferenca passa" 'passou "$c" && ! aviso "$c"'

# Marca do arquiteto-revisor
agente r2 Agent Explore
c=$(roda "$(bashj r2 'gh pr create --base hml')")
rv "outro subagente nao conta" 'recusou "$c"'
agente r2 Agent arquiteto-revisor
c=$(roda "$(bashj r2 'gh pr create --base hml')")
rv "depois do arquiteto-revisor (Agent), o PR passa sem aviso" 'passou "$c" && ! aviso "$c"'
agente r3 Task arquiteto-revisor
c=$(roda "$(bashj r3 'gh pr create --base hml')")
rv "a ferramenta Task tambem conta" 'passou "$c" && ! aviso "$c"'

# Escapes
c1=$(roda "$(bashj r4 'gh pr create --base hml')" TRACKNODE_REVISAO_MODO=aviso)
c2=$(roda "$(bashj r4 'gh pr create --base hml')" TRACKNODE_REVISAO_MODO=aviso)
rv "TRACKNODE_REVISAO_MODO=aviso nao recusa, so avisa, em toda tentativa" 'passou "$c1" && aviso "$c1" && passou "$c2" && aviso "$c2"'
c=$(roda "$(semsess 'gh pr create --base hml')")
rv "sem session_id nao recusa, so avisa" 'passou "$c" && aviso "$c"'
c=$(roda "$(bashj r4 'gh pr create --base ramo-que-nao-existe')")
rv "base desconhecida nao recusa (nao ha como listar os arquivos)" 'passou "$c"'

agente ../fora Agent arquiteto-revisor
rv "so marca dentro da pasta de marcadores" '[ ! -e "$(dirname "$TRACKNODE_REVISAO_DIR")/fora/revisou" ] && [ -z "$(find "$TRACKNODE_REVISAO_DIR" -name revisou | grep -vE "/r[1-4]/|/fora/")" ]'
rv "a recusa nunca pede confirmacao (so deny, nunca ask)" '! grep -q "\"ask\"" "$RAIZ/.claude/hooks/pre-edicao.sh"'
rv "settings.json liga PreToolUse em Bash e *create_pull_request e PostToolUse Agent/Task" 'RAIZ="$RAIZ" node -e "
  const h = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.claude/settings.json\", \"utf8\")).hooks;
  const liga = (ev, nomes, cmd) => (h[ev] || []).some(e => nomes.every(t => new RegExp(\"^(\" + (e.matcher || \"\") + \")$\").test(t)) && e.hooks.some(k => k.command.includes(cmd)));
  process.exit(liga(\"PreToolUse\", [\"Bash\", \"mcp__github__create_pull_request\", \"mcp__plugin_engineering_github__create_pull_request\"], \"pre-edicao.sh\") &&
    liga(\"PostToolUse\", [\"Agent\", \"Task\"], \"revisao.sh marca\") ? 0 : 1)"'
rm -rf "$T" "$TRACKNODE_REVISAO_DIR"
exit "$falhas"
