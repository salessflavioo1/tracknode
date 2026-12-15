# Grupo do testa-hooks.sh: o pre-edicao.sh nunca bloqueia, e o checklist (JSON additionalContext)
# aparece só em Edit, Write e git commit. Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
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
exit "$falhas"
