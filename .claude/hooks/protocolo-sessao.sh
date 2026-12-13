#!/usr/bin/env bash
# SessionStart (início, retomada e pós-compactação): o texto em stdout entra no contexto do agente.
# Além do protocolo, confere o próprio harness e avisa o que estiver quebrado. Nunca falha a sessão.
set -uo pipefail

cd "${CLAUDE_PROJECT_DIR:-.}" 2>/dev/null || true

cat << 'MSG'
[PROTOCOLO OBRIGATORIO DO PROJETO]
- Nao pule etapas por parecer "pequena correcao" ou pos-compactacao de contexto. Apos compactar, RELEIA os arquivos antes de edita-los: o resumo nao substitui o codigo.
- Leia/siga AGENTS.md e CLAUDE.md. Carregue a skill da tarefa antes de codar: arquitetura-modular, go-idiomatico, frontend-fsd ou testes-pragmaticos.
- Consulte o MCP knowledge-graph (search_nodes) antes de mexer em modulos/contratos. O grafo e pista; o codigo e a verdade: divergiu, confira no codigo e corrija o grafo.
- Achados de subagentes sao hipoteses: confirme no arquivo (caminho:linha) antes de agir ou relatar.
- Use explorador-rapido para mapear/logs e arquiteto-revisor antes de alterar contratos, migrations ou repositorios multi-SGBD.
- Escopo: faca so o pedido. Nao remova testes, CI, hooks ou checagens; nao crie deploy/integracao com producao; nao mude arquivos do harness sem pedido explicito.
- Trabalhe em branch propria (claude/<tema>) a partir da hml; commit e push livres nela. Nunca push direto na hml/main nem merge de PR sem pedido: o responsavel aprova no PR para a hml.
- UI: alinhe no Paper/Open-Pencil MCP antes de implementar em FSD e valide via Playwright MCP em artifacts/screenshots/<fluxo>.png (so dados ficticios).
- Seguranca: proibido versionar segredos/IPs de servidor, usar git add -f ou pular hooks (--no-verify).
MSG

avisos=()

# 1) Knowledge-graph com caminho próprio do projeto (sem isso ele fica no cache do npx: compartilhado e volátil).
if [ -f .mcp.json ]; then
  mem=$(node -e '
    try {
      const j = JSON.parse(require("fs").readFileSync(".mcp.json", "utf8"));
      const m = (j.mcpServers || {}).memory;
      if (!m) { console.log("sem-memory"); process.exit(0); }
      const p = (m.env || {}).MEMORY_FILE_PATH || "";
      if (!p) console.log("sem-caminho");
      else if (p.includes("<")) console.log("placeholder");
      else console.log("ok");
    } catch { console.log("invalido"); }
  ' 2>/dev/null || echo "invalido")
  case "$mem" in
    sem-caminho) avisos+=("knowledge-graph SEM MEMORY_FILE_PATH no .mcp.json: o grafo fica no cache do npx (compartilhado entre projetos e apagado em limpezas). Veja .mcp.json.example.") ;;
    placeholder) avisos+=("MEMORY_FILE_PATH do .mcp.json ainda tem placeholder <...>: preencha com o caminho absoluto do projeto.") ;;
    invalido) avisos+=(".mcp.json invalido (JSON nao parseia).") ;;
  esac
  if grep -Eq '"(Authorization|authorization)"[^$]*"Bearer [A-Za-z0-9|]{20,}' .mcp.json 2>/dev/null; then
    avisos+=(".mcp.json tem token literal: use \${VARIAVEL} de ambiente.")
  fi
else
  avisos+=("sem .mcp.json: copie .mcp.json.example e preencha (nunca versione o .mcp.json).")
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
  command -v gitleaks >/dev/null 2>&1 || avisos+=("gitleaks fora do PATH: rode 'mise install'.")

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
