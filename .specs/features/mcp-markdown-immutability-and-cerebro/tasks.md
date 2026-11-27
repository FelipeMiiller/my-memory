# Feature: mcp-markdown-immutability-and-cerebro — Tasks

## Execution Protocol (MANDATORY -- do not skip)

- Execution is **strictly sequential** — each task consumes the artifacts of the previous one.
- Every task must satisfy its **Done when** checklist and its **Gate** before the next task starts.
- The frontend gate lives in `viewer/`: `npm run typecheck`, `npm run test`, `npm run lint`, `npm run build`.
- Bundle budget check: the total JS bundle across `viewer/dist/assets/*.js` must strictly satisfy $\le 163.840$ bytes (160 kB gzip -9).
- The Go gate (`go build ./cmd/mem && go vet ./... && go test -count=1 ./...`) must remain 100% green.

---

## Test Coverage Matrix

| Layer | Test type | File | Status |
| :--- | :--- | :--- | :--- |
| ADR & Regras de Conduta | none | `docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md` | Concluído |
| Referências Arquiteturais | none | `docs/REFERENCES.md` | Concluído |
| Nomenclatura & Imutabilidade Go | unit/http | `internal/mcp/writer_handlers_test.go` | Concluído |
| Store de Autenticação e Configurações | unit | `viewer/src/lib/mcp-client.test.ts` | Concluído |
| Dialog de Configurações Protegido | unit | `viewer/src/store/viewer-store.test.ts` | Concluído |
| Editor Markdown & Split View | unit | `viewer/src/lib/wikilinks.test.ts` | Concluído |
| Testes E2E (Playwright) | e2e | `viewer/e2e/app.spec.ts` | Concluído |
| Build e Budget do Bundle | gate | `viewer/dist/assets/*.js` | Concluído |

---

## Gate Check Commands

```bash
# Validação Go
go build -v -o bin/mem.exe ./cmd/mem
go test -count=1 ./...

# Validação Frontend
cd viewer
npm run typecheck
npm run test
npm run lint
npm run build
```

---

## Execution Plan

### Phase 1: Governança, Regras Canônicas e ADR-069

```text
T1 -> T2
```

### Phase 2: Nomenclatura Cérebro e Backend Go

```text
T2 -> T3
```

### Phase 3: Autenticação de Configurações e Shell Frontend

```text
T4 -> T5
T5 -> T6
```

### Phase 4: Editor de Notas Markdown (Split View & Toolbar)

```text
T7 -> T8
```

### Phase 5: Testes E2E e Quality Gates Finais

```text
T9 -> T10
```

### Phase 6: Correções da Auditoria Independente e ADR-073

```text
T3 -> T11 -> T12 -> T13 -> T14
T3 -> T15 -> T16
T3 -> T17 -> T18
T4 -> T19
T5 -> T19
T7 -> T20
T18 -> T20
T19 -> T21
T20 -> T21
```

---

## Task Breakdown

### Phase 1: Governança, Regras Canônicas e ADR-069

### T1: Registro do ADR-069 e Regras Canônicas

**Where**: `docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md`
**Depends on**: none
**Tests**: none
**Gate**: `mem doctor` / encoding UTF-8 sem BOM e links válidos (também atualiza `AGENTS.md` e `.agents/rules/repo-relative-paths-and-mcp-immutability.md`)

### T2: Registro de Prior Art e Referências (Markdown Filesystem-First & Obsidian Git)

**Where**: `docs/REFERENCES.md`
**Depends on**: T1
**Tests**: none
**Gate**: formatação Markdown consistente e URLs verificadas

### Phase 2: Nomenclatura Cérebro e Backend Go

### T3: Nomenclatura "Cérebro (Obsidian)" e Imutabilidade no Backend Go

**Where**: `internal/mcp/writer_handlers.go`
**Depends on**: T2
**Tests**: `internal/mcp/writer_handlers_test.go`
**Gate**: `go test -count=1 ./internal/mcp/... && go build -v -o bin/mem.exe ./cmd/mem` (inclui labels em `cmd/mem/main.go`)

### Phase 3: Autenticação de Configurações e Shell Frontend

### T4: Store de Autenticação e Configurações Sensíveis

