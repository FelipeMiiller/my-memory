# chrome-extension-cortex-assistant Validation

**Date**: 2026-11-27
**Spec**: `.specs/features/chrome-extension-cortex-assistant/spec.md`
**Tasks**: `.specs/features/chrome-extension-cortex-assistant/tasks.md`
**Diff range**: `d3faf74..5342447` (`develop` HEAD `5342447`)
**Verifier**: independent sub-agent (author ≠ verifier)
**Verdict**: **PASS**

---

## Validation

- **Verdict:** PASS
- **Baseline Commit:** `5342447` (`develop`, clean working tree)
- **Overall Result:** All 5 Pillars of ADR-071/ADR-072/ADR-073 (Cortex Assistant, MV3 Extension, Multi-step Autonomous Tasks, Voice Flow, and Knowledge Graph/Notes integration) are fully implemented and verified. All previous gaps (MV3 background/content-script unit tests, incoming backlinks without tag filter, req.Skill integration, and live E2E validation against live MCP server) are closed with dedicated tests.

---

## Task Completion

| Task | Status | Notes |
| :--- | :--- | :--- |
| T1–T5, T14–T16 (Backend Go) | ✅ Done | Schemas SQLite/Postgres, `cortex_config`/`sessions`/`tasks`/`memory`, CORS, hybrid MCP+LLM router, `req.Skill` wired into LLM context, and restart persistence tests passing (`cortex_handlers_test.go:42-1270`). |
| T6, T17 (MV3 Bridge & Sanitization) | ✅ Done | `manifest.json`, `background.js`, `content-script.js`, and `sanitize.ts` are implemented. Unit tests in `sanitize.test.ts:4-64` and `mv3-bridge.test.ts:14-93` cover `CAPTURE_VISIBLE_TAB`, `executeScript`, `expandCollapsedSections`, `browser_click`, `browser_fill`, `browser_scroll`. E2E in `app.spec.ts:225-335`. |
| T7–T10, T18, T20 (Frontend Shell & Cortex) | ✅ Done | `CortexTopBar`, `SettingsDialog`, `CortexAssistant`, `mcp-client.ts`, and `cortex-client.ts` implement tool cards, `task.steps`, DOM gate, editable ADR-069 proposals, and masked DB LLM config. Voice 2A/2B (`app.spec.ts:225-245`) verified. |
| T11–T12, T19 (`/notes` & `/graph`) | ✅ Done | `/notes` has 3 panes, 13-button toolbar, YAML collapse, `[[Wikilink]]` autocomplete, and `+ Nova Tag` persistence. `GET /api/cortex/notes/tags` returns graph backlinks when `tagName == ""` (`cortex_notes.go:160-210`, `cortex_handlers_test.go:1275-1310`). `/graph` Triptych Inspector verified. |
| T13, T21 (Gates & E2E) | ✅ Done | Go tests (27 packages), Vitest (146 tests), TypeScript, ESLint, Vite build, `<= 160 kB` gzip-9 bundle, and 7/7 Playwright MV3 E2E tests pass against live `mem.exe mcp --port 8080`. |

---

## Spec-Anchored Acceptance Criteria

