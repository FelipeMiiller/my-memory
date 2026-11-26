# Modo 2 — Workflow e Templates de ADR

> [!important]
> **Canonical markdown reference**: este fluxo gera arquivos `.md`. Quando aplicável no vault do repositório, consulte a skill canônica `my-memory-format` para formatação de frontmatter, wikilinks e validação pós-criação; para ADRs, mantém-se a convenção histórica de links markdown relativos.

Use este fluxo quando uma decisão técnica significativa **já foi tomada** (diretamente pelo usuário ou ao concluir [`grilling-interview.md`](grilling-interview.md)) e precisar de registro duradouro.

> **Não use ADR para:** decisões ainda em aberto sem consenso (use o Modo 1 `grilling` ou uma RFC), planos de implementação detalhados (use skill de spec/tasks) ou escolhas triviais de código/config.

---

## 1. ADR vs. RFC e Escolha de Formato

| Aspect | ADR | RFC |
| :--- | :--- | :--- |
| **Timing** | Decision already made (or being finalized) | Before the decision (seeking input) |
| **Purpose** | Record for future team members | Proposal seeking approval |
| **Length** | Short — 200–500 words | Long — thorough comparison |
| **Mutability** | Immutable — superseded, never edited | Iterative — evolves during review |

**Formatos:**
- **MADR (padrão recomendado):** estruturado com drivers, opções consideradas e prós/contras.
- **Nygard:** minimalista (*Status / Context / Decision / Consequences*), ideal para decisões simples.
- **Y-Statement:** compacto em um parágrafo para contextos enxutos.

**Idioma:** sempre gere o ADR no **mesmo idioma do pedido do usuário**, preservando termos técnicos consagrados quando apropriado.

---

## 2. Workflow Passo a Passo

### Step 1: Coletar Contexto Faltante
Se faltarem dados essenciais, pergunte de forma objetiva (ou utilize `ask_question`) cobrindo: decisão tomada, formato (`MADR` / `Nygard` / `Y-Statement`), status (`Accepted` / `Proposed` / `Deprecated` / `Superseded`) e se substitui algum ADR anterior.

### Step 2: Validar Campos Obrigatórios
- **Obrigatórios:** Título (frase nominal — nunca pergunta), Data, Status, Contexto (forças e restrições), A decisão e por que, Consequências honestas (positivas e negativas).
- **Recomendados (MADR):** Decision drivers, opções consideradas, prós/contras por opção, rationale comparativo, links.

### Step 3: Atribuir Número Sequencial e Nome de Arquivo
1. Verifique o diretório de ADRs do projeto (`docs/adr/`, `docs/decisions/`, `.adr/` ou `adr/`).
2. Encontre o maior número existente e atribua o próximo com zero-padding (`001`, `002`, ..., `099`, `100`). Se não existir diretório, inicie em `001`.
3. Convenção de arquivo: `docs/adr/{NNN}-{kebab-case-title}.md`.

### Step 4: Gerar e Revisar
Gere o documento no formato escolhido e valide contra [`adr-anti-patterns.md`](adr-anti-patterns.md) antes de salvar.

### Step 5: Confirmar Destino
Se o caminho não estiver implícito pelo padrão do repositório, confirme onde gravar (`docs/adr/`, outro local ou exibir conteúdo).

---

## 3. Templates

### MADR Format (Default)

```markdown
# ADR-{NNN}: {Title}

- **Date**: YYYY-MM-DD
- **Status**: Accepted | Proposed | Deprecated | Superseded by [ADR-NNN]({link})
- **Deciders**: {who was involved in the decision}
- **Tags**: {optional: architecture, security, performance, database, etc.}

## Context and Problem Statement

{Describe the context and the problem or question that led to this decision.
2–4 sentences. What situation forced this choice?}

## Decision Drivers

- {Driver 1}
- {Driver 2}

## Considered Options

- {Option A}
- {Option B}
- {Option C — "Do nothing / status quo" when relevant}

## Decision Outcome

Chosen option: **"{Option A}"**, because {concise rationale tied to decision drivers}.

### Positive Consequences

- {Benefit 1}

### Negative Consequences

- {Trade-off 1 — be honest}

## Pros and Cons of the Options

### {Option A} ✅ Chosen

- ✅ {Pro 1}
- ❌ {Con 1}

### {Option B}

- ✅ {Pro 1}
- ❌ {Con 1}

## Links

- {Related ADR, RFC, ticket, or documentation}
- Supersedes: [ADR-{NNN}: {Title}]({link}) (if applicable)
- Superseded by: [ADR-{NNN}: {Title}]({link}) (if applicable)
```

### Nygard Format (Minimal)

```markdown
# ADR-{NNN}: {Title}

## Status

Accepted | Proposed | Deprecated | Superseded by ADR-{NNN}

## Context

{Situation, technical/business forces, and constraints. 2–5 sentences.}

## Decision

{Active voice: "We will use X" + brief rationale over alternatives.}

## Consequences

{What becomes easier/better, what becomes harder/worse, and new constraints.}
```

### Y-Statement Format (Compact)

```markdown
# ADR-{NNN}: {Title}

**Date**: YYYY-MM-DD | **Status**: Accepted

In the context of **{situation/use case}**,
facing **{concern or constraint}**,
we decided **{the option chosen}**,
to achieve **{quality attribute or goal}**,
accepting **{the downside or trade-off}**.

**Deciders**: {names or roles}
**Links**: {related ADRs, tickets}
```
