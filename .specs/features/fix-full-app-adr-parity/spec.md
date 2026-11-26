# Feature: fix-full-app-adr-parity

- **Spec ID**: `fix-full-app-adr-parity`
- **Created**: 2026-11-25
- **Owner**: Felipe Miiller
- **Source**: Auditoria E2E Playwright + Auditoria Backend Go & Frontend (ADR-042, ADR-050, ADR-056, ADR-069, ADR-071, ADR-072, ISSUE-018, ISSUE-026)
- **Related**: ADR-042 · ADR-050 · ADR-056 · ADR-069 · ADR-071 · ADR-072

---

## Problem Statement

Uma auditoria técnica automatizada (Playwright no Chromium real com a extensão carregada + inspeção estática no Backend Go e Frontend React) revelou lacunas críticas entre o que foi documentado nos ADRs/specs e o comportamento real em execução:

### 1. Bugs Críticos Quebrando o Uso Imediato da Extensão Chrome
- **Tela inicial cai em `"Rota não encontrada."`**: `viewer/public/manifest.json` abre `index.html`, fazendo `window.location.pathname` ser `"/index.html"`. O `TanStack Router` (`viewer/src/router.tsx`) usa `browserHistory` sem tratar `/index.html`, exibindo `NotFoundComponent` antes que o redirect de `index.tsx` aconteça.
- **Badge exibe sempre `"MCP Offline"`**: `GET /health` em `internal/mcp/http_server.go:288` retorna `{"status": "healthy"}`, mas `viewer/src/components/cortex-topbar.tsx:33` verifica `health.data?.status === "ok"`.
- **Botão `"Abrir nota ↗"` quebrado no Grafo**: `viewer/src/components/graph-canvas.tsx:668` usa `window.location.hash = '#/notes?path=...'`, incompatível com `browserHistory`.
- **Editor e Grafo vazios no Side Panel (`380px`)**: `notes.tsx` oculta a toolbar até selecionar um arquivo e `graph.tsx` fixa `height={560}` sem adaptação compacta.

### 2. Gaps no Backend Go (`internal/`, `cmd/mymemoryd/`)
- **Ausência das rotas `/api/cortex/*` e CORS incompleto**: `internal/mcp/http_server.go:133-139, 342-344` expõe apenas `/health`, `/sse`, `/message`, `/mcp` e `Access-Control-Allow-Methods: GET, POST, OPTIONS` (faltam `PUT`, `DELETE`, `X-Cortex-Client`, rotas de chat/sessões/tarefas/memória/skills/config e endpoints do Editor MD).
- **ADR-069 incompleto no servidor MCP**: `internal/mcp/writer_handlers.go` grava `.md` diretamente no disco (`defaultVaultRoot = "."`) em vez de exigir fluxo de Proposta no Postgres (`repo_central`) para arquivos do repositório.
- **ADR-056 / ISSUE-026 pendentes**: Tabela `document_properties` e comandos de propriedades de frontmatter ausentes em `internal/db/` e `internal/store/`.
- **ADR-042 / ISSUE-018 pendentes**: `cmd/mymemoryd/main.go:92` passa `nil` para `*sql.DB` em `supervisor.NewManager` e `internal/supervisor/manager.go:162-166` bloqueia ocioso sem gerenciar workers.
- **ADR-050 & ADR-072 Pilar 1 ausentes**: Falta sanitização `<web_content_sandbox>` no backend e falta o motor Playwright background opt-in (`playwright.enabled`).

