---
name: coordinator-workflow
description: Generic orchestration workflow separating Coordinator (defines scope, priorities, acceptance criteria, and final audit) from Subagents (research, implementation, and black-box verification). Use when coordinating multi-step tasks with subagents, enforcing delegation contracts (PRIORITIES, CONSTRAINTS, DONE WHEN), running output-only black-box critic loops, or auditing deliveries before approval.
---

# Coordinator Workflow (Coordenador ↔ Subagentes)

Esta skill define a separação estrita de responsabilidades entre quem **especifica e audita** (**Agente Principal / Coordenador**) e quem **pesquisa, executa ou critica** (**Subagentes**). É agnóstica a linguagem, framework e domínio.

> **Invariantes Obrigatórias ([`rules/coordinator-and-subagent-workflow.md`](rules/coordinator-and-subagent-workflow.md) e [`rules/require-complementary-skills.md`](rules/require-complementary-skills.md)):**
> 1. **Define ≠ Executa ≠ Aprova**: quem define o escopo nunca executa; quem executa nunca aprova o próprio trabalho.
> 2. **Crítico Caixa-Preta (*Output-Only Critic*)**: para entregas com saída observável (UI, gráficos, CLI, API, automações), o verificador crítico avalia **apenas os artefatos finais**, sem acesso ao código-fonte nem ao raciocínio do executor.
> 3. **Saída por Severidade (`Blocker = 0` e `Major = 0`)**: todo defeito acima de `Minor` bloqueia a aprovação e dispara nova iteração com o executor.
> 4. **Pedido Obrigatório de Skills Complementares**: se faltar definição fora do escopo de orquestração (spec, decisão arquitetural, padrão de domínio ou ferramenta), carregue ou peça uma skill complementar antes de delegar.
> 4. **Pedido Obrigatório de Skills Complementares**: se faltar definição fora do escopo de orquestração (spec, decisão arquitetural, padrão de domínio ou ferramenta), carregue ou peça uma skill complementar antes de delegar.

---

## 1. Papéis e Fronteiras

| Papel | Tipo (`invoke_subagent`) | O que recebe | O que entrega |
| :--- | :--- | :--- | :--- |
| **Coordenador** | Agente Principal | Requisitos do usuário, contexto e skills complementares | Decisões, especificações (via skills próprias), briefs com `PRIORITIES` / `CONSTRAINTS` / `DONE WHEN`, auditoria e aprovação final |
| **Pesquisador** | `research` | Pergunta fechada + escopo | Evidências objetivas (`arquivo:linha`) em modo somente leitura |
| **Executor** | `self` | Escopo fechado, prioridades, proibições, gates e entregáveis | Implementação, saída bruta dos gates, provas exatas do `DONE WHEN` |
| **Crítico Caixa-Preta** | `research` ou `browser` | **Apenas artefatos de saída** (capturas, gravações, logs, métricas) + critérios de aceite | Lista priorizada de defeitos (`Blocker / Major / Minor`) com evidência observável |

---

## 2. Fronteira de Escopo e Dependência de Outras Skills

Esta skill **não define** formatos de especificação, ADRs/RFCs, arquitetura, linguagem ou regras de domínio. Antes de delegar:
- Verifique se faltam definições (requisitos testáveis, decisão arquitetural, padrão de domínio ou ferramenta de captura).
- Se faltar definição, **carregue a skill especializada correspondente** já disponível no ambiente (ex.: skill de spec/planejamento, ADR/RFC, clarificação/entrevista, browser/a11y ou domínio).
- Se **não houver** skill instalada que supra a lacuna, **busque ou peça uma skill complementar** (no catálogo/marketplace ou ao usuário) ou alinhe a definição diretamente com o usuário antes de delegar ao Executor. Consulte [`references/skill-dependencies.md`](references/skill-dependencies.md).

---

## 3. Ciclo Padrão com Loop de Crítica

```text
Usuário ↔ Agente Principal (Verifica lacunas → carrega/pede skills complementares → fecha definição)
                │
                ▼ invoke_subagent (Contrato: PRIORITIES + CONSTRAINTS + DONE WHEN)
          Subagente Executor (Implementa + Roda Gates Estáticos/Dinâmicos)
                │
                ▼ Apenas artefatos de saída (sem código nem raciocínio)
          Crítico Caixa-Preta (Estados fixos + Fluxo contínuo + Métricas de cauda)
                │
        ┌───────┴───────────────────────────────┐
        ▼ Blocker > 0 ou Major > 0              ▼ Blocker = 0 e Major = 0
  Devolve defeitos concretos              Auditoria Independente do Coordenador
  ao Executor e re-verifica               (re-executa gates reais e checa regras)
                                                │
                                                ▼
                                          Entrega validada ao Usuário
```

---

## 4. Referências e Templates (Carregar Sob Demanda)

Leia apenas o documento necessário para a etapa atual:

| Arquivo | Quando consultar |
| :--- | :--- |
| [`rules/coordinator-and-subagent-workflow.md`](rules/coordinator-and-subagent-workflow.md) | Regras invioláveis de separação de papéis, isolamento caixa-preta e bloqueio por severidade |
| [`rules/require-complementary-skills.md`](rules/require-complementary-skills.md) | Regra obrigatória para detectar lacunas fora do escopo e carregar/buscar/pedir skills complementares antes de delegar |
| [`references/skill-dependencies.md`](references/skill-dependencies.md) | Como detectar lacunas fora do escopo e carregar, buscar ou pedir skills complementares (spec, ADR, domínio, verificação) |
| [`rules/require-complementary-skills.md`](rules/require-complementary-skills.md) | Regra obrigatória para detectar lacunas fora do escopo e carregar/buscar/pedir skills complementares antes de delegar |
| [`references/skill-dependencies.md`](references/skill-dependencies.md) | Como detectar lacunas fora do escopo e carregar, buscar ou pedir skills complementares (spec, ADR, domínio, verificação) |
| [`references/delegation-contract.md`](references/delegation-contract.md) | Como estruturar briefs (`PRIORITIES`, `CONSTRAINTS`, `TARGET`, `SCOPE`, `DONE WHEN`) |
| [`references/blackbox-critic.md`](references/blackbox-critic.md) | Protocolo de Crítico Caixa-Preta, cobertura estática + temporal e classificação `Blocker/Major/Minor` |
| [`references/runtime-and-tail-gates.md`](references/runtime-and-tail-gates.md) | Gates estáticos vs dinâmicos, métricas de cauda (`avg / p99 / max`) e auditoria anti-atalho |
| [`resources/executor-brief-template.md`](resources/executor-brief-template.md) | Template genérico pronto para delegar implementação (`self`) |
| [`resources/critic-brief-template.md`](resources/critic-brief-template.md) | Template genérico pronto para acionar um Crítico Caixa-Preta |