**Where**: `viewer/src/store/auth-store.ts`
**Depends on**: T3
**Tests**: `viewer/src/store/viewer-store.test.ts`
**Gate**: `npm --prefix viewer run typecheck`

### T5: Diálogo de Configurações com Validação de PIN

**Where**: `viewer/src/components/settings-dialog.tsx`
**Depends on**: T4
**Tests**: `viewer/e2e/app.spec.ts`
**Gate**: `npm --prefix viewer run typecheck && npm --prefix viewer run lint`

### T6: Integração no Layout Root e Sidebar

**Where**: `viewer/src/components/app-sidebar.tsx`
**Depends on**: T5
**Tests**: `viewer/e2e/app.spec.ts`
**Gate**: `npm --prefix viewer run typecheck` (inclui `viewer/src/routes/__root.tsx` e `viewer/src/store/viewer-store.ts`)

### Phase 4: Editor de Notas Markdown (Split View & Toolbar)

### T7: Rota de Notas com Split View, Toolbar e Nova Nota

**Where**: `viewer/src/routes/notes.tsx`
**Depends on**: T6
**Tests**: `viewer/src/lib/wikilinks.test.ts`
**Gate**: `npm --prefix viewer run typecheck && npm --prefix viewer run lint && npm --prefix viewer run build`

### T8: Atualização de Nomenclatura na Rota de Grafo

**Where**: `viewer/src/routes/graph.tsx`
**Depends on**: T7
**Tests**: `viewer/src/store/viewer-store.test.ts`
**Gate**: `npm --prefix viewer run typecheck && npm --prefix viewer run test`

### Phase 5: Testes E2E e Quality Gates Finais

### T9: Suíte de Testes E2E (Playwright)

**Where**: `viewer/e2e/app.spec.ts`
**Depends on**: T8
**Tests**: `viewer/e2e/app.spec.ts`
**Gate**: `npm --prefix viewer run test:e2e`

### T10: Verificação de Orçamento de Bundle e Quality Gate Completo

**Where**: `viewer/package.json`
**Depends on**: T9
**Tests**: `viewer/src/lib/mcp-client.test.ts`
**Gate**: `go test -count=1 ./... && npm --prefix viewer run typecheck && npm --prefix viewer run test && npm --prefix viewer run lint && npm --prefix viewer run build`

---

### Phase 6: Correções da Auditoria Independente e ADR-073 (Fixes F1–F4)

### T11: Schema e Store `note_proposals` em SQLite

**Where**: `internal/db/proposals.go`
**Depends on**: T3
**Tests**: `internal/db/proposals_test.go`
**Gate**: `go test -count=1 ./internal/db/...`
**Done when**: Tabela `note_proposals` criada em `internal/db/schema.go` (`Schema` e `FallbackSchema`, ADR-073) com helpers `InsertProposal` e `ListProposals` em `internal/db/proposals.go` validando `target_files` POSIX relativos.

### T12: Schema e Store `note_proposals` em PostgreSQL (`repo_central`)

**Where**: `internal/store/proposals.go`
**Depends on**: T11
**Tests**: `internal/store/postgres_integration_test.go`
**Gate**: `go test -count=1 ./internal/store/...`
**Done when**: Tabela `note_proposals` criada em `internal/store/postgres.go` (escopo `repo_central`) com helpers `InsertProposal` e `ListProposals` em `internal/store/proposals.go` e normalização POSIX relativa de `target_files`.

### T13: Persistência de Propostas no Servidor MCP e Endpoint HTTP `/api/cortex/proposals`

