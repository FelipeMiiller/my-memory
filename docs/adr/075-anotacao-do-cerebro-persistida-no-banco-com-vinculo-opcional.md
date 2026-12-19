# ADR-075: Anotação do Cérebro como Conteúdo de Primeira Classe no Banco, com Vínculo Opcional a Documento

* Status: Aceito
* Decisores: Felipe Miiller
* Data: 2026-12-04
* Requisito / Origem: [[docs/adr/074-plugin-captura-pwa-ingestao-autenticacao-e-offline.md|ADR-074]], [[docs/adr/073-persistencia-cortex-propostas-provedor-llm-e-caminhos-relativos.md|ADR-073]], [[docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md|ADR-069]], [[docs/adr/064-todo-conceito-linkado-no-cofre-central-tem-nota.md|ADR-064]], [[docs/adr/041-issue-009-tag-sem-casa-removida-do-grafo.md|ADR-041]]
* Spec: `.specs/features/plugin-pwa-split-offline/`

---

## Contexto e Declaração do Problema

O plugin Chrome captura o conteúdo de uma página e o chat do Cortex o transforma em **proposta** (ADR-069, ADR-073). A proposta é editável no card (caminho, categoria, tags, sumário, corpo) e, ao ser aprovada, é gravada com `memory_write_note` em `repo_central`, sob `notes/capturas/`.

Esse fluxo já funciona, mas carrega quatro defeitos medidos:

1. **A anotação nasce órfã por acidente.** O card de proposta **não tem** campo para vincular a um documento existente — nem por wikilink nem por busca. O usuário pediu explicitamente a capacidade de "buscar documento ou gerar outro". O endpoint `GET /api/cortex/notes/wikilinks` (autocomplete) e a tool `memory_search` já existem no backend, mas não estão acessíveis a partir da proposta.

2. **Anotação avulsa penaliza o Health Score.** A contagem de órfãos do `mem doctor` (`internal/store/doctor.go:257`) exclui apenas caminhos *by-design* — `docs/adr/`, `.specs/`, `.agents/skills/`, `.memory/`, `.github/`. Uma anotação em `notes/capturas/` **sem nenhuma aresta** conta como órfã, e a fórmula `orphanRatio × 40` (teto 30) degrada o Cérebro em até 30 pontos. Capturar 10 anotações avulsas baixa o score do vault mesmo com o vault saudável.

3. **A persistência no banco é circunstancial, não declarada.** `memory_write_note` → `compiler.WriteAndSyncNoteWithRevision` grava o `.md` e **depois** indexa (`SyncFileWithRoot`). O resultado — anotação sempre presente em `documents`/`chunks` — é uma consequência da implementação, não um contrato declarado. Uma refatoração quetroque o sync por escrita diferida quebraria a garantia silenciosamente.

4. **Proveniência misturada com conteúdo.** A origem da captura (`Fonte: [título](url)`) é escrita no **corpo** da nota pelo backend (`internal/mcp/cortex_chat.go:493`). O corpo passa a ser metade conteúdo e metade metadado, e a origem não é consultável por query.

---

## Decisões do Dono (2026-12-04)

| ID | Decisão |
| :--- | :--- |
| **D-1** | **Toda anotação é sempre persistida no banco** (`documents` + `chunks`) e materializada como `.md` no cofre central (`repo_central`), em `notes/capturas/`. Nunca permanece só no histórico efêmero da sessão. |
| **D-2** | **O vínculo a um documento existente é opcional.** Havendo vínculo, grava-se aresta tipada `links_to`; não havendo, a anotação é gravada do mesmo jeito, avulsa. |
| **D-3** | **Anotação avulsa é *by-design*** e fica **fora da contagem de órfãos** do `mem doctor`. |
| **D-4** | **A proveniência vai para o frontmatter** (`source`, `captured_at`), não para o corpo. |

---

## Opções Consideradas

### Opção A: anotação sempre avulsa, sem vínculo

O usuário captura, a nota é salva e o curador decide depois, no PWA, se quer conectá-la.

**Rejeitada:** o Cérebro vale pela conexão. Forçar que a conexão exista na captura (quando existe) tira o trabalho manual justamente no momento em que o contexto está fresco — e o PWA (ADR-074) ainda não existe para assumir essa tarefa. A opção C é o meio-termo correto.

### Opção B: anotação sempre vinculada (vínculo obrigatório)

O card de proposta exigiria escolher um documento de destino; sem ele, a gravação é bloqueada.

**Rejeitada:** nem toda captura tem documento correspondente no vault (uma referência de API, um post solto, uma anotação pessoal). O vínculo obrigatório produziria **arestas falsas** — conexões forçadas para satisfazer o formulário — que poluem o grafo com ruído exatamente onde a taxonomia de arestas epistêmicas (ADR-011) promete sinal.

### Opção C: anotação sempre no banco, vínculo opcional, fora da contagem de órfãos, proveniência em frontmatter (Escolhida)

---

## Decisão Tomada

### 1. Persistência no banco como contrato (D-1)

A anotação passa a ter **duas garantias simultâneas e verificadas**:

