# Grupo do testa-hooks.sh: índice de ADRs (ADR 0021). Cada ADR de docs/adr/ tem uma linha só no índice, com
# estado conhecido; "substituída" sempre diz por qual; toda substituta citada existe; nenhuma ADR remenda outra
# no cabeçalho. Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
ai() {  # ai <nome> <condição> : registra ok/FALHA
  if eval "$2"; then echo "ok    [adr: $1]"; else echo "FALHA [adr: $1]"; falhas=$((falhas+1)); fi
}
I="$RAIZ/docs/adr/indice.md"
# Linhas de dados do índice, como "NNNN|estado|substituída por"
linhas() { awk -F'|' 'NR>2 && NF>=5 { gsub(/^ +| +$/, "", $2); gsub(/^ +| +$/, "", $4); gsub(/^ +| +$/, "", $5); print $2 "|" $4 "|" $5 }' "$I"; }
arquivos() { find "$RAIZ/docs/adr" -name '[0-9][0-9][0-9][0-9]-*.md' -printf '%f\n' | cut -c1-4 | sort; }

ai "cabecalho do indice tem estado e substituida por" 'head -1 "$I" | grep -q "| Estado | Substituída por |"'
ai "cada ADR tem exatamente uma linha no indice" '[ "$(linhas | cut -d"|" -f1 | sort)" = "$(arquivos)" ]'
ai "estado e vale, substituida, abandonada ou proposta" '! linhas | cut -d"|" -f2 | grep -qvxE "vale|substituída|abandonada|proposta"'
ai "substituida sempre diz por qual" '! linhas | awk -F"|" "\$2 == \"substituída\" && \$3 == \"\"" | grep -q .'
ai "toda substituta citada existe" 'ok=1; for n in $(linhas | cut -d"|" -f3 | grep -oE "[0-9]{4}"); do
  [ -n "$(find "$RAIZ/docs/adr" -name "$n-*.md")" ] || { ok=0; echo "  (substituta inexistente: $n)"; }; done; [ "$ok" = 1 ]'
ai "nenhum cabecalho de ADR remenda outra (Corrige/Desde o ADR/foi substituida)" '! grep -lE "^- (Corrige|Desde o ADR|Muda a regra)|^- Status:.*(substituíd|corrigid)" "$RAIZ"/docs/adr/0*.md | grep -q .'
ai "CLAUDE.md e AGENTS.md mandam ler o indice e abrir so a ADR do assunto" 'grep -q "docs/adr/indice.md" "$RAIZ/CLAUDE.md" && grep -q "Leia o índice, não as ADRs" "$RAIZ/AGENTS.md"'
exit "$falhas"