**Where**: `internal/mcp/server.go`
**Depends on**: T12
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`
**Done when**: `Server.AddProposal` e `Server.ListProposals` (`internal/mcp/server.go`) leem/gravam via SQLite/PostgreSQL quando configurados e `internal/mcp/http_server.go` expõe `/api/cortex/proposals` com `target_files` persistidas entre reinícios.

### T14: Guardas ADR-069 de Imutabilidade para `repository=""`, `append` e `compile`

**Where**: `internal/mcp/writer_handlers.go`
**Depends on**: T13
**Tests**: `internal/mcp/writer_handlers_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`
**Done when**: `isCodeRepositoryTarget("")` rejeita escrita direta quando o vault alvo não é explicitamente `repo_central`/`central`; paths absolutos em `target_files` são normalizados ou rejeitados; `memory_append_section`, `memory_compile_note`, arquivo existente (`overwrite: true`) e `repository: ""` têm asserções discriminantes em `internal/mcp/cortex_handlers_test.go` e `writer_handlers_test.go` (Mutante M2 eliminado).

### T15: Caminhos POSIX Relativos no Compiler e Atomic Writer

**Where**: `internal/compiler/note.go`
**Depends on**: T3
**Tests**: `internal/compiler/sync_test.go`
**Gate**: `go test -count=1 ./internal/compiler/...`
**Done when**: `WriteAtomicNoteWithWriter` (`internal/compiler/note.go`), `AppendAndSyncSectionWithRevision` (`internal/compiler/compile.go`) e `SyncEngine` (`internal/compiler/sync.go`) gravam estritamente caminhos POSIX relativos em `documents(id, path)` e `event_log`, mantendo resolução física via `vaultRoot`.

### T16: Caminhos POSIX Relativos nos Indexadores CLI/Watcher, Migração e `cerebro_path` no MCP

**Where**: `internal/watcher/indexer.go`
**Depends on**: T15
**Tests**: `internal/watcher/index_identity_test.go`
**Gate**: `go test -count=1 ./internal/watcher/... ./cmd/mem/...`
**Done when**: `runIndexSQLite`/`runIndexPostgres` (`cmd/mem/main.go`) e `watcher/indexer.go` persistem estritamente `filepath.ToSlash(relPath)` em `documents(id, path)`; linhas legadas absolutas são migradas/removidas na reindexação/`doctor --fix`; MCP (`internal/mcp/server.go` e `cmd/mem/main.go`) configura `cerebro_path` (`--cerebro-path` / `central_vault.path`); teste dedicado em `cmd/mem/index_paths_test.go` proíbe paths absolutos do SO no banco.

### T17: Nomenclatura Canônica Cérebro Central / Repositório Local na CLI

**Where**: `cmd/mem/setup.go`
**Depends on**: T3
**Tests**: `cmd/mem/setup_test.go`
**Gate**: `go test -count=1 ./cmd/mem/...`
**Done when**: Todas as mensagens e flags CLI em `cmd/mem/setup.go`, `cmd/mem/status.go` e `cmd/mem/main.go` substituem `"Cofre Central"` por `"Cérebro Central"`.

### T18: Nomenclatura Canônica Cérebro Central no Federation e Graphview

**Where**: `internal/federation/bootstrap.go`
**Depends on**: T17
**Tests**: `internal/federation/resolver_test.go`
**Gate**: `go test -count=1 ./internal/graphview/... ./internal/federation/...`
**Done when**: Templates e títulos em `internal/graphview/builder.go`, `internal/federation/bootstrap.go` e `internal/federation/resolver.go` substituem `"Cofre Central"` por `"Cérebro Central"` / `"Cérebro (Obsidian)"`.

### T19: Autenticação PIN Blindada e Cobertura Unitária (`auth-store` e `settings-dialog`)

**Where**: `viewer/src/store/auth-store.ts`
**Depends on**: T4, T5
**Tests**: `viewer/src/store/auth-store.test.ts`
**Gate**: `npm --prefix viewer run typecheck && npm --prefix viewer run test && npm --prefix viewer run lint`
**Done when**: `login` rejeita PIN vazio (`currentPin !== ""`); botão de bloqueio em `viewer/src/components/settings-dialog.tsx` exibe `"Bloquear e Sair"`; suíte Vitest (`auth-store.test.ts` e `settings-dialog.test.tsx`) valida PIN correto/errado, alteração de PIN, `updateSettings` e logout (Mutante M4 eliminado).

### T20: Editor Markdown Sem "FrankMD", Toolbar Completa, Validação de Path e Switcher no `CortexTopBar`

**Where**: `viewer/src/routes/notes.tsx`
**Depends on**: T7, T18
**Tests**: `viewer/src/routes/notes.test.tsx`
**Gate**: `npm --prefix viewer run typecheck && npm --prefix viewer run test && npm --prefix viewer run build`
**Done when**: Toolbar `/notes` contém H1, H2, H3, Bold, Italic, Strikethrough, Bullet List, Task List, Code, Braces, Blockquote, Callout e `[[Wikilink]]`; zero ocorrências de `"FrankMD"` ou `"Cofre Central"` (`schemas.test.ts`); `viewer/src/routes/graph.tsx` exibe `"Repositório Local"`; modal `"Nova Nota"` rejeita path absoluto/`..`; `viewer/src/components/cortex-topbar.tsx` expõe switcher `"Cérebro (Obsidian)"` vs `"Repositório Local"`, arquivo morto `app-sidebar.tsx` é removido e bundle fica `<= 163.840` B gzip-9.

### T21: Expansão E2E Playwright (PIN, Editor Markdown, Toolbar, Propostas e Escopo Grafo) e Gate Bundle 160 kB

**Where**: `viewer/e2e/app.spec.ts`
**Depends on**: T19, T20
**Tests**: `viewer/e2e/app.spec.ts`
**Gate**: `npm --prefix viewer run test:e2e && gzip -9 viewer/dist/assets/*.js <= 163840`
**Done when**: E2E valida fluxo PIN completo (`SettingsDialog` erro/login/`"Bloquear e Sair"`), `/notes` (`"Leitura"`/`"Split"`/`"Editor"`, toolbar, `Ctrl+S`/Salvar, banner `"Proposta de Alteração (ADR-069)"`, modal `"Nova Nota"` com path relativo) e alternância `central` vs `repo` no switcher e `/graph`, mantendo bundle total `gzip -9 <= 163.840` B.

---

### Phase 6: Correções da Auditoria Independente e ADR-073 (Fixes F1–F4)

### T11: Persistência SQLite/PostgreSQL de `note_proposals` com `target_files` Relativos

**Where**: `internal/db/schema.go`, `internal/db/proposals.go`, `internal/store/postgres.go`, `internal/store/proposals.go`, `internal/mcp/server.go`, `internal/mcp/writer_handlers.go`
**Depends on**: T3
**Tests**: `internal/mcp/cortex_handlers_test.go`, `internal/db/proposals_test.go`, `internal/store/postgres_integration_test.go`
**Gate**: `go test -count=1 ./internal/db/... ./internal/store/... ./internal/mcp/...`
**Done when**: Tabela `note_proposals` criada em SQLite e PostgreSQL (`repo_central`, ADR-073); `Server.AddProposal`/`ListProposals` persistem e leem do DB; `NoteProposal` expõe `target_files` (caminhos POSIX relativos normalizados); endpoint HTTP/tool retorna propostas persistidas entre reinícios.

### T12: Guardas ADR-069 de Imutabilidade para `repository=""`, `append` e `compile`
- **Status**: `[ ]` Pendente
- **Files**: `internal/mcp/writer_handlers.go`, `internal/mcp/cortex_handlers_test.go`, `internal/mcp/writer_handlers_test.go`
- **Tests**: `internal/mcp/cortex_handlers_test.go`, `internal/mcp/writer_handlers_test.go`
- **Depends on**: T11
- **Escopo**: Rejeitar escrita direta em repositórios de código mesmo quando `repository == ""` (default-deny quando `defaultVaultRoot` ou workspace não for `repo_central`/`central`), garantir normalização/rejeição de paths absolutos em `target_files` e adicionar testes discriminantes para `memory_append_section`, `memory_compile_note`, arquivo existente com `overwrite: true` e `repository: ""` (eliminando Mutante M2).

### T13: Caminhos POSIX Estritamente Relativos em `documents(id, path)` e `cerebro_path` no MCP
- **Status**: `[ ]` Pendente
- **Files**: `internal/compiler/note.go`, `internal/compiler/compile.go`, `internal/compiler/sync.go`, `internal/compiler/sync_test.go`, `internal/watcher/indexer.go`, `internal/watcher/index_identity_test.go`, `cmd/mem/main.go`, `cmd/mem/index_paths_test.go`, `internal/mcp/server.go`
- **Tests**: `internal/watcher/index_identity_test.go`, `internal/compiler/sync_test.go`, `cmd/mem/index_paths_test.go`
- **Depends on**: T3
- **Escopo**: Normalizar `documents(id, path)` para caminho POSIX relativo à raiz do repositório (`filepath.ToSlash(relPath)`) em `runIndexSQLite`, `runIndexPostgres`, `SyncEngine`, `WriteAtomicNoteWithWriter`, `AppendAndSyncSectionWithRevision` e `watcher/indexer.go`; migrar/limpar IDs absolutos legados durante indexação e `doctor --fix`; adicionar suporte e wiring de `cerebro_path` (`central_vault.path` / flag `--cerebro-path`) no servidor MCP e asseverar ausência de paths absolutos do SO no banco.

### T14: Nomenclatura Canônica Cérebro Central / Repositório Local (Go, CLI e Viewer)
- **Status**: `[ ]` Pendente
- **Files**: `cmd/mem/main.go`, `cmd/mem/setup.go`, `cmd/mem/status.go`, `internal/graphview/builder.go`, `internal/federation/bootstrap.go`, `internal/federation/resolver.go`, `viewer/src/routes/graph.tsx`, `viewer/src/lib/schemas.test.ts`
- **Tests**: `cmd/mem/setup_test.go`, `cmd/mem/status_test.go`, `viewer/src/lib/schemas.test.ts`
- **Depends on**: T3
- **Escopo**: Substituir ocorrências residuais de `"Cofre Central"` por `"Cérebro Central"` / `"Cérebro (Obsidian)"` na CLI, `setup`, `status`, `graphview`, `federation` e fixtures de teste, e atualizar o seletor de escopo em `viewer/src/routes/graph.tsx` para `"Repositório Local"`.

### T15: Autenticação PIN Blindada e Cobertura Unitária (`auth-store` e `settings-dialog`)
- **Status**: `[ ]` Pendente
- **Files**: `viewer/src/store/auth-store.ts`, `viewer/src/store/auth-store.test.ts`, `viewer/src/components/settings-dialog.tsx`
- **Tests**: `viewer/src/store/auth-store.test.ts`, `viewer/src/components/settings-dialog.test.tsx`
- **Depends on**: T4, T5
- **Escopo**: Impedir login com PIN vazio (`pin === currentPin && currentPin !== ""`), renomear botão de saída em `settings-dialog.tsx` para `"Bloquear e Sair"` e implementar testes Vitest completos cobrindo PIN válido/inválido, alteração de PIN, `updateSettings` e fluxo de bloqueio (eliminando Mutante M4).

### T16: Toolbar Completa do Editor Markdown (`/notes`), Validação de Path e Switcher no `CortexTopBar`
- **Status**: `[ ]` Pendente
- **Files**: `viewer/src/routes/notes.tsx`, `viewer/src/components/cortex-topbar.tsx`, `viewer/src/components/app-sidebar.tsx`
- **Tests**: `viewer/src/components/cortex-topbar.test.tsx`, `viewer/e2e/app.spec.ts`
- **Depends on**: T7, T14
- **Escopo**: Adicionar os botões H1, Bullet List, Task List e Blockquote na toolbar de `/notes`, remover qualquer uso do nome `"FrankMD"`, validar caminho relativo estrito no modal `"Nova Nota"` (rejeitando paths absolutos ou `..`), expor switcher de escopo/repositório (`Cérebro (Obsidian)` vs `Repositório Local`) no `CortexTopBar` e remover o arquivo morto `app-sidebar.tsx` (ADR-071).

### T17: Expansão E2E Playwright (PIN, Editor Markdown, Toolbar, Propostas e Escopo Grafo) e Gate Bundle 160 kB
- **Status**: `[ ]` Pendente
- **Files**: `viewer/e2e/app.spec.ts`
- **Tests**: `viewer/e2e/app.spec.ts`
- **Depends on**: T15, T16
- **Escopo**: Cobrir no Playwright fluxo completo de PIN no `SettingsDialog` (erro/login/`"Bloquear e Sair"`), modos `"Leitura"`/`"Split"`/`"Editor"`, botões da toolbar e `Ctrl+S`/Salvar, banner `"Proposta de Alteração (ADR-069)"`, modal `"Nova Nota"` e troca `central` vs `repo`, garantindo `gzip -9` <= 163.840 bytes.
