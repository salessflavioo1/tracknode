#!/usr/bin/env bash
# Testa os hooks do harness: roda cada grupo de scripts/testa-hooks.d/*.sh (em ordem de nome, cada um
# num bash próprio) e soma as falhas. Rode da raiz do projeto: bash scripts/testa-hooks.sh
# (sai com 1 se algum caso falhar).
# Caso novo de um assunto novo vai num arquivo novo da pasta (ex.: 60-<assunto>.sh), sem mexer nos
# outros (ADR 0014). Cada grupo recebe RAIZ, H e P, imprime "ok    [...]" ou "FALHA [...]" por caso
# e sai com o nº de falhas.
RAIZ="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
H="$RAIZ/.claude/hooks/pre-edicao.sh"
P="$RAIZ/.claude/hooks/protocolo-sessao.sh"
export RAIZ H P
falhas=0
for grupo in "$RAIZ"/scripts/testa-hooks.d/*.sh; do
  # O checklist uma vez por arquivo e sessão grava estado; cada grupo ganha uma pasta própria, para não herdar
  # os "arquivos vistos" de outro grupo nem de uma rodada anterior (nem tocar no cache real).
  export TRACKNODE_CHECKLIST_DIR; TRACKNODE_CHECKLIST_DIR=$(mktemp -d)
  saida=$(bash "$grupo" 2>&1); rc=$?
  rm -rf "$TRACKNODE_CHECKLIST_DIR"
  [ -n "$saida" ] && printf '%s\n' "$saida"
  n=$(printf '%s\n' "$saida" | grep -c '^FALHA')
  falhas=$((falhas+n))
  # Grupo que termina com um código diferente do nº de FALHA impressas quebrou no meio (ex.: erro de sintaxe).
  if [ "$rc" != "$n" ]; then
    echo "FALHA [grupo $(basename "$grupo") saiu com $rc, mas imprimiu $n FALHA]"; falhas=$((falhas+1))
  fi
done
echo "falhas=$falhas"
[ "$falhas" -eq 0 ]
