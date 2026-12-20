# Grupo do testa-hooks.sh: knowledge-graph versionado (docs/knowledge-graph.jsonl, decisão memoria-do-projeto).
# Linha ilegível o servidor de memória pula sem avisar, e relação para entidade que não existe engana quem lê.
# Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
ok() { if eval "$2"; then echo "ok    [grafo: $1]"; else echo "FALHA [grafo: $1]"; falhas=$((falhas+1)); fi; }
G="$RAIZ/docs/knowledge-graph.jsonl"
confere() { node -e '
  const linhas = require("fs").readFileSync(process.argv[1], "utf8").split("\n").filter(l => l.trim());
  const nomes = new Set(), erros = [];
  const rels = [];
  linhas.forEach((l, i) => {
    let o; try { o = JSON.parse(l) } catch { return erros.push(`linha ${i + 1}: JSON invalido`) }
    if (o.type === "entity") {
      if (typeof o.name !== "string" || typeof o.entityType !== "string" || !Array.isArray(o.observations) || o.observations.some(x => typeof x !== "string"))
        return erros.push(`linha ${i + 1}: entidade sem name, entityType ou observations de texto`);
      if (nomes.has(o.name)) erros.push(`linha ${i + 1}: entidade repetida ${o.name}`);
      nomes.add(o.name);
    } else if (o.type === "relation") {
      if (![o.from, o.to, o.relationType].every(x => typeof x === "string")) return erros.push(`linha ${i + 1}: relacao incompleta`);
      rels.push([i + 1, o]);
    } else erros.push(`linha ${i + 1}: type desconhecido`);
  });
  for (const [n, r] of rels) for (const lado of [r.from, r.to]) if (!nomes.has(lado)) erros.push(`linha ${n}: relacao para entidade inexistente ${lado}`);
  if (erros.length) { console.log(erros.map(e => "  (" + e + ")").join("\n")); process.exit(1) }' "$1"; }
ok "toda linha e entidade ou relacao valida, sem nome repetido nem relacao solta" 'confere "$G"'
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
{ cat "$G"; echo '{"type":"relation","from":"memoria-do-projeto","to":"nao-existe","relationType":"x"}'; } > "$tmp/solta.jsonl"
ok "relacao para entidade inexistente e acusada" '! confere "$tmp/solta.jsonl" >/dev/null'
{ cat "$G"; echo '{"type":"entity","name":"x","entityType":"decisao",'; } > "$tmp/quebrada.jsonl"
ok "linha quebrada e acusada" '! confere "$tmp/quebrada.jsonl" >/dev/null'
exit "$falhas"
