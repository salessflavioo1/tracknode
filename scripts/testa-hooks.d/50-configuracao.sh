# Grupo do testa-hooks.sh: configuração do Claude Code e do teste de tela. Recebe RAIZ, H e P; sai com o nº de falhas.
falhas=0
ok() { if eval "$2"; then echo "ok    [configuracao: $1]"; else echo "FALHA [configuracao: $1]"; falhas=$((falhas+1)); fi; }
S="$RAIZ/.claude/settings.json"
ok "settings.json e JSON valido" 'node -e "JSON.parse(require(\"fs\").readFileSync(process.argv[1],\"utf8\"))" "$S"'
ok "todo hook do settings.json aponta para um arquivo que existe" 'node -e "
  const s = JSON.parse(require(\"fs\").readFileSync(process.argv[1], \"utf8\"));
  const cmds = Object.values(s.hooks || {}).flat().flatMap(m => m.hooks).map(h => h.command);
  const faltam = cmds.map(c => (c.match(/\.claude\/hooks\/[^\" ]+/) || [\"?\"])[0]).filter(p => !require(\"fs\").existsSync(process.argv[2] + \"/\" + p));
  if (faltam.length) { console.log(faltam.join(\" \")); process.exit(1) }" "$S" "$RAIZ"'
ok "pnpm tela tem config propria, com celular emulado e API simulada" '
  grep -q "\"tela\": \"playwright test -c playwright.tela.config.ts\"" "$RAIZ/frontend/package.json" &&
  grep -q "Pixel 7" "$RAIZ/frontend/playwright.tela.config.ts" && grep -q "page.route" "$RAIZ/frontend/tela/"*.spec.ts'
exit "$falhas"
