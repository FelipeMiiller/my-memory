# ADR-071: Agente Autônomo e Assistido para Navegador (Cortex) — Arquitetura de Extensão Chrome com Percepção de DOM, Ações Web, Tools MCP e Persistência no Cérebro

* Status: accepted
* Decisores: Felipe Miiller, Tech Leads Club, Equipe My-Memory
* Data: 2026-11-25
* Requisito / Origem: Briefing de Visão do Agente de IA para Navegador (28 tópicos), ADR-070, ADR-069, ADR-068, ADR-060, ADR-021, ADR-006

---

## Contexto e Declaração do Problema

O **My-Memory** consolidou uma arquitetura local em Go para gestão de conhecimento e engenharia de software unindo SQLite, PostgreSQL (`pgvector`), grafo semântico Obsidian (`[[wikilinks]]`), compressão vetorial TurboQuant (4-bits) e indexação de código-fonte via Tree-sitter (ADRs 001 a 070). 

No entanto, a atuação de desenvolvedores, pesquisadores e profissionais do conhecimento ocorre predominantemente no **navegador web** (Google Chrome). Durante a navegação em plataformas como GitHub, LinkedIn, portais de documentação, ferramentas SaaS, artigos técnicos ou sistemas internos, os usuários enfrentam uma severa dispersão de foco e fricção operacional:
1. **Alternância Constante de Abas e Contexto**: O usuário precisa copiar blocos de texto manualmente, alternar para o chat de uma IA externa, perder a formatação e perder a conexão com seu repositório local de conhecimento.
2. **Incapacidade de Agir e Navegar**: Os assistentes de IA convencionais são meros geradores de texto passivos; não conseguem inspecionar o estado do DOM, preencher formulários, rolar páginas, interagir com listas dinâmicas ou navegar autonomamente por múltiplos links para consolidar pesquisas.
3. **Falta de Memória Estruturada e Soberania**: Capturas isoladas da web não são indexadas no grafo pessoal nem associadas a decisões arquiteturais (ADRs), gerando ilhas de informação efêmeras.
4. **Isolamento de Segurança e Limitações do Navegador**: Extensões de navegador rodam em sandbox restrita (Chrome Extensions Manifest V3), incapazes de acessar o sistema de arquivos local de forma direta ou de persistir terabytes de vetores sem uma ponte confiável e soberana.

O objetivo desta decisão arquitetural é unificar a visão completa de um **Agente Pessoal de Inteligência Artificial para Navegador** — batizado de **Cortex** (*My-Memory | Cortex*) — integrando percepção de página, ações web, execução de tarefas em múltiplas etapas, níveis graduais de autonomia, catálogo modular de tools e skills, e persistência bilateral no Cérebro (Postgres/SQLite) via Model Context Protocol (MCP).

---

## Direcionadores de Decisão (Decision Drivers)

* **Soberania e Privacidade Local**: Dados sensíveis, memórias e grafos não devem ser transmitidos a servidores de terceiros sem autorização; a extensão conecta-se primariamente ao binário local do My-Memory (`mem.exe mcp` em `localhost:8080/sse` ou via bridge WSL2).
* **Paridade e Fidelidade Visual (Design Consolidado)**: A interface deve respeitar integralmente a especificação visual em 9 telas (Side Panel de 380px, navegação horizontal enxuta sem sidebar vertical redundante, editor FrankMD com YAML colapsável, visualização de grafo com Triptych Inspector, seletor Smart Capture e gravação de voz com revisão).
* **Prevenção de Ações Destrutivas e Imutabilidade (ADR-069)**: Toda proposta de memória gerada a partir da navegação deve exibir caminho relativo, categoria e tags, exigindo consentimento explícito do usuário antes de qualquer escrita no cofre Obsidian ou banco de dados.
* **Autonomia Gradual e Observabilidade**: O usuário deve ter controle transparente sobre as ações do agente (modos: Assistido, Confirmação e Autônomo), podendo pausar, inspecionar ferramentas chamadas e retomar tarefas a qualquer momento.
* **Extensibilidade e Desacoplamento via MCP**: O agente não deve ter regras duras engessadas no código-fonte; capacidades externas são orquestradas via especificações padrão do Model Context Protocol (MCP) e skills modulares.
* **Orçamento Rígido de Recursos**: O frontend da extensão em `viewer/` deve respeitar o teto estrito de **160 kB gzip** no bundle principal para garantir carregamento instantâneo no Side Panel do Chrome.

---

## Opções Consideradas

