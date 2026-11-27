# Feature: chrome-extension-cortex-assistant — Tasks

## Test Coverage Matrix

| Layer | Test type | File | Status |
| :--- | :--- | :--- | :--- |
| Backend HTTP & CORS | unit/http | `internal/mcp/http_server_test.go` | Concluído |
| Backend Cortex & Notes Handlers | unit/http | `internal/mcp/cortex_handlers_test.go` | Concluído |
| Persistence SQLite / Postgres Cortex | unit/integration | `internal/db/cortex_test.go`, `internal/store/cortex_test.go` | Concluído |
| Plugin Chrome / MV3 Bridge | unit/jsdom | `viewer/src/lib/mv3-bridge.test.ts`, `viewer/src/lib/sanitize.test.ts` | Em progresso |
| Plugin Chrome / Frontend Client & UI | unit | `viewer/src/lib/mcp-client.test.ts`, `viewer/src/lib/cortex-client.test.ts`, `viewer/src/components/cortex-assistant.test.tsx`, `viewer/src/routes/notes.test.tsx`, `viewer/src/routes/graph.test.tsx` | Concluído |
| Plugin Chrome / Store | unit | `viewer/src/store/viewer-store.test.ts`, `viewer/src/store/auth-store.test.ts` | Concluído |
| Plugin Chrome / Frontend Wikilinks | unit | `viewer/src/lib/wikilinks.test.ts` | Concluído |
| Plugin Chrome / Bundle Dist & E2E | build/e2e | `viewer/dist/`, `viewer/e2e/app.spec.ts` | Concluído |

---

## Gate Check Commands

```bash
# 1. Gate Backend Go
go test -v ./internal/mcp/...
go build -v -o bin/mem.exe ./cmd/mem

# 2. Gate Frontend / Plugin Chrome (viewer/)
cd viewer
npm run typecheck
npm run test
npm run build
```

---

## Execution Plan

### Phase 1: Backend Go (`internal/mcp/` — Rotas HTTP, CORS, Cortex & Editor MD)

```
T1 -> T2
T1 -> T3
T1 -> T4
T2 -> T5
T3 -> T5
T4 -> T5
```

### Phase 2: Frontend / Plugin Chrome (`viewer/` — Manifest V3, Chat & Editor MD Completo)

```
T1 -> T6
T5 -> T8
T6 -> T9
T7 -> T9
T8 -> T9
T9 -> T10
T5 -> T11
T7 -> T11
T8 -> T11
T11 -> T12
```

### Phase 3: Quality Gate & Verificação End-to-End

```
T10 -> T13
T12 -> T13
```

### Phase 4: Correções da Auditoria Independente e ADR-073

```
T2 -> T14 -> T15 -> T16
T3 -> T16
T6 -> T17
T9 -> T18
T11 -> T19
T12 -> T19
T8 -> T20
T16 -> T21
T17 -> T21
T18 -> T21
T19 -> T21
T20 -> T21
```

---

## Task Breakdown

### T1: CORS Chrome Extension e Registro de Rotas `/api/cortex/*`

**Where**: `internal/mcp/http_server.go`
**Depends on**: none
**Tests**: `internal/mcp/http_server_test.go`
**Gate**: `go test -v ./internal/mcp/...`

### T2: Endpoints de Sessões, Tarefas Multi-Etapas e Memória 4 Camadas

**Where**: `internal/mcp/cortex_handlers.go`
**Depends on**: T1
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -v ./internal/mcp/...`

### T3: Endpoint de Chat, Orquestração LLM/Tools, Skills e Config de Autonomia

**Where**: `internal/mcp/cortex_chat.go`
**Depends on**: T1
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -v ./internal/mcp/...`

### T4: Endpoints do Editor MD (Árvore com Contadores, Autocomplete `[[Wikilink]]`, Tags e Backlinks)

**Where**: `internal/mcp/cortex_notes.go`
**Depends on**: T1
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -v ./internal/mcp/...`

### T5: Testes HTTP de Integração do Backend Cortex e Editor MD

**Where**: `internal/mcp/cortex_handlers_test.go`
**Depends on**: T2, T3, T4
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`

### T6: Bridge Manifest V3 (Service Worker & Content Script DOM/Ações)

**Where**: `viewer/public/content-script.js`
**Depends on**: T1
**Tests**: `viewer/public/manifest.json`
**Gate**: `npm --prefix viewer run build`