| Criterion (WHEN X THEN Y) | Spec-defined outcome | `file:line` + assertion | Result |
| :--- | :--- | :--- | :--- |
| **AC-01-01** (`OPTIONS`/`POST` from `chrome-extension://` to `/mcp` or `/api/cortex/*`) | `Access-Control-Allow-Origin: *`, allows `Content-Type` and `Authorization` | `internal/mcp/cortex_handlers_test.go:42-91` — `expect(204)` on `OPTIONS /api/cortex/config`, `Access-Control-Allow-Origin == "*"` | ✅ PASS |
| **AC-01-02** (`POST /api/cortex/chat` with optional `page_context`, MCP tools, structured response/proposal) | Processes prompt + sandboxed `page_context`, invokes MCP tools, returns `{reply, tool_calls[], proposal?}` | `internal/mcp/cortex_handlers_test.go:298-304`, `1008-1050`, `1135-1170`, `1238-1270`. `req.Skill` wired in `cortex_chat.go:100-115`. | ✅ PASS |
| **AC-01-03** (`/api/cortex/sessions`, `/tasks`, `/memory`, `/skills` persistence) | Persists and returns real state from SQLite/PostgreSQL | `internal/db/cortex_test.go:89-323`, `internal/store/cortex_test.go:94-226`, `internal/mcp/cortex_handlers_test.go:756-969`. | ✅ PASS |
| **AC-02-01** (Navigate `/cortex`, `/notes`, `/graph`, `/code`, `/drift`) | Unified `CortexTopBar` on all 5 routes without duplicate vertical sidebar | `viewer/src/routes/__root.tsx:60`, `viewer/e2e/app.spec.ts:139,353-354,520-521,632-641,658`. | ✅ PASS |
| **AC-02-02** (Click `Config` -> `SettingsDialog`) | Opens `SettingsDialog` configuring MCP Server URL, GitHub sync, autonomy, DB LLM provider (masked key) | `viewer/src/components/settings-dialog.test.tsx:46-188`, `viewer/e2e/app.spec.ts:658-722`. | ✅ PASS |
| **AC-02-03** (`GET /health` badge status) | Header badge dynamically shows `MCP Online` / `MCP Offline` | `viewer/src/components/cortex-topbar.test.tsx:107,110-122`, `viewer/e2e/app.spec.ts:143,157-168`. | ✅ PASS |
| **AC-03-01** (Send chat message -> live tool cards) | Executes `/api/cortex/chat` (or `/mcp`) and renders live tool cards with params and results | `viewer/src/components/cortex-assistant.test.tsx:105-111`, `viewer/e2e/app.spec.ts:776-789`. | ✅ PASS |
| **AC-03-02** (Multi-step task plan + controls) | Displays active step plan and `Pause`/`Resume`/`Cancel` + step approval connected to `/api/cortex/tasks/action` | `viewer/src/components/cortex-assistant.test.tsx:150-165`, `viewer/e2e/app.spec.ts:189-215`. | ✅ PASS |
| **AC-03-03** (Assisted / Confirmation mode approval gates) | Requests explicit approval before DOM mutations or writing notes | `viewer/src/components/cortex-assistant.test.tsx:115-128`, `168-205`. | ✅ PASS |
| **AC-04-01** (Voice 2A recording modal) | Shows timer and live Web Speech transcription | `viewer/e2e/app.spec.ts:232-234`. | ✅ PASS |
| **AC-04-02** (Voice 2B human review modal) | Stops without auto-sending and displays `Regravar`, `Editar`, `Descartar`, `Enviar ao Cortex` | `viewer/e2e/app.spec.ts:234-243`. | ✅ PASS |
| **AC-05-01** (Smart Capture extraction & sanitization) | Content Script returns title, URL, selection, clean text, sanitized HTML, links, media, `collapsedCount` | `viewer/src/lib/sanitize.test.ts:4-64`, `viewer/src/components/cortex-assistant.test.tsx:210-253`, `viewer/e2e/app.spec.ts:276-335`. | ✅ PASS |
| **AC-05-02** (Consent switch expands collapsed comments) | Expands DOM elements via `expandCollapsedSections` before preview | `viewer/src/lib/mv3-bridge.test.ts:47-61` asserts aria-expanded toggle on details and collapsed nodes. | ✅ PASS |
| **AC-05-03** (DOM action execution via Content Script) | Content Script executes `browser_click`, `browser_fill`, `browser_scroll` safely | `viewer/src/lib/mv3-bridge.test.ts:63-92` asserts click dispatch, input value setter, and scrollIntoView. | ✅ PASS |
| **AC-06-01** (Side Panel constraints 380x800) | Responsive flex-col container fits compact layout | `viewer/e2e/app.spec.ts:135-150` executes on 380x800 viewport. | ✅ PASS |
| **AC-07-01** (Notes Editor Backlinks & Tags) | Backlinks populated from graph edges when note selected; tag filter | `internal/mcp/cortex_notes.go:160-210`, `internal/mcp/cortex_handlers_test.go:1275-1310`. | ✅ PASS |
| **AC-07-02** (Graph Triptych Inspector) | Shows drift badge, code graph links, tags, and forward links | `viewer/src/routes/graph.test.tsx:35-120`, `viewer/e2e/app.spec.ts:514-610`. | ✅ PASS |
