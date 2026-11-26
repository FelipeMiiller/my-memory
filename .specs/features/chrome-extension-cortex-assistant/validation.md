# chrome-extension-cortex-assistant Validation

**Date**: 2026-11-26  
**Spec**: `.specs/features/chrome-extension-cortex-assistant/spec.md`  
**Diff range**: `a152edd`, `29ff484` (within `85bc0f1..HEAD`) + uncommitted working tree changes in `viewer/`  
**Verifier**: independent sub-agent (author != verifier)

## Validation: FAIL

**Verdict**: FAIL

Lead finding: **17 of 22 ACs fail verification** (concrete implementation stubs/omissions in backend persistence, `/api/cortex/chat` tool-calling, `SettingsDialog` autonomy, `CortexAssistant` task steps & tool cards, `content-script.js` HTML sanitization, `background.js` `chrome.scripting` & DOM action callers, `notes.tsx` `+ Nova Tag` YAML persistence & left `Backlinks`, and `graph.tsx` Semantic Drift / Code Graph inspector panels), **0 Vitest unit tests** were added for new Cortex frontend modules, and **1 of 5 Discrimination Sensor mutants survived** (`mcp-client.ts:76-77`). Build, typecheck, lint, `go test -count=1 ./...`, and the `gzip -9` bundle budget (`163,222 <= 163,840` bytes) pass.

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1 | ✅ Done | CORS (`http_server.go:358-375`) and `/api/cortex/*` routes (`http_server.go:103-112, 145-161`) registered; `http_server_test.go` / `cortex_handlers_test.go` pass. |
| T2 | ⚠️ Partial | Sessions/tasks/4-layer memory work in memory (`cortex_handlers.go:107-115`) but do not persist to SQLite/PostgreSQL (`AC-01-03`), and `POST /api/cortex/sessions` lacks `rename`/`archive` actions (`spec.md:63`). |
| T3 | ⚠️ Partial | `WrapWebContentSandbox` (`cortex_chat.go:14-21`) and config/skills endpoints exist, but `handleCortexChat` (`cortex_chat.go:90-113`) is an echo stub (`tool_calls: []`, no MCP tool execution, no `proposal`). `CortexConfig` omits `llm_provider`/`allowed_domains`/`blocked_domains`; `CortexSkill` omits `domains`/`enabled`. |
| T4 | ⚠️ Partial | `/api/cortex/notes/summary`, `/wikilinks`, `/tags` exist (`cortex_notes.go:21-216`), but `POST /api/cortex/notes/tags` only mutates in-memory `h.cortex.noteTags` (no YAML/DB persistence). |
| T5 | ⚠️ Partial | `cortex_handlers_test.go` exists (9 new test functions) and passes, yet `tasks.md:7-8` still lists backend test rows as `Pendente`. |
| T6 | ⚠️ Partial | `manifest.json`, `background.js`, `content-script.js` exist, but `content-script.js:44` returns unsanitized `innerHTML`, `background.js` lacks `chrome.scripting`, DOM actions / `CAPTURE_VISIBLE_TAB` have zero callers, and zero tests exercise MV3 scripts. |
| T7 | ✅ Done | Dark `#0B0D14` theme (`index.css:86-118`), `CortexTopBar` (`cortex-topbar.tsx:23-236`), and `__root.tsx` (`__root.tsx:56-71`) replace sidebar, though unused `viewer/src/components/app-sidebar.tsx` remains in repo. |
| T8 | ⚠️ Partial | `viewer/src/lib/cortex-client.ts` implemented, but zero Vitest tests cover `cortex-client.ts` or `chrome-extension:` URL fallback in `mcp-client.ts:76-78` (`tasks.md:9-11` marks existing test files `Concluído`). |
| T9 | ⚠️ Partial | `CortexAssistant` renders autonomy bar, skills toggle, and chat input, but `handleSendMessage` (`cortex-assistant.tsx:597-619`) returns early on `/api/cortex/chat` 200 without tool cards, active tasks omit `task.steps`, and no autonomy approval gates DOM mutations. |
| T10 | ⚠️ Partial | Voice 2A/2B, Smart Capture 3/4, and ADR-069 proposal UI exist, but zero unit tests cover them and E2E leaves capture tabs, consent switch DOM expansion, and `Salvar no Cérebro` click-gating unasserted. |
| T11 | ⚠️ Partial | FrankMD editor (`notes.tsx`) renders line gutter, collapsible YAML, toolbar, and `[[Wikilink]]` dropdown, but left pane lacks `Backlinks` (`AC-07-01`) and wikilink dropdown has zero frontend test assertions. |
| T12 | ⚠️ Partial | `notes.tsx` right inspector has tabs, but `handleAddTag` (`notes.tsx:406-416`) does not update YAML frontmatter or call `memory_write_note` (`AC-07-04`); `graph.tsx:240-328` Triptych Inspector omits `Semantic Drift` and `Code Graph links` (`AC-08-02`). |
| T13 | ⚠️ Partial | Go suite, Vitest, lint, build, and `163,222` B gzip-9 bundle budget pass, but acceptance/test gaps above block feature closure. |

