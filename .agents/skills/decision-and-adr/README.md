# Decision Discovery & ADR Creator (`decision-and-adr`)

Skill consolidada que une **entrevista estruturada de descoberta (`grilling` / `/grill-me`)** e **criação de Architecture Decision Records (`decision-and-adr`)** com *Progressive Disclosure*.

## Dois Modos sob Demanda

1. **Modo 1 — Descoberta & Entrevista (`references/grilling-interview.md`):**
   - Mapeia decisões abertas como uma *design tree* e percorre a fronteira em rodadas numeradas (`❓ Q1` + `➡️ recomendação`).
   - Separa **fatos** (o agente busca no ambiente via subagente em paralelo) de **decisões** (o usuário responde).
2. **Modo 2 — Registro de ADR (`references/adr-workflow-and-templates.md` + `references/adr-anti-patterns.md`):**
   - Registra decisões arquiteturais já fechadas nos formatos **MADR** (padrão), **Nygard** ou **Y-Statement**.
   - Atribui numeração sequencial automática (`NNN-kebab-case-title.md`), gera no idioma do usuário e valida trade-offs e imutabilidade.

## Estrutura

```text
.agents/skills/decision-and-adr/
├── SKILL.md                                 # Roteador enxuto (~40 linhas)
├── README.md                                # Documentação da skill
└── references/
    ├── grilling-interview.md                # Protocolo de entrevista em árvore
    ├── adr-workflow-and-templates.md        # Passo a passo e templates MADR/Nygard/Y-Statement
    └── adr-anti-patterns.md                 # Checklist e antipadrões de revisão
```
