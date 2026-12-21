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
ok ".mcp.json e JSON valido, sem servidor com cabecalho ou URL (segredo fica no escopo local)" 'node -e "
  const m = JSON.parse(require(\"fs\").readFileSync(process.argv[1], \"utf8\")).mcpServers;
  const ruins = Object.entries(m).filter(([, c]) => c.headers || c.url || c.env).map(([n]) => n);
  if (ruins.length) { console.log(ruins.join(\" \")); process.exit(1) }" "$RAIZ/.mcp.json"'
ok "settings.json aprova exatamente os servidores do .mcp.json" 'node -e "
  const fs = require(\"fs\");
  const m = Object.keys(JSON.parse(fs.readFileSync(process.argv[1], \"utf8\")).mcpServers).sort().join();
  const a = (JSON.parse(fs.readFileSync(process.argv[2], \"utf8\")).enabledMcpjsonServers || []).slice().sort().join();
  if (m !== a) { console.log(m + \" x \" + a); process.exit(1) }" "$RAIZ/.mcp.json" "$S"'
ok "pnpm tela tem config propria, com celular emulado e API simulada" '
  grep -q "\"tela\": \"playwright test -c playwright.tela.config.ts\"" "$RAIZ/frontend/package.json" &&
  grep -q "Pixel 7" "$RAIZ/frontend/playwright.tela.config.ts" && grep -q "page.route" "$RAIZ/frontend/tela/"*.spec.ts'
# Lançador do Playwright no .mcp.json, com um npx falso que só mostra os argumentos.
stub=$(mktemp -d); printf '#!/bin/sh\necho "$*"\n' > "$stub/npx"; chmod +x "$stub/npx"
pw=$(node -e 'console.log(JSON.parse(require("fs").readFileSync(process.argv[1], "utf8")).mcpServers.playwright.args[1])' "$RAIZ/.mcp.json")
local_args=$(PATH="$stub:$PATH" env -u CLAUDE_CODE_REMOTE node -e "$pw" </dev/null)
nuvem_args=$(PATH="$stub:$PATH" CLAUDE_CODE_REMOTE=true XDG_DATA_HOME=/dados node -e "$pw" </dev/null)
ok "playwright no local abre o navegador com janela, sem argumentos da nuvem" '[ "$local_args" = "-y @playwright/mcp@0.0.88" ]'
ok "playwright na nuvem usa o Chromium do preparo, sem janela" 'case "$nuvem_args" in *--headless*"--executable-path /dados/tracknode-preparo/navegador/chromium"*) true;; *) false;; esac'
rm -rf "$stub"
exit "$falhas"