---

## Spec-Anchored Acceptance Criteria

| Criterion (WHEN X THEN Y) | Spec-defined outcome | `file:line` + assertion | Result |
| ------------------------- | -------------------- | ----------------------- | ------ |
| **AC-01-01** WHEN extension sends `OPTIONS` or `POST` from `chrome-extension://` to `/mcp` or `/api/cortex/*` | Respond `Access-Control-Allow-Origin: *` and allow `Content-Type` and `Authorization` headers | `internal/mcp/http_server_test.go:260` asserts `Access-Control-Allow-Origin == "*"` on `OPTIONS /mcp` (no `Origin`); `internal/mcp/cortex_handlers_test.go:48-60` asserts `204`, `Allow-Methods`, and `X-Cortex-Client` on `OPTIONS /api/cortex/config` with `Origin: chrome-extension://abcdef` (missing assertions for `Allow-Origin: *`, `Content-Type`, `Authorization`, and `POST`). | ❌ GAP |
| **AC-01-02** WHEN frontend calls `POST /api/cortex/chat` | Process prompt with optional `page_context`, invoke relevant MCP tools, return structured responses or memory proposals | `internal/mcp/cortex_chat.go:90-113` returns static echo `"Cortex [mode]: solicitação recebida..."` with `"tool_calls": []any{}` and no tool invocation or `proposal`; `internal/mcp/cortex_handlers_test.go:267-273` asserts only `<web_content_sandbox>` wrapping. | ❌ GAP |
| **AC-01-03** WHEN frontend calls `/api/cortex/sessions`, `/tasks`, `/memory`, `/skills` | Persist and return real state from SQLite/PostgreSQL | `internal/mcp/cortex_handlers.go:107-115` uses in-memory Go maps (`sessions`, `tasks`, `memory`, `noteTags`, `config`), not SQLite/PostgreSQL; `internal/mcp/cortex_handlers_test.go:63-238` tests in-memory maps only. | ❌ GAP |
| **AC-02-01** WHEN navigating `/cortex`, `/notes`, `/graph`, `/code`, `/drift` | Render unified `CortexTopBar` without duplicate vertical sidebar | `viewer/src/routes/__root.tsx:60-71` renders `CortexTopBar`; `viewer/e2e/app.spec.ts:64, 200, 244, 268-277` verifies navigation via `header nav` across all 5 routes (absence of `aside` not explicitly asserted; unused `app-sidebar.tsx` remains). | ✅ PASS |
| **AC-02-02** WHEN user clicks `Config` in top bar | Open `SettingsDialog` allowing MCP Server URL, GitHub sync, and autonomy level config | `viewer/src/components/settings-dialog.tsx:154-305` configures GitHub sync (`190-252`) and MCP URL (`266-275`), but omits autonomy level completely; `viewer/e2e/app.spec.ts:280-283` only checks PIN lock title `"Configurações do Cérebro"`. | ❌ GAP |
| **AC-02-03** WHEN MCP server status changes | Header badge dynamically reflects `MCP Online` or `MCP Offline` based on `GET /health` | `viewer/src/components/cortex-topbar.tsx:33-35, 89-109` implements badge; `viewer/e2e/app.spec.ts:64` asserts `"MCP Online"` only — zero tests cover `MCP Offline` or dynamic transition on `/health` change. | ❌ GAP |
| **AC-03-01** WHEN user sends a message | Execute real backend requests (`/api/cortex/chat` or `/mcp`) and display live tool execution cards with parameters and real results | `viewer/src/components/cortex-assistant.tsx:597-619` returns early on 200 from `cortexChat` without rendering tool cards (lines `624-665` fallback unreachable); `viewer/e2e/app.spec.ts:88-96` asserts only prompt visibility and input re-enablement, not any tool card or result. | ❌ GAP |
| **AC-03-02** WHILE a multi-step task is executing | Display active step plan and Pause, Resume, Cancel controls connected to `/api/cortex/tasks/action` | `viewer/src/components/cortex-assistant.tsx:759-814` renders Pause/Resume/Cancel buttons (`776-809`), but never renders `task.steps` (the step plan); zero frontend tests cover task controls or step plan. | ❌ GAP |
| **AC-03-03** WHEN in Assisted or Confirmation mode | Request explicit user approval before executing DOM mutations or writing notes | `viewer/src/components/cortex-assistant.tsx:708-730` toggles `activeAutonomy`, but no DOM mutation execution/approval flow exists and `activeAutonomy` does not gate writes (`544-578`); zero tests cover approval gating. | ❌ GAP |
| **AC-04-01** WHEN user clicks microphone button | Enter state 2A showing animated waveform, timer, and live Web Speech transcription | `viewer/src/components/cortex-assistant.tsx:334-367, 1051-1107` implements state 2A; `viewer/e2e/app.spec.ts:106-107` asserts `expect(page.getByText(/Gravando\.\.\./)).toBeVisible()` (waveform/timer/live transcript unasserted). | ✅ PASS |
| **AC-04-02** WHEN recording stops | Enter state 2B without auto-sending and display `Regravar`, `Editar`, `Descartar`, `Enviar ao Cortex` buttons | `viewer/src/components/cortex-assistant.tsx:369-377, 1110-1179`; verified in `viewer/e2e/app.spec.ts:108-117` asserting `"Transcrição para Revisão"` and all 4 buttons visible. | ✅ PASS |
| **AC-05-01** WHEN user triggers Smart Capture | Content Script inspects active Chrome tab and returns title, URL, selection, clean text, sanitized HTML, links, media, collapsed element count | `viewer/public/content-script.js:44` returns raw `mainEl?.innerHTML` (unsanitized); `viewer/e2e/app.spec.ts:120-134` runs against the extension page itself (falling back to `extractCurrentPageDOM` in `cortex-assistant.tsx:424`), so `content-script.js` and its fields are untested. | ❌ GAP |
| **AC-05-02** IF collapsed comments exist and user enables consent switch | Content Script expands them in DOM before generating 5-tab capture preview | `viewer/public/content-script.js:9-34` and `viewer/src/components/cortex-assistant.tsx:1254-1366` implement switch and tabs; zero tests enable the consent switch, test collapsed DOM expansion, or assert the 5 preview tabs (`app.spec.ts:126-134`). | ❌ GAP |
| **AC-05-03** WHEN task requires `click`/`fill`/`scroll` or visual capture | Background Worker coordinates execution via `chrome.scripting` and `chrome.tabs.captureVisibleTab` | `viewer/public/background.js:21-58` uses `captureVisibleTab` and `chrome.tabs.sendMessage` (no `chrome.scripting`); zero callers in `viewer/src/` or `internal/mcp/`; zero tests. | ❌ GAP |
| **AC-06-01** WHEN Cortex proposes a memory note | Render editable inputs for relative file path, category, tags, and collapsible content preview | `viewer/src/components/cortex-assistant.tsx:911-988` renders editable inputs and collapsible preview; `viewer/e2e/app.spec.ts:99-101` asserts only `"Proposta de Memória — ADR-069"` heading is visible (inputs and collapsible preview unasserted). | ❌ GAP |
| **AC-06-02** THE system SHALL execute `memory_write_note` only after explicit click on `Salvar no Cérebro` | Proposal never auto-writes; `memory_write_note` fires only on `Salvar no Cérebro` click | `viewer/src/components/cortex-assistant.tsx:544-578, 1006-1020` wires click handler, but zero unit or E2E tests assert non-invocation prior to click or invocation upon clicking `Salvar no Cérebro`. | ❌ GAP |
| **AC-07-01** WHEN viewing `/notes` | Render 3-pane layout with left nav (`+ Nova Nota`, `Todas`, `Recentes`, `Favoritas`, `Tags` with counts, `Backlinks`), center FrankMD editor, right inspector (`Metadados`, `Tags`, `Backlinks`) | `viewer/src/routes/notes.tsx:448-1047` omits `Backlinks` in left navigation pane (`449-585`); `viewer/e2e/app.spec.ts:204-232` checks `Nova Nota`, list click, and right tabs only (not `Todas`/`Recentes`/`Favoritas`, tag counts, or left `Backlinks`). | ❌ GAP |
| **AC-07-02** WHEN editing a note in center pane | Display line numbers, collapsible YAML (`title`, `category`, `tags`, `summary`), Live Split Preview toggle, toolbar (`H2`, `H3`, `B`, `I`, `S`, `</>`, `{}`, `T`, `Inserir Wikilink [[...]]`) | `viewer/src/routes/notes.tsx:639-899`; `viewer/e2e/app.spec.ts:212-228` asserts line gutter (`213-214`), toggling `Frontmatter YAML` (`217-224`), and `Inserir [[Wikilink]]` button (`227`). | ✅ PASS |
| **AC-07-03** WHEN user clicks `Inserir Wikilink [[...]]` or types `[[` | Query `/api/cortex/notes/wikilinks` to offer autocomplete suggestions from existing vault notes | Backend `internal/mcp/cortex_handlers_test.go:313-327` verifies `GET /api/cortex/notes/wikilinks?q=cortex`; frontend `notes.tsx:244-251, 754-804` has zero unit or E2E test assertions triggering `[[` or asserting dropdown suggestions. | ❌ GAP |
| **AC-07-04** WHEN user clicks `+ Nova Tag` in right inspector or edits tags | Update note's YAML frontmatter and persist via `memory_write_note`, updating save status indicator (`🟢 Salvo`) | `viewer/src/routes/notes.tsx:406-416` (`handleAddTag`) calls in-memory `POST /api/cortex/notes/tags` only — does NOT update YAML frontmatter, does NOT call `memory_write_note`, and has no `🟢 Salvo` indicator; zero tests. | ❌ GAP |
| **AC-08-01** WHEN viewing `/graph` | Render interactive force-directed canvas with left filters (scope, node types with counts, connection legend) and bottom zoom/reset controls | `viewer/src/routes/graph.tsx:120-238`, `viewer/src/components/graph-canvas.tsx:554-585`; verified in `viewer/e2e/app.spec.ts:244-257` (`Tipos de Nós`, `canvas`, `Zoom in`, `Zoom out`, `Redefinir câmera`). | ✅ PASS |
| **AC-08-02** WHEN user selects a node in the graph | Right Triptych Inspector displays tags, Backlinks, Forward Links, Semantic Drift, Code Graph links, and `Abrir Nota no Editor` button to `/notes?path=...` | `viewer/src/routes/graph.tsx:240-328` renders tags, Backlinks, Forward Links, and `Abrir Nota no Editor`, but **omits Semantic Drift and Code Graph links**; zero tests select a graph node or click `Abrir Nota no Editor`. | ❌ GAP |