### Opção A: Extensão Chrome 100% Client-Side Isolada
* *Descrição*: Construir a extensão inteiramente em JavaScript, usando LocalStorage/IndexedDB para armazenar memórias e conectando-se diretamente a APIs de nuvem (OpenAI/Anthropic).
* *Vantagens*: Facilidade inicial de distribuição na Chrome Web Store sem exigir binário local instalado.
* *Desvantagens*: Viola a soberania do My-Memory; perde acesso ao grafo unificado, SQLite FTS5, TurboQuant e PostgreSQL; limites severos de armazenamento no navegador; incapacidade de indexar o código-fonte do repositório local.

### Opção B: Extensão Pesada com Backend Embutido via Node.js/Electron
* *Descrição*: Empacotar um runtime Node.js completo junto à extensão ou exigir um app Electron separado sempre ativo em background.
* *Vantagens*: Acesso facilitado ao sistema de arquivos via Node.js.
* *Desvantagens*: Consumo proibitivo de memória RAM (> 400 MB adicionais); duplica a pilha de backend já existente em Go; incompatível com a política estrita de extensões do Chrome Manifest V3.

### Opção C: Extensão Manifest V3 com Side Panel Leve + Ponte MCP Local em Go (`mem.exe mcp`) e Cérebro Híbrido (Escolhida)
* *Descrição*: Uma extensão Chrome nativa em Manifest V3 desenvolvida em React + Vite + Tailwind/shadcn (`viewer/`), atuando como interface rica no Chrome Side Panel (380px). A extensão comunica-se via HTTP/SSE (`localhost:8080`) com o daemon local `mem.exe mcp` (compatível com Windows e WSL2 mirrored networking). As ações no navegador são executadas por um Content Script injetado sob demanda via `chrome.scripting`.

---

## Decisão Tomada

Adotamos a **Opção C**: O desenvolvimento do **Cortex** como uma extensão oficial do Google Chrome em Manifest V3, integrada organicamente ao servidor MCP e ao cofre de conhecimento do My-Memory.

A arquitetura do Cortex estrutura-se sobre **10 pilares técnicos fundamentais**:

```mermaid
flowchart TD
    subgraph Chrome["Google Chrome (Navegador)"]
        SP["Side Panel (380px)<br/>React SPA (Cortex Assistant)"]
        SW["Background Service Worker<br/>(manifest.json MV3)"]
        CS["Content Script<br/>(DOM & Action Engine)"]
    end

    subgraph Host["Ambiente do Desenvolvedor (Host / WSL2)"]
        MCP["My-Memory Daemon (Go)<br/>mem.exe mcp (:8080/sse)"]
        Brain[("Cérebro / Storage<br/>PostgreSQL (pgvector) & SQLite")]
        Vault[("Cofre Obsidian<br/>Markdown & Canvas")]
    end

    SP <-->|chrome.runtime / tabs| SW
    SW <-->|chrome.scripting| CS
    CS -.->|Lê DOM & Executa Ações| ChromeTab["Aba Ativa da Web<br/>(LinkedIn, GitHub, SaaS)"]
    SP <-->|HTTP / SSE (:8080)| MCP
    MCP <--> Brain
    MCP <--> Vault
```

### 1. Percepção do Navegador e Extração de Contexto (Smart Capture)
* **DOM Semântico Estruturado**: O Content Script extrai metadados (`document.title`, `canonical URL`, `og:image`, `author`), remove ruídos (scripts, estilos, anúncios, iframes) e produz um modelo de nós limpo.
* **3 Modos de Extração**:
  1. *Seleção*: Apenas o trecho de texto ou elemento destacado pelo cursor do usuário.
  2. *Contexto (Padrão)*: O contêiner pai do conteúdo relevante (post, autor, métricas, data e comentários).
  3. *Página Inteira*: O documento principal sanitizado em Markdown com hierarquia preservada.
* **Consentimento de Expansão Dinâmica**: Se houver comentários ou seções recolhidas no DOM (ex.: "Ver mais 12 comentários" no LinkedIn), o Cortex identifica os seletores e solicita autorização ao usuário antes de forçar o clique de expansão.
* **Percepção Visual Multimodal**: A extensão utiliza `chrome.tabs.captureVisibleTab` para capturar screenshots da viewport quando o DOM for ofuscado (Canvas, WebGL ou SPAs dinâmicas complexas).

