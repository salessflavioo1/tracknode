# Proposta: empresas, coleções, itens numerados e posse

**Estado: aprovada pelo responsável em 2026-12-27.** Tudo é feito e validado primeiro em hml. Fase 1 implementada (decisões empresas-isoladas, itens-numerados, prova-v3-itens e ordem-das-etapas); fases 2 a 4 pendentes. Cada decisão vira entidade no knowledge-graph no commit que a implementa, e este arquivo sai quando a última fase terminar.

## 1. Objetivo

Atender qualquer negócio que precise provar a origem e o percurso de um item. O primeiro cliente é uma marca de moda iniciante, com coleções exclusivas e peças numeradas. Nada no núcleo é exclusivo de moda.

| Onde | Quem usa | Para quê |
|---|---|---|
| Painel web (novo) | Empresa | Cadastrar, gerar e imprimir QRs, acompanhar |
| App Android | Equipe da empresa | Registrar etapas em campo |
| App Android | Cliente final | Escanear, guardar e transferir itens |
| Página pública `/v/{id}` | Qualquer pessoa | Conferir histórico e autenticidade |

**Fora do escopo:** pedidos, financeiro, nota fiscal, estoque por quantidade, loja virtual, app para iPhone e acesso de parceiros (transportadora, loja) com conta própria.

## 2. Modelo

```
Empresa ── Coleção ── Modelo ── Item (tem o QR) ── Eventos ── Provas
                                  └── Posse ── Conta do cliente
```

| Conceito | Campos principais | Na moda |
|---|---|---|
| Empresa | nome, nomes de exibição ("Coleção", "Peça") | A marca |
| Coleção | nome, descrição, situação | Coleção Inverno |
| Modelo | nome, código, origem, descrição, tiragem, atributos livres | Jaqueta X, 50 unidades |
| Item | número, tiragem, código único na empresa, atributos próprios | Peça 07/50, tamanho M |

- **O item é a tabela `products` de hoje, ampliada.** O id não muda, então QRs, eventos e provas existentes continuam valendo.
- `products.sku` passa a ser o código do item (ex.: `JAQX-0007`), único por empresa. O código do modelo fica no modelo.
- Os produtos atuais vão para uma empresa inicial, sem coleção, modelo nem número.
- Atributos livres (tamanho, cor, voltagem): pares nome e valor, até 20 por modelo ou item.
- **Trava de cadastro:** gerado o primeiro item, nome, código, origem, descrição, tiragem e atributos do modelo e o nome da coleção não mudam mais, porque entram na prova. Errou? Cancela os itens e gera outros.

## 3. Contas e perfis

| Perfil | Empresa | Pode |
|---|---|---|
| Plataforma | nenhuma | Criar e desativar empresas e o primeiro administrador delas |
| Administrador | uma | Tudo na própria empresa, inclusive a equipe |
| Operador | uma | Cadastrar, gerar itens e registrar etapas |
| Auditor | uma | Só ler |
| Cliente | nenhuma | Itens próprios: assumir, transferir, marcar como perdido |

- Uma conta de equipe pertence a uma só empresa. Conta em várias empresas fica para quando houver necessidade.
- **Isolamento:** toda consulta da equipe filtra pela empresa. Item de outra empresa responde 404, sem revelar que existe.
- A regra atual continua: gravações conferem o perfil no banco (decisão perfil-conferido-no-banco), agora com a empresa.

## 4. Etapas

- Os status atuais continuam, com o acréscimo de **Vendido** (`SOLD`). Cada empresa escolhe quais usa e como se chamam. O significado é fixo, para a página pública ser comparável entre ramos.
- Fluxo sugerido para moda: Criado → Fabricado → Armazenado → Em trânsito → Entregue ou Vendido.
- **Ordem, hoje livre, passa a ter regra mínima:**
  - Cancelado é final.
  - Depois de Entregue, só Vendido, Devolvido, Cancelado ou os eventos de posse.
  - Depois de Vendido, só o envio (Coletado, Em trânsito, Chegou ao centro, Saiu para entrega, Entregue), Devolvido, Cancelado ou os eventos de posse.
  - Depois de Devolvido, o item pode voltar a circular.
  - O resto continua livre, porque o percurso real nem sempre é linear.
- Evento da fila offline que viole a ordem é recusado com 409 e aparece no app como não enviado.

## 5. Geração em lote e impressão

1. A empresa escolhe o modelo e a quantidade (até 500 por vez).
2. O servidor cria os itens numerados, o evento Criado e a prova de cada um na mesma transação: ou todos, ou nenhum. Repetir o pedido não duplica.
3. O painel gera duas folhas separadas: a de **QRs** e a de **códigos secretos**.

- Número único por modelo, nunca acima da tiragem.
- Cada item gera uma transação na blockchain, registrada aos poucos e sem travar a operação. Pela estimativa da decisão redes-ethereum-por-ambiente (cerca de R$ 0,03 por evento), 50 peças com 6 eventos custariam perto de R$ 9. O preço do gas varia. Agrupar provas numa só transação fica para quando o volume pedir.

