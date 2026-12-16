#!/usr/bin/env bash
set -euo pipefail

INPUT=$(cat)
INFO=$(printf '%s' "$INPUT" | node -e '
  let d = "";
  process.stdin.on("data", c => d += c);
  process.stdin.on("end", () => {
    try {
      const j = JSON.parse(d);
      const tool = j.tool_name || "";
      const ti = j.tool_input || {};
      const filePath = ti.file_path || ti.path || "";
      const cmd = ti.command || "";
      const sessao = j.session_id || "";
      const base = String(ti.base || "");
      const head = String(ti.head || "");
      console.log(JSON.stringify({ tool, filePath, cmd, sessao, base, head }));
    } catch {
      console.log(JSON.stringify({ tool: "", filePath: "", cmd: "", sessao: "", base: "", head: "" }));
    }
  });
' 2>/dev/null || echo '{"tool":"","filePath":"","cmd":"","sessao":"","base":"","head":""}')

TOOL=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.tool)')
FILE_PATH=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.filePath)')
CMD=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.cmd)')
SESSAO=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.sessao)')
PR_BASE=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.base)')
PR_HEAD=$(printf '%s' "$INFO" | node -e 'const j=JSON.parse(require("fs").readFileSync(0,"utf8")); console.log(j.head)')

# Commit e abertura de PR (gh pr create, gh api .../pulls com campos, ferramenta MCP *create_pull_request).
COMMIT=""; PR=""
if [ "$TOOL" = "Bash" ]; then
  printf '%s' "$CMD" | grep -Eq '(^|[;&|[:space:]])git( -C [^ ]+)? commit' && COMMIT=1
  if printf '%s' "$CMD" | grep -Eq '(^|[;&|[:space:]])gh pr create' ||
    { printf '%s' "$CMD" | grep -Eq '(^|[;&|[:space:]])gh api ' &&
      printf '%s' "$CMD" | grep -Eq "repos/[^ ]+/pulls([ '\"?]|$)" &&
      printf '%s' "$CMD" | grep -Eq '(^| )(-f|-F|--field|--raw-field|--input|-X POST|--method POST)( |=|$)'; }; then
    PR=1
    # base= / head= (gh api -f) e --base / --head (gh pr create). Os atalhos -B/-H ficam de fora: no gh api, -H
    # é cabeçalho HTTP. Só vale o argumento solto (início, espaço ou aspas antes), para não ler `head=` citado no corpo do PR.
    PR_BASE=$(printf '%s' "$CMD" | grep -oE "(^|[ '\"])(base=|--base[ =])[^ '\"\`]+" | head -1 | sed -E "s/^[ '\"]?(base=|--base[ =])//" || true)
    PR_HEAD=$(printf '%s' "$CMD" | grep -oE "(^|[ '\"])(head=|--head[ =])[^ '\"\`]+" | head -1 | sed -E "s/^[ '\"]?(head=|--head[ =])//" || true)
  fi
  # No Bash o checklist só aparece no commit e na abertura de PR; Edit e Write sempre o recebem.
  if [ -z "$COMMIT" ] && [ -z "$PR" ]; then
    exit 0
  fi
elif printf '%s' "$TOOL" | grep -Eq 'create_pull_request$'; then
  PR=1
