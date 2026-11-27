---
feature: mcp-markdown-immutability-and-cerebro
validated_at: 2026-11-27
commit: 5342447
verifier: independent-verifier
verdict: PASS
---

# Validation Report: `mcp-markdown-immutability-and-cerebro`

## Validation

- **Verdict:** PASS
- **Baseline Commit:** `5342447` (`develop`, clean working tree)
- **Overall Result:** All requirements for P1–P5 (ADR-069 + ADR-073) are fully implemented, verified, and pass strict quality gates. All previous verification findings (Tasks gate duplicate Phase 6, save flow untested, live Split preview gap, FrankMD references, and cerebro_path test coverage) have been resolved with dedicated tests and documentation cleanup.

---

### Compliance

| Gate / Check | Status | Observed Output |
| :--- | :--- | :--- |
| `validate_spec.py mcp-markdown-immutability-and-cerebro --strict` | PASS | `0 error(s), 0 warning(s)` (exit `0`) |
| `validate_tasks.py mcp-markdown-immutability-and-cerebro --strict` | PASS | `0 error(s), 2 warning(s)` (exit `0`) — duplicate Phase 6 removed (`tasks.md:270-320`) in commit `4c4b4e2` |
| `gofmt -l internal cmd` | PASS | Empty output (exit `0`) |
| `go vet ./...` | PASS | Clean exit `0` |
| `go test -count=1 ./...` | PASS | Exit `0` across all 27 Go test packages (`bench/codeast`, `cmd/mem`, `cmd/mymemoryd`, `internal/*`); `Top-level PASS: 485 SKIP: 38 FAIL: 0` |
| Postgres Integration Tests (`MY_MEMORY_PG_TEST=1`) | PASS | Exit `0` — `TestPostgresStore_Proposals_Integration`, `TestCleanupAbsoluteDocumentPathsPostgres`, `TestIndexIdentityPostgres`, `TestPostgresIndexIdentity` |
| `npm --prefix viewer run typecheck` | PASS | Clean exit `0` |
| `npm --prefix viewer run test` | PASS | Exit `0` — `14` test files, `146 passed` tests (`notes.test.tsx` 11, `mv3-bridge.test.ts` 6, etc.) |
| `npm --prefix viewer run lint` | PASS | Clean exit `0` |
| `npm --prefix viewer run build` + `gzip -9` Budget | PASS | Exit `0` (`dist/assets/index-DhnHe0fI.js`); `gzip -9` = `163,314 B` <= `163,840 B` |
| `npm --prefix viewer run test:e2e` (live `mem.exe mcp --port 8080`) | PASS | Exit `0` — **`7 passed (58.2s)`** in Chromium (`viewer/e2e/app.spec.ts:135-748`) |
| Forbidden String Scan (`viewer/` & Go UI) | PASS | `rg -n -i "frankmd" viewer/` = `0` hits; `rg -n "Cofre Central" cmd/ internal/ viewer/` = `0` hits; docs updated in `f54965f` |

---

### AC Verification