### 3. Gaps no Frontend / Plugin Chrome (`viewer/`) & E2E
- **Manifest V3 e Content Script dedicados ausentes**: Falta `viewer/public/content-script.js` com ações DOM (`browser_click`, `browser_fill`, `browser_scroll`, `browser_inspect_state`) e `chrome.tabs.captureVisibleTab`.
- **Orquestração Agêntica na UI ausente**: Faltam cliente `/api/cortex/*`, painel de tarefas multi-etapas (Pausar/Retomar/Cancelar), seletor de autonomia (`Assistido`, `Confirmação`, `Autônomo`), Skills e Memória em 4 camadas.
- **Paridade das Telas 6 e 7 incompleta**: `notes.tsx` não tem números de linha, YAML colapsável, autocomplete `[[wikilinks]]` nem `+ Nova Tag`; `graph.tsx` não tem filtros com contadores à esquerda nem Triptych Inspector lateral com `Abrir Nota no Editor`.
- **Suíte Playwright E2E obsoleta**: `viewer/e2e/app.spec.ts` procura `<aside>` removido e `playwright.config.ts` não carrega a extensão empacotada (`viewer/dist`).

---

## Out of Scope

| Item | Motivo |
| :--- | :--- |
| Engine ASR Nemotron 3.5 ONNX em Go (ADR-045) | Permanece `Deferred` pela ADR-046; o ditado de voz opera nativamente no navegador via Web Speech API / WebGPU. |
| Bindings CGO Tree-sitter Multi-Linguagem (ADR-047) | Permanece `Parcial` (deferido pela ADR-046 até atingir gatilho de demanda); o parser Go nativo continua ativo. |
| Gravação Automática sem Aprovação | Toda escrita originada de navegação web ou chat exige aprovação explícita do usuário (ADR-069). |

---

## Assumptions & Open Questions

| Premissa / Questão | Escolha Adotada | Racional | Confirmada? |
| :--- | :--- | :--- | :--- |
| Roteamento na Extensão Chrome | Redirecionar `/index.html` e `/` (sob `chrome-extension:`) para `/cortex` e usar `navigate()` no Grafo | Mantém `browserHistory` compatível com SPA web e elimina `"Rota não encontrada."` no Side Panel. | Sim |
| Contrato `/health` | Reconhecer `"healthy"` e `"ok"` no frontend | Preserva compatibilidade com `internal/mcp/http_server.go:288`. | Sim |
| Ordem de Execução | Correções críticas + Backend Go → Plugin MV3 → Frontend React → Playwright E2E | Garante base sólida e dados reais antes dos ajustes de UI e testes E2E. | Sim |
| Orçamento de Bundle | Bundle principal $\le 163.840$ bytes gzip -9 | Obrigatório no CI (`frontend` job). | Sim |

Open questions: none.

---

## User Stories

### US-01: Boot Limpo da Extensão, Saúde MCP e Navegação sem Quebras
Como usuário abrindo a extensão Chrome no Side Panel,  
Quero cair diretamente na tela do Cortex com o status real do servidor MCP e navegação funcional entre todas as rotas,  
Para usar o plugin imediatamente sem telas de erro.

- **AC-01-01**: WHEN the extension loads `chrome-extension://<id>/index.html`, the router SHALL immediately redirect to `/cortex` without showing `NotFoundComponent`.
- **AC-01-02**: WHEN `GET /health` returns `status: "healthy"` or `status: "ok"`, `CortexTopBar` SHALL render the green `MCP Online` badge.
- **AC-01-03**: WHEN the user clicks `"Abrir nota ↗"` in `GraphCanvas`, the app SHALL navigate via TanStack Router to `/notes` with the selected note path.

### US-02: Rotas REST/SSE do Agente Cortex e CORS Completo no Backend Go
Como extensão Chrome comunicando-se com `mem.exe mcp`,  
Quero suporte completo a CORS e endpoints `/api/cortex/*` no servidor Go,  
Para operar chat, sessões, tarefas, memória em 4 camadas, skills, autonomia e editor Markdown com persistência real.

- **AC-02-01**: WHEN the extension sends `OPTIONS`, `GET`, `POST`, `PUT`, or `DELETE` with `X-Cortex-Client`, `internal/mcp/http_server.go` SHALL respond with valid CORS headers.
- **AC-02-02**: WHEN calling `/api/cortex/chat`, `/api/cortex/sessions`, `/api/cortex/tasks`, `/api/cortex/tasks/action`, `/api/cortex/memory`, `/api/cortex/skills`, and `/api/cortex/config`, the backend SHALL persist and return structured JSON responses.
- **AC-02-03**: WHEN calling `/api/cortex/notes/summary`, `/api/cortex/notes/wikilinks`, and `/api/cortex/notes/tags`, the backend SHALL return real vault counts, wikilink suggestions, tags, and backlinks.

