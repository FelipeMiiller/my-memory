# Índice Geral: Documentação & Agent Skills

Este documento é o **mapa central de conhecimento** do projeto **My-Memory**. Ele conecta a documentação técnica, as decisões de arquitetura (ADRs) e as habilidades de IA (*Agent Skills*) instaladas para desenvolvedores e agentes autônomos.

---

## 🗺 1. Mapa da Documentação Técnica (`docs/`)

| Documento | Foco | Descrição |
| :--- | :--- | :--- |
| **[`docs/ARCHITECTURE.md`](ARCHITECTURE.md)** | Arquitetura | Diagrama de fluxo de dados, DDL do SQLite, índices FTS5, vetores e consultas recursivas em grafo. |
| **[`docs/CENTRAL_VAULT.md`](CENTRAL_VAULT.md)** | Cofre Central & Federação | Arquitetura do **Global Brain**, setup do `mem setup --central`, URIs `memory://`, fallback FTS quando o provider de embeddings não está disponível e ciclo de promoção do conhecimento. |
| **[`docs/TURBOQUANT.md`](TURBOQUANT.md)** | Matemática & Algoritmo | Teoria da quantização vetorial de 4-bit (Google DeepMind, ICLR 2026), rotações de Householder e produto escalar não-viesado. |
| **[`docs/BENCHMARKS.md`](BENCHMARKS.md)** | Performance & Métricas | Relatório empírico de micro-benchmarks (TurboQuant 4-bit, RRF, hashing SHA-256 e parsing). |
| **[`docs/CLI_GUIDE.md`](CLI_GUIDE.md)** | Operação | Manual prático de comandos da CLI (`mem index`, `mem search`, `mem embed download`/`mem embed doctor`, `mem bench`, `mem insights`). |
| **[`docs/REPOSITORY_BRAIN.md`](REPOSITORY_BRAIN.md)** | Integração com IA | Como utilizar o `my-memory` como memória de contexto dentro de projetos via **Model Context Protocol (MCP)**. |
| **[`docs/AGENT_INTEGRATION_GUIDE.md`](AGENT_INTEGRATION_GUIDE.md)** | Guia para Agentes | Manual completo de integração, comandos CLI, servidor MCP e instruções para `AGENTS.md`. |
| **[`docs/REFERENCES.md`](REFERENCES.md)** | Arte Prévia & Referências | Referências técnicas e ecossistemas que inspiram e refinam o projeto (`graphify`, `ai-memory`, `obsidian-skills`, `codegraph`, `openviking`, `atlas`). |
| **[`docs/OBSIDIAN_PARITY_MATRIX.md`](OBSIDIAN_PARITY_MATRIX.md)** | Paridade com o Obsidian | Levantamento completo da distância entre a superfície do Obsidian e o My-Memory, por área, com evidência `caminho:linha`. Medição vigente de 2026-10-22. |
| **[`docs/CHROME_EXTENSION_FILESYSTEM_AND_WSL_GUIDE.md`](CHROME_EXTENSION_FILESYSTEM_AND_WSL_GUIDE.md)** | Extensão Chrome & WSL | Soluções de acesso ao disco para plugins de navegador, transposição da sandbox e integração com WSL2 via `localhost` e `mirrored networking`. |

---

## 📋 2. Registros de Decisão de Arquitetura (`docs/adr/`)

Decisões registradas no formato padronizado **MADR**:

