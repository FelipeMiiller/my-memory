---
name: decision-and-adr
description: Decision discovery and Architecture Decision Records (ADRs). Stress-test plans, designs, or unresolved choices via structured grilling interviews (design tree, facts via subagents vs. user decisions), and record settled architectural decisions in MADR, Nygard, or Y-Statement format. Triggers on "grill", "grill me", "stress-test", "help me decide", "write an ADR", "create an ADR", "document why we chose X", or "record this decision". Do NOT use for implementation planning or task breakdowns (use a spec/planning skill).
---

# Decision Discovery & ADR Creator

Skill unificada para **tomar decisões claras** (entrevista em árvore / *grilling*) e **registrá-las de forma duradoura** como *Architecture Decision Records* (ADRs). Carregue apenas a referência do modo necessário para economizar contexto.

---

## Qual Modo Usar?

| Situação | Modo | Referência (Carregar Sob Demanda) |
| :--- | :--- | :--- |
| Ideia, plano ou escolha técnica **ainda em aberto**; pedido de `/grill-me`, *stress-test* ou entrevista de alinhamento | **Modo 1: Descoberta & Entrevista (`grilling`)** | [`references/grilling-interview.md`](references/grilling-interview.md) |
| Decisão arquitetural **já tomada** (ou recém-fechada no Modo 1) que precisa ser documentada | **Modo 2: Registro de ADR** | [`references/adr-workflow-and-templates.md`](references/adr-workflow-and-templates.md) |
| Revisão final antes de salvar um ADR (checklist e antipadrões) | **Revisão de Qualidade ADR** | [`references/adr-anti-patterns.md`](references/adr-anti-patterns.md) |

---

## Regras Essenciais

1. **Não misture entrevista com registro prematuro:** se a escolha ainda estiver em aberto, execute primeiro o **Modo 1** até esvaziar a fronteira da árvore de decisões.
2. **Fatos vs. Decisões (Modo 1):** apurar **fatos** no repositório/ambiente é trabalho do agente (via subagente `research` em paralelo); **decisões** pertencem exclusivamente ao usuário.
3. **Transição Modo 1 → Modo 2:** ao concluir a entrevista, pergunte se a decisão arquitetural deve ser registrada em ADR. Se for apenas alinhamento operacional/produto sem escolha arquitetural duradoura, **não crie ADR** — encaminhe para a skill de especificação/planejamento.
4. **ADR é registro histórico imutável:** nunca edite um ADR antigo para mudar uma decisão; crie um novo ADR e marque o anterior como `Superseded`.
5. **Idioma e concisão:** gere no mesmo idioma do usuário; mantenha ADRs enxutos (200–500 palavras). Se precisar de planejamento de implementação, delegue à skill de spec/design.
