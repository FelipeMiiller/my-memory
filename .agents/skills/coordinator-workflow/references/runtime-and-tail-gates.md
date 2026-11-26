# Gates Dinâmicos e Métricas de Cauda (*Runtime & Tail Gates*)

Testes unitários isolados e médias agregadas escondem falhas de integração, picos de latência (*stutter*), degradação de inicialização e desvios no ambiente real. O Coordenador exige separação explícita entre **Gates Estáticos** e **Gates Dinâmicos/Temporais**.

---

## 1. Matriz Genérica de Gates

### Gates Estáticos (Compilação, Unidade, Estilo e Orçamento)
| Camada | O que verificar | Critério de Aprovação |
| :--- | :--- | :--- |
| Formatação e Lint | Ferramentas oficiais de estilo e lint do projeto | `0` arquivos fora do padrão e `0` erros |
| Tipagem e Build | Checagem estática de tipos e compilação em modo produção | Exit code `0`, `0` erros |
| Testes Unitários e Contrato | Suíte unitária e de contrato sem mocks abusivos | `100%` passando, `0` skips injustificados |
| Orçamento de Artefato | Medição exata de tamanho (ex.: bytes brutos ou comprimidos `gzip`/`brotli`) | Estritamente dentro do teto definido em `TARGET` |

### Gates Dinâmicos & Temporais (Ambiente Real e Fluxo Contínuo)
| Camada | O que verificar | Critério de Aprovação |
| :--- | :--- | :--- |
| **Execução Ponta a Ponta Real** | Fluxos completos no runtime/navegador/serviço real com o artefato final | `100%` PASS, `0` erros de console/runtime/rede |
| **Dinâmica Temporal / Performance** | Execução contínua instrumentada (ex.: fly-through, carga sustentada, streaming) | `avg`, `p95`/`p99` e `max` dentro dos SLAs definidos |
| **Ciclo de Vida e Limpeza** | Inicialização, recarregamento, shutdown e inspeção do estado do workspace | Sem leaks de processo, sem locks presos e sem arquivos temporários residuais |

---

## 2. Regra de Métricas de Cauda (`avg / p99 / max`)

Sempre que a tarefa envolver performance, renderização, benchmarks, streaming, indexação em lote ou latência de resposta:
1. **Nunca aceite apenas a média.** Exija no relatório **média (`avg`), percentil de cauda (`p95`/`p99`) e pior caso (`max`)**.
2. **Picos reprovam o gate:** uma média excelente acompanhada de um `max` acima do SLA (ex.: *frame drop*, pausa de GC, travamento pontual ou timeout) equivale a **FAIL** até que a cauda seja corrigida.
3. **Inspecione alocações em hot paths:** quando houver requisito de estabilidade temporal, exija comprovação de pré-alocação / ausência de alocações evitáveis por ciclo.

---

## 3. Auditoria Anti-Mock e Anti-Relaxamento

Antes de aprovar qualquer entrega de subagente, o Coordenador deve conferir no diff:
- Nenhum teste passou porque asserções foram removidas, enfraquecidas ou puladas.
- Nenhuma verificação ponta a ponta em ambiente real foi substituída silenciosamente por stub ou resposta simulada.
- Nenhum artefato de build, log ou dado temporário de teste ficou rastreado ou poluindo o workspace.