elif [ -n "$FILE_PATH" ] && [ "${FILE_PATH:0:1}" = "/" ]; then
  # Edit/Write fora do projeto (pasta temporária, scratchpad, outro repositório): nada a decidir, sem
  # checklist nem travas (ADR 0020). Caminho relativo conta como do projeto.
  RAIZ_PROJ=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
  RAIZ_FIS=$(cd "$RAIZ_PROJ" && pwd -P)
  case "$FILE_PATH" in
    "$RAIZ_PROJ"/* | "$RAIZ_FIS"/*) ;;
    *) exit 0 ;;
  esac
fi

LABEL="$FILE_PATH"
if [ -z "$LABEL" ] && [ -n "$CMD" ]; then
  LABEL="Bash: $CMD"
fi
[ -z "$LABEL" ] && LABEL="$TOOL"

# Trava de revisão (ADR 0018, corrigida no ADR 0019): commit ou PR que leva migration ou contrato entre
# módulos é recusado se o conteúdo exato de algum desses arquivos não foi revisado pelo arquiteto-revisor
# nesta sessão. No PR, os arquivos vêm da diferença base...head do próprio PR, não do HEAD local.
# TRACKNODE_REVISAO_MODO=aviso ou sem session_id: só avisa.
RV="$(dirname "${BASH_SOURCE[0]}")/revisao.sh"
AVISO_REVISAO=""
if [ -n "$COMMIT$PR" ]; then
  if [ -n "$PR" ]; then
    PEND=$(bash "$RV" pendentes "$SESSAO" pr "${PR_BASE:-hml}" "$PR_HEAD" 2>/dev/null || true)
  else
    PEND=$(bash "$RV" pendentes "$SESSAO" commit "$CMD" 2>/dev/null || true)
  fi
  if [ "${PEND:0:1}" = "?" ]; then
    AVISO_REVISAO="[REVISAO DE ARQUITETURA] Nao deu para listar os arquivos do PR (${PEND#? }): rode git fetch e confira se ele leva migration ou contrato entre modulos sem revisao.
"
  elif [ -n "$PEND" ]; then
    SENS=$(printf '%s\n' "$PEND" | head -5 | paste -sd, - | sed 's/,/, /g')
    if [ "${TRACKNODE_REVISAO_MODO:-}" != "aviso" ] && [ -n "$SESSAO" ]; then
      MOTIVO="[REVISAO DE ARQUITETURA] Recusado: este commit ou PR leva migration ou contrato entre modulos ($SENS) com conteudo que o subagente arquiteto-revisor nao revisou nesta sessao (nunca revisado, ou mudou depois da revisao). A revisao vale so para o conteudo exato revisado. Rode-o (ferramenta Agent, subagent_type arquiteto-revisor) sobre a versao final; para PR de outra branch, faca checkout dela antes. Escape do responsavel: TRACKNODE_REVISAO_MODO=aviso (ADR 0018 e 0019)."
      MOTIVO="$MOTIVO" node -e 'console.log(JSON.stringify({ hookSpecificOutput: { hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: process.env.MOTIVO } }))'
      exit 0
    fi
    AVISO_REVISAO="[REVISAO DE ARQUITETURA] Este commit ou PR leva migration ou contrato entre modulos ($SENS) com conteudo nao revisado pelo arquiteto-revisor nesta sessao (CLAUDE.md).
"
  fi
  # Autorizacao (backend/internal/auth, fora testes): so o PR, e so aviso, nunca recusa (CLAUDE.md).
  if [ -n "$PR" ]; then
    AUTH=$(bash "$RV" auth-pr "$SESSAO" "${PR_BASE:-hml}" "$PR_HEAD" 2>/dev/null | head -5 | paste -sd, - | sed 's/,/, /g' || true)
    if [ -n "$AUTH" ]; then
      AVISO_REVISAO="${AVISO_REVISAO}[REVISAO DE ARQUITETURA] Este PR mexe em autorizacao ($AUTH) com conteudo nao revisado pelo arquiteto-revisor nesta sessao: um erro ali abre ou fecha acesso para todos. Aviso, nao recusa (CLAUDE.md).
"
    fi
  fi
fi

# Skills do dominio do arquivo ainda nao carregadas nesta sessao (ADR 0012).
# Modo padrao: a 1a edicao de cada skill que falta e recusada (permissionDecision deny, sem
# perguntar nada a ninguem) com o nome da skill; a recusa fica gravada e a proxima tentativa
# passa, com ou sem a skill, so com o aviso no contexto. TRACKNODE_SKILL_MODO=aviso: nunca recusa.
SD="$(dirname "${BASH_SOURCE[0]}")/skills-dominio.sh"
AVISO_SKILL=""
if [ -n "$FILE_PATH" ]; then
  FALTAM=$(bash "$SD" faltam "$SESSAO" "$FILE_PATH" 2>/dev/null || true)
  if [ -n "$FALTAM" ]; then
    LISTA=$(printf '%s\n' "$FALTAM" | paste -sd, - | sed 's/,/, /g')
    if [ "${TRACKNODE_SKILL_MODO:-}" != "aviso" ]; then
      # shellcheck disable=SC2086
      NOVAS=$(bash "$SD" recusa "$SESSAO" $FALTAM 2>/dev/null | paste -sd, - | sed 's/,/, /g' || true)
      if [ -n "$NOVAS" ]; then
        MOTIVO="[SKILL DO DOMINIO] Edicao recusada uma vez: $FILE_PATH e do dominio da skill $NOVAS, que ainda nao foi carregada nesta sessao. Chame-a com a ferramenta Skill e repita a edicao. Esta recusa nao se repete nesta sessao (ADR 0012)."
        MOTIVO="$MOTIVO" node -e 'console.log(JSON.stringify({ hookSpecificOutput: { hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: process.env.MOTIVO } }))'
        exit 0
      fi
    fi
    AVISO_SKILL="[SKILL DO DOMINIO] Antes de seguir editando, chame com a ferramenta Skill: $LISTA. Este arquivo e do dominio dela(s) e ela(s) ainda nao foi(ram) carregada(s) nesta sessao. O aviso some depois de carregar.
"
  fi
fi

# MCP de design antes de editar tela (ADR 0016 e 0017; so aviso por padrao desde o ADR 0020): edicao de
# tela numa sessao que ainda nao chamou mcp__stitch__* nem mcp__open-pencil__* recebe o aviso. So com
# TRACKNODE_DESIGN_MODO=trava (e STITCH_API_KEY e session_id) a edicao e recusada ate a consulta.
DM="$(dirname "${BASH_SOURCE[0]}")/design-mcp.sh"
AVISO_DESIGN=""
if [ -n "$FILE_PATH" ] && [ -n "$(bash "$DM" falta "$SESSAO" "$FILE_PATH" 2>/dev/null || true)" ]; then
  if [ "${TRACKNODE_DESIGN_MODO:-}" = "trava" ] && [ -n "${STITCH_API_KEY:-}" ] && [ -n "$SESSAO" ]; then
    MOTIVO="[MCP DE DESIGN] Edicao recusada (TRACKNODE_DESIGN_MODO=trava): $FILE_PATH e arquivo de tela, e esta sessao ainda nao consultou o MCP de design. A edicao e recusada ate a sessao consultar o Stitch (mcp__stitch__list_projects, list_screens, get_screen; o Open-Pencil so como alternativa, AGENTS.md). Tela nova ou mudada precisa ainda do desenho aprovado pelo responsavel (link do projeto e imagem da tela na conversa, ADR 0017). Sem a variavel, so avisa (ADR 0020)."
    MOTIVO="$MOTIVO" node -e 'console.log(JSON.stringify({ hookSpecificOutput: { hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: process.env.MOTIVO } }))'
    exit 0
  fi
  SEM_CHAVE=""
  [ -z "${STITCH_API_KEY:-}" ] && SEM_CHAVE=" STITCH_API_KEY ausente: so aviso, sem recusa."
  AVISO_DESIGN="[MCP DE DESIGN] Arquivo de tela: confira o desenho aprovado no Stitch (ou, se ele estiver indisponivel, no Open-Pencil) antes de seguir; esta sessao ainda nao consultou o MCP de design. Tela nova ou mudada so se codifica depois do \"aprovado\" do responsavel (ADR 0017).${SEM_CHAVE} O aviso some depois da primeira chamada ao MCP.
"
fi

# Teste de tela leve antes do PR (ADR 0020): PR que leva codigo do frontend (frontend/src, fora testes
# unitarios) recebe o pedido de rodar `pnpm tela` em frontend/. Nunca recusa.
AVISO_TELA=""
if [ -n "$PR" ]; then
  # Sem pipe até o grep -q: com pipefail, o SIGPIPE de quem escreve faria o if falhar mesmo com o arquivo.
  ARQS_PR=$(bash "$RV" arquivos-pr "${PR_BASE:-hml}" "$PR_HEAD" 2>/dev/null || true)
  if printf '%s\n' "$ARQS_PR" | awk '/^frontend\/src\// && !/\.test\.tsx?$/ { achou = 1 } END { exit !achou }'; then
    AVISO_TELA="[TESTE DE TELA] Este PR mexe no frontend: antes de abri-lo, rode o teste de tela leve (pasta frontend/: pnpm tela; API simulada, celular emulado, fora do CI) e diga o resultado ao responsavel (ADR 0020).
"
  fi
fi

# Trava de docs (ADR 0018): edicao num modulo e recusada ate a sessao ler, com a ferramenta Read, o documento
# dele em docs/. Modulo sem documento, TRACKNODE_DOCS_MODO=aviso ou sem session_id: so avisa.
DOCS="$(dirname "${BASH_SOURCE[0]}")/docs-modulo.sh"
AVISO_DOCS=""
if [ -n "$FILE_PATH" ]; then
  read -r D_TIPO D_DOC D_MOD < <(bash "$DOCS" falta "$SESSAO" "$FILE_PATH" 2>/dev/null || true) || true
  if [ "${D_TIPO:-}" = "doc" ]; then
    if [ "${TRACKNODE_DOCS_MODO:-}" != "aviso" ] && [ -n "$SESSAO" ]; then
      MOTIVO="[DOCS DO MODULO] Edicao recusada: $FILE_PATH e do modulo $D_MOD, e esta sessao ainda nao leu o documento dele, $D_DOC. Leia-o com a ferramenta Read (cat no Bash nao conta) e repita. A recusa se repete ate a leitura. Escape do responsavel: TRACKNODE_DOCS_MODO=aviso (ADR 0018)."
      MOTIVO="$MOTIVO" node -e 'console.log(JSON.stringify({ hookSpecificOutput: { hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: process.env.MOTIVO } }))'
      exit 0
    fi
    AVISO_DOCS="[DOCS DO MODULO] $FILE_PATH e do modulo $D_MOD: leia $D_DOC (ferramenta Read) antes de seguir.
"
  elif [ "${D_TIPO:-}" = "sem" ]; then
    AVISO_DOCS="[DOCS DO MODULO] O modulo $D_DOC ainda nao tem documento em docs/ (seção em docs/arquitetura.md): crie-o na mesma mudanca (AGENTS.md, memoria do projeto).
"
  fi
fi

# No PreToolUse, texto puro em stdout nao chega ao agente: o checklist precisa
# ir em JSON (hookSpecificOutput.additionalContext). Nao define permissionDecision,
# entao as regras de permissao continuam valendo.

# Checklist uma vez por arquivo e sessao: a 2a edicao do mesmo arquivo na mesma sessao nao repete o
# checklist (so os avisos, se houver). Commit e PR sempre o recebem. Os arquivos ja vistos ficam fora do
# repositorio; a compactacao apaga a lista (checklist-vistos.sh limpa), porque o texto sai do contexto.
CK_MOSTRAR=1
if [ -z "$COMMIT$PR" ] && [ -n "$FILE_PATH" ] && [ -n "$SESSAO" ]; then
  CK_DIR="${TRACKNODE_CHECKLIST_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/tracknode-checklist}/$(printf '%s' "$SESSAO" | tr -cd 'A-Za-z0-9_-')"
  if [ -f "$CK_DIR/vistos" ] && grep -qxF -- "$FILE_PATH" "$CK_DIR/vistos" 2>/dev/null; then
    CK_MOSTRAR=""
  elif mkdir -p "$CK_DIR" 2>/dev/null; then
    printf '%s\n' "$FILE_PATH" >> "$CK_DIR/vistos" 2>/dev/null || true
  fi
fi
AVISOS="${AVISO_REVISAO}${AVISO_SKILL}${AVISO_DESIGN}${AVISO_TELA}${AVISO_DOCS}"
if [ -z "$CK_MOSTRAR" ]; then
  [ -n "$AVISOS" ] || exit 0
  CORPO="$AVISOS"
else
  CORPO="${AVISOS}[CHECKLIST PRE-EDICAO${LABEL:+ — $LABEL}]
1. Skill da tarefa carregada, docs/ do modulo lido e, pelo indice docs/adr/indice.md, a ADR do assunto consultada?
2. Codigo de produto em contrato entre modulos, proof, migration, repositorio multi-SGBD ou autorizacao (no PR): passou pelo arquiteto-revisor? (CI, docs e harness: nao se aplica)
3. No escopo do pedido, editado so com Edit/Write, com docs/ atualizado se a mudanca for estrutural ou mudar regra de negocio do modulo?
"
fi
printf '%s' "$CORPO" | node -e 'console.log(JSON.stringify({ hookSpecificOutput: { hookEventName: "PreToolUse", additionalContext: require("fs").readFileSync(0, "utf8") } }))'
