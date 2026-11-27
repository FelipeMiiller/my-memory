# Feature: chrome-extension-cortex-assistant

- **Spec ID**: `chrome-extension-cortex-assistant`
- **Created**: 2026-11-25
- **Owner**: Felipe Miiller
- **Source**: ADR-071, ADR-070, `docs/designer/assets/telas-refinadas-consolidadas.jpg`, `docs/CHROME_EXTENSION_FILESYSTEM_AND_WSL_GUIDE.md`
- **Related**: ADR-071 · ADR-070 · ADR-069 · ADR-068 · ADR-060 · ADR-059 · ADR-021 · ADR-006

---

## Problem Statement

A aplicação web de visualização do My-Memory (`viewer/`), embora possua grafos 2D, navegação de código AST e editor de notas, operava isolada em abas locais (`http://localhost:8080/app/`) e sem um agente de IA completo conectado ao navegador.

Quando usuários navegam pela web (LinkedIn, GitHub, documentações técnicas, portais de vagas, SaaS), enfrentam quatro gargalos:
1. **Desconexão entre Navegador e Cérebro**: A cópia manual de textos perde estrutura DOM, links e metadados, além de desconectar a pesquisa do grafo local.
2. **Ausência de Backend Agêntico para o Plugin**: O servidor HTTP em `internal/mcp/http_server.go` expõe hoje apenas `/health`, `/sse`, `/message` e `/mcp` (JSON-RPC 2.0), carecendo de rotas dedicadas para sessões de chat, orquestração de tarefas multi-etapas, memória em 4 camadas, catálogo de Skills e configuração de autonomia.
3. **Inconsistência Visual e Telas Desconectadas**: O frontend alternava entre tema claro/escuro e mantinha uma sidebar vertical duplicada fora da rota `/cortex`, quebrando a identidade visual das 9 telas consolidadas.
4. **Falta de Bridge Real no Chrome (Manifest V3)**: É necessário conectar o Side Panel (380px) a um Content Script capaz de ler o DOM real da aba ativa, expandir comentários sob consentimento, capturar screenshots e executar ações seguras na página.

---

## Out of Scope

| Item | Motivo |
| :--- | :--- |
| Síntese de Voz (TTS / Voice Output) | O Cortex responde exclusivamente por texto estruturado em Markdown para manter foco, discrição e velocidade. |
| Gravação Automática sem Consentimento | Capturar páginas ou sintetizar dados nunca grava arquivos no cofre automaticamente; exige aprovação explícita no Card de Proposta (ADR-069). |
| Leitura de Cookies HTTP-Only ou Senhas | O agente nunca acessa credenciais salvas nem tokens privados do navegador; opera estritamente via DOM visível. |
| Eliminar o Modo Web SPA | A viewer continua funcionando como SPA web servida pelo binário Go via `make viewer`. |

---

## Assumptions & Open Questions

| Premissa / Questão | Escolha Adotada | Racional | Confirmada? |
| :--- | :--- | :--- | :--- |
| Nome do Assistente | **Cortex** (My-Memory \| Cortex) | Identidade alinhada ao "Cérebro" (*Repository Brain*). | Sim |
| Ordem de Implementação | **Fase 1: Backend Go → Fase 2: Frontend / Plugin Chrome (MV3 + React)** | O plugin Chrome *é* o frontend; construímos primeiro as rotas reais no backend e depois todo o plugin/UI em cima delas. | Sim |
| Comunicação Plugin → Backend | HTTP/REST + JSON-RPC (`/mcp`) + SSE em `localhost:8080` | Compatível nativamente com Windows e WSL2 mirrored networking, com CORS para `chrome-extension://*`. | Sim |
| Tema Visual Único | Dark `#0B0D14` + Superfícies `#111827`/`#1F2937` + Lilás `#A855F7` | Fidelidade 100% às 9 telas consolidadas em todas as rotas. | Sim |
| Limite de Bundle | Bundle principal $\le 163.840$ bytes gzip -9 | Obrigatório no CI (`frontend` job). | Sim |

Open questions: none.

---

