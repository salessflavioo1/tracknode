# Grupo do testa-hooks.sh: protocolo de sessão (SessionStart) e knowledge-graph congelado (ADR 0005).
# Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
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
exit "$falhas"