- **No disco**: `.md` em `notes/capturas/<data>-<slug>.md`, UTF-8 sem BOM, gravado pelo writer transacional (ADR-044) com controle de revisão.
- **No banco**: linhas em `documents` e `chunks`, com vetor e busca FTS5.

Ambas decorrem de `memory_write_note` → `compiler.WriteAndSyncNoteWithRevision`, que grava e **indexa na mesma operação**. O status da indexação (`created` | `updated` | `cached` | `skipped`) volta na resposta da tool e é exibido no card de proposta — o usuário vê que a anotação **entrou** no Cérebro, não apenas que um arquivo apareceu.

### 2. Vínculo opcional a documento existente (D-2)

O card de proposta ganha um campo **opcional** "Vincular a um documento", alimentado por dois autocompletes:

- `GET /api/cortex/notes/wikilinks?q=` —Matching por título/caminho relativo nas notas já indexadas (ADR-056), para notas que **já existem** no vault.
- `memory_search` — busca híbrida RRF (ADR-009) sobre o conteúdo indexado, para achar o documento por **conteúdo** e não por nome.

O alvo selecionado é gravado pelo parâmetro `relations` de `memory_write_note`:

```json
{ "relations": [{ "target": "ADR-074", "relation": "links_to" }] }
```

O writer materializa a aresta de forma **idempotente** (`internal/compiler/note.go:289`): se o corpo já contém `[[ADR-074]]`, nada é acrescentado; caso contrário, ele acrescenta `- [[rel:links_to:ADR-074]]` sob `## Conexões e Relações`. Não há caminho de aresta duplicada.

Quando o usuário **não** escolhe documento, `relations` é omitido e a anotação é gravada avulsa — mesmo caminho de código, mesmo resultado no banco.

### 3. Anotação avulsa fora da contagem de órfãos (D-3)

A consulta de órfãos do `mem doctor` passa a excluir `notes/capturas/` pelo mesmo mecanismo que já exclui `docs/adr/`, `.specs/`, `.agents/skills/`, `.memory/` e `.github/`.

A exclusão é **por caminho, não por estado**: tanto a anotação avulsa quanto a anotação vinculada ficam fora da contagem — e a vinculada, de todo modo, nunca entraria nela (tem aresta de saída). O critério continua sendo "a nota é uma anotação de captura, não um conceito que deveria estar interligado", e o Health Score volta a medir **saúde do conhecimento**, não **quantidade de capturas**.

### 4. Proveniência no frontmatter (D-4)

O frontmatter da anotação passa a carregar:

```yaml
---
title: "TurboQuant — papel das reflexões de Householder"
category: memory
summary: "..."
tags:
  - captura
  - cortex
source: "https://exemplo.artigo/post"
captured_at: "2026-12-04T17:33:27Z"
---
```

`mergeFrontmatter` (`internal/compiler/note.go:107`) preserva chaves desconhecidas (ISSUE-013), então `source` e `captured_at` sobrevivem à gravação sem alteração no backend Go. As propriedades passam a ser consultáveis pela tabela `document_properties` (ADR-056) — o PWA pode listar "anotações capturadas de `exemplo.artigo`" por query.

O corpo fica limpo: só o conteúdo capturado, mais as conexões tipadas quando existirem.

---

## Consequências

* **Positivas**:
  - O Health Score do Cérebro deixa de punir o uso da ferramenta: capturar não degrada o vault.
  - A anotação tem contrato de persistência explícito, verificável em teste, em vez de herdado de detalhe de implementação.
  - O vínculo opcional entrega o melhor dos dois mundos: captura com contexto → conexão; captura avulsa → anotação limpa, sem aresta falsa.
  - A proveniência vira dado consultável, não texto solto no corpo.
* **Negativas / Trade-offs**:
  - **O campo de vínculo aumenta a densidade do card de proposta**, que já é o elemento mais carregado do Side Panel (360–420 px). O campo é opcional e colapsável por padrão.
  - **A exclusão de `notes/capturas/` da contagem de órfãos abre uma porta**: um usuário que use `notes/capturas/` para guardar notas que *deveriam* estar interligadas deixa de ver o sinal do doctor. O risco é contido porque `notes/capturas/` é, por convenção, a área de captura — não a área de conceitos (que vive em `notes/`).
  - **Duas fontes de verdade para o alvo do vínculo**: `relations` (aresta tipada, canônica) e o wikilink no corpo (materialização). O writer resolve a duplicação, mas qualquer escritor futuro precisa saber que não deve gravar os dois.
  - A semântica de `notes/capturas/` fica **por convenção**, não por schema: nada impede um agente de gravar em outro caminho e cair na penalidade de órfã. A mitigação é a skill `my-memory-format`, que passa a listar `notes/capturas/` como área de anotações.

---

## Seguimento

* Spec de execução: `.specs/features/plugin-pwa-split-offline/` — Slice 1 (T5 "fluxo de anotação" + T6 "órfãos *by-design*").
* ADRs relacionadas a revisar no mesmo ciclo: ADR-074 (superfícies), ADR-069 (imutabilidade), ADR-064 (cobertura de conceitos), ADR-041 (tags sem casa).
* Skill a atualizar: `.agents/skills/my-memory-format/SKILL.md` — seção de convenções por tipo de artefato, para registrar `notes/capturas/` como área de anotações com vínculo opcional.