**Status**: ❌ Gaps present (5/22 PASS, 17/22 GAP)

---

## Discrimination Sensor

Baseline `git status --porcelain` captured (`116` entries) before sensor runs; Go mutants ran in isolated `git worktree` `$env:TEMP\wt-cortex`, frontend mutants ran in isolated temp copy `$env:TEMP\wt-cortex-fe` with safe junction cleanup, and post-sensor `git status --porcelain` matched baseline 100% (`ISOLATION_OK`).

| Mutation | File:line | Description | Killed? |
| -------- | --------- | ----------- | ------- |
| 1 | `internal/mcp/cortex_chat.go:19` | Removed `</web_content_sandbox>` escaping in `WrapWebContentSandbox` (`safe := trimmed`) | ✅ Killed (`TestCortex_Chat_SandboxPageContext`, `cortex_handlers_test.go:272`, exit 1) |
| 2 | `internal/mcp/writer_handlers.go:41` | Flipped `isCodeRepositoryTarget` fallback `return true` → `return false` | ✅ Killed (`TestWriterHandlers_ADR069_Immutability`, `cortex_handlers_test.go:379`, exit 1) |
| 3 | `internal/mcp/http_server.go:366` | Removed `X-Cortex-Client` (and `Authorization`) from `Access-Control-Allow-Headers` | ✅ Killed (`TestHTTPServer_CORS_PutDeleteAndCortexHeader`, `cortex_handlers_test.go:59`, exit 1) |
| 4 | `viewer/src/lib/mcp-client.ts:77` | Disabled `chrome-extension:` fallback `"http://localhost:8080"` → `""` in `mcpBaseUrl()` | ❌ Survived (Vitest 103/103 passed, exit 0) → fix task created |
| 5 | `viewer/src/store/viewer-store.ts:73` | Corrupted `setActiveScope("central")` repository ID `"repo_central"` → `"repo_wrong"` | ✅ Killed (`viewer-store.test.ts:78`, exit 1) |

