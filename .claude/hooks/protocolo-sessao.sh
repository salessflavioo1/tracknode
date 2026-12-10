#!/usr/bin/env bash
set -euo pipefail

cat << 'MSG'
[PROTOCOLO OBRIGATORIO DO PROJETO]
- Nao pule etapas por parecer "pequena correcao" ou pos-compactacao de contexto.
- Leia/siga AGENTS.md e CLAUDE.md.
- Carregue a skill da tarefa antes de codar: arquitetura-modular, go-idiomatico, frontend-fsd ou testes-pragmaticos.
- Consulte o MCP knowledge-graph (search_nodes) antes de mexer em modulos/contratos; atualize o grafo ao concluir mudancas estruturais.
- Use explorador-rapido para mapear/logs e arquiteto-revisor antes de alterar contratos, migrations ou repositorios multi-SGBD (PostgreSQL LTS, MySQL 8.0, MySQL LTS, MariaDB LTS).
- UI: alinhe no Paper MCP ou Open-Pencil MCP antes de implementar em FSD e valide no navegador via Playwright MCP salvando em artifacts/screenshots/<fluxo>.png (apenas dados ficticios).
- Seguranca: proibido versionar segredos/IPs de servidor, usar git add -f ou pular hooks (--no-verify).
MSG
