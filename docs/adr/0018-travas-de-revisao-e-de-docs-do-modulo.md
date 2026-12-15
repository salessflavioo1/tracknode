# 0018. Travas de revisão de arquitetura e de leitura dos docs do módulo

- Status: aprovada (pedido do responsável em 2026-12-15). A marca da revisão e a lista de arquivos do PR foram corrigidas pelo ADR 0019: a revisão vale só para o conteúdo revisado, e o PR é conferido por `base...head`. O resto deste ADR continua valendo.
- Data: 2026-12-15

## Contexto
Duas regras do `CLAUDE.md`/`AGENTS.md` eram só texto:
- **Arquiteto-revisor:** o `CLAUDE.md` torna o subagente `arquiteto-revisor` obrigatório em mudança que toque contrato entre módulos ou migration, mas nada impedia um commit ou um PR sem ele.
- **Memória do projeto (ADR 0005):** o `AGENTS.md` manda ler `docs/arquitetura.md` (módulos, portas, contratos) antes de mexer, mas uma sessão podia editar um módulo sem ter aberto o documento.

As travas de skill (ADR 0012) e de design (ADR 0016 e 0017) mostraram o modelo: hook `PreToolUse` que recusa com `permissionDecision: deny`, sem pedir confirmação, marca por sessão gravada fora do repositório e uma variável de modo aviso como escape.

## Opções consideradas
Para a revisão:
1. **Recusar a edição dos arquivos sensíveis até a revisão.** A revisão precisa da mudança pronta para olhar, então travaria a ordem errada.
2. **Recusar o commit e a abertura de PR que levam arquivos sensíveis até a sessão rodar o `arquiteto-revisor`.** É o momento em que a mudança vai sair da sessão, e a revisão já tem o que olhar.
3. **Conferir no CI.** O CI não sabe o que a sessão fez.

Para os docs:
1. **Um documento por módulo, novo.** Duplicaria o `docs/arquitetura.md`, que já tem uma seção por módulo.
2. **Usar o documento que existe:** o módulo aponta para `docs/arquitetura.md` (ou `docs/regras-operacionais.md`, para migration). Módulo do backend sem seção em `docs/arquitetura.md` conta como "sem documento".

## Decisão
Opção 2 nos dois casos. As duas recusas se repetem até a sessão cumprir a regra, como a trava de design depois do ADR 0017.

**Trava de revisão (`.claude/hooks/revisao.sh` + `pre-edicao.sh`):**
- **O que é sensível:** `backend/db/migrations/**` e os `.go` de `backend/cmd/api` (exceto `*_test.go`). Toda porta entre módulos é ligada em `cmd/api` (`wire.go`), então mudar uma porta obriga a mudar um arquivo de lá.
- **Quando confere:**
  - `git commit`: os arquivos do índice e, se o mesmo comando faz `git add` ou `commit -a`/`--all`, os alterados e os novos da árvore;
  - abertura de PR (`gh pr create`, `gh api …/pulls` com campos, ferramenta MCP `*create_pull_request`): a diferença de `origin/<base>` (ou `<base>`) até `HEAD`, com base `hml` quando o comando não diz outra.
- **Marca:** o `PostToolUse` de `Agent`/`Task` com `subagent_type: arquiteto-revisor` grava `~/.cache/tracknode-revisao/<sessão>/revisou` (trocada no ADR 0019 por `revisado`, com caminho e hash de cada arquivo revisado). A compactação não apaga a marca: a revisão já aconteceu.
- **Recusa:** `[REVISAO DE ARQUITETURA]`, citando até 5 arquivos sensíveis.
- **Escapes:** `TRACKNODE_REVISAO_MODO=aviso`, falta de `session_id` ou base de PR desconhecida (não há como listar os arquivos): só avisa, ou passa.

**Trava de docs (`.claude/hooks/docs-modulo.sh` + `pre-edicao.sh`):**

| Arquivo editado | Módulo | Documento |
|---|---|---|
| `backend/internal/<mod>/**` | `<mod>` | `docs/arquitetura.md`, se tem a seção ``### `<mod>` ``; senão, sem documento |
| `backend/internal/platform/<pacote>/**` | `platform/<pacote>` | idem, pela seção do pacote |
| `backend/cmd/api/**`, `backend/db/**` (fora migrations) | `cmd/api`, `backend/db` | `docs/arquitetura.md` |
| `backend/db/migrations/**` | `migrations` | `docs/regras-operacionais.md` |
| `contracts/{src,test,script}/**`, `frontend/src/**`, `mobile/app/src/**` | `contracts`, `frontend`, `mobile` | `docs/arquitetura.md` |

- **Marca:** o `PostToolUse` de `Read` sobre um `docs/*.md` que existe grava `~/.cache/tracknode-docs/<sessão>/leu.<nome>`. `cat` no Bash não conta. Leitura parcial (com `offset`/`limit`) conta.
- **Recusa:** `[DOCS DO MODULO]`, dizendo o módulo e o documento. Módulo sem documento só avisa, pedindo para criá-lo na mesma mudança.
- **Compactação:** o `SessionStart` apaga as marcas de leitura, e as edições voltam a ser recusadas até nova leitura, porque o documento saiu do contexto.
- **Escapes:** `TRACKNODE_DOCS_MODO=aviso` ou falta de `session_id`: só avisa.

**Ordem no `pre-edicao.sh`:** revisão (só em commit e PR) → skill → design → docs. Cada recusa encerra a conferência, então uma edição de tela sem nada carregado pode ser recusada pela skill, depois pelo design e depois pelos docs.

## Consequências
- Commit ou PR com migration ou `cmd/api` não sai da sessão sem o `arquiteto-revisor`. O hook confere que o subagente rodou, não o que ele achou.
- Porta mudada só no `service.go` de um módulo, sem tocar o `cmd/api`, não é pega. Na prática, mudar a assinatura de uma porta obriga a mudar o adaptador em `cmd/api`. `proof`, `ProofRegistry` e repositórios multi-SGBD, que o `CLAUDE.md` também manda revisar, não entram nesta trava.
- Como quase todo módulo aponta para `docs/arquitetura.md`, uma leitura dele libera todos; a migration pede também o `docs/regras-operacionais.md`.
- Os grupos `scripts/testa-hooks.d/80-revisao.sh` (num repositório git temporário) e `90-docs-modulo.sh` cobrem as recusas, as marcas, os escapes, a compactação e a ligação no `settings.json`. Contra o `pre-edicao.sh` anterior, 16 e 13 casos falham. Os grupos 10, 20 e 70 rodam as travas novas em modo aviso, para isolar a regra de cada um.
