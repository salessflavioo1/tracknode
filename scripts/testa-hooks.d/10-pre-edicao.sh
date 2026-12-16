# Grupo do testa-hooks.sh: o pre-edicao.sh nunca bloqueia, e o checklist (JSON additionalContext)
# aparece só em Edit e Write de arquivo do projeto, git commit e abertura de PR. Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
# As travas de revisão e de docs (ADR 0018) têm grupo próprio (80 e 90); aqui ficam em modo aviso.
export TRACKNODE_REVISAO_MODO=aviso TRACKNODE_DOCS_MODO=aviso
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

# Edit/Write em arquivo do projeto recebem o checklist (caminho relativo conta como do projeto)
t "Edit"                  com '{"tool_name":"Edit","tool_input":{"file_path":"x.go"}}'
t "Write"                 com '{"tool_name":"Write","tool_input":{"file_path":"x.go"}}'
t "Edit absoluto no projeto" com "{\"tool_name\":\"Edit\",\"tool_input\":{\"file_path\":\"$RAIZ/docs/api.md\"}}"
# Fora do projeto (pasta temporária, scratchpad, pasta vizinha com o mesmo prefixo): nada (ADR 0020)
t "Write em /tmp"         sem '{"tool_name":"Write","tool_input":{"file_path":"/tmp/rascunho.md"}}'
t "Write no scratchpad"   sem '{"tool_name":"Write","tool_input":{"file_path":"/tmp/claude-0/s/1/scratchpad/pr.md"}}'
t "Edit em pasta vizinha" sem "{\"tool_name\":\"Edit\",\"tool_input\":{\"file_path\":\"$RAIZ-outro/frontend/src/pages/x/ui/X.tsx\"}}"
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

# Checklist uma vez por arquivo e sessao; commit e PR sempre; a compactacao zera a lista
CK=$(mktemp -d); export TRACKNODE_CHECKLIST_DIR="$CK"
ed() { printf '{"session_id":"%s","tool_name":"Edit","tool_input":{"file_path":"%s"}}' "$1" "$2"; }
t "1a edicao do arquivo na sessao"      com "$(ed ck1 x.go)"
t "2a edicao do mesmo arquivo"          sem "$(ed ck1 x.go)"
t "outro arquivo na mesma sessao"       com "$(ed ck1 y.go)"
t "mesmo arquivo em outra sessao"       com "$(ed ck2 x.go)"
t "commit sempre recebe o checklist"    com "$(CMD='git commit -m x' node -e 'console.log(JSON.stringify({session_id:"ck1",tool_name:"Bash",tool_input:{command:process.env.CMD}}))')"
t "sem session_id sempre recebe"        com '{"tool_name":"Edit","tool_input":{"file_path":"x.go"}}'
printf '{"session_id":"ck1"}' | bash "$RAIZ/.claude/hooks/checklist-vistos.sh" limpa
t "depois de compactar, volta a aparecer" com "$(ed ck1 x.go)"
rm -rf "$CK"; unset TRACKNODE_CHECKLIST_DIR
exit "$falhas"