## Especificação de Backend (Go — `internal/mcp/` & `internal/cortex/`)

O servidor HTTP em `internal/mcp/http_server.go` (`mem.exe mcp --port 8080`) atua como o cérebro e orquestrador central acessado pela extensão Chrome.

### 1. Contrato de Rotas HTTP & CORS

Todas as rotas abaixo devem ser registradas em `isProtocolPath(urlPath)` no `http_server.go` com suporte completo a CORS (`Access-Control-Allow-Origin: *`, `Access-Control-Allow-Methods: GET, POST, PUT, DELETE, OPTIONS`, `Access-Control-Allow-Headers: Content-Type, Authorization, X-Cortex-Client`).

| Método | Rota | Propósito | Payload / Resposta |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | Readiness do servidor MCP e versão | `{ status, name, version, tools_count, active_sessions }` |
| `GET` | `/sse` | Canal Server-Sent Events (MCP + eventos de tarefas em tempo real) | Stream `text/event-stream` |
| `POST` | `/mcp` | JSON-RPC 2.0 (`tools/call`) para as 26+ tools cognitivas | `{ jsonrpc, id, result: { content, structuredContent } }` |
| `POST` | `/api/cortex/chat` | Envio de mensagem no chat com contexto da página, Skill ativa e loop de tool calling | `{ session_id, message, page_context?, autonomy_mode }` → SSE ou JSON `{ reply, tool_calls[], proposal? }` |
| `GET` | `/api/cortex/sessions` | Listar histórico de conversas do usuário | `{ sessions: [{ id, title, domain, updated_at }] }` |
| `POST` | `/api/cortex/sessions` | Criar, renomear, arquivar ou excluir conversa | `{ action, id?, title? }` |
| `GET` | `/api/cortex/tasks` | Listar tarefas multi-etapas em andamento ou concluídas | `{ tasks: [{ id, session_id, title, status, steps[], current_step }] }` |
| `POST` | `/api/cortex/tasks/action` | Intervenção humana em tarefa (`pause`, `resume`, `cancel`, `approve_step`, `reject_step`) | `{ task_id, action, step_id? }` |
| `GET` | `/api/cortex/memory` | Consultar as 4 camadas de memória (Usuário, Tarefas, Contexto, Operacional) | `?layer=user\|task\|context\|operational` |
| `POST` | `/api/cortex/memory` | Persistir aprendizado operacional ou preferência no SQLite/Postgres | `{ layer, key, content, domain? }` |
| `GET` | `/api/cortex/skills` | Listar Skills disponíveis em `skills/` e no cofre | `{ skills: [{ id, name, domains[], description, enabled, path }] }` |
| `GET/PUT` | `/api/cortex/config` | Ler e atualizar nível de autonomia padrão, provedor LLM persistido no banco (`cortex_config`, ADR-073) e permissões por site | `{ autonomy, autonomy_mode, playwright_enabled, llm_provider, llm_base_url, llm_model, llm_api_key_masked?, has_api_key, allowed_domains[], blocked_domains[], updated_at }` |
| `GET` | `/api/cortex/notes/summary` | Listar árvore de notas com contadores (`total`, `total_notes`, `total_tags`, `tags[]` com contagem) | `{ total, total_notes, total_tags, notes[], tags: [{ tag, key, count }] }` |
| `GET` | `/api/cortex/notes/wikilinks` | Autocomplete de `[[wikilinks]]` por prefixo de título ou caminho relativo | `?q=prefix` → `{ suggestions: [{ path, label }] }` |
| `GET/POST` | `/api/cortex/notes/tags` | Consultar tags da nota, criar `+ Nova Tag` ou atualizar frontmatter de tags | `{ path, tags[], backlinks[] }` |

### 2. Segurança e Isolamento no Backend

- **Sanitização de Prompt Injection**: Todo `page_context` recebido em `POST /api/cortex/chat` é encapsulado em `<web_content_sandbox>` antes de ser enviado ao modelo de linguagem.
- **Imutabilidade de Markdown (ADR-069)**: O endpoint de chat nunca grava diretamente em `.md`; ele gera uma estrutura `proposal` que só é persistida quando o usuário aciona explicitamente `memory_write_note` via `/mcp`.

