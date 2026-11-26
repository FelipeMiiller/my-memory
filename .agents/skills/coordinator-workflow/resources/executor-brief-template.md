# Template de Brief — Subagente Executor (`self`)

> Copie e preencha todos os blocos ao invocar um subagente executor via `invoke_subagent` (`TypeName: "self"`).

```markdown
Implemente a tarefa fechada abaixo na raiz do projeto (`<workspace>`).

## PRIORITIES (nesta ordem em caso de conflito)
1. <Prioridade 1 — ex.: Invariantes de segurança, integridade de dados e arquitetura>
2. <Prioridade 2 — ex.: Corretude e estabilidade no ambiente/runtime alvo>
3. <Prioridade 3 — ex.: Orçamento de performance (avg/p99/max) e tamanho de artefato>
4. <Prioridade 4 — ex.: Qualidade visual / ergonomia>

## CONSTRAINTS (Proibições Non-Negotiable)
- NÃO modificar `<arquivos, módulos ou contratos protegidos fora do escopo>`.
- NÃO relaxar asserções de teste, usar skip artificial nem substituir testes reais por mocks.
- NÃO adicionar dependências proibidas ou exceder o orçamento definido em TARGET.
- NÃO deixar arquivos temporários/artefatos de teste no workspace nem usar comandos destrutivos.
- NÃO executar ações externas, remotas ou em produção (ex.: push, deploy, escrita em banco externo) sem autorização explícita.
- Preserve comentários/documentação existentes fora do escopo e respeite as regras de estilo/encoding do projeto.
- <adicionar restrições específicas desta tarefa>

## TARGET
- Ambiente alvo: <SO, runtime, navegador, serviço ou hardware de referência>
- Orçamentos / SLAs: <ex.: tamanho <= X bytes, avg <= Y ms, p99 <= Z ms, max <= W ms, 0 erros de console>

## SCOPE
- Referências: `<especificação, decisão de arquitetura, issue ou documento de requisitos>`
- Arquivos permitidos / alvo: `<lista explícita de arquivos/módulos>`
- O que fazer exatamente:
  1. <passo objetivo 1>
  2. <passo objetivo 2>

## VERIFICATION GATES
- Estáticos: `<comandos exatos de lint, typecheck, build, testes unitários e medição de tamanho>`
- Dinâmicos: `<comandos exatos de E2E, benchmark/telemetria com avg/p99/max e smoke test real>`

## DONE WHEN (Entregáveis Obrigatórios — Retorno Compacto)
Só considere concluído e responda em **formato compacto** (sem despejar logs brutos extensos) quando todos os gates acima passarem, incluindo:
1. Contagem exata (pass/fail) de todos os comandos executados após a última edição.
2. Medições quantitativas exigidas em TARGET (tamanho exato em bytes, métricas avg/p99/max, etc.).
3. Rastreabilidade `caminho/relativo:linha` para cada requisito implementado.
4. Lista de arquivos alterados/criados e confirmação de workspace limpo de resíduos temporários.
```