**Sensor depth**: Lightweight (5 targeted mutations across backend security/ADR-069/CORS and frontend URL/store)  
**Result**: 4/5 killed, 1/5 survived - FAIL ❌

---

## Code Quality

| Principle | Status | Notes |
| --------- | ------ | ----- |
| Minimum code | ❌ | Dead/unreferenced `viewer/src/components/app-sidebar.tsx` still present; unused `CAPTURE_VISIBLE_TAB` / `browser_click` / `browser_fill` / `browser_scroll` bridge endpoints without callers. |
| Surgical changes | ✅ | Uncommitted cleanup in `viewer/` removed unused shadcn templates (`viewer/src/components/ui/*`). |
| No scope creep | ✅ | Changes align with Cortex extension / editor / graph scope. |
| Matches patterns | ⚠️ | `notes.tsx` mixes `/api/cortex/notes/tags` (in-memory) with `memory_write_note` (vault disk) without syncing YAML frontmatter. |
| Spec-anchored outcome check (asserted values match spec) | ❌ | 17/22 ACs have implementation omissions or unasserted spec outcomes. |
| Per-layer Coverage Expectation met (domain 1:1 ACs; routes happy+edge+error) | ❌ | 0 Vitest tests for `cortex-client.ts`, `cortex-assistant.tsx`, `cortex-topbar.tsx`, `settings-dialog.tsx`, `notes.tsx`, `graph.tsx`, `background.js`, `content-script.js`; E2E `app.spec.ts:144-197` stubs `-32602` on `memory_read_note`. |
| Every test maps to a spec requirement - no unclaimed tests | ✅ | Added tests in `cortex_handlers_test.go` and `app.spec.ts` map to US-01..US-08. |
| Documented guidelines followed: `AGENTS.md`, `.agents/rules/always-quality-gate.md` | ⚠️ | `gofmt -l .` clean, bundle gzip-9 under 163,840 B, Go/Vitest/lint green, but feature specs/tasks and test coverage gaps remain open. |

