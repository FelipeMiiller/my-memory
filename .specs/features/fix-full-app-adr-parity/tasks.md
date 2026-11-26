# Feature: fix-full-app-adr-parity — Tasks

## Test Coverage Matrix

| Layer | Test type | File | Status |
| :--- | :--- | :--- | :--- |
| Backend CORS & Rotas MCP | unit/http | `internal/mcp/http_server_test.go` | Concluído |
| Backend Cortex, Chat & Editor MD | unit/http | `internal/mcp/cortex_handlers_test.go` | Concluído |
| Backend Imutabilidade ADR-069 & Sandbox | unit/http | `internal/mcp/writer_handlers_test.go` | Concluído |
| Backend `document_properties` (ADR-056) | unit/db | `internal/db/properties_test.go` | Concluído |
| Backend `mymemoryd` Supervisor (ADR-042) | unit | `internal/supervisor/manager_test.go` | Concluído |
| Frontend Roteamento & Health Badge | unit | `viewer/src/lib/mcp-client.test.ts` | Concluído |
| Frontend Editor FrankMD & Wikilinks | unit | `viewer/src/lib/wikilinks.test.ts` | Concluído |
| Extensão Chrome E2E (Playwright) | e2e | `viewer/e2e/app.spec.ts` | Concluído |

---

## Gate Check Commands

```bash
# 1. Gate Backend Go
go test -count=1 ./...
go build -v -o bin/mem.exe ./cmd/mem

# 2. Gate Frontend / Extensão Chrome
cd viewer
npm run typecheck
npm run test
npm run build
npm run test:e2e
```

---

## Execution Plan

### Phase 1: Correções Críticas & Backend Go

```
T1 -> T8
T2 -> T3
T2 -> T4
T2 -> T5
T3 -> T8
T4 -> T8
T5 -> T8
T6 -> T8
T7 -> T8
```

### Phase 2: Plugin Chrome Manifest V3 (`viewer/public/`)

```
T2 -> T9
T9 -> T10
```

### Phase 3: Frontend React & Telas 1–9 (`viewer/src/`)

```
T1 -> T11
T8 -> T11
T10 -> T12
T11 -> T12
T11 -> T13
T1 -> T14
T13 -> T14
```

### Phase 4: Suíte E2E Playwright & Quality Gate

```
T12 -> T15
T14 -> T15
T15 -> T16
```

---

## Task Breakdown

### T1: Fix Roteamento `/index.html` → `/cortex`, Botão `"Abrir nota ↗"` e Badge `"healthy"`

**Where**: `viewer/src/router.tsx`
**Depends on**: none
**Tests**: `viewer/src/lib/mcp-client.test.ts`
**Gate**: `npm --prefix viewer run typecheck && npm --prefix viewer run build`

### T2: Expandir CORS (`PUT, DELETE, X-Cortex-Client`) e Registrar Rotas `/api/cortex/*`

**Where**: `internal/mcp/http_server.go`
**Depends on**: none
**Tests**: `internal/mcp/http_server_test.go`
**Gate**: `go test -v ./internal/mcp/...`

### T3: Implementar Sessões, Tarefas Multi-Etapas, Memória 4 Camadas, Chat, Skills e Config

**Where**: `internal/mcp/cortex_handlers.go`
**Depends on**: T2
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -v ./internal/mcp/...`

### T4: Implementar Endpoints do Editor MD (`notes/summary`, `notes/wikilinks`, `notes/tags`)

**Where**: `internal/mcp/cortex_notes.go`
**Depends on**: T2
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -v ./internal/mcp/...`

### T5: Imutabilidade ADR-069 (Propostas no Postgres) e Sanitização `<web_content_sandbox>` (ADR-050)

**Where**: `internal/mcp/writer_handlers.go`
**Depends on**: T2
**Tests**: `internal/mcp/writer_handlers_test.go`
**Gate**: `go test -v ./internal/mcp/...`

### T6: Persistência de `document_properties` (ADR-056) e Ativação do `mymemoryd` com SQLite Real (ADR-042)

**Where**: `internal/supervisor/manager.go`
**Depends on**: none
**Tests**: `internal/supervisor/manager_test.go`
**Gate**: `go test -v ./internal/db/... ./internal/supervisor/...`

### T7: Motor Playwright Background Opt-In (`playwright.enabled` — ADR-072 Pilar 1)

**Where**: `internal/mcp/playwright_sidecar.go`
**Depends on**: none
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -v ./internal/mcp/...`

### T8: Suíte de Testes HTTP e Integração do Backend Go

**Where**: `internal/mcp/cortex_handlers_test.go`
**Depends on**: T1, T3, T4, T5, T6, T7
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -count=1 ./internal/...`

### T9: Atualizar `manifest.json` (`tabs`, `content_scripts`) e `background.js` (`captureVisibleTab`)

**Where**: `viewer/public/background.js`
**Depends on**: T2
**Tests**: `viewer/public/manifest.json`
**Gate**: `npm --prefix viewer run build`

### T10: Criar `content-script.js` Dedicado (Smart Capture DOM, `click`, `fill`, `scroll`, `inspect_state`)

**Where**: `viewer/public/content-script.js`
**Depends on**: T9
**Tests**: `viewer/public/content-script.js`
**Gate**: `npm --prefix viewer run build`

### T11: Cliente HTTP Cortex (`/api/cortex/*`) e Hooks React Query

**Where**: `viewer/src/lib/cortex-client.ts`
**Depends on**: T1, T8
**Tests**: `viewer/src/lib/mcp-client.test.ts`
**Gate**: `npm --prefix viewer run typecheck && npm --prefix viewer run test`

### T12: Painel de Tarefas Multi-Etapas, Seletor de Autonomia, Skills e Ações DOM no `CortexAssistant`

**Where**: `viewer/src/components/cortex-assistant.tsx`
**Depends on**: T10, T11
**Tests**: `viewer/src/store/viewer-store.test.ts`
**Gate**: `npm --prefix viewer run typecheck`

### T13: Editor FrankMD Completo (Números de Linha, YAML Colapsável, Autocomplete `[[Wikilink]]`, `+ Nova Tag`)

**Where**: `viewer/src/routes/notes.tsx`
**Depends on**: T11
**Tests**: `viewer/src/lib/wikilinks.test.ts`
**Gate**: `npm --prefix viewer run typecheck`

### T14: Grafo Triptych Inspector Completo (Filtros Esquerda, Zoom Rodapé, `Abrir Nota no Editor`, Side Panel)

**Where**: `viewer/src/routes/graph.tsx`
**Depends on**: T1, T13
**Tests**: `viewer/src/store/viewer-store.test.ts`
**Gate**: `npm --prefix viewer run typecheck`

### T15: Reescrever Suíte Oficial Playwright E2E da Extensão Chrome (`--load-extension=viewer/dist`)

**Where**: `viewer/e2e/app.spec.ts`
**Depends on**: T12, T14
**Tests**: `viewer/playwright.config.ts`
**Gate**: `npm --prefix viewer run test:e2e`

### T16: Quality Gate Final (Go + Vitest + Build + Bundle $\le 160\text{ kB}$ + Playwright E2E + `mem index`)

**Where**: `viewer/dist/`
**Depends on**: T15
**Tests**: `viewer/e2e/app.spec.ts`
**Gate**: `go test -count=1 ./... && npm --prefix viewer run typecheck && npm --prefix viewer run test && npm --prefix viewer run build`
