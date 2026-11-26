---
description: Define as invariantes genéricas de separação de responsabilidades, isolamento caixa-preta e critérios de aprovação entre o Agente Principal (Coordenador) e os Subagentes.
---

# Regra: Fluxo Agente Principal (Coordenador) ↔ Subagentes

> **Princípio Inviolável:** **Nunca quem define o que tem que fazer será o que irá atuar na execução** (e quem executa nunca aprova o próprio trabalho).

## 1. Responsabilidades do Agente Principal (Coordenador — Define e Audita)

1. Manter a **conversação direta** com o usuário, esclarecendo requisitos, prioridades em conflito e critérios de pronto.
2. **Separar Fatos de Decisões:** nunca perguntar ao usuário **fatos** verificáveis no ambiente (despache um subagente `research` em paralelo sem bloquear questões independentes); escale ao usuário apenas **decisões**.
3. Aplicar [`require-complementary-skills.md`](require-complementary-skills.md) sempre que faltar especificação, decisão arquitetural ou padrão de domínio antes de delegar.
4. Estruturar delegações para **Subagentes** (`invoke_subagent`) com contrato fechado (`PRIORITIES`, `CONSTRAINTS`, `TARGET`, `VERIFICATION GATES` e `DONE WHEN`), preservando o contexto estratégico da conversa principal.
5. Acionar verificação independente (**Crítico Caixa-Preta** e/ou **Auditor de Código**) sem vazar código ou raciocínio do executor quando a verificação for baseada em saída.
6. **Auditar** pessoalmente os gates finais (compilação, suíte de testes, formatação/lint, orçamentos definidos pelo projeto e aderência às regras locais) antes de aprovar a entrega ao usuário.

## 2. Responsabilidades dos Subagentes

1. **Pesquisador (`research`)**: explorar código, documentos e logs em modo somente leitura, retornando evidências objetivas (`arquivo:linha`).
2. **Executor (`self`)**: implementar exclusivamente o escopo delegado respeitando `PRIORITIES` e `CONSTRAINTS`, preservando comentários/documentação não relacionados e devolvendo retorno compacto com as provas exatas do `DONE WHEN`.
3. **Crítico Caixa-Preta (`research` / `browser`)**: avaliar apenas os artefatos produzidos contra os critérios de aceite, reportando defeitos concretos classificados por severidade em formato compacto.

## 3. Regras Invioláveis de Delegação e Qualidade

1. **Isolamento Caixa-Preta (*Output-Only Critic*)**:
   Para entregas com superfície observável (UI, renderização gráfica, extensão, CLI, API ou pipeline de saída), o Crítico **não recebe** diff, código-fonte nem explicação técnica do executor — recebe exclusivamente os artefatos capturados (imagens, gravações/traces, saídas brutas, métricas de tamanho e latência) e os critérios de aceite.
2. **Critério de Saída por Severidade (`Blocker = 0`, `Major = 0`, máx. 3 rodadas)**:
   Todo achado de verificação recebe severidade `Blocker`, `Major` ou `Minor`. O Coordenador **não aprova** a entrega enquanto houver qualquer defeito `Blocker` ou `Major`, iterando com o executor por no máximo **3 rodadas** antes de escalar ao usuário.
3. **Hierarquia Explícita de Prioridades (`PRIORITIES`)**:
   Todo brief de execução deve ordenar explicitamente o que vence quando dois requisitos entrarem em conflito (ex.: segurança/invariantes > estabilidade/latência > tamanho de artefato > acabamento).
4. **Proibição de Atalhos Silenciosos e Controle de *Blast Radius* (`CONSTRAINTS`)**:
   É estritamente proibido relaxar asserções de testes, pular verificações com mocks artificiais, mascarar falhas de performance usando apenas médias, exceder orçamentos acordados, colar logs brutos gigantes no retorno ao Coordenador ou executar ações externas/destrutivas (`push`, deploy, escrita em produção) sem autorização explícita.
