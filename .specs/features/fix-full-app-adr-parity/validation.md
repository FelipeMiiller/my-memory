# Feature: fix-full-app-adr-parity — Validation

**Date**: 2026-11-26  
**Spec**: `.specs/features/fix-full-app-adr-parity/spec.md`  
**Verifier**: Coordinator Independent Audit & Playwright E2E  
**Verdict**: PASS  

---

## Validation Summary

| Category | Gate Command | Expected Outcome | Status |
| :--- | :--- | :--- | :--- |
| **Go Backend & MCP Tests** | `go test -count=1 ./internal/mcp/... ./internal/db/... ./internal/supervisor/... ./cmd/mymemoryd/...` | All packages PASS | ✅ PASS |
| **Go Build & Formatting** | `go build -v -o bin/mem.exe ./cmd/mem && gofmt -l internal/ cmd/` | Exit code 0, clean diff | ✅ PASS |
| **Frontend Typecheck** | `npm --prefix viewer run typecheck` | Exit code 0, 0 errors | ✅ PASS |
| **Frontend Unit Tests** | `npm --prefix viewer run test` | 5 files, 103/103 PASS | ✅ PASS |
| **Frontend Production Build** | `npm --prefix viewer run build` | Bundle `143.474` bytes gzip ($\le 163.840$) | ✅ PASS |
| **Chrome Extension E2E (Playwright)** | `npm --prefix viewer run test:e2e` | 6/6 tests PASS against live MCP `:8080` | ✅ PASS |
| **Spec & Tasks Closure Gates** | `validate_spec.py` & `validate_tasks.py` | 0 errors, 0 warnings | ✅ PASS |

---

## Spec-Anchored Acceptance Criteria Traceability

| Criterion | Spec-defined outcome | Implementation Evidence (`file:line`) | Result |
| :--- | :--- | :--- | :--- |
| **AC-01-01** | Redirect `/index.html` → `/cortex` without NotFound | `viewer/src/routes/__root.tsx:41-49` | ✅ PASS |
| **AC-01-02** | Badge `MCP Online` accepts `"healthy"` or `"ok"` | `viewer/src/components/cortex-topbar.tsx:33-35` | ✅ PASS |
| **AC-01-03** | `"Abrir nota ↗"` navigates via router | `viewer/src/components/graph-canvas.tsx:669-675`, `viewer/src/routes/graph.tsx` | ✅ PASS |
| **AC-02-01** | CORS allows `PUT, DELETE, X-Cortex-Client` | `internal/mcp/http_server.go:342-345` | ✅ PASS |
| **AC-02-02** | `/api/cortex/*` routes registered & functional | `internal/mcp/cortex_handlers.go`, `internal/mcp/cortex_chat.go` | ✅ PASS |
| **AC-02-03** | Editor MD endpoints (`/notes/summary`, `/wikilinks`, `/tags`) | `internal/mcp/cortex_notes.go` | ✅ PASS |
| **AC-03-01** | `<web_content_sandbox>` isolation (ADR-050) | `internal/mcp/cortex_chat.go` (`WrapWebContentSandbox`) | ✅ PASS |
| **AC-03-02** | ADR-069 blocks direct writes to `repo_*`, allows `repo_central` | `internal/mcp/writer_handlers.go:36-70` | ✅ PASS |
| **AC-04-01** | `document_properties` table in SQLite & Postgres (ADR-056) | `internal/db/properties.go`, `internal/store/properties.go` | ✅ PASS |
| **AC-04-02** | `mymemoryd` connects real `*sql.DB` & runs manager (ADR-042) | `cmd/mymemoryd/main.go`, `internal/supervisor/manager.go` | ✅ PASS |
| **AC-05-01** | Dedicated `content-script.js` with DOM actions & Smart Capture | `viewer/public/content-script.js` | ✅ PASS |
| **AC-05-02** | `background.js` handles `captureVisibleTab` & messaging | `viewer/public/background.js`, `viewer/public/manifest.json` | ✅ PASS |
| **AC-06-01** | Autonomy selector (`Assistido`, `Confirmação`, `Autônomo`) | `viewer/src/components/cortex-assistant.tsx` | ✅ PASS |
| **AC-06-02** | Multi-step task controls (`Pausar`, `Retomar`, `Cancelar`) | `viewer/src/components/cortex-assistant.tsx`, `viewer/src/lib/cortex-client.ts` | ✅ PASS |
| **AC-07-01** | Editor FrankMD with line numbers, YAML, `[[Wikilink]]` autocomplete | `viewer/src/routes/notes.tsx` | ✅ PASS |
| **AC-07-02** | Right inspector with `Metadados`, `Tags` (`+ Nova Tag`), `Backlinks` | `viewer/src/routes/notes.tsx` | ✅ PASS |
| **AC-08-01** | Graph left filters + bottom zoom/reset controls | `viewer/src/routes/graph.tsx`, `viewer/src/components/graph-canvas.tsx` | ✅ PASS |
| **AC-08-02** | Triptych Inspector with `Abrir Nota no Editor` | `viewer/src/routes/graph.tsx` | ✅ PASS |
| **AC-09-01** | Playwright background sidecar opt-in (`playwright.enabled`) | `internal/mcp/playwright_sidecar.go` | ✅ PASS |
| **AC-10-01** | Playwright E2E suite loads `viewer/dist` and passes 6/6 | `viewer/playwright.config.ts`, `viewer/e2e/app.spec.ts` | ✅ PASS |