---

## Edge Cases

- [x] Prompt injection closing tag `</web_content_sandbox>` inside `page_context` escaped (`internal/mcp/cortex_chat.go:19`, verified in `internal/mcp/cortex_handlers_test.go:271-273`).
- [x] ADR-069 write immutability blocks direct disk write for code repos (`repo_abc123`) while allowing `repo_central` (`internal/mcp/writer_handlers.go:36-42`, verified in `internal/mcp/cortex_handlers_test.go:354-406`).
- [ ] Protected Chrome tabs (`chrome://` in `viewer/src/components/cortex-assistant.tsx:405-419`): handled in code, untested.
- [ ] Unsanitized `html` extraction (`viewer/public/content-script.js:44`): `mainEl?.innerHTML` is not sanitized for `<script>` / event handlers (`AC-05-01`).
- [ ] `MCP Offline` state & `/health` failure handling (`viewer/src/components/cortex-topbar.tsx:89-109`): untested.
- [ ] Real `-32602` error on `memory_read_note` in E2E (`viewer/e2e/app.spec.ts:144-197`): intercepted and replaced with mock markdown instead of surfacing real vault resolution.

---

## Gate Check

- **Gate commands**:
  - `go test -count=1 ./...`: Exit 0 (all Go packages pass, including `internal/mcp` 195 test checks passed, 0 failed, 0 skipped).
  - `go test -v -count=1 ./internal/mcp/...`: Exit 0 (195 passed, 0 failed, 0 skipped).
  - `gofmt -l .`: Exit 0 (empty output).
  - `npm --prefix viewer run typecheck`: Exit 0.
  - `npm --prefix viewer run test`: Exit 0 (5 test files passed, 103/103 tests passed, 0 skipped).
  - `npm --prefix viewer run lint`: Exit 0.
  - `npm --prefix viewer run build`: Exit 0 (`dist/assets/index-B6_ZTXVm.js` raw `533,685` B).
  - Bundle budget (`gzip -9` on `viewer/dist/assets/*.js`): **`163,222` bytes** (`<= 163,840` bytes budget, margin `-618` bytes) — PASS.
  - Playwright E2E (`npm --prefix viewer run test:e2e`, `viewer/e2e/app.spec.ts` run by Coordinator against `.\bin\mem.exe mcp --port 8080`): 6 passed (`12.2s`), NOT re-run by Verifier per constraint.
  - `python .agents/skills/spec-driven/scripts/validate_spec.py chrome-extension-cortex-assistant --strict`: Exit 0 (`0 error(s), 0 warning(s)`).
  - `python .agents/skills/spec-driven/scripts/validate_tasks.py chrome-extension-cortex-assistant --strict`: Exit 0 (`0 error(s), 0 warning(s)`).
