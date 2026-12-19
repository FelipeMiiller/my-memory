# Architecture Decision Records (ADRs)

Este diretório contém os Registros de Decisão de Arquitetura (**ADRs**) do projeto **My-Memory**, estruturados no formato **MADR** conforme as melhores práticas de engenharia de software.

---

## 📋 Índice de Decisões

| Número | Título | Status real | Implementado por | Data | Tags |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **[ADR-001](001-uso-de-sqlite-como-camada-unificada-de-dados.md)** | Uso de SQLite como Camada Unificada de Dados | Implementado | spec `incremental-indexing-cache` (PASS) | 2026-09-12 | `database`, `sqlite`, `fts5`, `architecture` |
| **[ADR-002](002-adocao-de-go-como-linguagem-principal.md)** | Adoção de Go como Linguagem Principal de Implementação | Implementado | todo o repo — suíte completa (27/27 packages ok) | 2026-09-12 | `language`, `go`, `cli`, `performance` |
| **[ADR-003](003-compressao-vetorial-de-4-bit-via-turboquant.md)** | Compressão Vetorial de 4-bit via TurboQuant | Implementado | spec `benchmarks-and-surprising-connections` (PASS) | 2026-09-12 | `vectors`, `quantization`, `turboquant`, `math` |
| **[ADR-004](004-modelagem-de-grafo-com-recursive-ctes.md)** | Modelagem e Travessia de Grafo com SQL Recursivo (CTEs) | Implementado | spec `blast-radius-impact-analysis` (PASS) | 2026-09-12 | `graph`, `sqlite`, `sql`, `knowledge-graph` |
| **[ADR-005](005-markdown-com-wikilinks-como-fonte-de-verdade.md)** | Markdown e [[Wikilinks]] como Entrada e Grafo Humano | Implementado | spec `obsidian-integration` (PASS) | 2026-09-12 | `obsidian`, `parser`, `markdown`, `pkm` |
| **[ADR-006](006-integracao-com-agentes-de-ia-via-mcp.md)** | Integração com Agentes de IA via Model Context Protocol (MCP) | Implementado | spec `mcp-server` (PASS) | 2026-09-12 | `ai`, `mcp`, `claude`, `cursor`, `integration` |
| **[ADR-007](007-suporte-opcional-a-postgresql-com-pgvector-e-multi-repositorio.md)** | Suporte Opcional a PostgreSQL com pgvector e Referência Multi-Repositório | Implementado | spec `hybrid-search-rrf` (PASS) | 2026-09-13 | `database`, `postgres`, `pgvector`, `multi-repository` |
| **[ADR-008](008-interoperabilidade-obsidian-flavored-markdown-e-json-canvas.md)** | Interoperabilidade com Obsidian Flavored Markdown e JSON Canvas 1.0 | Implementado | spec `obsidian-integration` (PASS) | 2026-09-13 | `obsidian`, `markdown`, `wikilinks`, `json-canvas`, `agent-skills` |
| **[ADR-009](009-busca-hibrida-com-reciprocal-rank-fusion-rrf.md)** | Busca Híbrida com Reciprocal Rank Fusion (RRF) | Implementado | spec `hybrid-search-rrf` (PASS) | 2026-09-13 | `rrf`, `hybrid-search`, `fts5`, `pgvector`, `graph` |
| **[ADR-010](010-cache-incremental-de-indexacao-com-sha256.md)** | Cache Incremental de Indexação com SHA-256 | Implementado | spec `incremental-indexing-cache` (PASS) | 2026-09-13 | `cache`, `indexing`, `sha256`, `performance`, `ollama` |
| **[ADR-011](011-arestas-epistemicas-e-god-nodes.md)** | Arestas Epistêmicas e God Nodes / Hubs de Conhecimento | Implementado | spec `epistemic-edges-and-god-nodes` (PASS) | 2026-09-13 | `epistemic-edges`, `god-nodes`, `knowledge-hubs`, `degree-centrality`, `graphify` |
| **[ADR-012](012-benchmarks-e-conexoes-inesperadas.md)** | Benchmarks de Performance e Conexões Inesperadas (Surprising Connections) | Implementado | spec `benchmarks-and-surprising-connections` (PASS) | 2026-09-13 | `benchmarks`, `performance`, `surprising-connections`, `turboquant`, `rrf`, `mcp` |
| **[ADR-013](013-higiene-de-grafo-pruning-e-doctor.md)** | Higiene de Grafo, Pruning Incremental e Linter Doctor | Implementado | spec `graph-hygiene-and-doctor` (PASS) | 2026-09-13 | `lifecycle`, `pruning`, `garbage-collection`, `graph-doctor`, `health-score`, `mcp`, `cli` |
| **[ADR-014](014-centralidade-de-grafo-com-pagerank-ponderado.md)** | Centralidade de Grafo com PageRank Ponderado | Implementado | spec `pagerank-and-graph-centrality` (PASS) | 2026-09-13 | `graph`, `pagerank`, `centrality`, `epistemic-edges`, `god-nodes`, `hubs`, `mcp`, `cli` |
| **[ADR-015](015-decaimento-temporal-exponencial-na-busca-hibrida.md)** | Decaimento Temporal Exponencial na Busca Híbrida | Implementado | spec `temporal-decay-and-recency-search` (PASS) | 2026-09-13 | `search`, `rrf`, `time-decay`, `recency`, `sqlite`, `postgres`, `mcp`, `cli` |
| **[ADR-016](016-configuracao-declarativa-e-auto-scoping-de-vault.md)** | Configuração Declarativa e Auto-Scoping de Vault | Implementado | spec `vault-configuration-and-auto-scoping` (PASS) | 2026-09-13 | `config`, `yaml`, `cli`, `auto-scoping`, `glob`, `vault`, `mcp` |
| **[ADR-017](017-indexacao-continua-com-file-watcher-e-git-hooks.md)** | Indexação Contínua em Tempo Real com File Watcher e Git Hooks | Implementado | spec `live-indexing-and-file-watcher` (PASS) | 2026-09-13 | `watcher`, `live-indexing`, `debounce`, `git-hooks`, `pre-commit`, `sqlite`, `postgres`, `mcp` |
| **[ADR-018](018-padrao-compile-not-retrieve-e-escrita-bilateral-mcp.md)** | Padrão Compile-not-Retrieve e Escrita Bilateral na Memória via MCP e CLI | Implementado | spec `compile-not-retrieve-and-bilateral-mcp` (PASS) | 2026-09-13 | `compile-not-retrieve`, `llm-wiki`, `mcp`, `bilateral-memory`, `atomic-notes`, `cli` |
| **[ADR-019](019-versionamento-semantico-e-tagging-ci.md)** | Versionamento Semântico Automatizado e Criação de Tags no CI | Implementado | spec `automated-semver-and-ci-tagging` (PASS) | 2026-09-13 | `semver`, `conventional-commits`, `github-actions`, `ci-cd`, `releases`, `ldflags` |
| **[ADR-020](020-visualizador-interativo-de-grafo-em-html-svg.md)** | Visualizador Interativo de Grafo em HTML/SVG Standalone | Substituído (ADR-068) | substituído por React Canvas na SPA (ADR-068) | 2026-09-13 | `graphview`, `interactive-graph`, `force-directed`, `svg`, `zero-cdn`, `pagerank`, `cli`, `mcp` |
| **[ADR-021](021-servidor-mcp-com-transporte-http-sse.md)** | Servidor MCP com Transporte HTTP e Server-Sent Events (SSE) | Implementado | spec `mcp-http-sse-server` (PASS) | 2026-09-13 | `mcp`, `sse`, `server-sent-events`, `http`, `network-server`, `cors`, `remote-agents`, `cli` |
| **[ADR-022](022-deteccao-de-comunidades-e-clusters-no-grafo.md)** | Detecção de Comunidades e Clusters no Grafo de Conhecimento | Implementado | spec `graph-community-detection` (PASS) | 2026-09-13 | `graph`, `community-detection`, `lpa`, `modularity`, `newman-girvan`, `graphview`, `clustering`, `cli`, `mcp` |
| **[ADR-023](023-analise-de-impacto-e-raio-de-destruicao-blast-radius.md)** | Análise de Impacto e Raio de Destruição (Blast Radius Analysis) | Implementado | spec `blast-radius-impact-analysis` (PASS) | 2026-09-13 | `graph`, `impact-analysis`, `blast-radius`, `reverse-dependencies`, `risk-scoring`, `pagerank`, `cli`, `mcp` |
| **[ADR-024](024-visualizacao-cirurgica-em-3-colunas-triptych-inspector.md)** | Visualização Cirúrgica em 3 Colunas (Triptych Node Inspector) | Implementado | spec `triptych-node-inspector` (PASS) | 2026-09-14 | `graph`, `triptych`, `inspector`, `surgical-context`, `zero-file-reads`, `codegraph`, `pagerank`, `cli`, `mcp` |
| **[ADR-025](025-progressive-context-loading-e-taxonomia-de-memoria.md)** | Carregamento Progressivo de Contexto e Taxonomia de Memória | Implementado | spec `obsidian-parity-foundation` (PASS) + spec `progressive-context-loading` (PARTIAL → corrigida por spec `fix-progressive-context-test-coverage`, PASS) | 2026-09-14 | `progressive-context`, `context-stuffing`, `l0-abstract`, `taxonomy`, `openviking`, `codegraph`, `search`, `mcp`, `cli` |
| **[ADR-026](026-auto-wiring-e-instalacao-zero-touch-de-ferramentas-de-ia.md)** | Auto-Wiring e Instalação Zero-Touch de Ferramentas de IA (`mem install`) | Implementado | spec `ai-tool-auto-wiring` (FAIL) → corrigida por spec `fix-autowiring-cli-contract` (PASS, sensor 9/9) | 2026-09-14 | `autowire`, `mcp`, `zero-touch`, `devx`, `claude-desktop`, `cursor`, `vscode`, `windsurf`, `cli` |
| **[ADR-027](027-descoberta-de-rotas-e-caminho-minimo-no-grafo.md)** | Descoberta de Rotas e Caminho Mínimo no Grafo de Conhecimento (`mem path` / `memory_find_path`) | Implementado | spec `graph-path-discovery` (PASS) + spec `fix-graph-path-resolution` (PASS) | 2026-09-14 | `graph`, `pathfinding`, `dijkstra`, `shortest-path`, `epistemic-weights`, `bfs`, `mcp`, `cli` |
| **[ADR-028](028-staleness-banners-e-deteccao-de-desatualizacao.md)** | Staleness Banners e Detecção de Desatualização de Conhecimento (`mem status`) | Implementado | spec `staleness-detection-and-banners` (PASS) + spec `fix-staleness-cli-banner` (PASS) | 2026-09-14 | `staleness`, `drift-detection`, `banners`, `watcher`, `mcp`, `cli`, `consistency`, `codegraph` |
| **[ADR-029](029-context-packager-e-subgraph-bundle.md)** | Context Packager e Subgraph Bundle com Orçamento de Tokens (`mem pack` / `memory_pack_context`) | Implementado | spec `code-graph-real` (PASS) + spec `context-packager-and-subgraph-bundle` (PASS) + spec `fix-packager-token-budget` (PASS) | 2026-09-14 | `graph`, `context-packager`, `subgraph`, `token-budget`, `mermaid`, `progressive-context`, `mcp`, `cli` |
| **[ADR-030](030-deep-linking-e-navegacao-de-editores.md)** | Deep Linking e Integração de Navegação com Editores (`mem open` e URIs `obsidian://` / `vscode://`) | Implementado | spec `deep-linking-and-editor-navigation` (PASS) | 2026-09-14 | `deeplink`, `obsidian`, `vscode`, `editor-navigation`, `cli`, `mcp`, `uri-scheme`, `ux` |
| **[ADR-031](031-semantic-drift-e-deteccao-de-desvio-codigo-memoria.md)** | Semantic Drift e Detecção de Desvio Código-Memória (`mem drift` e `memory_get_drift`) | Implementado | spec `semantic-drift-detection` (PASS) | 2026-09-14 | `semantic-drift`, `knowledge-drift`, `git-diff`, `uncovered-code`, `cli`, `mcp`, `governance`, `ci-cd` |
| **[ADR-032](032-instalador-universal-one-liner.md)** | Instalador Universal One-Liner para Windows, Linux e macOS (`install.ps1` e `install.sh`) | Implementado | spec `universal-binary-installer` (PASS) | 2026-09-14 | `installer`, `one-liner`, `devx`, `release-automation`, `powershell`, `posix-shell`, `sha256`, `security` |
| **[ADR-033](033-federated-central-vault-and-repo-identity.md)** | Arquitetura Federada de Vault Central e Identidade Imutável de Repositório (`repo_id`) | Implementado | spec `repo-id-alignment` (PASS) | 2026-09-15 | `federation`, `central-vault`, `repo-id`, `google-drive`, `multi-vault`, `postgresql`, `sqlite`, `bootstrap` |
| **[ADR-034](034-protocolo-canonico-federado-e-wikilinks-cross-vault.md)** | Protocolo Canônico Federado e Wikilinks Cross-Vault (`memory://`) | Implementado | spec `federated-canonical-protocol-and-cross-vault-wikilinks` (PASS) | 2026-09-16 | `federation`, `cross-vault`, `canonical-uri`, `wikilinks`, `graph`, `parser`, `deeplink`, `mcp` |
| **[ADR-035](035-embedder-embutido-com-fallback-onnx-minilm.md)** | Embedder Embutido com Fallback Automático (`paraphrase-multilingual-MiniLM-L12-v2` via ONNX Runtime) | Implementado | spec `embedder-builtin-onnx-minilm` (PASS) + spec `fix-release-onnx-provider` (PASS) | 2026-09-16 | `embedding`, `semantic-search`, `onnx`, `minilm`, `frugal`, `cpu-only` |
| **[ADR-036](036-backlog-pos-release-v1.3.0-e-roadmap-v1.4.0.md)** | Consolidação Pós-Release v1.3.0 — Backlog Técnico e Roadmap para v1.4.0 | vivo (backlog) | spec `post-release-v1.3.0-bugfixes` (PASS) | 2026-09-16 | `backlog`, `technical-debt`, `release-planning`, `embedder`, `multi-repo` |
| **[ADR-039](039-calibracao-do-detector-de-drift-page-rank-e-match-de-path.md)** | Calibração do Detector de Drift (PageRank e Match de Path) | Implementado | spec `fix-drift-repo-context` (PASS) | 2026-09-17 | `semantic-drift`, `calibration`, `pagerank`, `path-matching`, `false-positive`, `ci-cd` |
| **[ADR-040](040-config-global-unica-storage-opt-in.md)** | Configuração única em `~/.memory/` + SQLite auto-scope por padrão (Postgres opt-in) | Implementado | spec `repo-realignment` (PASS) | 2026-09-18 | `architecture`, `federation`, `config`, `storage`, `central-vault`, `pgvector` |
| **[ADR-041](041-issue-009-tag-sem-casa-removida-do-grafo.md)** | Tags sem doc-casa são removidas do grafo (não viram dead links) | Implementado | spec `repo-realignment` (PASS) | 2026-09-18 | `architecture`, `parser`, `graph`, `dead-links`, `tag-resolution` |
| **[ADR-042](042-nucleo-local-mymemoryd-com-workers-sidecar-isolados.md)** | Núcleo Local `mymemoryd` com Workers Sidecar Isolados | Implementado (core wired via `fix-full-app-adr-parity`; desvios em `mymemoryd-supervisor`) | `internal/supervisor/` + `cmd/mymemoryd/` + spec `fix-full-app-adr-parity` (PASS) | 2026-09-19 | `runtime`, `supervision`, `sidecar`, `sandbox`, `mymemoryd` |
| **[ADR-043](043-envelope-de-eventos-canonico-event-runtime.md)** | Envelope de Eventos Canônico (`event_runtime`) | Implementado | spec `event-runtime-event-log` (PASS) | 2026-09-19 | `events`, `event-driven`, `envelope`, `outbox`, `replay`, `idempotency` |
| **[ADR-044](044-memory-writer-atomico-outbox-e-reprojecao-idempotente.md)** | Memory Writer Atômico, Outbox e Reprojeção Idempotente | Implementado | `internal/writer`, compiler, mcp, cli (PASS) | 2026-09-19 | `writer`, `atomicity`, `outbox`, `idempotency`, `projection`, `crash-safety` |
| **[ADR-045](045-asr-streaming-engine-nemotron-35-via-onnx-runtime.md)** | ASR Streaming Engine — Nemotron 3.5 (0.6B) Embutido via ONNX Runtime | Deferred | padrao da ADR-046 (gatilhos definidos) | 2026-09-19 | `asr`, `voice`, `streaming`, `nemotron`, `onnx-runtime`, `frugal`, `language-pt-br` |
| **[ADR-046](046-deferred-until-padrao-para-fallbacks-opcionais-em-adrs.md)** | Padrão "Deferred Until" para Fallbacks Opcionais em ADRs | Implementado (convencao) | aplicada na ADR-045 e na ADR-036 | 2026-09-19 | `methodology`, `architecture`, `yagni`, `adr-038`, `deferral`, `scope-reduction`, `cross-cutting` |
| **[ADR-047](047-code-ast-tree-sitter-multi-linguagem.md)** | Indexação de Código-Fonte via Tree-sitter (Code AST Multi-linguagem) | **Parcial** - so Go; o tree-sitter segue deferido | spec `feat-code-ast` (PARTIAL) | 2026-09-21 | `code-intelligence`, `tree-sitter`, `ast`, `multi-language`, `cgo`, `search`, `hybrid-ranking`, `code-graph` |
| **[ADR-050](050-threat-model-owasp-llm-aplicado-ao-mymemory.md)** | Threat Model — OWASP LLM Top 10 Aplicado ao MyMemory | Proposed - sem entrega | spec `threat-model-owasp-controls` (planejada) | 2026-09-19 | `security`, `threat-model`, `owasp`, `llm`, `sandbox`, `egress`, `policy`, `red-team` |
| **[ADR-054](054-escopo-de-paridade-com-o-obsidian.md)** | Escopo de paridade com o Obsidian é o vault, não o aplicativo | Implementado | spec `obsidian-parity-foundation` (PASS) | 2026-10-18 | `scope`, `product`, `vault`, `obsidian`, `parity` |
| **[ADR-055](055-semantica-de-tag-consultavel-sem-nos-mortos.md)** | Semântica de tag consultável sem nós mortos (adenda da ADR-041) | Implementado | spec `fix-doctor-tag-edges` (PASS) + spec `obsidian-tag-parity` (PASS) | 2026-10-18 | `graph`, `tags`, `adr-041`, `semantics`, `document_tags` |
| **[ADR-056](056-persistencia-de-propriedades-de-frontmatter.md)** | Persistência de propriedades de frontmatter em tabela consultável | Implementado | spec `obsidian-parity-foundation` (PASS) | 2026-10-18 | `schema`, `frontmatter`, `properties`, `obsidian` |
| **[ADR-057](057-mtime-e-metadados-de-arquivo-no-indice.md)** | mtime e metadados de arquivo no índice | Implementado | spec `obsidian-parity-foundation` (PASS) | 2026-10-18 | `schema`, `metadata`, `staleness`, `obsidian` |
| **[ADR-058](058-renderizador-vis-network-vendorizado-sem-build-step.md)** | Renderizador vis-network vendorizado, sem build step e sem CDN | Substituído (ADR-068) | substituído por React Canvas na SPA (ADR-068) | 2026-10-19 | `graphview`, `vis-network`, `vendorizado`, `go-embed`, `offline` |
| **[ADR-059](059-spa-react-vite-em-viewer-servida-pelo-mcp.md)** | SPA React/Vite em `viewer/`, compilada para estático e servida pelo MCP | Implementado | spec `viewer-dashboard` (PASS) | 2026-10-19 | `viewer`, `react`, `vite`, `mcp`, `http`, `build-estatico`, `seguranca` |
| **[ADR-060](060-stack-do-frontend-da-viewer-e-fallback-spa.md)** | Stack do frontend da viewer (TanStack) e a rota de fallback SPA | Implementado | spec `viewer-dashboard` (PASS) | 2026-10-19 | `viewer`, `react`, `tanstack`, `router`, `query`, `zustand`, `zod`, `markdown`, `wikilinks`, `spa` |
| **[ADR-061](061-dois-conceitos-de-memoria-vault-central-e-code-graph.md)** | Dois conceitos de memória — Vault Central (aprendizagem) e Vault de Repositório (code graph) | Implementado | spec `code-graph-real` (PASS) | 2026-10-23 | `code-graph`, `central-vault`, `obsidian`, `graphify`, `provenance`, `federation`, `cgo`, `adr-047` |
| **[ADR-062](062-contrato-dos-dois-cofres-e-o-que-o-ai-memory-ensina.md)** | Contrato dos dois cofres, critério de prontidão por lado e o que o `ai-memory` ensina | Implementado | spec `fix-doctor-unindexed-links` (PASS) + spec `fix-release-onnx-provider` (PASS) | 2026-11-13 | `central-vault`, `code-graph`, `ai-memory`, `graphify`, `embeddings`, `onnx`, `cgo`, `gaps` |
| **[ADR-063](063-o-doctor-distingue-link-rompido-de-link-fora-do-indice.md)** | O doctor distingue link rompido de link fora do índice por decisão | Implementado | spec `fix-doctor-unindexed-links` (PASS) | 2026-11-14 | `doctor`, `dead-links`, `health-score`, `obsidian`, `vault`, `adr-013` |
| **[ADR-064](064-todo-conceito-linkado-no-cofre-central-tem-nota.md)** | Todo conceito linkado no cofre central tem nota | Implementado | spec `central-vault-concept-notes` (PASS) | 2026-11-14 | `cofre-central`, `vault`, `wikilinks`, `moc`, `conteudo`, `adr-062` |
| **[ADR-065](065-o-caminho-de-limpeza-do-repo-e-inventario-podar-simplificar.md)** | O caminho de limpeza do repo é inventário → podar → simplificar | Implementado (fases 1-3 concluídas) | inventário + poda ISSUE-042 + simplificação de governança (PASS) | 2026-11-14 | `governanca`, `limpeza`, `backlog`, `dead-code`, `adr-036`, `adr-062` |
| **[ADR-066](066-a-identidade-canonica-do-no-no-grafo.md)** | A identidade canônica do nó no grafo é o id do documento | Implementado | spec `fix-graph-node-identity` (PASS, 18/18 ACs, cofre central reparado) | 2026-11-16 | `graph`, `node-identity`, `documents-id`, `wikilinks`, `indexer`, `doctor` |
| **[ADR-067](067-mcp-web-viewer-fallback-structured-content-e-protocolo.md)** | MCP Web e Viewer — Regra de Fallback SPA, structuredContent Aditivo e Negociação de Protocolo | Implementado | unit tests em `internal/mcp` + schemas viewer (PASS) | 2026-11-18 | `mcp`, `viewer`, `spa-fallback`, `structured-content`, `protocol-negotiation` |
| **[ADR-068](068-descontinuacao-de-html-no-go-e-centralizacao-no-react.md)** | Descontinuação de HTML no Go e Centralização da Visualização de Grafo na SPA React | Implementado | migração para React Canvas, remoção de templates Go (PASS) | 2026-11-18 | `graphview`, `react`, `canvas`, `spa`, `mcp`, `deprecates-adr-020`, `deprecates-adr-058` |
| **[ADR-069](069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md)** | Imutabilidade de Markdown pelo MCP, Resolução de Caminhos Relativos e Cérebro no GitHub | Implementado (com gaps) | spec `mcp-markdown-immutability-and-cerebro` (FAIL — 18 gaps em `validation.md`) + `fix-full-app-adr-parity` (PASS) | 2026-11-24 | `architecture`, `mcp`, `brain`, `github`, `obsidian`, `frankmd`, `portability`, `security` |
| **[ADR-070](070-extensao-chrome-smart-capture-e-chat-jarvis.md)** | Conversão da Viewer em Extensão Chrome e Assistente Completo Jarvis com Smart Capture | Substituído (ADR-071) | expandido e consolidado pelo ADR-071 | 2026-11-25 | `chrome-extension`, `side-panel`, `viewer`, `jarvis`, `smart-capture`, `speech-to-text`, `asr`, `mcp`, `shadcn-ui`, `complete-assistant` |
| **[ADR-071](071-agente-ia-navegador-cortex-chrome-extension-mcp-e-memoria.md)** | Agente Autônomo e Assistido para Navegador (Cortex) — Extensão Chrome com Percepção de DOM, Ações Web, Tools MCP e Persistência no Cérebro | Implementado (com gaps) | spec `chrome-extension-cortex-assistant` (FAIL — 17/22 ACs com gaps em `validation.md`) + `fix-full-app-adr-parity` (PASS) | 2026-11-25 | `chrome-extension`, `side-panel`, `cortex`, `autonomous-agent`, `dom-actions`, `mcp`, `memory-4-layers`, `smart-capture`, `shadcn-ui` |
| **[ADR-072](072-integracao-playwright-automacao-background-e-testes-e2e-extensao-chrome.md)** | Integração do Playwright — Automação em Background (Sidecar/MCP) e Testes E2E da Extensão Chrome | Implementado | spec `fix-full-app-adr-parity` (PASS) — `playwright_sidecar.go` + `viewer/e2e/app.spec.ts` | 2026-11-25 | `playwright`, `chrome-extension`, `e2e-testing`, `sidecar`, `background-automation`, `mv3`, `mcp` |
| **[ADR-073](073-persistencia-cortex-propostas-provedor-llm-e-caminhos-relativos.md)** | Persistência Unificada de Cortex/Propostas, Provedor LLM no Banco e Caminhos Relativos | Aceito | spec `mcp-markdown-immutability-and-cerebro` + `chrome-extension-cortex-assistant` (correção de gaps) | 2026-11-26 | `cortex`, `sqlite`, `postgres`, `llm-provider`, `proposals`, `relative-paths`, `adr-069` |
| **[ADR-074](074-plugin-captura-pwa-ingestao-autenticacao-e-offline.md)** | Plugin de Captura e PWA de Ingestão como Superfícies Separadas, com Autenticação, OAuth e Leitura Offline | Aceito | spec `plugin-pwa-split-offline` (Slice 1 — Separação) | 2026-11-28 | `pwa`, `service-worker`, `offline-first`, `auth`, `oauth`, `google-drive`, `prompt-api`, `cortex`, `adr-069` |
| **[ADR-075](075-anotacao-do-cerebro-persistida-no-banco-com-vinculo-opcional.md)** | Anotação do Cérebro como Conteúdo de Primeira Classe no Banco, com Vínculo Opcional a Documento | Aceito | spec `plugin-pwa-split-offline` (Slice 1 — T5/T6) | 2026-12-04 | `annotation`, `cortex`, `adr-069`, `adr-041`, `adr-064`, `orphan`, `frontmatter` |
| **[ADR-076](076-importacao-exportacao-arquivos-pwa-arrastar-e-soltar-e-cofre-oculto-no-drive.md)** | Importação e Exportação de Arquivos no PWA com Arrastar e Soltar, e Cofre Oculto no Google Drive | Aceito | spec `plugin-pwa-split-file-io` (Slice 5) | 2026-12-05 | `pwa`, `import`, `export`, `drag-and-drop`, `json-canvas`, `obsidian`, `google-drive`, `adr-069` |
| **[ADR-076](076-importacao-exportacao-arquivos-pwa-arrastar-e-soltar-e-cofre-oculto-no-drive.md)** | Importação e Exportação de Arquivos no PWA com Arrastar e Soltar, e Cofre Oculto no Google Drive | Aceito | spec `plugin-pwa-split-file-io` (Slice 5 — Importação/Exportação) | 2026-12-05 | `pwa`, `drag-and-drop`, `import`, `export`, `json-canvas`, `obsidian`, `google-drive`, `cortex`, `adr-069` |
> **Como ler o status desta coluna.** O status aqui e o **real**, medido em
> 2026-11-14 (ADR-065, fase 1 — inventario read-only) e **recalculado em
> 2026-11-15** com a logica autoritativa do `validate_state.py`. O **texto da ADR
> e imutavel** e nao e reescrito: o status vive no indice (ISSUE-024, "ADRs, so no
> indice"). O rotulo dentro da ADR pode estar desatualizado — o que manda e esta
> coluna.
>
> | Status | Significado |
> | :--- | :--- |
> | **Implementado** | a decisao esta no codigo e ha spec com veredito **PASS** que a implementou |
> | **Implementado (com gaps)** | a decisao esta no codigo, mas a spec que a implementou tem veredito **FAIL** ou **PARTIAL**: o comportamento existe e a verificacao achou lacunas (a lista esta em `.specs/ISSUES.md`) |
> | **Implementado (sem verificacao)** | a decisao esta no codigo, mas a spec que a implementou **nunca foi verificada** por um Verifier (o `validation.md` e um plano, nao um relatorio) |
> | **Parcial** | parte da decisao esta entregue (ex.: ADR-047: so o backend Go; o tree-sitter real segue deferido) |
> | **Nao implementado** | nada entregue — o caso e a ADR-058 (ISSUE-020) |
> | **Obsoleto** | decisao revertida; o registro e preservado (regra *supersede-not-delete* da ADR-062) |
> | **Proposed** / **Deferred** / **Slot reservado** | decidida mas nao fechada / adiada com gatilho / reservado sem arquivo |
>
> **A coluna "Implementado por"** e a evidencia: a spec que verificou (com o
> veredito entre parenteses), ou o caminho de codigo que entrega a decisao. O
> veredito vem do proprio `validate_state.py` — nao de um regex proprio.

> [!info]
> **O que o inventario de 2026-11-14 mediu (ADR-065, fase 1).**
>
> | Medida | Valor |
> | :--- | :---: |
> | ADRs com status real verificado | **67** (66 arquivos + 1 slot reservado) |
> | Specs com veredito **PASS** / **FAIL** / **PARTIAL** | **61** / **0** / **1** |
> | Specs com `validation.md` que era **plano**, nao relatorio | **0** (eram 5 — as 5 verificadas em 2026-11-15) |
> | Specs planejadas, nunca executadas | 6 |
> | Implementadas e verificadas **sem gaps** | **53** |
> | Implementadas **com gaps** (veredito FAIL ou PARTIAL) | **0** |
> | Implementadas **sem** verificacao independente | **0** |
> | Implementada por convencao (ADR-046) / viva como backlog (ADR-036) / fases 1-3 concluidas (ADR-065) | 1 / 1 / 1 |
> | **Parcial** | 1 (ADR-047: so o backend Go) |
> | **Nao implementada** | **0** (ADR-058 implementada na spec `graph-view-vis-engine`) |
> | Obsoletas (registro preservado) | 6 |
> | Proposed / Deferred / Slot reservado | 2 / 1 / 1 |
> | Funcoes sem chamada (17 pelo `deadcode` com a tag do release; 14 depois da prova de chamada) | **14** |
> | `.md` duplicados byte a byte (repo / cofre) | **0 / 0** |
>
> **Antes do painel**, 50 ADRs diziam "Accepted" sem marcar implementado — e
> isso **mintia**: ADR-001 (SQLite), ADR-002 (Go) e ADR-013 (doctor) estao
> implementadas. O rotulo dentro da ADR e historico; **esta coluna e a que vale**.
>
> **O recalculo de 2026-11-15.** A coluna passa a ser derivada do veredito que o
> proprio `validate_state.py` le no `validation.md` de cada spec. Isso corrigiu
> **4 ADRs** que um regex proprio classificava como "sem verificacao" apesar de
> terem PASS (ADR-030, ADR-031, ADR-032, ADR-034) e marcou **5 ADRs** como
> "Implementado (com gaps)" depois da bateria de verificacao das 5 features que
> nunca tiveram relatorio (ISSUE-043 a ISSUE-048).


> [!success]
> **ADR-055: implementada.** A pergunta que a ADR deixou em
> aberto — para onde `resolved_doc_id` aponta — foi respondida em 2026-10-21:
> para **`documents.id`**, que é a única referência estável do schema, com o
> título guardado como rótulo. O título resolveria o vínculo silenciosamente
> quando o frontmatter muda e colide entre pastas; `documents.id` sobrevive à
> renomeação, e a reindexação passa a ser o reconciliador explícito.
>
> A **Opção A** da ADR está implementada: a tabela `document_tags` existe nos dois
> engines e é populada *antes* do passo fuzzy de resolução, o que destrava
> `mem tags` e `mem search --tag` sem reintroduzir nós mortos no grafo (a ADR-041
> continua intacta). A superfície de leitura existe nos dois motores e nos dois
> transportes: `mem tags`, `mem tag <nome>`, `mem search --tag <tag>` e as tools
> MCP `memory_get_tags` e `memory_get_tag`.
>
> [!success]
> **ADR-057: implementada.** `documents.mtime` e `documents.size` existem nos dois
> engines (SQLite e PostgreSQL) e são preenchidos a partir do `stat` real do arquivo em
> ambos os caminhos de indexação (`mem index` e watcher). O decaimento temporal do
> `--decay` lê `mtime` com fallback para `updated_at`, a detecção de staleness compara o
> `mtime` persistido contra o do disco, e `mem doctor` reporta quantos documentos foram
> indexados antes das colunas existirem. A superfície de leitura acompanha em
> `mem files`, `mem folders`, `mem read`, `mem outline`, `mem wordcount`, `mem random`,
> `mem deadends`, `mem file` e `mem recents`, com o mesmo comportamento exposto via MCP
> em `memory_list_files`, `memory_read_note`, `memory_note_outline` e
> `memory_file_metadata`.
>
> Vault indexado antes da migração continua funcionando sem `mem index --force`: os
> documentos com `mtime = 0` caem no `updated_at` e vão para o fim de `mem recents`.

> [!success]
> **ADR-061: implementada.** Os dois conceitos de memória estão em serviço com o
> **mesmo motor**: o **Cofre Central** guarda a aprendizagem (Markdown Obsidian
> Flavored — `mem lesson` grava a lição com `category: memory` e `summary`, e falha
> com erro claro quando não há cofre central resolvido), e o **Vault de
> Repositório** guarda o code graph do código.
>
> O code graph roda com o **backend Go puro** (`go/parser` + `go/ast` + `go/token`,
> sem CGO e sem build tag), grava no **engine configurado** (PostgreSQL ou SQLite) e
> é filtrado por `repository` (`repo_id`). As arestas são `calls` (com o **ponto de
> chamada**), `imports`, `inherits`, `uses_type` e `references`, cada uma com
> `epistemic_status` (`EXTRACTED`/`INFERRED`) e `confidence`; o destino ambíguo vai
> para `code_edges_uncertain` e nunca vira aresta resolvida. As arestas estruturais
> vêm do backend AST, que hoje entende **Go** — as demais linguagens seguem no
> `MockParser` (fallback determinístico da ADR-047) com arestas `references` por
> **igualdade de nome** (`INFERRED`, sem ponto de chamada): a chave é o
> `qualified_name` quando existe, e o `name` quando não — um símbolo do
> `MockParser` só casa com outro de mesmo nome simples **sem** `qualified_name`
> (ver `ISSUE-030`). O `mem index` roda o code stage quando há escopo de código configurado
> (seção `code:` do config), sem derrubar o `mem index` quando o estágio falha.
>
> A **ponte `documents` ↔ `code_symbols`** mora no grafo único: nó
> `graph_nodes.type='code_symbol'` (id `code:<qualified_name>`) e aresta
> `graph_edges.relation='references_code'`, com status epistêmico (`EXTRACTED` para
> match literal, `INFERRED` para match por nome). É o que permite ao
> `memory_code_neighbors` listar as notas que citam um símbolo e ao blast radius
> alcançar as notas que dependem dele.

> [!warning]
> **ADR-059: emendada pela ADR-060.** O contrato de rotas do servidor ganhou a
> **rota de fallback SPA**: uma requisição de navegação (`Accept: text/html`)
> para um path que não corresponde a arquivo existente devolve `index.html` em
> vez de 404. A checagem de path traversal acontece **antes** do fallback, e o
> fallback só se aplica a `text/html` — um asset faltando continua sendo 404.
> A ADR-060 também registra o stack do frontend (TanStack Query, Router, Zustand,
> `zod/mini`, `@tanstack/markdown`) com os custos medidos, e a duplicação da
> gramática de wikilink entre o parser Go e o pré-processador do SPA.
> O texto da ADR-059 permanece inalterado, como registro histórico.
>
> [!warning]
> **ADR-060: implementada, com uma pendência resolvida.** A viewer foi
> construída com o stack decidido — TanStack Query, Router, Zustand, `zod/mini`
> e `@tanstack/markdown` — e o bundle final mede **133.086 bytes gzip -9** (a
> mesma medição do job `frontend` do CI), contra a meta de ~139 kB registrada na
> ADR-060 e o orçamento de 160 kB do CI. O relatório do próprio Vite, que
> comprime em zlib nível 6, mostra 143,3 kB para os mesmos arquivos.
>
> A pendência é a D-1: `@tanstack/vite-config@0.6.0` **não foi adotado**, e a
> dependência foi removida do `package.json`. A leitura do pacote mostra por
> quê: ele é um preset de **biblioteca**, não de aplicação — `build.lib` com
> formatos `es` + `cjs`, `minify: false`, `sourcemap: true` e
> `preserveModules: true`, além de `vite-plugin-dts` gerando `.d.ts` e `.d.cts`.
> Adotá-lo transformaria o build da SPA em build de biblioteca e desligaria a
> minificação. A ADR-060 já registrava esse `vite-plugin-dts` como inerte e
> delegava a desligá-lo à implementação; foi o que aconteceu.
>
> Consequência: **o slot "Config" da stack não tem candidato correto para uma
> SPA**. O `@tanstack/config` está deprecado no npm ("Package no longer
> supported") e o sucessor é de biblioteca. A `vite.config.ts` da viewer segue
> explícita e local — 56 linhas, sem preset.

> [!warning]
> **ADR-062: o contrato dos dois cofres, e o que ainda impede o Cofre Central de
> funcionar como memória.** A ADR-061 separou os conceitos; a ADR-062 fecha o
> contrato de **cada lado** (o que o cofre central responde: "o que eu aprendi",
> busca semântica; o que o vault de repositório responde: "como este código se
> conecta", travessia do grafo), escreve o **critério de "pronto"** de cada lado
> e registra a matriz de padrões do [graphify](https://github.com/Graphify-Labs/graphify)
> e do [ai-memory](https://github.com/akitaonrails/ai-memory) — o `my-memory` é
> **superior** em grafo de código, vetor, multi-repo, drift e blast radius, e
> **deficiente** em captura de sessão, handoff, decaimento por tier e artefato
> portátil.
>
> A ADR-062 registra também a **causa raiz medida** de "a aplicação não está
> funcionando": o provider semântico (ADR-035) está atrás de `//go:build onnx`,
> e **nem o release nem a CI compilam com essa tag** → todo binário oficial
> roda em FTS lexical e **cada nota reindexada perde o vetor em silêncio**. O
> toolchain existe nesta máquina (`C:\msys64\ucrt64\bin\gcc.exe`, fora do PATH)
> e o build com a tag foi **provado** (`CGO_ENABLED=1 go build -tags onnx` →
> a busca passa a responder `[vector:1]`). Gaps rastreados: ISSUE-037 (binário
> sem o provider), ISSUE-038 (o doctor conta aresta de tag como link morto) e
> ISSUE-039 (os wikilinks para o material bruto fora do índice).

> [!success]
> **ADR-063: implementada.** O `mem doctor` distingue **três** estados de link:
> **rompido** (não existe em disco nem no índice), **fora do índice por
> decisão** (existe em disco, mas fora do escopo de indexação do vault — o caso
> do material bruto do cofre central) e **não verificável** (a raiz do vault é
> desconhecida ou ilegível). Só o rompido e o não verificável penalizam o
> Health Score, e o `--fix` consome a **mesma** lista que o relatório mostra —
> a lição da ISSUE-038. Medido no `repo_central`: as 138 arestas suspeitas se
> dividem em **125** fora do índice por decisão (112 por basename, 13 só por
> `title:`) e **13** realmente rompidas; o `--fix` passou de 138 para 13
> arestas.

> [!warning]
> **ADR-047: decisão mantida, motor trocado — e a ADR-054:37 afirma o contrário.**
> A ADR-047 decide indexar código via tree-sitter e traz um plano de deferral
> ("Plano Real tree-sitter Binding") com 3 gatilhos, hoje **0 de 3** disparados.
> O que roda em produção **não** é mais o `MockParser` regex: desde a ADR-061 o
> parser é o **backend Go puro** (`internal/codeast/go_parser.go`, `go/parser` +
> `go/ast` + `go/token` da stdlib), sem CGO e sem build tag, e `newBackendParser()`
> é o caminho vivo. A tag `treesitter` continua isolada e o binding real segue
> pendente — a ADR-047 **não** foi supersedida.
>
> As arestas também deixaram de ser só `references` por igualdade de nome: hoje
> existem `calls` (com o ponto de chamada), `imports`, `inherits` e `uses_type`, e
> cada aresta carrega `epistemic_status` (`EXTRACTED`/`INFERRED`) e `confidence`,
> com o destino ambíguo isolado em `code_edges_uncertain`. As arestas estruturais
> vêm do backend AST, que hoje entende **Go** — as demais linguagens seguem no
> `MockParser` (fallback determinístico) com arestas `references` por **igualdade
> de nome** (`INFERRED`, sem ponto de chamada; a chave é o `qualified_name`
> quando existe e o `name` quando não — ver `ISSUE-030`). As 2
> tools MCP de código (`memory_code_search` e `memory_code_neighbors`) são
> injetadas no servidor MCP e respondem de verdade — antes devolviam
> "indisponível".
>
> Consequência: a **ADR-054:37**, que lista `code-*` (AST tree-sitter) entre os
> recursos "superiores já hoje", continua **factualmente imprecisa** — o code
> graph existe e funciona, mas o motor **não** é tree-sitter. O texto das ADRs é
> imutável, então a correção fica aqui. O estado real do code graph e o que
> passa a valer estão na [ADR-061](061-dois-conceitos-de-memoria-vault-central-e-code-graph.md),
> que decide o motor em Go puro (ADR-022) e mantém o plano de deferral do
> tree-sitter intacto.

> [!note]
> **ADR-058: implementação concluída.** A ADR vendorizou o vis-network 10.1.2 em
> `internal/graphview/assets/vis-network.min.js` com `go:embed`, sem CDN e sem build step.
> O motor é ativado via `mem graph view --engine vis` ou chamada MCP correspondente,
> fechando a [ISSUE-020](../../.specs/ISSUES.md).

> [!note]
> **ADR-044: implementação restaurada e integrada em produção.** Os pacotes
> `internal/writer`, `internal/writer/projection` e `internal/policy` foram reativados e
> conectados ao `internal/compiler` (`SyncEngine`), `internal/mcp` (`memory_write_note` e
> `memory_append_section`) e `cmd/mem` (`mem note create/append --if-match`). O writer atômico
> emite eventos `memory.committed` e `conflict.detected` no outbox transacional (`event_log`),
> mantendo controle de versão monotônico (`documents.revision`) e rejeitando concorrência conflitante
> com erro 409 Conflict.

> [!warning]
> **ADR-054: duas correções factuais na medição de 2026-10-18.** O corpo da ADR é
> imutável, mas duas afirmações dela não fecham e a medição de 2026-10-22 as corrige:
> (1) a conta "~115 comandos" — "48 comandos de conteúdo de vault" + "os ~45 comandos
> restantes" — dá 93, e a lista oficial do CLI do Obsidian tem **116** comandos;
> (2) a lista de escopo "a construir" (linha 33) já lista **7 comandos que existem**
> (`files`, `folders`, `read`, `wordcount`, `random`, `outline`, `deadends`), o que
> sobrestima o trabalho pendente. A matriz vigente, com evidência `caminho:linha`, está
> em [`docs/OBSIDIAN_PARITY_MATRIX.md`](../OBSIDIAN_PARITY_MATRIX.md) — é ela que
> substitui a matriz de 2026-10-18 citada na linha 76, que nunca foi registrada no
> repositório.

> [!warning]
> **ADR-056: decisão aceita, implementação ausente.** A tabela `document_properties`
> que a ADR descreve (`document_id`, `key`, `value_type`, `value_text`, `created_at`)
> **não existe** em nenhum dos dois motores, e os comandos `properties`,
> `property:read`, `property:set` e `property:remove` **não existem** na CLI. Trate a
> ADR-056 como especificação não implementada, não como estado atual. A medição
> está em [`docs/OBSIDIAN_PARITY_MATRIX.md`](../OBSIDIAN_PARITY_MATRIX.md), seção 3.

> [!warning]
> **ADR-040: a precedência do storage é "flag > env > config", e a fonte que vence fica visível.**
> O corpo da ADR é imutável, e a "Detection Logic" dele já põe o *override
> consciente* (flag/env) **acima** do config — mas o `AGENTS.md` §2 dizia
> "global > local > env", invertendo a ordem real do código: `MY_MEMORY_PG_URL`
> **vence** o `storage.postgres_url` do config global. A **documentação** é que
> estava errada, e a inversão era silenciosa: um config de teste era ignorado
> sem aviso e o binário conectava no Postgres real. O **código não mudou**
> (inverter a precedência quebraria o setup em produção); o que mudou foi (1) a
> documentação, alinhada numa frase canônica, e (2) o log de inicialização do
> storage, que passa a dizer **qual fonte venceu** — `storage: postgres (fonte:
> MY_MEMORY_PG_URL)`, `storage: postgres (fonte: config global)`, `storage:
> sqlite (fonte: flag --storage=sqlite)` — sem URL e sem credencial.
>
> **Frase canônica:** flag CLI > variável de ambiente > config (global ou local) > SQLite auto-scope; a fonte que vence é registrada em log (`storage: <engine> (fonte: <origem>)`).

> [!note]
> **ADR-013: o Health Score é "não aplicável" quando o vault não tem documentos indexados.**
> O corpo da ADR é imutável, e o contrato que ela define — *Health Score* de 0 a 100
> com penalidades graduadas — **continua valendo integralmente** para qualquer vault
> com documentos indexados. O que a correção de 2026-10-28 (ISSUE-019) acrescenta é a
> **precondição de aplicabilidade**: o Health Score é uma razão sobre a população de
> documentos indexados, e sem documentos ele não tem denominador. Antes, a guarda
> (`if report.TotalDocuments > 0`) pulava o cálculo inteiro e o relatório ficava com o
> valor inicial `100` — um vault nunca indexado saía com a nota máxima.
>
> Três consequências concretas:
> - No payload público da tool MCP `memory_doctor`, `health_score` é **anulável**:
>   quando o score não se aplica, a chave **não viaja** no payload (`omitempty`).
>   Ausência **não** é 0 (saúde catastrófica) e **não** é 100 (saúde perfeita) — um
>   vault nunca indexado não é um vault doente. O tipo interno
>   `store.DoctorReport.HealthScore` continua `int`; a ausência nasce na conversão
>   para o payload MCP. O campo viaja **ausente, e não `null`**, porque o contrato
>   do wire do `structuredContent` proíbe `null`
>   (`TestStructuredContentNeverEmitsNullArrays`, em
>   `internal/mcp/structured_content_test.go`): o `encoding/json` serializa ponteiro
>   nil como `null` quando o campo não tem `omitempty`, e a viewer — que valida com
>   `zod/mini` — aceita ausência mas **rejeita** `null`, caindo no fallback textual.
> - A regra de aplicabilidade é única: `DoctorReport.HealthScoreApplicable()`
>   (`TotalDocuments > 0`).
> - A matemática de penalidades passou a viver numa **função só**
>   (`store.CalculateHealthScore`), usada pelo SQLite (`internal/db/graph.go`) e pelo
>   PostgreSQL (`internal/store/doctor.go`). Antes a guarda *e* a matemática estavam
>   duplicadas nos dois motores — e foi essa duplicação que produziu o defeito.
>
> Spec e evidências: `.specs/features/doctor-empty-vault-score/`.

---

## 🗄️ ADRs Obsoletas — viewer Electron (removido em 2026-10-18)

O viewer Electron foi removido do repositório por decisão de produto. O texto
das ADRs abaixo é **mantido como memória histórica**, mas nenhuma delas
representa mais o estado vigente do projeto.

| Número | Título | Status real | Implementado por | Data |
| :--- | :--- | :--- | :--- | :--- |
| [ADR-037](037-rewrite-viewer-com-vite-vanilla-ts.md) | Rewrite do Viewer com Vite + Vanilla TypeScript | Obsoleto (antes *Superseded by ADR-048*) | viewer Electron removido (2026-10-18) | 2026-09-17 |
| [ADR-038](038-viewer-site-unico-dataset-fixo.md) | Viewer com Site Único e Dataset Fixo (B3 do ADR-036 Revertido) | Obsoleto | viewer Electron removido (2026-10-18) | 2026-09-17 |
| [ADR-048](048-viewer-electron-react-vite-shadcn.md) | Viewer Desktop — Electron + React + Vite + shadcn/ui | Obsoleto | viewer Electron removido (2026-10-18) | 2026-09-21 |
| [ADR-049](049-viewer-restructure-electron-forge-and-src-split.md) | Viewer Restructure — Electron Forge 7 + `electron/` ↔ `src/` split | Obsoleto | viewer Electron removido (2026-10-18) | 2026-09-22 |
| [ADR-051](051-viewer-chat-llm-provider-and-ipc-streaming.md) | Chat LLM no Viewer — Provider Abstraction + IPC Streaming + RAG via `mem search` | Obsoleto | viewer Electron removido (2026-10-18) | 2026-09-22 |
| [ADR-053](053-viewer-v3-3-pane-layout-shell.md) | Layout Shell 3-pane + Dock (M1 do Roadmap v3) | Obsoleto | viewer Electron removido (2026-10-18) | 2026-09-22 |

> [!note]
> **Slot ADR-052 reservado, sem arquivo.** O número 052 é citado por documentos
> do repositório (a spec `feat-chat-language-models` e notas de handoff em
> [`.specs/STATE.md`](../../.specs/STATE.md)), mas **não existe** nenhum
> `docs/adr/052-*.md`. A decisão sobre a extensão multi-provider de chat foi
> escrita junto do código que a implementava, e esse código foi removido com o
> viewer em `b477200`. Nenhum ADR foi inventado para preencher o buraco: se a
> decisão voltar a valer, escreva o `052-*.md` na primeira commit; enquanto isso,
> trate qualquer referência a "ADR-052" como órfã.
>
> O `data-central.json` fixo do ADR-038 e o `resources/chatLanguageModels.default.json`
> foram removidos junto com o viewer. A visualização de grafo
> disponível hoje é a do CLI (`mem graph view`, ADR-020), que segue **Aceita**.

---

## 📝 Errata Textual e Imutabilidade das ADRs

Conforme a convenção do repositório de que **ADRs são registros históricos imutáveis** (ISSUE-024), caracteres espúrios ou lapsos textuais ocorridos durante a redação das ADRs aprovadas são registrados formalmente nesta seção de errata, preservando a integridade original dos documentos:

| ADR | Linha | Texto no arquivo | Leitura correta pretendida | Observação |
|---|---|---|---|---|
| **[ADR-036](036-backlog-pos-release-v1.3.0-e-roadmap-v1.4.0.md)** | 233 | `por未来的 leitor` | `por futuros leitores` | Caractere CJK espúrio de digitação / encoding |
| **[ADR-047](047-code-ast-tree-sitter-multi-linguagem.md)** | 172 | `` `code_edges`参加的 na CTE `` | `` `code_edges` participa na CTE `` | Caractere CJK espúrio de digitação / encoding |