### T7: Design System Dark Unificado e Shell `CortexTopBar`

**Where**: `viewer/src/components/cortex-topbar.tsx`
**Depends on**: none
**Tests**: `viewer/src/routes/__root.tsx`
**Gate**: `npm --prefix viewer run typecheck`

### T8: Cliente HTTP Cortex (`/api/cortex/*` & `/api/cortex/notes/*`) e Hooks React Query

**Where**: `viewer/src/lib/cortex-client.ts`
**Depends on**: T5
**Tests**: `viewer/src/lib/mcp-client.test.ts`
**Gate**: `npm --prefix viewer run typecheck && npm --prefix viewer run test`

### T9: Chat Principal, Tool Calling Real, Tarefas Multi-Etapas e Autonomia

**Where**: `viewer/src/components/cortex-assistant.tsx`
**Depends on**: T6, T7, T8
**Tests**: `viewer/src/store/viewer-store.test.ts`
**Gate**: `npm --prefix viewer run typecheck`

### T10: Voz (2A/2B), Smart Capture Real (3/4) e Proposta Editável ADR-069 (5)

**Where**: `viewer/src/components/cortex-assistant.tsx`
**Depends on**: T9
**Tests**: `viewer/src/store/viewer-store.test.ts`
**Gate**: `npm --prefix viewer run typecheck`

### T11: Editor Markdown (Painel Esquerdo, Números de Linha, Frontmatter Colapsável e Autocomplete `[[Wikilink]]`)

**Where**: `viewer/src/routes/notes.tsx`
**Depends on**: T5, T7, T8
**Tests**: `viewer/src/lib/wikilinks.test.ts`
**Gate**: `npm --prefix viewer run typecheck`

### T12: Inspector Direito do Editor (`Metadados`, `Tags`, `Backlinks`) e Grafo Triptych Inspector

**Where**: `viewer/src/routes/graph.tsx`
**Depends on**: T11
**Tests**: `viewer/src/lib/wikilinks.test.ts`
**Gate**: `npm --prefix viewer run typecheck`

### T13: Quality Gate Completo (Go + Vitest + Build + Bundle 160 kB + `mem index`)

**Where**: `viewer/dist/`
**Depends on**: T10, T12
**Tests**: `viewer/src/store/viewer-store.test.ts`
**Gate**: `go test -count=1 ./... && npm --prefix viewer run typecheck && npm --prefix viewer run test && npm --prefix viewer run build`

### Phase 4: Correções da Auditoria Independente e ADR-073 (Fixes 1–5)

### T14: Schema e Persistência Cortex em SQLite (`cortex_config` com Provedor LLM, `sessions`, `tasks`, `memory`)

**Where**: `internal/db/cortex.go`
**Depends on**: T2
**Tests**: `internal/db/cortex_test.go`
**Gate**: `go test -count=1 ./internal/db/...`
**Done when**: Tabelas `cortex_config` (`autonomy`, `playwright_enabled`, `llm_provider`, `llm_base_url`, `llm_model`, `llm_api_key`, `allowed_domains`, `blocked_domains`), `cortex_sessions`, `cortex_tasks` e `cortex_memory` criadas em `internal/db/schema.go` (`Schema` e `FallbackSchema`) com CRUD completo em `internal/db/cortex.go`.

### T15: Schema e Persistência Cortex em PostgreSQL (`cortex_config` com Provedor LLM, `sessions`, `tasks`, `memory`)

**Where**: `internal/store/cortex.go`
**Depends on**: T14
**Tests**: `internal/store/cortex_test.go`
**Gate**: `go test -count=1 ./internal/store/...`
**Done when**: Tabelas `cortex_*` adicionadas ao `PostgresSchema` (`internal/store/postgres.go`) com helpers em `internal/store/cortex.go`, incluindo preservação/mascaramento seguro de `llm_api_key`.

### T16: Roteador Híbrido MCP + Provedor LLM Persistido em `/api/cortex/chat` e Backend DB nos Handlers

**Where**: `internal/mcp/cortex_chat.go`
**Depends on**: T3, T15
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`
**Done when**: `internal/mcp/cortex_handlers.go` persiste `sessions` (`rename`/`archive`), `tasks`, `memory` e `config` no SQLite/PostgreSQL; `GET /api/cortex/config` mascara `llm_api_key` e `PUT` atualiza no DB sem logar segredos; `POST /api/cortex/chat` executa roteamento determinístico de tools MCP (`memory_search`, `memory_doctor`, `memory_get_hubs`, `memory_find_path`, propostas ADR-069) + cliente HTTP LLM opt-in lendo de `cortex_config`; campos `autonomy_mode`, `CortexSkill` e testes CORS (`chrome-extension://`, `Access-Control-Allow-Origin: *`, `Authorization`) alinhados com `spec.md`.