- **Test count before feature (`85bc0f1`)**: Go `internal/mcp` = `186` test functions; Vitest `viewer/` = `103` tests (5 files).
- **Test count after feature**: Go `internal/mcp` = `195` test functions (`195` subtests/runs); Vitest `viewer/` = `103` tests (5 files); Playwright E2E = `6` tests (`viewer/e2e/app.spec.ts`).
- **Delta**: `+9` Go tests in `internal/mcp/cortex_handlers_test.go`; `+0` Vitest unit tests; `6` E2E specs in `viewer/e2e/app.spec.ts`.
- **Skipped tests**: None (`0` skipped).
- **Failures**: `0` test failures in automated runners; `17` AC validation gaps and `1` surviving mutant in Discrimination Sensor.

---

## Fix Plans

### Fix 1: Wire Real MCP Tool Execution, Memory Proposals, and SQLite/PostgreSQL Persistence in Cortex Backend

- **Root cause**: `handleCortexChat` (`internal/mcp/cortex_chat.go:90-113`) returns a hardcoded string with `"tool_calls": []any{}` and never invokes `h.server` tools or emits proposals; `CortexState` (`internal/mcp/cortex_handlers.go:107-115`) uses volatile in-memory maps instead of SQLite/PostgreSQL (`AC-01-02`, `AC-01-03`).
- **Fix task**: Persist Cortex sessions, tasks, 4-layer memory, and config in SQLite/PostgreSQL; wire `handleCortexChat` to invoke MCP tools and emit `tool_calls[]` / `proposal` payloads (and align `autonomy_mode`, `CortexSession`, `CortexSkill`, `CortexConfig` fields with `spec.md:61-72`). Strengthen CORS test assertions in `internal/mcp/cortex_handlers_test.go:31-61` for `Access-Control-Allow-Origin: *`, `Content-Type`, `Authorization`, and `POST` from `chrome-extension://`.
- **Priority**: Blocker

