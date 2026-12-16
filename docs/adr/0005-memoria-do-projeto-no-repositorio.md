# 0005. Memória do projeto versionada no repositório

- Status: aprovada (pedido escrito do responsável na conversa de 2026-12-13)
- Data: 2026-12-13

## Contexto
Até aqui as decisões e regras do projeto viviam em dois lugares: ADRs/AGENTS.md (versionados) e o knowledge-graph (`.claude/knowledge-graph.jsonl`, fora do Git). O grafo guardava a maior parte do detalhe útil: contratos entre módulos, lições do app no aparelho, regras de operação. Uma sessão na nuvem clona só o repositório e não enxerga o grafo, então começa sem esse contexto. O grafo também diverge do código sem aviso, e ninguém o revisa em PR.

## Opções consideradas
1. **Manter o grafo como fonte e sincronizá-lo à mão.** Custo: continua invisível para sessões na nuvem e para revisão.
2. **Versionar o arquivo do grafo.** Ganho: viaja com o clone. Custo: JSONL cresce e dá diff ilegível; o hook de pre-commit barra o arquivo por desenho, e liberar isso enfraquece a proteção.
3. **Passar o conteúdo para documentos Markdown versionados** (ADRs para decisões, `docs/arquitetura.md` e `docs/regras-operacionais.md` para o resto). Ganho: revisado em PR, lido por qualquer sessão, legível. Custo: manter o texto atualizado na mesma mudança que altera o código.

## Decisão
Opção 3. A memória do projeto é o que está versionado:

- **Decisões** (porquê, alternativas, consequências): `docs/adr/`. Um ADR aprovado prevalece sobre qualquer outro texto.
- **Mapa de módulos e contratos**: `docs/arquitetura.md`.
- **Regras de operação e lições** (Coolify, mobile, blockchain, migrations, harness): `docs/regras-operacionais.md`.
- **Contrato HTTP**: `docs/api.md`. **Procedimentos**: `docs/runbook.md`.

O knowledge-graph deixa de ser fonte de verdade. Pode continuar como índice local de consulta, mas nada que só exista nele vale: se importa, vai para um desses arquivos. Quando grafo e documento divergirem, vale o documento; quando documento e código divergirem, vale o código, e o documento é corrigido na mesma mudança.

## Consequências
- Quem muda módulo, porta, contrato, variável de ambiente ou regra de operação atualiza o documento correspondente no mesmo PR. Isso entra na revisão do PR para a `hml`.
- O AGENTS.md e o CLAUDE.md passam a apontar para estes arquivos como primeira leitura, no lugar de "consultar o grafo antes de agir".
- Não se registra nestes arquivos segredo, token, IP ou URL de infraestrutura (regra do AGENTS.md vale para a documentação também).
- A migração de 2026-12-13 copiou o grafo para os documentos. O que foi conferido no código nesse dia ficou listado no fim de `docs/arquitetura.md` até 2026-12-14, quando a lista saiu por estar desatualizada; o restante vem do grafo e deve ser conferido no código antes de se apoiar nele.
- O arquivo local do grafo não é apagado nem alterado por esta decisão.
- A decisão de CI (item separado do mesmo pedido) fica em ADR próprio, porque substitui a decisão anterior de manter só o Gitleaks no GitHub Actions.
- **Complemento (2026-12-13, aprovado pelo responsável):** sessões na nuvem não têm o grafo nem o servidor `knowledge-graph`. Por algumas semanas o grafo local **não é atualizado**, e `docs/` mais as ADRs são a única fonte de verdade. O checklist do hook `pre-edicao.sh` e o protocolo do hook de sessão mandam consultar `docs/` e as ADRs; o grafo só entra como pista, se existir. O hook de sessão deixa de avisar sobre grafo, `MEMORY_FILE_PATH` ou servidor ausente, e também sobre a falta do `.mcp.json` (sessões na nuvem não o têm). Continuam os avisos de `.mcp.json` inválido ou com token literal e de arquivos locais versionados. Ao fim do período, o responsável decide se o grafo volta, é recriado a partir de `docs/` ou é abandonado.
