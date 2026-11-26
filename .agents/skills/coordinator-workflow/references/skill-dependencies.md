# Dependências de Skills Complementares (Fronteira de Escopo)

A `coordinator-workflow` é estritamente uma skill de **orquestração, contratos de delegação e verificação independente**. Ela **não** substitui skills de especificação, arquitetura, estilo, domínio ou captura.

Manter essa fronteira evita que o protocolo de coordenação fique inchado e garante que cada lacuna de definição seja resolvida pela especialidade certa **antes** de delegar execução.

---

## 1. O que NÃO é Escopo da `coordinator-workflow`

- Escrever especificações formais, requisitos testáveis ou matrizes de rastreabilidade.
- Decidir ou formatar registros de decisão arquitetural (ADRs/RFCs).
- Definir regras de estilo de código, sintaxe de formatos específicos, acessibilidade ou padrões de UI/banco/infra.
- Executar automações específicas de domínio (browser, CLI de nuvem, análise de performance gráfica) sem a skill/ferramenta especializada.

---

## 2. Checklist Pré-Delegação (Detector de Falta de Definição)

Antes de montar um brief em [`delegation-contract.md`](delegation-contract.md), o Coordenador verifica 4 perguntas:

1. **Especificação:** Os requisitos, critérios de aceite objetivos e decomposição em tarefas estão fechados?
2. **Arquitetura / Decisão:** Existe alguma escolha estrutural ou trade-off em aberto que precise de alinhamento ou registro (ADR/RFC)?
3. **Domínio / Padrões:** Faltam convenções técnicas, de formato, de segurança ou de interface que regem a entrega?
4. **Meio de Verificação:** Existe skill ou ferramenta definida para gerar os artefatos reais que o Crítico Caixa-Preta e os gates exigem?

Se **qualquer resposta for "não"**, há uma **falta de definição fora do escopo desta skill**.

---

## 3. Matriz de Capacidades Dependentes

Quando detectar uma lacuna, procure e carregue a skill correspondente pela **capacidade necessária** (independente do nome exato no projeto):

| Lacuna Detectada | Capacidade / Tipo de Skill Necessária | O que ela supre para o Coordenador |
| :--- | :--- | :--- |
| Escopo vago, feature grande ou critérios não testáveis | **Especificação & Planejamento** (ex.: spec-driven, requisitos, breakdown de tasks) | Requisitos fechados, critérios verificáveis, plano por fases e matriz de testes |
| Dúvidas de produto ou trade-offs abertos | **Entrevista / Alinhamento** (ex.: grill/clarificação) | Perguntas direcionadas ao usuário antes de travar requisitos |
| Escolha arquitetural ou mudança estrutural duradoura | **Decisão Arquitetural** (ex.: ADR / RFC / design doc) | Contexto, opções comparadas, decisão registrada e consequências |
| Falta de verificação interna de código/testes | **Auditoria de Código / Mutação** (ex.: code-verifier, security audit) | Cobertura linha a linha e prova de discriminação dos testes (complementar ao Crítico Caixa-Preta) |
| Padrão de UI, browser, acessibilidade, formato ou stack | **Skill de Domínio / Ferramenta** (ex.: browser/DevTools, a11y, schema, linguagem) | Regras do domínio e meios de captura/execução real |

---

## 4. Protocolo Quando a Skill Dependente Falta

Se o Coordenador identificar uma lacuna fora do escopo desta skill, deve seguir esta ordem:

1. **Consultar skills disponíveis no ambiente:** se houver uma skill instalada que cubra a capacidade necessária, carregue o `SKILL.md` dela antes de redigir o brief.
2. **Pedir / buscar skill complementar:** se **nenhuma** skill instalada cobrir a lacuna (por exemplo, falta uma skill de spec, ADR, browser ou domínio), **busque no catálogo/marketplace de skills** (quando disponível no ambiente) ou **peça ao usuário** a indicação/instalação de uma skill complementar — ou peça diretamente ao usuário a definição/decisão faltante.
3. **Bloquear delegação prematura:** nunca envie um brief para um subagente executor (`self`) esperando que ele invente requisitos, decida arquitetura ou improvise critérios de aceite ausentes.
