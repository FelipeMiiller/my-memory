# Protocolo do Crítico Caixa-Preta (*Output-Only Critic*)

O **Crítico Caixa-Preta** existe para eliminar o **viés de confirmação**: quando um verificador lê o código-fonte ou o raciocínio do executor, tende a aceitar intenções em vez de julgar o resultado real entregue ao usuário.

---

## 1. Quando Acionar

Acione um Crítico Caixa-Preta dedicado antes de aprovar entregas que produzam superfície observável ou experiência externa, tais como:
- Interfaces web, apps desktop, extensões de navegador, canvas ou visualizações gráficas.
- Comandos CLI, SDKs, APIs HTTP/RPC ou fluxos ponta a ponta automatizados.
- Conteúdos gerados, relatórios, dashboards ou fluxos interativos multi-etapa.

---

## 2. Barreira de Informação (Regra Estrita)

| O Crítico **RECEBE** | O Crítico **NUNCA RECEBE** |
| :--- | :--- |
| Capturas em **poses ou estados fixos** (telas principais, modais, estado vazio, estado de erro, temas/resoluções-alvo) | Diff Git ou código-fonte de implementação |
| **Captura de fluxo contínuo** (gravação, trace ou sequência cronológica de interações) | Explicações, justificativas ou cadeia de raciocínio do subagente executor |
| Logs brutos de execução (console, rede, stderr, respostas HTTP/CLI literais) | Afirmações do tipo "os testes unitários já garantem" |
| Métricas observadas (tamanho de artefato, tempos `avg / p95 / p99 / max`) | — |
| Critérios de aceite e referências visuais/funcionais esperadas | — |

---

## 3. Cobertura Obrigatória: Estática + Temporal

1. **Inspeção em Poses/Estados Fixos**:
   Avalie capturas individuais na resolução ou formato alvo cobrindo estado inicial, carregado com dados reais, estado vazio e estado de erro. Detecta: sobreposição, contraste ilegível, cortes de layout, dados simulados/placeholder e violações de contrato visual.
2. **Inspeção em Fluxo Contínuo (Dinâmica Temporal)**:
   Avalie gravação ou sequência contínua de uso (navegação entre rotas/visões, entrada de dados, câmera/movimento, recarregamento, ciclos de erro e recuperação). Detecta: *flicker*, *shimmer*, *popping*, *banding*, *layout shift*, travamentos, perda de estado entre transições e erros assíncronos.

---

## 4. Taxonomia de Severidade

O Crítico deve classificar **cada defeito concreto** em exatamente um nível:

| Severidade | Definição | Exemplos Genéricos |
| :--- | :--- | :--- |
| **`Blocker`** | Impede uso principal, quebra invariante crítica ou viola gate duro | Tela em branco / erro fatal, exceção de runtime bloqueante, vazamento de dados/permissão, violação de limite rígido de tamanho/tempo, funcionalidade central inoperante |
| **`Major`** | Degrada seriamente função, fidelidade ou confiabilidade; exige workaround ou gera sinal enganoso | Controle interativo não navega ou falha silenciosamente, badge de status mente sobre conectividade, artefato visual severo (*popping*/corte), pico de latência (`max`) estoura o SLA |
| **`Minor`** | Ajuste cosmético pequeno ou detalhe de acabamento sem impacto funcional | Pequeno desvio de alinhamento/espaçamento, variação leve de contraste secundário, texto truncado em elemento não crítico |

---

## 5. Loop de Iteração do Coordenador (Limitado)

1. O Coordenador reúne os artefatos de saída (ou aciona captura limpa) sem expor código-fonte.
2. O Coordenador envia apenas os artefatos + critérios ao **Crítico Caixa-Preta** usando [`resources/critic-brief-template.md`](../resources/critic-brief-template.md).
3. Se o retorno contiver **qualquer `Blocker` ou `Major`**:
   - O Coordenador devolve a **lista priorizada de defeitos concretos** ao subagente executor.
   - O executor corrige e regenera o artefato final + novas capturas/métricas.
   - O Coordenador aciona **nova rodada isolada** do Crítico sobre os novos artefatos.
4. **Limite de iterações (`máx. 3 rodadas`):** o loop Executor ↔ Crítico Caixa-Preta é limitado a no máximo **3 iterações**. Se ainda restar `Blocker` ou `Major` após a 3ª rodada, **pare e escale ao usuário** com os defeitos remanescentes em vez de queimar contexto em loop infinito.
5. Quando o Crítico reportar **`0 Blocker` e `0 Major`** (apenas `Minor` ou nenhum defeito), o fluxo avança para a auditoria final e aprovação do Coordenador.