### Fix 2: Complete Chat Tool Cards, Multi-Step Plan UI, Autonomy Gating, and Settings Autonomy Control

- **Root cause**: `CortexAssistant` (`viewer/src/components/cortex-assistant.tsx:597-619`) returns early on `/api/cortex/chat` 200 without rendering `tool_calls`, omits `task.steps` in active tasks (`759-814`), and lacks DOM approval prompts (`AC-03-01`, `AC-03-02`, `AC-03-03`); `SettingsDialog` (`viewer/src/components/settings-dialog.tsx:154-305`) omits autonomy level (`AC-02-02`).
- **Fix task**: Render live `tool_call` cards from `cortexChat` responses, render `task.steps` with step approval (`approve_step`/`reject_step`), enforce Assisted/Confirmation approval prompts before DOM actions/note writes, and add autonomy configuration to `SettingsDialog` (unlocking and testing it in E2E).
- **Priority**: Blocker

### Fix 3: Sanitize Smart Capture HTML, Wire MV3 DOM/Screenshot Bridge, and Remove Dead Sidebar

- **Root cause**: `viewer/public/content-script.js:44` returns raw `innerHTML` (`AC-05-01`), `viewer/public/background.js:38-58` never uses `chrome.scripting` (`AC-05-03`), `CAPTURE_VISIBLE_TAB`/`browser_*` have zero callers, and `viewer/src/components/app-sidebar.tsx` is dead code.
- **Fix task**: Sanitize captured HTML in `content-script.js` (strip `<script>`, `<iframe>`, inline `on*` handlers), wire `chrome.scripting` execution and real callers for `CAPTURE_VISIBLE_TAB` / DOM actions, remove unused `app-sidebar.tsx`, and test MV3 capture/expansion on a real HTML page fixture.
- **Priority**: Major

### Fix 4: Complete FrankMD `/notes` Persistence & Navigation and `/graph` Triptych Inspector

- **Root cause**: `viewer/src/routes/notes.tsx:406-416` (`handleAddTag`) posts only to in-memory `/api/cortex/notes/tags` instead of updating YAML frontmatter and calling `memory_write_note` with `🟢 Salvo` indicator (`AC-07-04`), and left nav omits `Backlinks` (`AC-07-01`); `viewer/src/routes/graph.tsx:240-328` omits `Semantic Drift` and `Code Graph links` (`AC-08-02`).
- **Fix task**: Update `handleAddTag` to mutate YAML frontmatter and persist via `memory_write_note` (`🟢 Salvo`), add left-pane `Backlinks` in `notes.tsx`, and render `Semantic Drift` + `Code Graph links` in `graph.tsx` Triptych Inspector.
- **Priority**: Major

### Fix 5: Add Vitest Unit Coverage (Kill Mutant 4) and Tighten E2E Assertions

