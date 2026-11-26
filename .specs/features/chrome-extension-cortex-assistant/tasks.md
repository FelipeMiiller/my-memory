# Feature: chrome-extension-cortex-assistant — Tasks

## Test Coverage Matrix

| Layer | Test type | File | Status |
| :--- | :--- | :--- | :--- |
| Backend HTTP & CORS | unit/http | `internal/mcp/http_server_test.go` | Pendente |
| Backend Cortex & Notes Handlers | unit/http | `internal/mcp/cortex_handlers_test.go` | Pendente |
| Plugin Chrome / Frontend Client | unit | `viewer/src/lib/mcp-client.test.ts` | Concluído |
| Plugin Chrome / Frontend Store | unit | `viewer/src/store/viewer-store.test.ts` | Concluído |
| Plugin Chrome / Frontend Wikilinks | unit | `viewer/src/lib/wikilinks.test.ts` | Concluído |
| Plugin Chrome / Bundle Dist | build | `viewer/dist/` | Concluído |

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

### T11: Editor Markdown FrankMD (Painel Esquerdo, Números de Linha, Frontmatter Colapsável e Autocomplete `[[Wikilink]]`)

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