### T17: Sanitização HTML do Smart Capture, `chrome.scripting` e Bridge DOM Real em MV3

**Where**: `viewer/public/content-script.js`
**Depends on**: T6
**Tests**: `viewer/src/lib/sanitize.test.ts`
**Gate**: `npm --prefix viewer run typecheck && npm --prefix viewer run test && npm --prefix viewer run lint`
**Done when**: `content-script.js` e `cortex-assistant.tsx` sanitizam HTML extraído removendo `<script>`, `<iframe>`, `<object>`, atributos `on*` e URIs `javascript:`; `viewer/public/background.js` usa `chrome.scripting.executeScript` em fallback de injeção e atende callers reais de `CAPTURE_VISIBLE_TAB` e `DOM_ACTION`.

### T18: Chat Tool Cards, Planos `task.steps`, Aprovação DOM e Config de Autonomia/LLM no `SettingsDialog`

**Where**: `viewer/src/components/cortex-assistant.tsx`
**Depends on**: T9
**Tests**: `viewer/src/components/cortex-assistant.test.tsx`
**Gate**: `npm --prefix viewer run typecheck && npm --prefix viewer run test`
**Done when**: `CortexAssistant` renderiza `tool_calls` retornados em `200 /api/cortex/chat`, exibe checklist `task.steps` com `approve_step`/`reject_step`, exige aprovação em modos `assisted`/`confirmation` antes de ações DOM reais e aciona `CAPTURE_VISIBLE_TAB`; `viewer/src/components/settings-dialog.tsx` expõe autonomia padrão e provedor LLM persistido no banco (com `llm_api_key` mascarado).

### T19: Persistência YAML de `+ Nova Tag`, `Backlinks` Esquerdo em `/notes` e Triptych Drift/Code no `/graph`

**Where**: `viewer/src/routes/notes.tsx`
**Depends on**: T11, T12
**Tests**: `viewer/src/routes/notes.test.tsx`
**Gate**: `npm --prefix viewer run typecheck && npm --prefix viewer run test`
**Done when**: `handleAddTag` em `viewer/src/routes/notes.tsx` atualiza o frontmatter YAML e grava via `memory_write_note` exibindo `"🟢 Salvo"`; painel esquerdo exibe `Backlinks`; `viewer/src/routes/graph.tsx` exibe `Semantic Drift` e `Code Graph links` no Triptych Inspector.

### T20: Cobertura Unitária `mcpBaseUrl` (`chrome-extension:`), `cortex-client` e Eliminação do Mutante 4

**Where**: `viewer/src/lib/mcp-client.test.ts`
**Depends on**: T8
**Tests**: `viewer/src/lib/cortex-client.test.ts`
**Gate**: `npm --prefix viewer run test`
**Done when**: `viewer/src/lib/mcp-client.test.ts` cobre fallback `chrome-extension:` (`http://localhost:8080`, eliminando Mutante 4) e override `cortex_mcp_url`; `viewer/src/lib/cortex-client.test.ts` valida chamadas `cortexChat`, `cortexConfig` mascarado, `sessions`, `tasks`, `memory` e `proposals`.

### T21: Remoção de Workaround `-32602` e Expansão E2E Playwright + Garantia de Bundle `<= 160 kB`

**Where**: `viewer/e2e/app.spec.ts`
**Depends on**: T16, T17, T18, T19, T20
**Tests**: `viewer/e2e/app.spec.ts`
**Gate**: `npm --prefix viewer run test:e2e && gzip -9 viewer/dist/assets/*.js <= 163840`
**Done when**: E2E remove interceptação `-32602` usando nota real do vault e assevera `MCP Offline`, 5 abas do Smart Capture + sanitização + screenshot, proposta `Salvar no Cérebro`, tool cards + `task.steps`, `SettingsDialog` LLM/autonomia, `/notes` (`+ Nova Tag` `🟢 Salvo`, `Backlinks`, `[[Wikilink]]`) e `/graph` Triptych (`Semantic Drift` + `Code Graph links`), com bundle total `gzip -9 <= 163.840` bytes.
