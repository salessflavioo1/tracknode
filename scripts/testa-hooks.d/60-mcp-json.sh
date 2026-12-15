# Grupo do testa-hooks.sh: .mcp.json versionado só com o Stitch (ADR 0015). Sem segredo nem endereço
# literal, sem o Paper, e o pre-commit e o protocolo de sessão barram/avisam chave literal.
# Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
C="$RAIZ/scripts/hooks/confere-mcp-json.js"
mj() {  # mj <nome> <condição> : registra ok/FALHA
  if eval "$2"; then echo "ok    [mcp.json: $1]"; else echo "FALHA [mcp.json: $1]"; falhas=$((falhas+1)); fi
}
confere() { printf '%s' "$1" | node "$C" >/dev/null; }
mj "o .mcp.json versionado passa na conferencia" 'node "$C" < "$RAIZ/.mcp.json"'
mj "Stitch em https://stitch.googleapis.com/mcp com X-Goog-Api-Key de STITCH_API_KEY" 'RAIZ="$RAIZ" node -e "
  const s = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.mcp.json\", \"utf8\")).mcpServers.stitch;
  process.exit(s.type === \"http\" && s.url === \"https://stitch.googleapis.com/mcp\" && s.headers[\"X-Goog-Api-Key\"] === \"\${STITCH_API_KEY}\" ? 0 : 1)"'
mj "settings.json habilita o stitch e libera so ferramentas de leitura" 'RAIZ="$RAIZ" node -e "
  const s = JSON.parse(require(\"fs\").readFileSync(process.env.RAIZ + \"/.claude/settings.json\", \"utf8\"));
  const st = s.permissions.allow.filter(a => a.startsWith(\"mcp__stitch\"));
  process.exit(s.enabledMcpjsonServers.includes(\"stitch\") && st.length > 0 && st.every(a => /__(list|get)_/.test(a)) ? 0 : 1)"'
mj "nenhuma configuracao cita o Paper" '! grep -qi paper "$RAIZ/.mcp.json" "$RAIZ/.mcp.json.example" "$RAIZ/.claude/settings.json" "$RAIZ/.claude/settings.local.json.example"'
mj "Stitch e o padrao de design e o open-pencil fica como alternativa local" 'linha=$(grep "Telas e fluxos novos" "$RAIZ/AGENTS.md") &&
  printf "%s" "$linha" | grep -q "Stitch MCP, a ferramenta de design padrão" && printf "%s" "${linha%%Open-Pencil*}" | grep -q Stitch &&
  grep -q "Open-Pencil MCP (alternativa ao Stitch" "$RAIZ/AGENTS.md" && grep -q "\"open-pencil\"" "$RAIZ/.mcp.json.example" &&
  grep -q "\"mcp__open-pencil__\*\"" "$RAIZ/.claude/settings.json" && ! grep -qi pencil "$RAIZ/.mcp.json"'
mj "chave literal no header e recusada" '! confere "{\"mcpServers\":{\"s\":{\"type\":\"http\",\"url\":\"https://stitch.googleapis.com/mcp\",\"headers\":{\"X-Goog-Api-Key\":\"AIzaFicticia000000000000000000000000000\"}}}}"'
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
printf '{"mcpServers":{"stitch":{"type":"http","url":"https://stitch.googleapis.com/mcp","headers":{"X-Goog-Api-Key":"AIzaFicticia000000000000000000000000000"}}}}' > "$tmp/repo/.mcp.json"
pc; rc_ruim=$?
mj "pre-commit aceita o .mcp.json do repo e barra chave literal" '[ "$rc_bom" = 0 ] && [ "$rc_ruim" != 0 ]'
saida=$(cd "$tmp/repo" && PREPARO_NUVEM_SEM_FUNDO=1 CLAUDE_PROJECT_DIR="$tmp/repo" bash -c 'mkdir -p scripts && cp '"$RAIZ"'/scripts/hooks/confere-mcp-json.js scripts/hooks/ && bash '"$P" 2>/dev/null)
mj "protocolo de sessao avisa chave literal no .mcp.json" 'printf "%s" "$saida" | grep -q "X-Goog-Api-Key tem valor literal"'
rm -rf "$tmp"
exit "$falhas"
