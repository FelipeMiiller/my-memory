# Contrato de Delegação (`invoke_subagent`)

Um brief de delegação bem-sucedido elimina ambiguidade, impede atalhos silenciosos e força o subagente a devolver prova verificável — não apenas um resumo otimista.

> **Pré-requisito:** Se ainda faltar especificação, decisão arquitetural, padrão de domínio ou ferramenta de captura/verificação, **resolva a lacuna antes** carregando ou solicitando a skill complementar correspondente (veja [`skill-dependencies.md`](skill-dependencies.md)). Nunca delegue requisitos subespecificados para o Executor adivinhar.

---

## 1. Anatomia Obrigatória do Brief de Execução

Todo prompt enviado a um subagente executor (`self`) deve conter os 6 blocos abaixo na ordem:

### 1.1 `PRIORITIES` (Ordem de Desempate em Conflito)
Quando dois objetivos colidirem durante a implementação, o item de número menor **sempre vence**.

Exemplo genérico:
1. **Invariantes de Segurança, Dados e Arquitetura** definidos pelo projeto.
2. **Corretude Funcional e Estabilidade no Ambiente Real**.
3. **Orçamento de Performance, Memória e Tamanho de Artefato** (p99/max e limites de build).
4. **Ergonomia e Acabamento Visual**.

### 1.2 `CONSTRAINTS` (Restrições Negativas — Non-Negotiable)
Declare explicitamente o que o subagente **NÃO pode fazer** para resolver o problema:
- Proibido editar arquivos ou módulos protegidos fora do escopo autorizado.
- Proibido relaxar asserções de testes existentes, marcar falhas como skip artificial ou substituir testes ponta a ponta reais por stubs/mocks.
- Proibido violar convenções do repositório (portabilidade de caminhos, encoding, preservação de comentários existentes).
- Proibido usar operações destrutivas ou sujas de controle de versão (ex.: `git stash` ou commitar artefatos gerados/temporários).
- Proibido adicionar dependências pesadas ou não autorizadas quando houver restrição de tamanho ou stack.
- **Controle de *Blast Radius*:** aprovação e delegação de tarefa local autorizam apenas trabalho e validação locais; ações remotas, destrutivas ou em produção (push, deploy, alteração de banco externo, deleção irreversível) são proibidas sem autorização explícita.

### 1.3 `TARGET` (Ambiente e Orçamento Real)
Especifique contra qual ambiente e limites quantitativos a tarefa precisa funcionar:
- Plataforma / runtime alvo (SO, runtime, navegador, serviço real ou hardware de referência).
- Limites mensuráveis (ex.: tamanho máximo de bundle/binário, tempo de frame ou latência p99/max, orçamento de memória, zero erros de runtime).

### 1.4 `SCOPE` (Escopo Fechado)
- Lista exata de arquivos, módulos ou diretórios permitidos e documentos de referência.
- Tarefas específicas (`T1..Tn`) e critérios de aceite objetivos.

### 1.5 `VERIFICATION GATES`
Liste os comandos exatos de validação estática e dinâmica exigidos ao final (veja [`runtime-and-tail-gates.md`](runtime-and-tail-gates.md)).

### 1.6 `DONE WHEN` + Entregáveis Obrigatórios (Retorno Compacto)
Uma tarefa **só termina** quando todos os entregáveis abaixo voltarem em **formato compacto** (protegendo a janela de contexto do Coordenador — sem colar logs brutos extensos):
- Contagem exata de pass/fail dos comandos de gate (nunca afirmações genéricas).
- Medições quantitativas exigidas pelo `TARGET` (tamanho de saída, latência média/p99/max, contagem de erros).
- Rastreabilidade (`arquivo:linha`) para o que foi alterado ou criado.
- Lista exata de arquivos modificados e confirmação de workspace limpo de arquivos temporários.

### 1.7 Seleção de Tier de Modelo (Quando Suportado pelo Ambiente)
Se o harness permitir escolher o modelo por subagente, ajuste o custo de raciocínio ao papel (se não suportar, ignore esta seção):
- **Crítico Caixa-Preta:** nunca usar o tier mais fraco (exige leitura crítica/adversarial de artefatos e detecção precisa de defeitos).
- **Executor em domínio complexo ou ambíguo:** tier de raciocínio alto.
- **Executor em tarefa mecânica e bem fechada** (boilerplate, configuração, wiring direto): tier rápido/econômico.

---

## 2. Anti-Padrões de Delegação (Evitar)

| Anti-padrão | Por que falha | Correção |
| :--- | :--- | :--- |
| Pedir "implemente X e rode os testes" | O subagente escolhe atalhos quando encontra atrito (mocka integração ou estoura orçamento) | Declarar `PRIORITIES` e `CONSTRAINTS` no topo do brief |
| Deixar critérios qualitativos ("deixe bonito / rápido") | Impossível auditar objetivamente | Traduzir em limites numéricos e estados/poses observáveis |
| Permitir que o executor declare "aprovado" | Viés de confirmação do próprio autor | Exigir artefatos brutos e acionar Crítico / Auditoria independente |
| Escopo aberto ("faça o que faltar") | Desperdiça contexto e gera regressão colateral | Fechar `SCOPE` por entregas e critérios rastreáveis |