## 6. Posse

**Código secreto:** 12 caracteres aleatórios, de uso único, em etiqueta interna coberta ou cartão, nunca ao lado do QR. O servidor guarda só o SHA-256 e mostra o código uma vez, na geração. Perdeu a folha? A empresa emite outro, enquanto o item não tiver dono, e o anterior deixa de valer.

| Ação | Regra |
|---|---|
| Assumir | Conta de cliente + código secreto. Item cancelado não aceita |
| Transferir | O dono gera um convite de uso único, válido por 48 h e cancelável. Só muda quando a outra pessoa aceita |
| Devolver à empresa | O dono libera o item, e a empresa emite um código novo |
| Perdido ou roubado | Só o dono marca e desmarca. Aviso na página pública, sem mudar o selo |
| Excluir a conta | Encerra as posses. O item fica sem dono e a empresa pode emitir código novo |

- Assumir e transferir criam eventos na corrente de provas (`CLAIMED`, `TRANSFERRED`), **sem nenhum dado da pessoa**.
- A página pública mostra só "tem dono" ou "sem dono". Nome e e-mail nunca aparecem, nem para a empresa, nem na prova, nem na blockchain.
- Tentativas de código têm limite por conta, IP e item.

**O que isso garante:** o registro não foi alterado, e cada item só tem um dono. **O que não garante:** que o objeto na mão seja o original, porque um QR pode ser copiado. Uma cópia escaneada mostra "tem dono", o que alerta o comprador. Etiqueta NFC segura é evolução futura.

## 7. Impacto técnico

- **Módulos novos no back-end:** `company` (empresas), `catalog` (coleções, modelos, geração) e `ownership` (posse). `product`, `event`, `proof`, `verification` e `auth` são ampliados. Integração só por portas ligadas em `cmd/api`.
- **Prova v3:** acrescenta à v2 empresa (id), coleção, modelo, número, tiragem e atributos em ordem fixa. Provas v1 e v2 continuam verificadas nas próprias versões. O contrato `ProofRegistry` não muda.
- **Migrations:** nos dois dialetos, primeiro só com acréscimos (colunas opcionais), para o código anterior continuar funcionando num rollback. A troca do SKU único global pelo único por empresa vem depois, com backup manual antes. Os testes rodam nos quatro bancos.
- **Painel:** no mesmo `frontend/`, em `/painel`, carregado à parte para não pesar na página pública. O access token fica em memória e o refresh em cookie `HttpOnly`, `Secure` e `SameSite=Strict`, com proteção contra CSRF. Isso complementa a decisão sessao-jwt-e-refresh; o app segue como está.
- **App:** abre itens sem login e mostra a área da equipe ou a do cliente conforme a conta.
- **E-mail:** criar conta de cliente exige confirmar o endereço e recuperar senha, o que pede um serviço de envio. Entrou na fase 4, por SMTP (decisão contas-de-cliente).

## 8. Fases

| Fase | Entrega | Pronta quando |
|---|---|---|
| 1. Base | Empresas, isolamento, coleção, modelo, item numerado, prova v3 e ordem das etapas (API) | Duas empresas não se enxergam; QRs e provas antigas seguem iguais |
| 2. Operação (na hml desde 2026-12-27, em validação) | Painel web, geração em lote, folhas de impressão, app da equipe ajustado | Uma coleção de 50 peças é criada, impressa e movimentada em hml |
| 3. Consulta (na hml desde 2026-12-27, em validação) | App sem login; página pública com coleção, número e foto do modelo | Qualquer pessoa escaneia e vê a peça, com e sem app |
| 4. Posse (na hml desde 2026-12-27, em validação) | Conta de cliente, código secreto, "Meus itens", transferência, perdido ou roubado | Uma peça é assumida e transferida entre duas contas em hml |

- Cada fase é validada em hml antes da seguinte. Telas novas passam pelo desenho aprovado.
- **O código secreto já é gerado na fase 2**, para as etiquetas impressas servirem na fase 4.

## 9. Antes de imprimir etiquetas de verdade

1. **Domínio definitivo.** O endereço fica gravado no QR para sempre; trocar de domínio depois inutiliza as etiquetas. QRs de hml são só para teste.
2. **Teste físico** do QR no tecido: leitura, tamanho, dobra e lavagem.
3. **Contrato em produção** com registro encadeado publicado (runbook, seção 4).

Antes de abrir contas a clientes reais: política de privacidade, consentimento e exclusão de conta (LGPD).

## 10. A decidir mais adiante

| Ponto | Até quando | Recomendação |
|---|---|---|
| Serviço de envio de e-mail | Antes de produção (em hml, Brevo grátis) | Provedor pronto, com chave no Coolify e domínio próprio |
| Domínio definitivo | Primeira impressão real | Domínio próprio do TrackNode, comum a todas as empresas |