---

## Especificação do Plugin Chrome (Manifest V3)

| Arquivo | Responsabilidade |
| :--- | :--- |
| `viewer/public/manifest.json` | Permissões `sidePanel`, `activeTab`, `scripting`, `storage`, `tabs` e `host_permissions` para `http://localhost:*/*`, `http://127.0.0.1:*/*`. |
| `viewer/public/background.js` | Service Worker: configura abertura do Side Panel ao clicar no ícone, executa `chrome.tabs.captureVisibleTab` (visão multimodal) e roteia mensagens entre Side Panel e Content Script. |
| `viewer/public/content-script.js` | Engine injetada na aba ativa: extração Smart Capture em 3 modos (`selection`, `context`, `full`), detecção/expansão de comentários recolhidos sob consentimento, e executor de ações DOM (`click`, `fill`, `scroll`, `inspect_state`). |

---

## Especificação de Frontend (Shell Unificado & Telas 1 a 9)

- **Shell Único (`CortexTopBar` + `__root.tsx`)**: Tema dark `#0B0D14` obrigatório em todas as rotas, barra superior horizontal enxuta (`Cortex`, `Notas`, `Grafo`, `Config`, `Mais ▾`) e badge vivo `MCP Online` / `MCP Offline`. Sem sidebar vertical duplicada.
- **Telas 1 a 9**:
  1. **Chat Principal (380px)**: Conversação conectada a `/api/cortex/chat` e `/mcp`, com cards de Tool Calling ao vivo e painel de progresso de tarefas multi-etapas com botões `Pausar`, `Retomar` e `Cancelar`.
  2. **Voz (2A e 2B)**: Gravação real via Web Speech API com waveform e tela de revisão humana com 4 botões (`Regravar`, `Editar`, `Descartar`, `Enviar ao Cortex`).
  3. **Smart Capture (Seletor)**: Leitura real da aba ativa via Content Script, seleção de 3 modos e switch de consentimento para expandir comentários.
  4. **Prévia da Captura**: 5 abas (`Resumo`, `Texto`, `HTML`, `Links`, `Mídias`) e botão `Enviar como Contexto ao Cortex`.
  5. **Proposta de Memória (ADR-069)**: Caminho relativo, categoria e tags editáveis, prévia colapsável e botão `✓ Salvar no Cérebro`.
  6. **Editor Markdown (`/notes`)**: Números de linha, toolbar com `[[Wikilink]]`, frontmatter YAML colapsável, árvore de notas à esquerda e painel direito de Metadados/Tags/Backlinks.
  7. **Grafo do Cérebro (`/graph`)**: Canvas force-directed com filtros de nós à esquerda e Triptych Inspector à direita com `Abrir Nota no Editor`.
  8. **Menu `Mais ▾`**: Acesso rápido a `Code Graph`, `Drift Semântico` e `Overview MCP`.
  9. **Configurações (`Config`)**: Modal protegido por PIN para URL do MCP, autonomia, provedor LLM e sincronização GitHub.

---

## User Stories

### US-01: Rotas Backend, CORS e Ponte HTTP para o Plugin
Como extensão do Chrome comunicando com o daemon local,  
Quero rotas HTTP dedicadas com CORS habilitado em `internal/mcp/http_server.go`,  
Para que o plugin consulte saúde, envie mensagens de chat, gerencie sessões/tarefas e salve memórias sem bloqueio de origem.

- **AC-01-01**: WHEN the Chrome extension sends an `OPTIONS` or `POST` request from a `chrome-extension://` origin to `/mcp` or `/api/cortex/*`, the backend SHALL respond with `Access-Control-Allow-Origin: *` and allow `Content-Type` and `Authorization` headers.
- **AC-01-02**: WHEN the frontend calls `POST /api/cortex/chat`, the backend SHALL process the user prompt with optional `page_context`, invoke relevant MCP tools, and return structured responses or memory proposals.
- **AC-01-03**: WHEN the frontend calls `/api/cortex/sessions`, `/api/cortex/tasks`, `/api/cortex/memory`, or `/api/cortex/skills`, the backend SHALL persist and return real state from SQLite/PostgreSQL.

