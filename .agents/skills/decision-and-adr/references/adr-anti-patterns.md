# Checklist de Qualidade e Antipadrões de ADR

Consulte este arquivo antes de finalizar um ADR gerado em [`adr-workflow-and-templates.md`](adr-workflow-and-templates.md).

---

## 1. Checklist de Qualidade

- [ ] **Title** é uma frase nominal descrevendo a decisão (nunca uma pergunta nem rótulo vago).
- [ ] **Date** está presente (decisões sem data perdem validade histórica rapidamente).
- [ ] **Status** está explícito (`Accepted`, `Proposed`, `Deprecated` ou `Superseded`).
- [ ] **Context** explica as *forças* e restrições que forçaram a escolha, não apenas o que foi feito.
- [ ] **Decision** está clara em voz ativa e ligada ao contexto e ao porquê frente às alternativas.
- [ ] **Consequences** incluem trade-offs negativos honestos — não só benefícios.
- [ ] **Options** (no formato MADR) trazem pelo menos 2 alternativas realmente avaliadas.
- [ ] **Links / Supersedes** apontam para ADRs relacionados ou substituídos quando aplicável.
- [ ] **Arquivo e numeração** seguem sequência do diretório (`NNN-kebab-case-title.md`).

---

## 2. Antipadrões Comuns

### Título como Pergunta
- **BAD:** `# ADR-001: Should we use PostgreSQL?`
- **GOOD:** `# ADR-001: Use PostgreSQL for Primary Storage`

### Contexto Vago
- **BAD:** `We needed a database and chose PostgreSQL.`
- **GOOD:** explica requisitos (ex.: ACID, JSONB), restrições de equipe/infra e por que a alternativa não bastava.

### Consequências sem Trade-offs
- **BAD:** `PostgreSQL is fast and reliable.`
- **GOOD:** lista ganhos concretos **e** custo operacional, migrações ou limitações aceitas.

### Editar ADR Antigo em Vez de Substituir (*Supersede*)
- **BAD:** editar um ADR já aceito para mudar a decisão depois.
- **GOOD:** criar novo ADR e atualizar o antigo apenas com `Status: Superseded by ADR-{NNN}`. ADRs preservam o que fazia sentido na época.

### Omitir o "Por que não as outras?"
- **BAD:** `We will use Redis for session storage.`
- **GOOD:** registra que alternativas já existentes na stack foram avaliadas e por que o trade-off de adotar outra compensou.

---

## 3. Notas Finais
- **Alvo ideal:** 200–500 palavras; detalhes de implementação pertencem a specs/TDDs ou RFCs vinculados.
- **Sempre atualize o índice** (ex.: `docs/adr/README.md`) se o projeto mantiver um painel de ADRs.