### US-03: Segurança ADR-050 e Imutabilidade de Markdown ADR-069
Como desenvolvedor protegendo meu repositório e meu cofre,  
Quero que conteúdos web sejam isolados contra prompt injection e que propostas do MCP não sobrescrevam `.md` automaticamente,  
Para garantir segurança e curadoria humana em toda alteração.

- **AC-03-01**: WHEN `POST /api/cortex/chat` receives `page_context`, the backend SHALL wrap the external payload in `<web_content_sandbox>` tags before LLM/tool processing.
- **AC-03-02**: WHEN an MCP tool or the Editor attempts to write or edit a file in any code repository (`repo_*`), the backend SHALL block direct filesystem mutation and store a reviewable proposal in Postgres (`repo_central`) instead; direct `.md` writes SHALL be permitted strictly inside the Brain (`repo_central` / `central_vault.path`) upon explicit user action.

### US-04: Propriedades Frontmatter (ADR-056) e Daemon `mymemoryd` (ADR-042)
Como usuário consultando metadados e rodando o daemon local,  
Quero propriedades de frontmatter indexadas em tabela consultável e um supervisor `mymemoryd` conectado ao banco local,  
Para consultar propriedades via CLI/MCP e manter workers ativos sem estado ocioso.

- **AC-04-01**: WHEN indexing Markdown notes with YAML frontmatter, the SQLite and Postgres stores SHALL persist key-value properties in `document_properties`.
- **AC-04-02**: WHEN `cmd/mymemoryd` starts, it SHALL initialize a real `*sql.DB` connection and invoke `supervisor.Manager.Run` with active worker lifecycle management.

### US-05: Bridge Manifest V3, Ações DOM e Visão Multimodal
Como agente atuando no navegador do usuário,  
Quero um `content-script.js` dedicado e permissões para capturar screenshots e interagir com a página ativa,  
Para automatizar cliques, preenchimentos e rolagens sob autorização.

- **AC-05-01**: WHEN executing `browser_click`, `browser_fill`, `browser_scroll`, or `browser_inspect_state`, `content-script.js` SHALL locate target elements and dispatch trusted DOM events, returning post-action verification.
- **AC-05-02**: WHEN visual inspection is requested, `background.js` SHALL capture the active viewport via `chrome.tabs.captureVisibleTab`.

### US-06: Orquestração Completa no Chat Cortex (Tarefas, Autonomia, Skills e Memória)
Como usuário delegando pesquisas complexas no Side Panel,  
Quero alternar níveis de autonomia, acompanhar e controlar tarefas multi-etapas e visualizar ferramentas executadas em tempo real,  
Para manter controle total sobre a execução do agente.

- **AC-06-01**: WHEN using `CortexAssistant`, the user SHALL be able to select `Assistido`, `Confirmação`, or `Autônomo` autonomy modes.
- **AC-06-02**: WHILE a multi-step task is running, the UI SHALL display active steps and functional `Pausar`, `Retomar`, and `Cancelar` controls wired to `/api/cortex/tasks/action`.

### US-07: Editor Markdown FrankMD Completo (Tela 6 — Cérebro Somente-Escrita)
Como curador de notas no navegador,  
Quero um editor Markdown completo com números de linha, frontmatter YAML colapsável, autocomplete de `[[wikilinks]]` e gestão de tags/backlinks restrito às notas do Cérebro (`repo_central`),  
Para editar e organizar meu conhecimento sem jamais alterar arquivos dos repositórios de código.