### US-02: Navegação Unificada e Tema Único em Todas as Telas
Como usuário navegando entre Chat, Notas, Grafo e Configurações,  
Quero um layout visual único em dark mode (`#0B0D14` / `#A855F7`) com barra horizontal fixa no topo,  
Para que nenhuma tela quebre o padrão visual ou exiba sidebars duplicadas.

- **AC-02-01**: WHEN the user navigates across `/cortex`, `/notes`, `/graph`, `/code`, and `/drift`, the system SHALL render the unified `CortexTopBar` without any duplicate vertical sidebar.
- **AC-02-02**: WHEN the user clicks `Config` in the top navigation bar, the system SHALL open the `SettingsDialog` allowing configuration of MCP Server URL, GitHub sync, and autonomy level.
- **AC-02-03**: WHEN the MCP server status changes, the header badge SHALL dynamically reflect `MCP Online` or `MCP Offline` based on `GET /health`.

### US-03: Chat Completo com Tools MCP, Tarefas Multi-Etapas e Autonomia
Como desenvolvedor pesquisando no navegador,  
Quero enviar instruções para o Cortex, acompanhar ferramentas invocadas, pausar/cancelar tarefas multi-etapas e definir o nível de autonomia,  
Para delegar pesquisas complexas com total transparência e controle.

- **AC-03-01**: WHEN the user sends a message, the system SHALL execute real requests to the backend (`/api/cortex/chat` or `/mcp`) and display live tool execution cards with parameters and real results.
- **AC-03-02**: WHILE a multi-step task is executing, the system SHALL display the active step plan and provide Pause, Resume, and Cancel controls connected to `/api/cortex/tasks/action`.
- **AC-03-03**: WHEN configured in Assisted or Confirmation mode, the system SHALL request explicit user approval before executing DOM mutations or writing notes.

### US-04: Ditado de Voz Push-to-Talk com Revisão Humana (Telas 2A / 2B)
Como usuário que prefere ditar comandos,  
Quero gravar minha voz com transcrição ao vivo e revisá-la antes do envio,  
Para corrigir eventuais erros de reconhecimento sem disparos acidentais.

- **AC-04-01**: WHEN the user clicks the microphone button, the system SHALL enter state 2A showing an animated waveform, timer, and live Web Speech transcription.
- **AC-04-02**: WHEN recording stops, the system SHALL enter state 2B without auto-sending and display explicit `Regravar`, `Editar`, `Descartar`, and `Enviar ao Cortex` buttons.

### US-05: Smart Capture, Ações DOM e Visão Multimodal (Telas 3 / 4)
Como pesquisador analisando páginas web,  
Quero capturar o DOM real da aba ativa, expandir comentários sob consentimento e executar ações seguras na página,  
Para extrair informações estruturadas e automatizar tarefas repetitivas.

- **AC-05-01**: WHEN the user triggers Smart Capture, the Content Script SHALL inspect the active Chrome tab and return title, URL, selection, clean text, sanitized HTML, links, media, and collapsed element count.
- **AC-05-02**: IF collapsed comments exist and the user enables the consent switch, the Content Script SHALL expand them in the DOM before generating the 5-tab capture preview.
- **AC-05-03**: WHEN a task requires interacting with the page (`click`, `fill`, `scroll`) or capturing visual layout, the Background Worker SHALL coordinate execution via `chrome.scripting` and `chrome.tabs.captureVisibleTab`.

### US-06: Proposta de Memória Editável e Gravação Segura (Tela 5 — ADR-069)
Como curador do meu Cérebro,  
Quero revisar e editar caminho relativo, categoria e tags de uma proposta antes de salvá-la,  
Para manter meu cofre organizado e livre de gravações automáticas indesejadas.