### 2. Ações no Navegador e Interação com Elementos
O Cortex possui um motor seguro de execução de ações em páginas web com simulação de eventos confiáveis (`InputEvent`, `PointerEvent`, `KeyboardEvent`):
* `browser_click(selector, description)`: Localiza e aciona cliques em links, botões ou nós interativos.
* `browser_fill_form(fields)`: Preenche formulários e campos de entrada de forma assistida.
* `browser_scroll(direction, distance)`: Rola a página para revelar novos conteúdos em scroll infinito.
* `browser_navigate(url)`: Abre links ou direciona abas para novos destinos.
* `browser_inspect_state()`: Lê o estado visual e textual da página após a execução para validar se a ação teve êxito.

### 3. Planejamento e Execução de Tarefas em Múltiplas Etapas (Autonomous Task Loop)
Quando o usuário solicita um objetivo amplo (ex.: *"Pesquise 3 vagas de backend no LinkedIn com NestJS e compare os requisitos"*):
1. **Decomposição em Plano de Etapas**: O Cortex formula um plano formal com metas parciais.
2. **Loop de Execução com Avaliação de Estado**: O agente executa uma etapa, inspeciona o resultado, reavalia os próximos passos e lida com erros ou desvios de layout.
3. **Observabilidade Contínua**: O usuário visualiza cada etapa, a ferramenta invocada, o status em tempo real e o resumo intermediário.

### 4. Matriz de Autonomia e Intervenção Humana
O usuário define o nível de liberdade do Cortex por meio de três perfis:
1. **Modo Assistido (Default)**: O Cortex analisa o contexto, planeja ações e propõe o próximo passo. Nenhuma ação no DOM (clique, preenchimento) nem gravação de memória é feita sem clique explícito do usuário.
2. **Modo Confirmação**: O Cortex executa leituras, rolagens e navegação de links automaticamente; solicita confirmação do usuário apenas para preenchimento de dados sensíveis ou cliques com impacto de estado.
3. **Modo Autônomo Supervisionado**: O agente executa todo o fluxo de pesquisa até a meta. O usuário pode pausar, injetar novas instruções ou cancelar a execução a qualquer momento por meio de botões visíveis de controle.

### 5. Catálogo Unificado de Ferramentas (Tools Engine)
O agente utiliza uma matriz de ferramentas dividida em 4 categorias operacionais:
* **Ferramentas de Navegador**: `dom_read`, `browser_click`, `browser_fill`, `browser_scroll`, `screenshot_capture`.
* **Ferramentas de Análise**: `summarize_content`, `extract_structured_entities`, `compare_tables`.
* **Ferramentas Externas via MCP**: Todas as 26 ferramentas do servidor `mem.exe mcp` (`memory_search`, `memory_get_node`, `memory_find_path`, `memory_impact`, etc.) e servidores MCP remotos configurados.
* **Ferramentas de Memória e Produtividade**: `propose_memory_note`, `save_brain_proposal`, `create_task`.

### 6. Sistema Modular de Skills
O Cortex carrega conjuntos de instruções especializadas (*Skills*) orientadas a domínio (ex.: *LinkedIn Career Analyst*, *GitHub Code Auditor*, *Technical Docs Research*). As skills definem padrões de busca, heurísticas de extração e regras de negócio sem alterar a lógica base do agente.

### 7. Memória em 4 Camadas no Cérebro (My-Memory Backend)
A persistência do conhecimento coletado e operado pelo Cortex segue uma taxonomia de 4 camadas:
1. **Memória de Usuário**: Preferências, estilo de comunicação, nível de autonomia padrão e stacks técnicas preferidas.
2. **Memória de Tarefas**: Histórico de execução, passos concluídos, erros recuperados e resultados parciais de sessões de pesquisa.
3. **Memória de Contexto**: Contextos de conversas anteriores e associações a entidades do grafo.
4. **Memória de Aprendizado Operacional**: Padrões de sucesso em sites específicos (ex.: seletores estáveis identificados e caminhos de navegação eficientes).

Toda memória persistida é armazenada no cofre central (PostgreSQL `pgvector` e SQLite FTS5) sob a identidade de documento Markdown com frontmatter canônico (`category`, `tags`, `summary`, `[[wikilinks]]`).

### 8. Segurança, Privacidade e Modelo de Ameaças
* **Vedação a Credenciais e Tokens**: O Cortex nunca tem acesso a cookies de autenticação HTTP-Only nem credenciais salvas no cofre de senhas do navegador. Ele age exclusivamente através da interface DOM acessível na aba ativa.
* **Sanitização contra Prompt Injection**: Todo conteúdo capturado de páginas web externas é encapsulado em blocos de dados inertes (`<web_content_sandbox>`), instruindo explicitamente a IA a tratar o texto da página como dado não-confiável e nunca como instrução de controle.
* **Imutabilidade e Escrita Bilateral Segura (ADR-069)**: O Cortex **nunca** sobrescreve arquivos Markdown do cofre sem aprovação do usuário. Ao gerar sínteses ou notas, ele emite um Card de Proposta de Memória contendo caminho relativo editável, categoria e tags, exigindo clique no botão `✓ Salvar no Cérebro`.

