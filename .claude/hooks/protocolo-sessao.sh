#!/usr/bin/env bash
# SessionStart (docs/harness.md): o texto em stdout entra no contexto do agente. Na nuvem, chama o preparo;
# depois só avisa o que estiver faltando (sem nada faltando, não imprime nada). Nunca falha a sessão.
set -uo pipefail
cd "${CLAUDE_PROJECT_DIR:-.}" 2>/dev/null || true

[ -f scripts/preparo-nuvem.sh ] && bash scripts/preparo-nuvem.sh 2>/dev/null || true

if [ "${CLAUDE_CODE_REMOTE:-}" = "true" ]; then instala="bash scripts/preparo-nuvem.sh --agora"; else instala="mise install && mise run hooks"; fi
avisos=()
if git rev-parse --git-dir >/dev/null 2>&1; then
  hooks_dir=$(git rev-parse --git-path hooks)
  [ -x "$hooks_dir/pre-commit" ] && [ -x "$hooks_dir/pre-push" ] ||
    avisos+=("hooks do git (pre-commit com Gitleaks, pre-push que protege hml e main) nao instalados: rode '$instala'.")
  if ! command -v gitleaks >/dev/null 2>&1 && ! [ -x "$HOME/.local/bin/gitleaks" ]; then
    if grep -qs preparando "${XDG_DATA_HOME:-$HOME/.local/share}/tracknode-preparo/estado"; then
      avisos+=("gitleaks ainda em preparo em segundo plano: commits falham ate ele terminar.")
    else
      avisos+=("gitleaks fora do PATH: commits falham. Rode '$instala'.")
    fi
  fi
  ramo=$(git branch --show-current 2>/dev/null)
  [ -n "$ramo" ] && [ "$ramo" != hml ] &&
    avisos+=("voce esta na branch '$ramo': o trabalho acontece direto na hml (git fetch origin hml && git switch hml).")
fi

if [ ${#avisos[@]} -gt 0 ]; then
  echo "[HARNESS — AVISOS]"
  for a in "${avisos[@]}"; do echo "- $a"; done
  echo "Relate estes avisos ao responsavel; nao os corrija por conta propria sem pedido."
fi
exit 0