- **AC-06-01**: WHEN Cortex proposes a memory note, the system SHALL render editable inputs for relative file path, category, tags, and a collapsible content preview.
- **AC-06-02**: THE system SHALL execute `memory_write_note` only after an explicit click on `Salvar no Cérebro`.

### US-07: Editor de Notas Markdown (Tela 6)
Como curador de conhecimento editando notas no navegador,  
Quero um editor Markdown completo com painel de notas/tags, frontmatter YAML colapsável, números de linha, botão `[[Wikilink]]` com autocomplete e inspector de metadados/backlinks,  
Para criar, editar e interligar notas no meu Cérebro com a mesma fluidez do Obsidian.

- **AC-07-01**: WHEN viewing `/notes`, the system SHALL render a 3-pane layout with left navigation (`+ Nova Nota`, `Todas`, `Recentes`, `Favoritas`, `Tags` with counts, and `Backlinks`), center Markdown editor, and right inspector (`Metadados`, `Tags`, `Backlinks`).
- **AC-07-02**: WHEN editing a note in the center pane, the system SHALL display line numbers, a collapsible YAML frontmatter section (`title`, `category`, `tags`, `summary`), a Live Split Preview toggle, and a formatting toolbar (`H2`, `H3`, `B`, `I`, `S`, `</>`, `{}`, `T`, and `Inserir Wikilink [[...]]`).
- **AC-07-03**: WHEN the user clicks `Inserir Wikilink [[...]]` or types `[[`, the system SHALL query `/api/cortex/notes/wikilinks` to offer autocomplete suggestions from existing vault notes.
- **AC-07-04**: WHEN the user clicks `+ Nova Tag` in the right inspector or edits tags, the system SHALL update the note's YAML frontmatter and persist via `memory_write_note`, updating the save status indicator (`🟢 Salvo`).

### US-08: Grafo do Cérebro com Triptych Inspector (Tela 7)
Como usuário explorando conexões entre notas e código,  
Quero um visualizador de grafo interativo com filtros à esquerda e Triptych Inspector à direita,  
Para navegar por comunidades, analisar backlinks/drift e abrir qualquer nó diretamente no Editor de Markdown.

- **AC-08-01**: WHEN viewing `/graph`, the system SHALL render the interactive force-directed canvas with left filters (scope, node types with counts, connection legend) and bottom zoom/reset controls.
- **AC-08-02**: WHEN the user selects a node in the graph, the right Triptych Inspector SHALL display tags, Backlinks, Forward Links, Semantic Drift, Code Graph links, and an `Abrir Nota no Editor` button navigating to `/notes?path=...`.

---

## Requirement Traceability

| Requirement ID | Acceptance Criteria | Component / Path | Status |
| :--- | :--- | :--- | :--- |
| REQ-01 | AC-01-01, AC-01-02, AC-01-03 | `internal/mcp/http_server.go`, `internal/mcp/cortex_handlers.go`, `internal/mcp/cortex_notes.go` | pending |
| REQ-02 | AC-02-01, AC-02-02, AC-02-03 | `viewer/src/components/cortex-topbar.tsx`, `viewer/src/routes/__root.tsx`, `viewer/src/index.css` | in tasks |
| REQ-03 | AC-03-01, AC-03-02, AC-03-03 | `viewer/src/components/cortex-assistant.tsx`, `viewer/src/lib/mcp-client.ts` | in tasks |
| REQ-04 | AC-04-01, AC-04-02 | `viewer/src/components/cortex-assistant.tsx` | in tasks |
| REQ-05 | AC-05-01, AC-05-02, AC-05-03 | `viewer/public/background.js`, `viewer/public/content-script.js`, `viewer/public/manifest.json` | in tasks |
| REQ-06 | AC-06-01, AC-06-02 | `viewer/src/components/cortex-assistant.tsx`, `internal/mcp` | in tasks |
| REQ-07 | AC-07-01, AC-07-02, AC-07-03, AC-07-04 | `viewer/src/routes/notes.tsx`, `internal/mcp/cortex_notes.go` | in tasks |
| REQ-08 | AC-08-01, AC-08-02 | `viewer/src/routes/graph.tsx` | in tasks |