- **Root cause**: Zero Vitest tests were written for new Cortex modules (`cortex-client.ts`, `mcpBaseUrl` `chrome-extension:` branch, `cortex-assistant.tsx`, `cortex-topbar.tsx`, `settings-dialog.tsx`, `notes.tsx`, `graph.tsx`), causing Mutant 4 in `mcp-client.ts:77` to survive; `viewer/e2e/app.spec.ts` skips assertions for `MCP Offline`, proposal inputs/`Salvar no Cérebro`, wikilink autocomplete, 5 capture tabs, graph node selection, and stubs `-32602` on `memory_read_note`.
- **Fix task**: Add Vitest unit tests covering `mcpBaseUrl()` (`chrome-extension:` and `cortex_mcp_url`), `cortex-client.ts`, and component behaviors (`MCP Offline`, proposal click-gating, wikilink dropdown, tag YAML update); remove `-32602` fallback mask and assert all AC outcomes in `viewer/e2e/app.spec.ts`; update `tasks.md` `Test Coverage Matrix`.
- **Priority**: Major

---

## Requirement Traceability Update

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| REQ-01 | pending | ❌ Needs Fix |
| REQ-02 | in tasks | ❌ Needs Fix |
| REQ-03 | in tasks | ❌ Needs Fix |
| REQ-04 | in tasks | ⚠️ Partial (AC-04-01 waveform/transcript unasserted) |
| REQ-05 | in tasks | ❌ Needs Fix |
| REQ-06 | in tasks | ❌ Needs Fix |
| REQ-07 | in tasks | ❌ Needs Fix |
| REQ-08 | in tasks | ❌ Needs Fix |

---

## Summary

**Overall**: ❌ Not Ready

**Spec-anchored check**: 5/22 ACs matched spec outcome & assertions; 17/22 ACs flagged as gaps  
**Sensor**: 4/5 mutations killed, 1/5 survived (`viewer/src/lib/mcp-client.ts:77`)  
**Gate**: `go test -count=1 ./...` pass (`195` MCP tests pass), `npm --prefix viewer run typecheck/test/lint/build` pass (`103` Vitest tests), `gzip -9` bundle `163,222` bytes (`<= 163,840`), `validate_spec.py` exit `0`, `validate_tasks.py` exit `0`.

**What works**:
- Go HTTP CORS middleware (`withCORS`), SSE/JSON-RPC routes, prompt-injection `<web_content_sandbox>` escaping (`WrapWebContentSandbox`), and ADR-069 code-repo write immutability (`isCodeRepositoryTarget`) work and have killed-mutant Go coverage.
- Unified dark `CortexTopBar` (`#0B0D14` / `#A855F7`), Voice 2A/2B UI transitions, `/notes` FrankMD editor layout + line gutter + YAML collapse, `/graph` canvas + zoom controls, and `163,222` B gzip-9 bundle size are green.

**Issues found**:
- Backend `/api/cortex/chat` (`AC-01-02`) is a static echo stub and `/api/cortex/{sessions,tasks,memory,skills}` (`AC-01-03`) use in-memory maps instead of SQLite/PostgreSQL.
- Frontend gaps: `SettingsDialog` lacks autonomy (`AC-02-02`); `CortexAssistant` bypasses tool cards (`AC-03-01`), omits `task.steps` (`AC-03-02`), and lacks DOM approval gating (`AC-03-03`); `content-script.js` returns unsanitized HTML (`AC-05-01`) and `background.js` DOM/capture actions have zero callers (`AC-05-03`); `notes.tsx` lacks left `Backlinks` (`AC-07-01`) and `+ Nova Tag` YAML+`memory_write_note` persistence (`AC-07-04`); `graph.tsx` Triptych Inspector omits Semantic Drift & Code Graph links (`AC-08-02`).
- Test coverage: `+0` Vitest unit tests added for any Cortex extension/frontend module (Mutant 4 survived in `mcp-client.ts:77`), and E2E lacks assertions on `AC-02-03`, `AC-05-02`, `AC-06-01`, `AC-06-02`, `AC-07-03`, `AC-08-02`.

**Next steps**: Execute Fix 1 through Fix 5, then re-dispatch independent Verifier before marking `chrome-extension-cortex-assistant` complete.