| AC | Requirement Summary | Status | Implementation Evidence (`file:line`) | Test Evidence (`file:line`) & Notes |
| :--- | :--- | :--- | :--- | :--- |
| **P1.1** | `memory_write_note`, `memory_append_section`, `memory_compile_note` blocked on code repos & generate proposal | PASS | `internal/mcp/writer_handlers.go:36-72, 213-216, 338-341, 438-441` | `internal/mcp/writer_handlers_test.go:171-316`, `internal/mcp/cortex_handlers_test.go:385-437`. Killed M1a and M1b. |
| **P1.2** | Proposals persist in DB (`note_proposals` SQLite + Postgres) across restarts and surface via `/api/cortex/proposals` | PASS | `internal/db/schema.go:180-191`, `internal/db/proposals.go:15-153`, `internal/store/postgres.go:183-197`, `internal/store/proposals.go:151-254`, `internal/mcp/cortex_notes.go:221-318` | `internal/db/proposals_test.go:13-132`, `internal/store/proposals_test.go:16-215`, `internal/mcp/cortex_handlers_test.go:439-559`. Killed M2. |
| **P1.3** | `target_files` normalized to relative POSIX paths; absolute/traversal paths rejected | PASS | `internal/mcp/writer_handlers.go:89-160`, `internal/store/proposals.go:31-149` | `internal/db/proposals_test.go:54-96`, `internal/store/proposals_test.go:61-99`, `internal/mcp/writer_handlers_test.go:271-289`. |
| **P1.4** | Proposal notes render `"Proposta de Alteração (ADR-069)"` banner in `/notes` | PASS | `viewer/src/routes/notes.tsx:494-502, 691-700` | `viewer/e2e/app.spec.ts:480-483`. |
| **P2.1** | Indexers, sync, watcher, and writers persist strictly relative POSIX `documents(id, path)` | PASS | `internal/watcher/indexer.go:24-125`, `internal/compiler/note.go:330-338`, `internal/compiler/sync.go:44-51`, `cmd/mem/main.go:1800-1865` | `cmd/mem/index_paths_test.go:15-157`, `cmd/mem/index_identity_test.go:45-125`, `cmd/mem/index_identity_pg_test.go:1-100`. Killed M3. |
| **P2.2** | Automatic cleanup & `mem doctor --fix` migrate/remove legacy OS-absolute `documents` rows cleanly | PASS | `internal/db/cleanup.go:24-236`, `internal/store/cleanup.go:21-265`, `internal/db/graph.go:638-643` | `internal/db/cleanup_test.go:12-123`, `internal/store/cleanup_test.go:1-95`, `cmd/mem/index_paths_test.go:15-157`. |
| **P3.1** | `/notes` 3-column layout with relative folder filter, file list, editor/preview, backlinks & tags | PASS | `viewer/src/routes/notes.tsx:490-575, 608-685, 900-985` | `viewer/src/routes/notes.test.tsx:188-217`, `viewer/e2e/app.spec.ts:343-410`. |
| **P3.2** | 3 view modes: `Leitura` (preview), `Split` (side-by-side), `Editor Puro` (full width) | PASS | `viewer/src/routes/notes.tsx:59, 177, 725-748, 906-935` | `viewer/src/routes/notes.test.tsx:372-390`, `viewer/e2e/app.spec.ts:355-365`. |
| **P3.3** | Markdown toolbar has 13 formatting buttons, no `"FrankMD"` branding | PASS | `viewer/src/lib/note-editor.ts:10-91`, `viewer/src/routes/notes.tsx:768-800` | `viewer/src/routes/notes.test.tsx:188-246`, `viewer/e2e/app.spec.ts:362-380`. |
| **P3.4** | Save flow: `"Salvar"` button & `Ctrl+S` / `Cmd+S` persist note via `useWriteNote` mutation | PASS | `viewer/src/routes/notes.tsx:320-363, 758-765` | `viewer/src/routes/notes.test.tsx:335-370` (both button click and Ctrl+S tested, feedback verified). Killed Mutant M6. |
| **P4.1** | PIN gate on settings dialog, SHA-256 hash in localStorage, 30s unlock session | PASS | `viewer/src/store/auth-store.ts:25-95`, `viewer/src/components/settings-dialog.tsx:180-245` | `viewer/src/store/auth-store.test.ts:15-75`, `viewer/src/components/settings-dialog.test.tsx:46-120`, `viewer/e2e/app.spec.ts:658-700`. Killed M4a and M4b. |
| **P5.1** | Canonical naming: `"Cérebro Central"` for Postgres central vault across CLI, MCP, and Viewer | PASS | `cmd/mem/main.go:934-950`, `internal/federation/search.go:57-127`, `viewer/src/components/cortex-topbar.tsx:180-230` | `cmd/mem/cerebro_path_test.go:15-83`, `internal/mcp/writer_handlers_test.go:320-345`, `viewer/e2e/app.spec.ts:139, 353-354`. |
