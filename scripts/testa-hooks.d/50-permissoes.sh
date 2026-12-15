# Grupo do testa-hooks.sh: permissões (ADR 0010). O settings.json é JSON válido, sem regras ask nem deny
# e com defaultMode acceptEdits. Recebe RAIZ, H e P do testa-hooks.sh; sai com o nº de falhas.
falhas=0
if RAIZ="$RAIZ" node -e '
const p = JSON.parse(require("fs").readFileSync(process.env.RAIZ + "/.claude/settings.json", "utf8")).permissions || {};
process.exit(p.ask === undefined && p.deny === undefined && Array.isArray(p.allow) && p.defaultMode === "acceptEdits" ? 0 : 1);
'; then
  echo "ok    [settings.json sem ask nem deny, com acceptEdits]"
else
  echo "FALHA [settings.json sem ask nem deny, com acceptEdits]"; falhas=$((falhas+1))
fi
exit "$falhas"
