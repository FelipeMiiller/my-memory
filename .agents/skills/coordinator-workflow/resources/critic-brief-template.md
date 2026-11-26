# Template de Brief — Crítico Caixa-Preta (*Output-Only Critic*)

> Copie e preencha ao invocar um subagente verificador isolado (`TypeName: "research"` para inspeção de artefatos gerados, ou `"browser"` para inspeção interativa sem ler código-fonte).
> **Regra:** Nunca inclua diffs, trechos de código-fonte nem justificativas do executor neste brief.

```markdown
Atue como **Crítico Independente Caixa-Preta**.

## REGRA DE ISOLAMENTO (OBRIGATÓRIA)
- Você avaliará **EXCLUSIVAMENTE** os artefatos de saída listados abaixo e o comportamento observável.
- **PROIBIDO** ler código-fonte, diffs, raciocínio ou explicações do implementador. Julgue apenas o resultado entregue ao usuário/contrato.

## CRITÉRIOS DE ACEITE & REFERÊNCIA
- Critérios esperados:
  - <Critério 1: comportamento funcional ou visual esperado>
  - <Critério 2: estados de erro, vazio, borda e fluxo contínuo>
- Orçamentos / SLAs:
  - <ex.: 0 erros de runtime/console/rede; tamanho <= X bytes; avg <= Y ms, p99 <= Z ms, max <= W ms>

## ARTEFATOS FORNECIDOS PARA INSPEÇÃO
1. **Poses / Estados Fixos:**
   - `<caminhos ou URLs das capturas de tela / saídas estáticas em estados-chave>`
2. **Fluxo Contínuo (Dinâmica Temporal):**
   - `<caminho da gravação/trace ou sequência exata de ações para detectar shimmer, popping, flicker, layout shift ou perda de estado>`
3. **Saídas e Métricas Brutas:**
   - `<logs de console/rede, saída CLI/HTTP literal, relatório avg/p99/max, tamanho medido em bytes>`

## FORMATO OBRIGATÓRIO DE RETORNO
Classifique cada defeito concreto encontrado por severidade (`Blocker`, `Major`, `Minor`):

### Veredito Preliminar: `<APROVADO (0 Blocker, 0 Major) | REPROVADO (N Blocker, M Major)>`

| # | Severidade | Onde / Fluxo | Defeito Concreto Observado | Evidência (captura/log/métrica) |
| :-: | :--- | :--- | :--- | :--- |
| 1 | Blocker / Major / Minor | `<tela, pose, rota ou comando>` | `<descrição objetiva do defeito sem especular sobre o código>` | `<artefato/timestamp/valor observado>` |

- Não sugira implementação interna; descreva **o que falha para o usuário/contrato** e **o que precisa ser verdadeiro** para fechar o defeito.
```
