---
description: Regra obrigatória para detectar falta de definição fora do escopo de coordenação e carregar, buscar ou pedir skills complementares (spec, decisão arquitetural, domínio, verificação) antes de delegar.
---

# Regra: Pedido Obrigatório de Skills Complementares

> **Invariante de Escopo:** A `coordinator-workflow` cobre exclusivamente **orquestração, contratos de delegação e verificação independente**. Ela **nunca** deve absorver ou improvisar regras de especificação, arquitetura, estilo ou domínio.

## 1. Quando Esta Regra Dispara (Pré-Delegação)

Antes de redigir um brief ou invocar um subagente executor, verifique se existe qualquer lacuna fora do escopo de coordenação:

- **Especificação / Planejamento:** faltam requisitos testáveis, critérios de aceite ou decomposição de tarefas.
- **Decisão Arquitetural / Alinhamento:** há trade-off técnico duradouro sem registro (ADR/RFC) ou requisito ambíguo que exige entrevista com o usuário.
- **Verificação Estrutural de Código:** é necessário auditar cobertura linha a linha ou força dos testes (além da verificação caixa-preta das saídas).
- **Domínio / Stack / Ferramenta:** faltam convenções de formato, UI, acessibilidade, banco de dados, segurança ou meio de captura real dos artefatos.

## 2. Ação Obrigatória Diante da Falta de Definição

1. **Carregar skill instalada:** procure entre as skills disponíveis no ambiente pela **capacidade necessária** e leia seu `SKILL.md` antes de prosseguir.
2. **Pedir / buscar skill faltante:** se **nenhuma** skill instalada cobrir a lacuna, **busque no catálogo/marketplace de skills** (quando o ambiente oferecer) para sugerir ao usuário **ou peça explicitamente ao usuário** a indicação/instalação de uma skill complementar (ou a definição fechada da regra) antes de iniciar a execução.
3. **Referenciar, nunca duplicar:** o brief de delegação deve apontar para o contrato/artefato produzido pela skill especializada em vez de reescrever metodologias inteiras dentro desta skill.

## 3. Proibições

- **Proibido improvisar** metodologias de spec, formatos de ADR ou regras de domínio ad hoc para compensar ausência de skill.
- **Proibido delegar no escuro:** nunca envie um escopo subespecificado ao subagente Executor esperando que ele adivinhe requisitos ou tome decisões arquiteturais implícitas.
