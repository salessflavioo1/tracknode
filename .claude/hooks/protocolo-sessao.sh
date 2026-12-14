#!/usr/bin/env bash
# SessionStart (início, retomada e pós-compactação): o texto em stdout entra no contexto do agente.
# Além do protocolo, confere o próprio harness e avisa o que estiver quebrado. Nunca falha a sessão.
set -uo pipefail

cd "${CLAUDE_PROJECT_DIR:-.}" 2>/dev/null || true

# Sessão na nuvem: prepara hooks do git e ferramentas (ADR 0011). Fora da nuvem o script não faz nada.
[ -f scripts/preparo-nuvem.sh ] && bash scripts/preparo-nuvem.sh 2>/dev/null || true

cat << 'MSG'
[PROTOCOLO OBRIGATORIO DO PROJETO]
- Nao pule etapas por parecer "pequena correcao" ou pos-compactacao de contexto. Apos compactar, RELEIA os arquivos antes de edita-los: o resumo nao substitui o codigo.
- Leia/siga AGENTS.md e CLAUDE.md. Carregue a skill da tarefa antes de codar: arquitetura-modular, go-idiomatico, frontend-fsd ou testes-pragmaticos.
- Antes de mexer em modulos/contratos, consulte docs/arquitetura.md, docs/regras-operacionais.md e as ADRs em docs/adr/ (fonte de verdade, ADR 0005). O codigo e a verdade: divergiu, confira no codigo e corrija o documento. O knowledge-graph local, se existir, e so uma pista e nao e atualizado.
- Achados de subagentes sao hipoteses: confirme no arquivo (caminho:linha) antes de agir ou relatar.
- Use explorador-rapido para mapear/logs e arquiteto-revisor antes de alterar contratos, migrations ou repositorios multi-SGBD.
- Escopo: faca so o pedido. Nao remova testes, CI, hooks ou checagens; nao crie deploy/integracao com producao; nao mude arquivos do harness sem pedido explicito.
- Trabalhe em branch propria (claude/<tema>) a partir da hml; commit e push livres nela. Nunca push direto na hml/main nem merge de PR sem pedido: o responsavel aprova no PR para a hml.
- UI: alinhe no Paper/Open-Pencil MCP antes de implementar em FSD e valide via Playwright MCP em artifacts/screenshots/<fluxo>.png (so dados ficticios).
- Seguranca: proibido versionar segredos/IPs de servidor, usar git add -f ou pular hooks (--no-verify).
MSG

avisos=()

# 1) .mcp.json local: só confere o que existir. A ausência do arquivo, do grafo ou do servidor
#    knowledge-graph não é aviso (sessões na nuvem não os têm; a memória é docs/ e as ADRs).
if [ -f .mcp.json ]; then
  if ! node -e 'JSON.parse(require("fs").readFileSync(".mcp.json", "utf8"))' 2>/dev/null; then
    avisos+=(".mcp.json invalido (JSON nao parseia).")
  fi
  if grep -Eq '"(Authorization|authorization)"[^$]*"Bearer [A-Za-z0-9|]{20,}' .mcp.json 2>/dev/null; then
    avisos+=(".mcp.json tem token literal: use \${VARIAVEL} de ambiente.")
  fi
fi

# 2) .mcp.json e estado local fora do Git.
if git rev-parse --git-dir >/dev/null 2>&1; then
  for f in .mcp.json .claude/settings.local.json .claude/knowledge-graph.jsonl; do
    if git ls-files --error-unmatch "$f" >/dev/null 2>&1; then
      avisos+=("$f esta VERSIONADO: remova do indice (git rm --cached) e confira o .gitignore.")
    fi
  done

  # 3) Pre-commit do Gitleaks instalado.
  hooks_dir=$(git config core.hooksPath 2>/dev/null || echo "$(git rev-parse --git-dir)/hooks")
  if [ ! -x "$hooks_dir/pre-commit" ]; then
    avisos+=("pre-commit do Gitleaks NAO instalado: rode 'mise run hooks'.")
  fi
  if [ ! -x "$hooks_dir/pre-push" ]; then
    avisos+=("pre-push NAO instalado (barreira contra push direto em hml/main): rode 'mise run hooks'.")
  fi
  if ! command -v gitleaks >/dev/null 2>&1 && ! [ -x "$HOME/.local/bin/gitleaks" ]; then
    if grep -qs preparando "${XDG_DATA_HOME:-$HOME/.local/share}/tracknode-preparo/estado"; then
      avisos+=("gitleaks ainda em preparo (scripts/preparo-nuvem.sh em segundo plano): commits falham ate ele terminar.")
    else
      avisos+=("gitleaks fora do PATH: rode 'mise install'.")
    fi
  fi

  # 4) Harness alterado e não commitado (guardrail desligado sem querer, ou de propósito).
  alterados=$(git status --porcelain -- .claude/settings.json .claude/hooks .claude/agents .claude/skills CLAUDE.md AGENTS.md scripts/hooks .github/workflows .gitleaks.toml .gitignore 2>/dev/null | head -10)
  if [ -n "$alterados" ]; then
    avisos+=("arquivos do harness com mudancas nao commitadas (confira com git diff antes de seguir):
$alterados")
  fi

  # 5) Branch.
  branch=$(git branch --show-current 2>/dev/null || true)
  [ "$branch" = "main" ] && avisos+=("voce esta na main: o trabalho acontece na hml.")
fi

[ -f .claude/settings.json ] || avisos+=("sem .claude/settings.json versionado: permissoes e hooks so existem nesta maquina.")

if [ ${#avisos[@]} -gt 0 ]; then
  echo
  echo "[HARNESS — AVISOS]"
  for a in "${avisos[@]}"; do echo "- $a"; done
  echo "Relate estes avisos ao responsavel antes de comecar; nao os corrija por conta propria sem pedido."
fi
exit 0
