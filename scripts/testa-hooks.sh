#!/usr/bin/env bash
# Simula entradas do PreToolUse no hook pre-edicao.sh e confere que ele nunca bloqueia
# e que o checklist (JSON additionalContext) aparece só quando o comando altera arquivos.
# Também confere que o protocolo de sessão roda sem falhar.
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
# Comandos que alteram arquivos ou o repositório: checklist, sem bloqueio
t "redirecionamento"      com "$(bash_json 'echo oi > arquivo.txt')"
t "cat > arquivo"         com "$(bash_json 'cat > x <<EOF')"
t "find -delete"          com "$(bash_json 'find . -name "*.tmp" -delete')"
t "sed -i"                com "$(bash_json 'sed -i s/a/b/ x.go')"
t "rm"                    com "$(bash_json 'rm -r pasta')"
t "python"                com "$(bash_json 'python3 script.py')"
t "git commit"            com "$(bash_json 'git commit -m "feat: x"')"
t "git push"              com "$(bash_json 'git push origin hml')"
# Leitura e testes: nada
t "git status"            sem "$(bash_json 'git status')"
t "cat de leitura"        sem "$(bash_json 'cat README.md')"
t "2>&1"                  sem "$(bash_json 'docker compose ps 2>&1')"
t ">/dev/null"            sem "$(bash_json 'go env GOPATH >/dev/null')"
t "pnpm test"             sem "$(bash_json 'pnpm test')"
# Protocolo de sessão: imprime o protocolo e sai com 0
saida=$(bash "$P" 2>/dev/null); rc=$?
if [ "$rc" = 0 ] && printf '%s' "$saida" | grep -q 'PROTOCOLO OBRIGATORIO'; then
  echo "ok    [protocolo de sessao] exit=0"
else
  echo "FALHA [protocolo de sessao] exit=$rc"; falhas=$((falhas+1))
fi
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