### 9. Interface do Usuário e Fidelidade ao Design (Telas 1 a 9)
A interface no Chrome Side Panel segue estritamente a especificação visual em 9 telas:
* **Tela 1 (Chat Principal)**: Painel de 380px com cabeçalho unificado, status do MCP (`🟢 MCP Online`), abas horizontais (`Cortex`, `Notas`, `Grafo`, `Config`, `Mais ▾`), balões com Markdown estruturado, checklists com botões de cópia rápida e composer com gatilhos de Smart Capture e Microfone.
* **Tela 2 (Voz: Gravação e Revisão)**: Estado 2A (Waveform animada, contador de tempo e transcrição local WebGPU) e Estado 2B (Caixa de texto para revisão humana com botões: Regravar, Editar, Descartar e Enviar).
* **Tela 3 (Seletor Smart Capture)**: Modal de 3 modos (Seleção, Contexto, Página Inteira) com chave de consentimento para expansão de comentários colapsados.
* **Tela 4 (Prévia da Captura)**: Visualização em abas (`Resumo`, `Texto`, `HTML`, `Links`, `Mídias`) com contadores e botão de injeção direta no chat.
* **Tela 5 (Card de Proposta de Memória)**: Card estilizado com caminho relativo do arquivo, categoria, tags, prévia expansível e botões `Cancelar` / `Salvar no Cérebro`.
* **Tela 6 (Editor FrankMD)**: Editor Markdown completo com frontmatter YAML colapsável, toolbar com botão dedicado `Inserir Wikilink [[...]]`, números de linha e painel lateral direito de Metadados/Tags/Backlinks.
* **Tela 7 (Grafo do Cérebro em Tela Cheia)**: Visualização force-directed 2D com filtros de categorias e nós à esquerda, controles de zoom/redefinir no rodapé e *Triptych Inspector* lateral com Backlinks, Forward Links, Code Graph e botão de navegação direta para o editor.
* **Tela 8 (Menu "Mais ▾")**: Acesso rápido a Code Graph (Tree-sitter), Detecção de Drift Semântico e ferramentas complementares.
* **Tela 9 (Layout Final do Side Panel)**: Top bar compacta horizontal sem sidebar vertical duplicada, otimizando 100% da área útil do painel lateral de 380px.

---

## Consequências

### Positivas
* **Experiência de Navegação Fluida**: O usuário dispõe de um assistente onipresente que pesquisa, resume, interage e memoriza sem que seja necessário sair da página.
* **Soberania e Integração Total com o Cérebro**: O conhecimento acumulado na web alimenta diretamente o grafo do My-Memory, conectando artigos e pesquisas às decisões e ao código do repositório.
* **Segurança e Confiança**: A separação entre leitura assistida e escrita deliberada (ADR-069) impede a contaminação acidental do vault do Obsidian.
* **Extensibilidade**: A compatibilidade nativa com MCP permite integrar qualquer ferramenta externa criada pela comunidade.

### Negativas / Custos
* **Limitações de Manifest V3**: O Service Worker em background pode ser suspenso pelo Chrome após inatividade; o fluxo de SSE com o daemon Go deve suportar reconexão automática e reenvio de heartbeat.
* **Variabilidade de DOM em Sites de Terceiros**: Ações no navegador dependem de heurísticas robustas para lidar com mudanças frequentes de classes em frameworks modernos (React/Tailwind).
* **Orçamento de Bundle**: Manter o bundle da SPA em $\le 160\text{ kB gzip}$ requer divisão de código criteriosa (`React.lazy` para módulos secundários).

---

## Relação com Decisões Anteriores

* **Supersedes / Expande**: ADR-070 (expande o escopo de uma ferramenta pontual de captura para um Agente de IA completo de navegação e automação, e adota a denominação definitiva **Cortex**).
* **Cumpre**: ADR-069 (Imutabilidade de Markdown pelo MCP, exigindo proposta prévia e confirmação explícita).
* **Integra**: ADR-068 (Centralização da interface na SPA React em `viewer/`), ADR-021 (Servidor MCP HTTP/SSE) e ADR-006 (Integração com Agentes de IA).