* **[`docs/adr/README.md`](adr/README.md)** — Índice consolidado de ADRs
* **[`ADR-001`](adr/001-uso-de-sqlite-como-camada-unificada-de-dados.md)** — Uso de SQLite como Camada Unificada de Dados
* **[`ADR-002`](adr/002-adocao-de-go-como-linguagem-principal.md)** — Adoção de Go como Linguagem Principal de Implementação
* **[`ADR-003`](adr/003-compressao-vetorial-de-4-bit-via-turboquant.md)** — Compressão Vetorial de 4-bit via TurboQuant
* **[`ADR-004`](adr/004-modelagem-de-grafo-com-recursive-ctes.md)** — Modelagem e Travessia de Grafo com SQL Recursivo (CTEs)
* **[`ADR-005`](adr/005-markdown-com-wikilinks-como-fonte-de-verdade.md)** — Markdown e [[Wikilinks]] como Entrada e Grafo Humano
* **[`ADR-006`](adr/006-integracao-com-agentes-de-ia-via-mcp.md)** — Integração com Agentes de IA via Model Context Protocol (MCP)
* **[`ADR-007`](adr/007-suporte-opcional-a-postgresql-com-pgvector-e-multi-repositorio.md)** — Suporte Opcional a PostgreSQL com pgvector e Referência Multi-Repositório
* **[`ADR-008`](adr/008-interoperabilidade-obsidian-flavored-markdown-e-json-canvas.md)** — Interoperabilidade com Obsidian Flavored Markdown e JSON Canvas 1.0
* **[`ADR-009`](adr/009-busca-hibrida-com-reciprocal-rank-fusion-rrf.md)** — Busca Híbrida com Reciprocal Rank Fusion (RRF)
* **[`ADR-010`](adr/010-cache-incremental-de-indexacao-com-sha256.md)** — Cache Incremental de Indexação com SHA-256
* **[`ADR-011`](adr/011-arestas-epistemicas-e-god-nodes.md)** — Arestas Epistêmicas e God Nodes / Hubs de Conhecimento
* **[`ADR-012`](adr/012-benchmarks-e-conexoes-inesperadas.md)** — Benchmarks de Performance e Conexões Inesperadas (Surprising Connections)
* **[`ADR-013`](adr/013-higiene-de-grafo-pruning-e-doctor.md)** — Higiene de Grafo, Pruning Incremental e Linter Doctor
* **[`ADR-014`](adr/014-centralidade-de-grafo-com-pagerank-ponderado.md)** — Centralidade de Grafo com PageRank Ponderado
* **[`ADR-015`](adr/015-decaimento-temporal-exponencial-na-busca-hibrida.md)** — Decaimento Temporal Exponencial na Busca Híbrida
* **[`ADR-016`](adr/016-configuracao-declarativa-e-auto-scoping-de-vault.md)** — Configuração Declarativa e Auto-Scoping de Vault
* **[`ADR-017`](adr/017-indexacao-continua-com-file-watcher-e-git-hooks.md)** — Indexação Contínua em Tempo Real com File Watcher e Git Hooks
* **[`ADR-018`](adr/018-padrao-compile-not-retrieve-e-escrita-bilateral-mcp.md)** — Padrão Compile-not-Retrieve e Escrita Bilateral na Memória via MCP e CLI
* **[`ADR-019`](adr/019-versionamento-semantico-e-tagging-ci.md)** — Versionamento Semântico Automatizado e Criação de Tags no CI
* **[`ADR-020`](adr/020-visualizador-interativo-de-grafo-em-html-svg.md)** — Visualizador Interativo de Grafo em HTML/SVG Standalone
* **[`ADR-021`](adr/021-servidor-mcp-com-transporte-http-sse.md)** — Servidor MCP com Transporte HTTP e Server-Sent Events (SSE)
* **[`ADR-022`](adr/022-deteccao-de-comunidades-e-clusters-no-grafo.md)** — Detecção de Comunidades e Clusters no Grafo de Conhecimento
* **[`ADR-023`](adr/023-analise-de-impacto-e-raio-de-destruicao-blast-radius.md)** — Análise de Impacto e Raio de Destruição (Blast Radius Analysis)
* **[`ADR-024`](adr/024-visualizacao-cirurgica-em-3-colunas-triptych-inspector.md)** — Visualização Cirúrgica em 3 Colunas (Triptych Node Inspector)
* **[`ADR-025`](adr/025-progressive-context-loading-e-taxonomia-de-memoria.md)** — Carregamento Progressivo de Contexto e Taxonomia de Memória
* **[`ADR-026`](adr/026-auto-wiring-e-instalacao-zero-touch-de-ferramentas-de-ia.md)** — Auto-Wiring e Instalação Zero-Touch de Ferramentas de IA (`mem install`)
* **[`ADR-027`](adr/027-descoberta-de-rotas-e-caminho-minimo-no-grafo.md)** — Descoberta de Rotas e Caminho Mínimo no Grafo de Conhecimento (`mem path` / `memory_find_path`)
* **[`ADR-028`](adr/028-staleness-banners-e-deteccao-de-desatualizacao.md)** — Staleness Banners e Detecção de Desatualização de Conhecimento (`mem status`)
* **[`ADR-029`](adr/029-context-packager-e-subgraph-bundle.md)** — Context Packager e Subgraph Bundle com Orçamento de Tokens (`mem pack` / `memory_pack_context`)
* **[`ADR-030`](adr/030-deep-linking-e-navegacao-de-editores.md)** — Deep Linking e Integração de Navegação com Editores (`mem open` e URIs `obsidian://` / `vscode://`)
* **[`ADR-031`](adr/031-semantic-drift-e-deteccao-de-desvio-codigo-memoria.md)** — Semantic Drift e Detecção de Desvio Código-Memória (`mem drift` e `memory_get_drift`)
* **[`ADR-032`](adr/032-instalador-universal-one-liner.md)** — Instalador Universal One-Liner para Windows, Linux e macOS
* **[`ADR-033`](adr/033-federated-central-vault-and-repo-identity.md)** — Arquitetura Federada de Vault Central e Identidade Imutável de Repositório (`repo_id`)
* **[`ADR-034`](adr/034-protocolo-canonico-federado-e-wikilinks-cross-vault.md)** — Protocolo Canônico Federado e Wikilinks Cross-Vault (`memory://`)
* **[`ADR-035`](adr/035-embedder-embutido-com-fallback-onnx-minilm.md)** — Embedder Embutido com Fallback Automático (`paraphrase-multilingual-MiniLM-L12-v2` via ONNX Runtime, 384d) — *Accepted*
* **[`ADR-036`](adr/036-backlog-pos-release-v1.3.0-e-roadmap-v1.4.0.md)** — Consolidação Pós-Release v1.3.0: Backlog Técnico e Roadmap para v1.4.0 — *Accepted*
* **[`ADR-037`](adr/037-rewrite-viewer-com-vite-vanilla-ts.md)** — ~~Rewrite do Viewer com Vite + Vanilla TypeScript~~ — *Obsoleta* (viewer removido do repositório)
* **[`ADR-038`](adr/038-viewer-site-unico-dataset-fixo.md)** — ~~Viewer com Site Único e Dataset Fixo~~ — *Obsoleta* (viewer removido do repositório)
* **[`ADR-039`](adr/039-calibracao-do-detector-de-drift-page-rank-e-match-de-path.md)** — Calibração do Detector de Drift (PageRank + match de path) — *Accepted*
* **[`ADR-040`](adr/040-config-global-unica-storage-opt-in.md)** — Configuração única em `~/.memory/` + SQLite auto-scope por padrão (Postgres opt-in) — *Accepted*
* **[`ADR-041`](adr/041-issue-009-tag-sem-casa-removida-do-grafo.md)** — Tags sem doc-casa são removidas do grafo (não viram dead links) — *Accepted*
* **[`ADR-042`](adr/042-nucleo-local-mymemoryd-com-workers-sidecar-isolados.md)** — Núcleo Local `mymemoryd` com Workers Sidecar Isolados — *Proposed*
* **[`ADR-043`](adr/043-envelope-de-eventos-canonico-event-runtime.md)** — Envelope de Eventos Canônico (`event_runtime`) — *Accepted*
* **[`ADR-044`](adr/044-memory-writer-atomico-outbox-e-reprojecao-idempotente.md)** — Memory Writer Atômico, Outbox e Reprojeção Idempotente — *Accepted*
* **[`ADR-045`](adr/045-asr-streaming-engine-nemotron-35-via-onnx-runtime.md)** — ASR Streaming Engine (Nemotron 3.5 via ONNX Runtime) — *Deferred*
* **[`ADR-046`](adr/046-deferred-until-padrao-para-fallbacks-opcionais-em-adrs.md)** — Padrão "Deferred Until" para Fallbacks Opcionais em ADRs — *Accepted*
* **[`ADR-047`](adr/047-code-ast-tree-sitter-multi-linguagem.md)** — Indexação de Código-Fonte via Tree-sitter (Code AST Multi-linguagem); habilita `mem code-index`, `mem code-search`, `mem code-graph`, `mem code-stats` + MCP tools `memory_code_search` e `memory_code_neighbors` — *Aceito* (o **motor em produção é o backend Go puro**, sem CGO e sem build tag; o plano de deferral do binding tree-sitter segue intacto — ver a ADR-061)
* **[`ADR-048`](adr/048-viewer-electron-react-vite-shadcn.md)** — ~~Viewer Desktop — Electron + React + Vite + shadcn/ui~~ — *Obsoleta* (viewer removido do repositório)
* **[`ADR-049`](adr/049-viewer-restructure-electron-forge-and-src-split.md)** — ~~Viewer Restructure — Electron Forge 7 + split `electron/` ↔ `src/`~~ — *Obsoleta* (viewer removido do repositório)
* **[`ADR-050`](adr/050-threat-model-owasp-llm-aplicado-ao-mymemory.md)** — Threat Model — OWASP LLM Top 10 Aplicado ao MyMemory — *Proposed*
* **[`ADR-051`](adr/051-viewer-chat-llm-provider-and-ipc-streaming.md)** — ~~Chat LLM no Viewer — Provider Abstraction + IPC Streaming~~ — *Obsoleta* (viewer removido do repositório)
* **[`ADR-052`](adr/README.md#arquitecture-decision-records-adrs)** — *Slot reservado, sem arquivo*: citado por documentos do repositório, mas nenhum `052-*.md` existe. Ver a nota no [índice de ADRs](adr/README.md).
* **[`ADR-053`](adr/053-viewer-v3-3-pane-layout-shell.md)** — ~~Layout Shell 3-pane + Dock~~ — *Obsoleta* (viewer removido do repositório)
* **[`ADR-054`](adr/054-escopo-de-paridade-com-o-obsidian.md)** — Escopo de paridade com o Obsidian é o vault, não o aplicativo — *Aceito*
* **[`ADR-055`](adr/055-semantica-de-tag-consultavel-sem-nos-mortos.md)** — Semântica de tag consultável sem nós mortos — *Aceito — Implementado* (a tabela `document_tags` e a superfície `mem tags` / `mem tag` / `mem search --tag` + as tools MCP `memory_get_tags` / `memory_get_tag` existem; ver a [matriz de paridade](OBSIDIAN_PARITY_MATRIX.md))
* **[`ADR-056`](adr/056-persistencia-de-propriedades-de-frontmatter.md)** — Persistência de propriedades de frontmatter em tabela consultável — *Aceito*
* **[`ADR-057`](adr/057-mtime-e-metadados-de-arquivo-no-indice.md)** — mtime e metadados de arquivo no índice — *Aceito — Implementado*
* **[`ADR-058`](adr/058-renderizador-vis-network-vendorizado-sem-build-step.md)** — Renderizador vis-network vendorizado, sem build step e sem CDN — *Substituído pela ADR-068*
* **[`ADR-059`](adr/059-spa-react-vite-em-viewer-servida-pelo-mcp.md)** — SPA React/Vite em `viewer/`, compilada para estático e servida pelo MCP — *Aceito — Emendado pela ADR-060*
* **[`ADR-060`](adr/060-stack-do-frontend-da-viewer-e-fallback-spa.md)** — Stack do frontend da viewer (TanStack) e a rota de fallback SPA — *Aceito*
* **[`ADR-061`](adr/061-dois-conceitos-de-memoria-vault-central-e-code-graph.md)** — Dois conceitos de memória — Vault Central (aprendizagem) e Vault de Repositório (code graph) — *Aceito — Implementado* (code graph com backend Go puro, arestas estruturais com provenance, escopo `code:` no config, rota `/code` na viewer e `mem lesson` no cofre central)
* **[`ADR-062`](adr/062-contrato-dos-dois-cofres-e-o-que-o-ai-memory-ensina.md)** — Contrato dos dois cofres, critério de prontidão por lado e o que o `ai-memory` ensina — *Aceito*
* **[`ADR-063`](adr/063-o-doctor-distingue-link-rompido-de-link-fora-do-indice.md)** — O doctor distingue link rompido de link fora do índice por decisão — *Aceito — Implementado* (três categorias de link, flag `--vault`, e o `--fix` consumindo a mesma lista do relatório)
* **[`ADR-064`](adr/064-todo-conceito-linkado-no-cofre-central-tem-nota.md)** — Todo conceito linkado no cofre central tem nota — *Aceito — Implementado* (13 notas de conceito no padrão Obsidian; o critério "doctor ≥ 90" da ADR-062 fecha)
* **[`ADR-065`](adr/065-o-caminho-de-limpeza-do-repo-e-inventario-podar-simplificar.md)** — O caminho de limpeza do repo é inventário → podar → simplificar — *Aceito* (o bucket GAP-6..10 é decidido item a item, com medição antes de cada corte)
* **[`ADR-066`](adr/066-a-identidade-canonica-do-no-no-grafo.md)** — A identidade canônica do nó no grafo é o id do documento — *Aceito — Implementado* (identidade unificada em `documents.id`, resolvedor canônico fuzzy alinhado e reparo do cofre central)
* **[`ADR-067`](adr/067-mcp-web-viewer-fallback-structured-content-e-protocolo.md)** — MCP Web e Viewer: Regra de Fallback SPA, structuredContent Aditivo e Negociação de Protocolo — *Aceito — Implementado* (barreira de assets no fallback, `structuredContent` em `memory_get_impact`/`memory_find_path` e negociação de protocolo MCP)
* **[`ADR-068`](adr/068-descontinuacao-de-html-no-go-e-centralizacao-no-react.md)** — Descontinuação de HTML no Go e Centralização da Visualização de Grafo na SPA React — *Aceito — Implementado* (remoção de templates Go e vis-network, visualizador Canvas 2D interativo nativo na rota `/graph` da SPA)
* **[`ADR-069`](adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md)** — Imutabilidade de Markdown pelo MCP, Resolução de Caminhos Relativos e Cérebro no GitHub — *Aceito — Implementado* (propostas de revisão no PostgreSQL, caminhos estritamente relativos ao repositório, renomeação oficial para Cérebro, Editor Markdown e sincronização GitHub estilo Obsidian Git)
* **[`ADR-070`](adr/070-extensao-chrome-smart-capture-e-chat-jarvis.md)** — Conversão da Viewer em Extensão Chrome e Assistente Completo Jarvis com Smart Capture — *Aceito — Implementado* (evolução da base React/shadcn da viewer para Side Panel do Chrome, chat com Jarvis, Smart Capture semântica e ASR push-to-talk local)
* **[`ADR-074`](adr/074-plugin-captura-pwa-ingestao-autenticacao-e-offline.md)** — Plugin de Captura e PWA de Ingestão como Superfícies Separadas, com Autenticação, OAuth e Leitura Offline — *Aceito — Slice 1 implementada* (dois bundles com a flag `VITE_SURFACE`: plugin MV3 em `viewer/dist/` só com `/cortex`, PWA instalável em `viewer/dist-pwa/` com as seis rotas; specs `.specs/features/plugin-pwa-split-{offline,auth,offline-reading,sync-curation}/`)
* **[`ADR-075`](adr/075-anotacao-do-cerebro-persistida-no-banco-com-vinculo-opcional.md)** — Anotação do Cérebro como Conteúdo de Primeira Classe no Banco, com Vínculo Opcional a Documento — *Aceito — Implementado* (anotação sempre indexada no banco, campo opcional de vínculo a documento no card de proposta, proveniência no frontmatter, anotações fora da contagem de órfãos do `mem doctor`)

### Duas superfícies da viewer (ADR-074 §1)

| Superfície | Comando de build | Bundle | Rotas |
| :--- | :--- | :--- | :--- |
| **PWA** — editor Markdown, grafo do Cérebro, Code Graph, Drift | `npm --prefix viewer run build:pwa` | `viewer/dist-pwa/` | `/`, `/cortex`, `/notes`, `/graph`, `/code`, `/drift` |
| **Plugin Chrome (MV3)** — captura de sites + chat com IA | `npm --prefix viewer run build:plugin` | `viewer/dist/` | `/cortex` |

O `make viewer` publica a PWA em `.mymemory/www/app/`; o `make viewer-plugin` gera o pacote da extensão.

### Higiene do índice (PostgreSQL)

* **MCP tool [`memory_reconcile`](CLI_GUIDE.md#ferramenta-memory_reconcile-postgresql)** — reconcilia o vault (filesystem) com o índice sem reindexar tudo, removendo apenas documentos cujo arquivo sumiu do disco. `dry_run` é `true` por padrão e a operação aborta se o vault não existir ou se a varredura do disco retornar 0 arquivos. Detalhes em [`docs/CLI_GUIDE.md`](CLI_GUIDE.md) e no ISSUE-015 em [`.specs/ISSUES.md`](../.specs/ISSUES.md).



---

## 🤖 3. Habilidades de IA Instaladas (`.agents/skills/`)

Habilidades de engenharia de software configuradas no repositório:

### 3.1. `decision-and-adr`
* **Local:** [`.agents/skills/decision-and-adr/`](../.agents/skills/decision-and-adr/)
* **Descrição:** Descoberta estruturada de decisões em aberto (entrevista *grilling* / `/grill-me`) e criação de *Architecture Decision Records* nos formatos **MADR**, **Nygard** e **Y-Statement**.
* **Gatilhos para IAs:** *"grill"*, *"grill me"*, *"crie um adr"*, *"documente essa decisão"*, *"registre por que escolhemos X"*.
* **Arquivos chave:**
  - [`.agents/skills/decision-and-adr/SKILL.md`](../.agents/skills/decision-and-adr/SKILL.md): Roteador de modos (Descoberta vs. Registro de ADR).
  - [`.agents/skills/decision-and-adr/references/grilling-interview.md`](../.agents/skills/decision-and-adr/references/grilling-interview.md): Entrevista em árvore de decisões (*design tree*).
  - [`.agents/skills/decision-and-adr/references/adr-workflow-and-templates.md`](../.agents/skills/decision-and-adr/references/adr-workflow-and-templates.md): Passo a passo e templates MADR/Nygard/Y-Statement.
  - [`.agents/skills/decision-and-adr/README.md`](../.agents/skills/decision-and-adr/README.md): Documentação da skill.

### 3.2. `spec-driven`
* **Local:** [`.agents/skills/spec-driven/`](../.agents/skills/spec-driven/)
* **Descrição:** Metodologia de desenvolvimento orientada a especificações com 4 fases adaptativas (*Specify → Design → Tasks → Execute*), validação em notação EARS e gates determinísticos em Python.
* **Gatilhos para IAs:** *"especifique a feature"*, *"planeje tarefas"*, *"implemente com verificação"*, *"valide requisitos"*.
* **Estrutura interna:**
  - `references/`: Guias de especificação, design, testes e sub-agentes.
  - `scripts/`: Validadores automáticos em Python (`validate_spec.py`, `validate_tasks.py`, `check_commit.py`, etc.).

### 3.3. `my-memory-format`
* **Local:** [`.agents/skills/my-memory-format/`](../.agents/skills/my-memory-format/)
* **Descrição:** Criação de **qualquer tipo de memória** do My-Memory — Markdown Obsidian Flavored (`.md` com wikilinks estruturados, frontmatter YAML `tags`/`aliases`, callouts e embeds) **e** mapas espaciais JSON Canvas 1.0 (`.canvas` com nós e arestas).
* **Gatilhos para IAs:** *"crie uma nota"*, *"adicione wikilinks"*, *"formate em obsidian"*, *"extraia frontmatter"*, *"exporte para canvas"*, *"crie um json canvas"*, *"mapa mental espacial"*.

> Substitui as antigas skills `memory-md` + `json-canvas`, agora unificadas. Cobre todos os formatos de memória do projeto num único source-of-truth.

### 3.4. `coordinator-workflow`
* **Local:** [`.agents/skills/coordinator-workflow/`](../.agents/skills/coordinator-workflow/)
* **Descrição:** Orquestração genérica separando Coordenador (escopo, limites, contratos e auditoria) de Subagentes (pesquisa, execução e Crítico Caixa-Preta *output-only*).
* **Arquivos chave:**
  - [`.agents/skills/coordinator-workflow/SKILL.md`](../.agents/skills/coordinator-workflow/SKILL.md): Roteador e fluxo com loop de crítica.
  - [`.agents/skills/coordinator-workflow/rules/`](../.agents/skills/coordinator-workflow/rules/): Regras de separação de papéis e pedido de skills complementares.

---

## 🧭 4. Guia para Agentes de IA (Como Navegar no Repositório)

Ao atuar neste repositório:
1. **Antes de propor decisões de arquitetura:** Consulte a pasta [`docs/adr/`](adr/) para verificar precedentes estabelecidos.
2. **Ao decidir ou registrar novas decisões:** Use a skill [`decision-and-adr`](../.agents/skills/decision-and-adr/SKILL.md) (entrevista *grilling* para decisões em aberto e formato MADR para registro).
3. **Ao planejar e implementar novas features:** Use a metodologia [`spec-driven`](../.agents/skills/spec-driven/SKILL.md) mantendo tarefas atômicas e rastreabilidade de requisitos.
4. **Ao alterar a estrutura do banco ou CLI:** Consulte [`docs/ARCHITECTURE.md`](ARCHITECTURE.md) e [`docs/TURBOQUANT.md`](TURBOQUANT.md).