- **AC-07-01**: WHEN viewing `/notes`, the editor SHALL render line numbers, a collapsible YAML frontmatter panel, and a formatting toolbar with `[[Wikilink]]` autocomplete backed by `/api/cortex/notes/wikilinks`.
- **AC-07-02**: WHEN viewing the right inspector in `/notes`, the user SHALL inspect `Metadados`, `Tags` (with `+ Nova Tag` creation), and clickable `Backlinks`.

### US-08: Grafo Triptych Inspector Completo (Tela 7)
Como usuário analisando o grafo do Cérebro e do Código,  
Quero filtros laterais à esquerda, controles de zoom no rodapé e Triptych Inspector à direita com link direto para o editor,  
Para navegar pelo conhecimento de forma fluida tanto em tela cheia quanto no Side Panel.

- **AC-08-01**: WHEN viewing `/graph`, the left panel SHALL offer node type filters with counts and the bottom bar SHALL provide zoom/reset controls.
- **AC-08-02**: WHEN a node is selected in `/graph`, the right Triptych Inspector SHALL show tags, Backlinks, Forward Links, and an `Abrir Nota no Editor` button.

### US-09: Motor Playwright Background Opt-In (ADR-072 Pilar 1)
Como usuário executando pesquisas paralelas pesadas,  
Quero que tarefas multi-abas opcionalmente utilizem um worker Playwright isolado no backend,  
Para coletar dados sem travar nem piscar minha aba principal de navegação.

- **AC-09-01**: WHEN `playwright.enabled` is configured in the backend, the agent SHALL expose a background browse tool running in an isolated headless context without accessing user cookies.

### US-10: Suíte Oficial Playwright E2E para Extensão Chrome (ADR-072 Pilar 2)
Como engenheiro validando a qualidade da extensão antes de cada release,  
Quero uma suíte Playwright E2E em `viewer/e2e/` que carregue `viewer/dist` no Chromium real,  
Para garantir automaticamente que boot, CORS, chat, captura, editor e grafo funcionem sem regressões.

- **AC-10-01**: WHEN running `npm --prefix viewer run test:e2e`, Playwright SHALL launch Chromium with `--load-extension=viewer/dist` and verify `/cortex`, MCP health badge, chat tool calling, Smart Capture, `/notes`, `/graph`, and `Config` with zero console/page errors.

---

## Requirement Traceability

| Requirement ID | Acceptance Criteria | Component / Path | Status |
| :--- | :--- | :--- | :--- |
| REQ-01 | AC-01-01, AC-01-02, AC-01-03 | `viewer/src/router.tsx`, `viewer/src/components/cortex-topbar.tsx`, `viewer/src/components/graph-canvas.tsx` | verified |
| REQ-02 | AC-02-01, AC-02-02, AC-02-03 | `internal/mcp/http_server.go`, `internal/mcp/cortex_handlers.go`, `internal/mcp/cortex_chat.go`, `internal/mcp/cortex_notes.go` | verified |
| REQ-03 | AC-03-01, AC-03-02 | `internal/mcp/cortex_chat.go`, `internal/mcp/writer_handlers.go` | verified |
| REQ-04 | AC-04-01, AC-04-02 | `internal/db/`, `internal/store/`, `cmd/mymemoryd/main.go`, `internal/supervisor/manager.go` | verified |
| REQ-05 | AC-05-01, AC-05-02 | `viewer/public/manifest.json`, `viewer/public/background.js`, `viewer/public/content-script.js` | verified |
| REQ-06 | AC-06-01, AC-06-02 | `viewer/src/lib/cortex-client.ts`, `viewer/src/components/cortex-assistant.tsx` | verified |
| REQ-07 | AC-07-01, AC-07-02 | `viewer/src/routes/notes.tsx` | verified |
| REQ-08 | AC-08-01, AC-08-02 | `viewer/src/routes/graph.tsx`, `viewer/src/components/graph-canvas.tsx` | verified |
| REQ-09 | AC-09-01 | `internal/mcp/playwright_sidecar.go` | verified |
| REQ-10 | AC-10-01 | `viewer/playwright.config.ts`, `viewer/e2e/app.spec.ts` | verified |
