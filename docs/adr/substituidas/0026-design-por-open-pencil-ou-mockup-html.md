# 0026. Design por Open-Pencil ou mockup HTML, sem o Stitch

- Status: aprovada (pedido do responsável em 2026-12-20: o Stitch não é mais usado)
- Data: 2026-12-20
- Substitui: ADR 0015, a parte do Stitch (a conferência do `.mcp.json` sem segredo fica); ADR 0016 e 0017, a consulta e a aprovação pelo Stitch.

## Contexto
O responsável informou que o Stitch não é mais usado. Hoje o desenho de tela é feito no Open-Pencil (MCP local) ou num mockup HTML, capturado com o Playwright, que funciona também nas sessões na nuvem. O `.mcp.json` versionado, as permissões do `settings.json`, o `AGENTS.md`, o `CLAUDE.md`, a skill `frontend-fsd` e os docs ainda mandavam usar o Stitch.

## Opções consideradas
1. **Manter o Stitch como padrão no texto.** Desalinha o que se escreve do que se faz.
2. **Open-Pencil ou mockup HTML (escolhida).** As duas ferramentas que o responsável usa; o mockup HTML cobre a nuvem, onde o Open-Pencil não existe.

## Decisão
- **Ferramentas de design:** Open-Pencil MCP (local, `claude mcp add-json -s local`) ou mockup HTML estático com os tokens de `frontend/src/shared/styles/tokens.css`, capturado com o Playwright. Sem dado real ou pessoal.
- **Aprovação de design:** tela nova ou mudada só se codifica depois de a sessão mandar na conversa uma imagem do desenho e o responsável responder "aprovado". Mudança que não altera o que se vê vai direto. É regra de conduta; o hook não confere.
- **`.mcp.json` versionado sem servidores.** A conferência do pre-commit e o aviso do `SessionStart` (ADR 0015) continuam, para o caso de alguém voltar a pôr servidor nele. O `settings.json` deixa de habilitar o Stitch (`enabledMcpjsonServers`) e de liberar as ferramentas dele.
- O `.mcp.json.example` perde também o servidor `memory` do knowledge-graph, que está congelado (ADR 0005).

## Consequências
- Sessões na nuvem não precisam mais de `STITCH_API_KEY`.
- Desenhos antigos que estejam no Stitch continuam lá, fora do repositório; o protótipo de referência do app segue em `docs/prototipo/`.
- Testes: grupo 60 do testa-hooks.
