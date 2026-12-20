# Grupo do testa-hooks.sh: .mcp.json versionado sem servidores (ADR 0026: o Stitch saiu; MCPs locais como o
# open-pencil e o playwright entram com `claude mcp add-json -s local`). Sem segredo nem endereço literal, sem
# o Paper nem o knowledge-graph, e o pre-commit e o protocolo de sessão barram/avisam chave literal (ADR 0015).
# Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
C="$RAIZ/scripts/hooks/confere-mcp-json.js"
mj() {  # mj <nome> <condição> : registra ok/FALHA
  if eval "$2"; then echo "ok    [mcp.json: $1]"; else echo "FALHA [mcp.json: $1]"; falhas=$((falhas+1)); fi
}
confere() { printf '%s' "$1" | node "$C" >/dev/null; }
mj "o .mcp.json versionado passa na conferencia" 'node "$C" < "$RAIZ/.mcp.json"'
mj ".mcp.json versionado sem servidores" 'RAIZ="$RAIZ" node -e "
  const s = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.mcp.json\", \"utf8\")).mcpServers;
  process.exit(Object.keys(s).length === 0 ? 0 : 1)"'
mj "settings.json sem Stitch e sem enabledMcpjsonServers" 'RAIZ="$RAIZ" node -e "
  const s = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.claude/settings.json\", \"utf8\"));
  process.exit(!(\"enabledMcpjsonServers\" in s) && !JSON.stringify(s).includes(\"stitch\") ? 0 : 1)"'
mj "nenhuma configuracao cita o Paper nem o knowledge-graph" '! grep -qiE "paper|knowledge-graph" "$RAIZ/.mcp.json" "$RAIZ/.mcp.json.example" "$RAIZ/.claude/settings.json" "$RAIZ/.claude/settings.local.json.example"'
mj "design por open-pencil ou mockup HTML; open-pencil no exemplo local e liberado no settings" 'grep -q "Open-Pencil MCP" "$RAIZ/AGENTS.md" && grep -q "mockup HTML" "$RAIZ/AGENTS.md" &&
  ! grep -qi stitch "$RAIZ/AGENTS.md" "$RAIZ/CLAUDE.md" && grep -q "\"open-pencil\"" "$RAIZ/.mcp.json.example" &&
  grep -q "\"mcp__open-pencil__\*\"" "$RAIZ/.claude/settings.json"'
mj "chave literal no header e recusada" '! confere "{\"mcpServers\":{\"s\":{\"type\":\"http\",\"url\":\"https://x.example/mcp\",\"headers\":{\"X-Goog-Api-Key\":\"AIzaFicticia000000000000000000000000000\"}}}}"'
mj "Bearer literal e recusado, Bearer \${VAR} passa" '! confere "{\"mcpServers\":{\"c\":{\"type\":\"http\",\"url\":\"https://x.example\",\"headers\":{\"Authorization\":\"Bearer abc123\"}}}}" && confere "{\"mcpServers\":{\"c\":{\"type\":\"http\",\"url\":\"https://x.example\",\"headers\":{\"Authorization\":\"Bearer \${TOKEN}\"}}}}"'
mj "url com IP ou sem https e recusada; \${VAR} passa" '! confere "{\"mcpServers\":{\"c\":{\"type\":\"http\",\"url\":\"https://203.0.113.7:8000/mcp\"}}}" && ! confere "{\"mcpServers\":{\"p\":{\"type\":\"http\",\"url\":\"http://127.0.0.1:29979/mcp\"}}}" && confere "{\"mcpServers\":{\"c\":{\"type\":\"http\",\"url\":\"\${COOLIFY_MCP_URL}\"}}}"'
mj "env literal e JSON invalido sao recusados" '! confere "{\"mcpServers\":{\"m\":{\"type\":\"stdio\",\"command\":\"npx\",\"env\":{\"A\":\"/home/x\"}}}}" && ! confere "{"'
# pre-commit num repositório temporário, com gitleaks de mentira (só a conferência do .mcp.json importa aqui)
tmp=$(mktemp -d)
mkdir -p "$tmp/repo/scripts/hooks" "$tmp/bin"
cp "$RAIZ/scripts/hooks/pre-commit" "$RAIZ/scripts/hooks/confere-mcp-json.js" "$tmp/repo/scripts/hooks/"
printf '#!/bin/sh\nexit 0\n' > "$tmp/bin/gitleaks"; chmod +x "$tmp/bin/gitleaks"
git -C "$tmp/repo" init -q
pc() { (cd "$tmp/repo" && git add .mcp.json && PATH="$tmp/bin:$PATH" bash scripts/hooks/pre-commit >/dev/null 2>&1); }
cp "$RAIZ/.mcp.json" "$tmp/repo/.mcp.json"
pc; rc_bom=$?
printf '{"mcpServers":{"s":{"type":"http","url":"https://x.example/mcp","headers":{"X-Goog-Api-Key":"AIzaFicticia000000000000000000000000000"}}}}' > "$tmp/repo/.mcp.json"
pc; rc_ruim=$?
mj "pre-commit aceita o .mcp.json do repo e barra chave literal" '[ "$rc_bom" = 0 ] && [ "$rc_ruim" != 0 ]'
saida=$(cd "$tmp/repo" && PREPARO_NUVEM_SEM_FUNDO=1 CLAUDE_PROJECT_DIR="$tmp/repo" bash -c 'mkdir -p scripts && cp '"$RAIZ"'/scripts/hooks/confere-mcp-json.js scripts/hooks/ && bash '"$P" 2>/dev/null)
mj "protocolo de sessao avisa chave literal no .mcp.json" 'printf "%s" "$saida" | grep -q "X-Goog-Api-Key tem valor literal"'
rm -rf "$tmp"
exit "$falhas"
