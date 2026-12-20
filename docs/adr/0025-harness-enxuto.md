# 0025. Harness enxuto: só a trava de revisão recusa, hook leve e testes do harness no CI

- Status: aprovada (pedido do responsável em 2026-12-20: corrigir os achados da vistoria `docs/vistoria/2026-12-20.md`, opção "Enxugar")
- Data: 2026-12-20
- Substitui: ADR 0012, só a recusa (a skill do domínio passa a só avisar); ADR 0018, só a trava de docs; ADR 0020, o checklist e o aviso de design (o teste de tela leve e os plugins ficam).

## Contexto
A vistoria de 2026-12-20 achou o harness maior que o produto:
- O `pre-edicao.sh` abria sete processos `node` em cada chamada de ferramenta, inclusive num `ls`. Medido nesta máquina: cerca de 270 ms por comando do Bash e 280 ms por edição.
- Cinco mecanismos agiam na edição: checklist (com estado por arquivo e sessão), recusa de skill uma vez, trava de docs do módulo, aviso de design e trava de revisão. Cada um tinha marcadores próprios em `~/.cache`, hooks de compactação e um grupo de testes.
- As mesmas regras estavam escritas no `CLAUDE.md`, no `AGENTS.md`, em `docs/regras-operacionais.md` e nas ADRs.
- Os 167 casos do `scripts/testa-hooks.sh` não rodavam no CI: só quando alguém se lembrava.

## Opções consideradas
1. **Manter e só otimizar o hook.** Mantém todas as travas, com um único `node`. Fica o custo de manter cinco mecanismos e as regras repetidas.
2. **Enxugar (escolhida).** Fica só o que protege algo que não se desfaz com facilidade; o resto vira regra de conduta, que já estava escrita.
3. **Tirar todos os hooks do Claude Code.** Perde a trava de revisão, que já pegou migration sem revisão.

## Decisão
- **Ficam:** o pre-commit com Gitleaks e a conferência do `.mcp.json`; o `pre-push` contra push direto em `hml`/`main`; o preparo da nuvem (ADR 0011); a trava de revisão de arquitetura para migration e `backend/cmd/api` (ADR 0018 e 0019); os avisos de PR (autorização e teste de tela).
- **Saem:** a trava de docs do módulo (`docs-modulo.sh`), a trava e o aviso de design (`design-mcp.sh`), o checklist (`checklist-vistos.sh`) e a recusa de skill. Ler o documento do módulo antes de editar e pedir o desenho antes de tela nova continuam como regra no `AGENTS.md`.
- **Skill do domínio:** o `pre-edicao.sh` só avisa, com `[SKILL DO DOMINIO]`, nunca recusa. `TRACKNODE_SKILL_MODO` deixa de existir.
- **Hook leve:** Bash que não contém `commit`, `gh pr create` nem `gh api` sai em bash puro, sem abrir `node`. O resto abre um único `node` para ler o JSON da ferramenta. Medido depois: cerca de 4 ms por comando comum do Bash e 50 ms por edição.
- **Regras numa fonte só:** a regra fica no `AGENTS.md`; o `CLAUDE.md` guarda só o que é do Claude Code (skills, subagentes, conduta da sessão) e aponta para o `AGENTS.md`; o funcionamento dos hooks fica em `docs/regras-operacionais.md`, seção 5.
- **Testes do harness no CI:** o job `harness` do `.github/workflows/ci.yml` roda `bash scripts/testa-hooks.sh` e entra no `CI ok`.

## Consequências
- Nada mais garante que a sessão leu o documento do módulo ou consultou o desenho: depende da conduta e da revisão do PR.
- Menos estado em `~/.cache` e menos hooks de compactação: só os marcadores de skill e de revisão.
- Mudança no harness quebra o CI se quebrar um caso do testa-hooks.
- Testes: grupos 10, 20, 60, 80 e 95 do testa-hooks; os grupos 70 (design) e 90 (docs) saem com os hooks.
