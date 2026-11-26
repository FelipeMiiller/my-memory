# mcp-markdown-immutability-and-cerebro Validation

## Validation: FAIL

**Verdict**: FAIL
**Date**: 2026-11-26
**Spec**: `.specs/features/mcp-markdown-immutability-and-cerebro/spec.md`
**Diff range**: `b89bf4b..HEAD` + uncommitted working tree
**Verifier**: independent sub-agent (author != verifier)

---

## Task Completion

| Task | Status | Notes |
| ---- | ------ | ----- |
| T1 | ✅ Done | ADR-069 (`docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md`), `AGENTS.md`, `.agents/rules/repo-relative-paths-and-mcp-immutability.md` criados. |
| T2 | ✅ Done | Prior art FrankMD & Obsidian Git adicionados em `docs/REFERENCES.md:121-143`, `281-283`. |
| T3 | ⚠️ Partial | `isCodeRepositoryTarget` bloqueia escrita em `internal/mcp/writer_handlers.go:36-70`, porém só `memory_write_note` tem teste em `cortex_handlers_test.go:354`, propostas ficam só em memória (`server.go:72,190`), não persistem no PostgreSQL, e `repo == ""` ainda escreve no disco (`cmd/mem/main.go:3172`). |
| T4 | ⚠️ Partial | `viewer/src/store/auth-store.ts:1-93` implementado, mas sem nenhum teste unitário (`viewer/src/store/` só possui `viewer-store.test.ts`). |
| T5 | ⚠️ Partial | `viewer/src/components/settings-dialog.tsx:1-310` implementado (botão de saída nomeado `"Bloquear"` em `:177`, spec exige `"Bloquear e Sair"`), porém sem testes de fluxo PIN/erro/formulário/bloqueio (E2E apenas abre e fecha o modal). |
| T6 | ⚠️ Partial | `viewer/src/components/app-sidebar.tsx` não é montado em `viewer/src/routes/__root.tsx:58-72` (substituído por `CortexTopBar`), deixando o switcher de repositório fora da UI. |
| T7 | ⚠️ Partial | `viewer/src/routes/notes.tsx` implementa Leitura/Split/Editor, preview com `wikilinks.ts`, `Ctrl+S`/`Salvar`, e modal `Nova Nota`, mas faltam botões exigidos na spec (H1, Bullet List, Task List, Blockquote) e faltam testes para toolbar, save, modal, toggle e banner de proposta. |
| T8 | ⚠️ Partial | `viewer/src/routes/graph.tsx:124-125` usa `"Cérebro (Obsidian)"` e `"Repositório (Código)"` (spec P5 AC2 pede `"Repositório Local"`); testes E2E de alternância `central`/`repo` foram removidos na reescrita de `viewer/e2e/app.spec.ts`. |
| T9 | ⚠️ Partial | `viewer/e2e/app.spec.ts` roda 6 testes da extensão MV3, mas não cobre PIN auth (P4), toggles/toolbar/save/modal/proposta de `/notes` (P1 AC4, P3) nem escopo `central` vs `repo` em `/graph` (P5 AC2). |
| T10 | ⚠️ Partial | Build + bundle gzip-9 passam (`163.222` B <= `163.840` B), mas `internal/mcp` e `viewer` não validam todos os ACs da spec. |

---

## Spec-Anchored Acceptance Criteria

| Criterion (WHEN X THEN Y) | Spec-defined outcome | `file:line` + assertion | Result |
| ------------------------- | -------------------- | ----------------------- | ------ |
| **P1 AC1**: WHEN write via MCP targets existing repo `.md`, SHALL NOT overwrite physical file on disk | Bloquear escrita direta em disco nas tools de escrita MCP para repositórios de código; provado por teste em todas as tools de escrita | `internal/mcp/cortex_handlers_test.go:378-380` - `if _, statErr := os.Stat(filepath.Join(tempVault, "README.md")); !os.IsNotExist(statErr)` (cobre **apenas** `memory_write_note` com `repository: "repo_abc123"` em temp dir vazio; `memory_append_section`, `memory_compile_note`, arquivo pré-existente com `overwrite: true`, e o caso default `repository: ""` com `defaultVaultRoot="."` em `writer_handlers.go:38` / `cmd/mem/main.go:3172` não são cobertos — Mutante M2 sobreviveu) | ❌ GAP |
| **P1 AC2**: WHEN change to repo `.md` is proposed via MCP, SHALL create a proposal note in PostgreSQL (`repo_central` / Cérebro) | Proposta persistida no PostgreSQL no escopo `repo_central` | `internal/mcp/server.go:72,190-203` armazena `proposals []NoteProposal` apenas em slice na RAM; `internal/mcp/cortex_handlers_test.go:381-383` só checa slice em memória `srv.Proposals()`. Nenhuma escrita no `PostgresStore` (`internal/store/postgres.go`) | ❌ GAP |
| **P1 AC3**: WHERE a proposal note is generated, SHALL include targeted repo file paths in repository-relative format (`target_files: ["docs/adr/001-sqlite.md"]`) | Campo `target_files` (ou caminhos validados estritamente relativos ao repositório) na proposta | `internal/mcp/writer_handlers.go:21,48` grava string singular `TargetPath: targetPath` sem validar/normalizar caminhos absolutos; `internal/mcp/cortex_handlers_test.go:382` verifica apenas `Repository` e `Status`, sem asserção sobre `TargetPath` / `target_files` | ❌ GAP |
| **P1 AC4**: WHERE a proposal note is rendered in viewer frontend, SHALL display explicit visual banner requiring human review | Banner visual explícito ao renderizar nota de proposta em `/notes` (`viewer/src/routes/notes.tsx:601-611`) | Sem evidência de teste (`viewer/e2e/app.spec.ts:101` testa apenas `"Proposta de Memória — ADR-069"` no chat `/cortex` em `cortex-assistant.tsx:907`, não o banner `"Proposta de Alteração (ADR-069)"` em `/notes`) | ❌ GAP |
| **P2 AC1**: WHERE any file path is indexed, linked, or returned by MCP/CLI, SHALL persist and expose paths strictly relative to repo root | Paths persistidos e expostos estritamente relativos à raiz do repositório | `cmd/mem/main.go:1870,1913,2137,2180`, `internal/compiler/sync.go:93`, `internal/watcher/indexer.go:46,99,209,256` persistem `path` absoluto quando `rootDir` / `AbsPath` é absoluto; `internal/watcher/index_identity_test.go:78` asserta `docB` absoluto como `documents.id` | ❌ GAP |
| **P2 AC2**: SHALL NOT store or persist absolute OS drive paths (`D:\...` or `C:\...`) in SQLite or PostgreSQL tables | Nenhuma tabela SQLite/PostgreSQL persiste paths com drive/raiz absoluta do SO | `internal/compiler/note.go:331-332` passa `absPath` ao `writer.Writer`; `internal/watcher/indexer.go:99,256` persiste `filePath` (`AbsPath` vindo de `compiler/sync.go:93`) em `documents(id, path)`. Sem teste bloqueando paths absolutos no banco | ❌ GAP |
| **P2 AC3**: WHEN MCP server is initialized, SHALL accept only `cerebro_path` and resolve relative paths via `filepath.Join(cerebroPath, relPath)` | Inicialização MCP via `cerebro_path` único e resolução dinâmica `filepath.Join(cerebroPath, relPath)` | `cerebro_path` inexiste em `cmd/` e `internal/`; `cmd/mem/main.go:3172,3436` passa `"."` como `defaultVaultRoot`, `config.go:24` usa `CentralVault.Path` (`central_vault.path`), e `writer_handlers.go:96,124` ainda aceita `vault_root` arbitrário | ❌ GAP |
| **P3 AC1**: WHEN navigating to `/notes`, SHALL provide view mode toggle between "Leitura", "Split", and "Editor" | Alternância funcional entre modos `"Leitura"`, `"Split"` e `"Editor"` (`notes.tsx:640-660`) | Sem evidência de teste (`viewer/e2e/app.spec.ts:200-235` não clica nem verifica os botões `"Leitura"`, `"Split"` ou `"Editor"`) | ❌ GAP |
| **P3 AC2**: WHILE typing in textarea in "Split" mode, SHALL render live preview simultaneously with preprocessed clickable `[[wikilinks]]` | Preview ao vivo durante digitação com `[[wikilinks]]` clicáveis | Parcial: `viewer/src/lib/wikilinks.test.ts:90-94` - `expect(preprocessWikilinks(testCase.entrada)).toBe(testCase.esperado)` cobre pré-processamento unitário, mas nenhum teste verifica a atualização simultânea do preview no DOM ao digitar em `/notes` (`viewer/e2e/app.spec.ts:219-220` só preenche se YAML faltar) | ❌ GAP |
| **P3 AC3**: WHERE user clicks toolbar buttons (Bold, Italic, H1, H2, Bullet List, Task List, Blockquote, Wikilink, Callout, Code Block), SHALL insert Markdown at cursor | Todos os 10 botões listados na spec inserem sintaxe no cursor sem reload | `viewer/src/routes/notes.tsx:678-765` **omite** H1, Bullet List, Task List e Blockquote; e `viewer/e2e/app.spec.ts:227` só checa `toBeVisible()` do botão `[[Wikilink]]` sem testar inserção de nenhum botão | ❌ GAP |
| **P3 AC4**: WHEN user presses `Ctrl+S` / `Cmd+S` or clicks "Salvar", SHALL invoke `memory_write_note` and refresh TanStack Query cache | Atalho `Ctrl+S`/`Cmd+S` ou `"Salvar"` chama `memory_write_note` e invalida cache | Implementado em `viewer/src/routes/notes.tsx:279-323` e `viewer/src/lib/queries.ts:298-324`, porém **zero testes** exercitam `Ctrl+S`, `"Salvar"` ou invalidação de cache | ❌ GAP |
| **P3 AC5**: WHEN user clicks "Nova Nota", SHALL open modal for relative path, title, category (`resource`, `memory`, `skill`), and tags | Modal cria nota com path relativo, título, categoria e tags | `viewer/e2e/app.spec.ts:204-205` apenas verifica `expect(novaNotaBtn).toBeVisible()`; não abre o modal, não testa campos nem validação de path relativo nem criação | ❌ GAP |
| **P4 AC1**: WHEN user opens "Configurações" dialog, SHALL require administrative PIN before revealing sensitive settings | Campos sensíveis ocultos até autenticação por PIN | `viewer/e2e/app.spec.ts:280-283` só verifica `expect(page.getByText("Configurações do Cérebro")).toBeVisible()` e fecha; não valida que campos sensíveis estão ocultos nem fluxo de PIN | ❌ GAP |
| **P4 AC2**: IF entered PIN does not match master PIN, SHALL display error message and keep fields hidden | Mensagem de erro exibida e campos mantidos ocultos | `settings-dialog.tsx:131-136` implementa `pinError`, mas **zero testes** cobrem PIN inválido (Mutante M4 em `auth-store.ts:59` sobreviveu) | ❌ GAP |
| **P4 AC3**: WHEN authenticated with correct PIN, SHALL display form for GitHub repo URL, PAT, branch, auto-sync, and PIN change | Formulário completo visível e salvável após PIN válido | `settings-dialog.tsx:154-305` implementa o form, mas **zero testes** autenticam e verificam os campos | ❌ GAP |
| **P4 AC4**: WHEN user clicks "Bloquear e Sair", SHALL clear authentication session immediately | Botão `"Bloquear e Sair"` limpa `isAuthenticated` imediatamente | `viewer/src/components/settings-dialog.tsx:177` rotula o botão como `"Bloquear"` (desvio de rótulo vs `"Bloquear e Sair"`) e **zero testes** cobrem `logout()` | ❌ GAP |
| **P5 AC1**: SHALL display "Cérebro (Obsidian)" and "Cérebro Central" across Go backend, CLI, MCP tools, and React frontend in place of "Cofre Central" | Substituição completa de `"Cofre Central"` por `"Cérebro (Obsidian)"` e `"Cérebro Central"` | `"Cofre Central"` permanece em `cmd/mem/main.go:951`, `cmd/mem/setup.go:26,70,171,175,178,213,256,260`, `cmd/mem/status.go:118`, `internal/graphview/builder.go:373`, `internal/federation/bootstrap.go:247,346`, `viewer/src/lib/schemas.test.ts:432`; `"Cérebro Central"` tem 0 ocorrências no código, e não há teste cobrindo os rótulos | ❌ GAP |
| **P5 AC2**: WHERE repo scopes are listed in viewer sidebar or graph routes, SHALL categorize under "Cérebro (Obsidian)" (`central`) and "Repositório Local" (`repo`) | Escopos `"Cérebro (Obsidian)"` (`central`) e `"Repositório Local"` (`repo`) listados e testados na sidebar e `/graph` | `AppSidebar` (`viewer/src/components/app-sidebar.tsx:37`) não está montada em `__root.tsx`; `/graph` (`viewer/src/routes/graph.tsx:125`) exibe `"Repositório (Código)"` em vez de `"Repositório Local"`; e testes de escopo em `app.spec.ts` foram removidos | ❌ GAP |

**Status**: ❌ Gaps present (18/18 ACs with coverage, precision, or implementation gaps)

---

## Discrimination Sensor

Worktree isolada usada para injeção de falhas: `$env:TEMP\wt-cerebro` (com arquivos modificados de `viewer/` copiados e `viewer/node_modules` via junction).

- **Pre-sensor baseline (`git status --porcelain`)**: 116 linhas
- **Post-cleanup check (`git status --porcelain`)**: idêntico ao baseline (116 linhas — `ISOLATION VERIFIED`)

| Mutation | `file:line` | Description | Killed? |
| -------- | ----------- | ----------- | ------- |
| M1 | `internal/mcp/writer_handlers.go:41` | `isCodeRepositoryTarget`: `return true` → `return false` (desabilita bloqueio de escrita direta) | ✅ Killed (`TestWriterHandlers_ADR069_Immutability`, exit 1) |
| M2 | `internal/mcp/writer_handlers.go:245` | `NewMemoryAppendSectionHandlerWithProposals`: `if isCodeRepositoryTarget(...)` → `if false && isCodeRepositoryTarget(...)` | ❌ Survived (exit 0 — `memory_append_section` não tem teste de imutabilidade ADR-069) |
| M3 | `internal/mcp/writer_handlers.go:53` | `recordCodeRepoProposal`: `Status: "pending_review"` → `Status: "approved"` | ✅ Killed (`TestWriterHandlers_ADR069_Immutability`, exit 1) |
| M4 | `viewer/src/store/auth-store.ts:59` | `login(pin)`: `if (pin === currentPin \|\| currentPin === "")` → `if (true)` (bypass total de PIN) | ❌ Survived (exit 0 — zero testes unitários cobrindo `auth-store.ts`) |
| M5 | `viewer/src/lib/wikilinks.ts:299` | `preprocessBody`: `if (isMasked(mask, start, end)) continue` → `if (false && ...)` | ✅ Killed (`viewer/src/lib/wikilinks.test.ts` — 4 falhas, exit 1) |
| M6 | `viewer/src/store/viewer-store.ts:72` | `setActiveScope`: `? "repo_central"` → `? "cofre_central"` | ✅ Killed (`viewer/src/store/viewer-store.test.ts` — 1 falha, exit 1) |

**Sensor depth**: P0-full (6 targeted behavior-level mutations across immutability, auth, wikilinks, and store)
**Result**: 4/6 killed, 2 survived (`M2`, `M4`) - FAIL ❌

---

## Code Quality

| Principle | Status | Notes |
| --------- | ------ | ----- |
| Minimum code | ⚠️ | `viewer/src/components/app-sidebar.tsx` tornou-se código morto (não importado em `__root.tsx` nem em nenhum outro arquivo). |
| Surgical changes | ⚠️ | Commit `29ff484` e working tree reestruturaram toda a navegação e removeram testes E2E preexistentes de sidebar e `/graph`. |
| No scope creep | ✅ | Itens fora de escopo de ADR-069 pertencem à feature irmã `chrome-extension-cortex-assistant` no mesmo batch. |
| Matches patterns | ✅ | Handlers MCP e hooks React Query seguem convenções do projeto (`gofmt`, `tsc --noEmit`, `eslint` limpos). |
| Spec-anchored outcome check | ❌ | Desvios em P1 (RAM vs Postgres, `target_files`), P2 (paths absolutos no índice, ausência de `cerebro_path`), P3 (botões faltantes na toolbar), P4 (`"Bloquear"` vs `"Bloquear e Sair"`), P5 (`"Cofre Central"` residual, `"Repositório (Código)"`). |
| Per-layer Coverage Expectation met | ❌ | Zero testes unitários para `auth-store.ts`, `settings-dialog.tsx`, `notes.tsx`; `writer_handlers` sem teste para `append`/`compile`/empty-repo; E2E não cobre P4 nem interações de `/notes` e `/graph`. |
| Every test maps to a spec requirement | ⚠️ | `viewer/src/lib/schemas.test.ts:432` ainda testa fixture legada `"Cofre Central (Obsidian)"`. |
| Documented guidelines followed (`AGENTS.md`) | ❌ | Regra 10 (proposta no Postgres) e Regra 11 (paths estritamente relativos) ainda não cumpridas no backend Go. |

---

## Edge Cases

- [ ] `repository` vazio (`""`) em `memory_write_note` / `memory_append_section` / `memory_compile_note` quando `defaultVaultRoot == "."` (`internal/mcp/writer_handlers.go:38`, `cmd/mem/main.go:3172`): **NOT handled** — permite sobrescrever `.md` na raiz do repositório.
- [ ] `memory_append_section` e `memory_compile_note` contra `repository: "repo_abc123"`: implementados em `writer_handlers.go:245,346`, **NOT tested** (M2 sobreviveu).
- [ ] Path traversal `../../evil.md`: **Handled** em `internal/mcp/writer_handlers_test.go:155-167` e `internal/compiler/note_test.go:182-189` (porém `SafeResolvePath` ainda aceita paths absolutos dentro do vault root).
- [ ] Entrada de path absoluto no modal "Nova Nota" (`viewer/src/routes/notes.tsx:356-361`): **NOT handled** — `newNotePath` aceita `C:\...` ou `../` sem validação no cliente.
- [ ] PIN incorreto / alteração de PIN / bloqueio (`viewer/src/store/auth-store.ts:57-77`): **NOT tested** (e `currentPin === ""` permite login irrestrito caso PIN seja limpo).

---

## Gate Check

- **Gate commands executados**:
  - `go test -count=1 ./internal/...` → exit 0 (todos os 25 pacotes `internal/...` passaram, incluindo `internal/mcp` com 209 passed, 0 failed, 0 skipped)
  - `go test -count=1 ./internal/mcp/... ./cmd/mem/...` → exit 0 (`internal/mcp` 4.779s; `cmd/mem` 129.926s; obs: com `-timeout 60s` `./cmd/mem` estourou o timeout em `TestCLI_MissingConfig_Exits2` devido ao `go build` dentro de `memBinary`, passando normalmente sem timeout artificial de 60s)
  - `go vet ./...` → exit 0
  - `go build -o $env:TEMP\mem_check.exe ./cmd/mem` → exit 0
  - `npm --prefix viewer run typecheck` → exit 0
  - `npm --prefix viewer run test` → exit 0 (`5` test files, `103 passed`, `0 failed`, `0 skipped`: `wikilinks.test.ts` 27, `viewer-store.test.ts` 9, `schemas.test.ts` 35, `code-view.test.ts` 21, `mcp-client.test.ts` 11)
  - `npm --prefix viewer run lint` → exit 0
  - `npm --prefix viewer run build` → exit 0 (`dist/assets/index-B6_ZTXVm.js`: `533.68 kB` bruto, `163.222 bytes` em `gzip -9` <= orçamento de `163.840 bytes`, margem de `618 bytes`)
  - Playwright E2E (executado pelo Coordinator contra `.\bin\mem.exe mcp --port 8080`, citado conforme escopo): `6 passed (12.2s)` em `viewer/e2e/app.spec.ts`
  - `python .agents/skills/spec-driven/scripts/validate_spec.py mcp-markdown-immutability-and-cerebro --strict` → exit 0 (0 errors, 0 warnings)
  - `python .agents/skills/spec-driven/scripts/validate_tasks.py mcp-markdown-immutability-and-cerebro` → exit 0 (0 errors, 2 warnings em T1/T2 `Tests: none`)
- **Test count delta**:
  - Adicionados: `TestWriterHandlers_ADR069_Immutability` (`internal/mcp/cortex_handlers_test.go:354-406`) + testes Cortex (`cortex_handlers_test.go`).
  - **Regressão de cobertura em E2E**: `viewer/e2e/app.spec.ts` teve testes anteriores de sidebar (listagem e troca de repositório `repo_central` vs `repo_e4c8f3b1a2d5`) e de `/graph` (`central` vs `repo` request/count separation) removidos na reescrita para Side Panel MV3 (`b89bf4b..HEAD`).

---

## Fix Plans

### Fix 1: Persistir propostas ADR-069 no PostgreSQL (`repo_central`), incluir `target_files` relativos e fechar gap de `repository=""` / `append` / `compile` (P1 AC1, P1 AC2, P1 AC3, M2)

- **Root cause**: `Server.AddProposal` (`internal/mcp/server.go:190`) guarda propostas apenas em memória; `NoteProposal` não valida paths relativos nem usa `target_files`; `isCodeRepositoryTarget("")` retorna `false` mesmo quando `defaultVaultRoot == "."`; e `TestWriterHandlers_ADR069_Immutability` não testa `memory_append_section`, `memory_compile_note` ou arquivo existente no disco.
- **What / Where**:
  1. Em `internal/mcp/writer_handlers.go` e `internal/mcp/server.go`: persistir a nota de proposta no PostgreSQL (escopo `repo_central`) com frontmatter contendo `target_files: [<relPath>]`, rejeitando ou normalizando paths absolutos do SO; bloquear escrita direta quando o alvo for o repositório de código mesmo com `repository == ""`.
  2. Em `internal/mcp/cortex_handlers_test.go`: adicionar casos para `memory_append_section`, `memory_compile_note`, arquivo pré-existente com `overwrite: true`, `repository: ""` em repo de código, e asserção estrita em `target_files` relativo e persistência no store.
- **Priority**: Blocker

### Fix 2: Garantir paths estritamente relativos no SQLite/PostgreSQL e configuração via `cerebro_path` no MCP (P2 AC1, P2 AC2, P2 AC3)

- **Root cause**: `runIndexPostgres` / `runIndexSQLite` (`cmd/mem/main.go:1851-1913,2118-2180`), `SyncEngine.SyncFile` (`internal/compiler/sync.go:93`) e `IndexSingleFile*` (`internal/watcher/indexer.go:46,99,209,256`) gravam o caminho absoluto do SO em `documents.id` e `documents.path`; `cerebro_path` não existe na inicialização do MCP (`cmd/mem/main.go:3172,3436` passa `"."`).
- **What / Where**: Normalizar `docID`/`path` com `filepath.Rel(rootDir, absPath)` + `filepath.ToSlash` em todo o pipeline de indexação/escrita e adicionar `cerebro_path` com resolução em runtime `filepath.Join(cerebroPath, relPath)` e testes garantindo ausência de paths absolutos (`C:\`, `D:\`, `/`) nas tabelas e retornos MCP.
- **Priority**: Blocker

### Fix 3: Implementar e testar PIN auth (`auth-store` + `settings-dialog`) e botões faltantes/banner/ações de `/notes` (P1 AC4, P3 AC1..AC5, P4 AC1..AC4, M4)

- **Root cause**: Nenhum teste unitário existe para `auth-store.ts`, `settings-dialog.tsx` ou `notes.tsx`; `settings-dialog.tsx:177` usa `"Bloquear"` em vez de `"Bloquear e Sair"`; e `notes.tsx:678-765` não possui os botões H1, Bullet List, Task List e Blockquote exigidos em P3 AC3.
- **What / Where**:
  1. Adicionar botões H1, Bullet List, Task List e Blockquote na toolbar de `viewer/src/routes/notes.tsx`, validar path relativo no modal `"Nova Nota"`, e renomear `"Bloquear"` → `"Bloquear e Sair"` em `viewer/src/components/settings-dialog.tsx:177` (além de remover a dica do PIN padrão ou ajustar conforme política de segurança).
  2. Criar `viewer/src/store/auth-store.test.ts` cobrindo PIN válido/inválido (matando M4), `setAdminPin`, `updateSettings` e `logout`.
  3. Expandir `viewer/e2e/app.spec.ts` (ou testes de componente Vitest) para testar: fluxo completo de PIN em `SettingsDialog` (bloqueado → PIN errado → erro → PIN certo → form visível → `"Bloquear e Sair"`), banner `"Proposta de Alteração (ADR-069)"` em `/notes`, toggle `"Leitura"`/`"Split"`/`"Editor"`, toolbar, `Ctrl+S`/`"Salvar"` e modal `"Nova Nota"`.
- **Priority**: Major

### Fix 4: Completar nomenclatura "Cérebro (Obsidian)" / "Cérebro Central" / "Repositório Local" e restaurar cobertura de escopo (P5 AC1, P5 AC2)

- **Root cause**: Rótulos `"Cofre Central"` persistem em `cmd/mem/main.go:951`, `cmd/mem/setup.go`, `cmd/mem/status.go:118`, `internal/graphview/builder.go:373`, `internal/federation/bootstrap.go:247,346` e `viewer/src/lib/schemas.test.ts:432`; `"Cérebro Central"` não aparece no código; `graph.tsx:125` mostra `"Repositório (Código)"` em vez de `"Repositório Local"`; e `AppSidebar` (`app-sidebar.tsx`) não está montada em `__root.tsx`.
- **What / Where**: Atualizar todos os rótulos Go/CLI/viewer para `"Cérebro (Obsidian)"`, `"Cérebro Central"` e `"Repositório Local"`, decidir/expor switcher de escopo/repositório em `CortexTopBar` ou montar `AppSidebar` conforme arquitetura vigente, e restaurar testes de escopo `central` vs `repo`.
- **Priority**: Major

---

## Requirement Traceability Update

Manter `spec.md` em `implementing` até resolução dos gaps acima (não promover para `verified`):

| Requirement | Previous Status | New Status |
| ----------- | --------------- | ---------- |
| REQ-01 | implementing | ❌ Needs Fix |
| REQ-02 | implementing | ❌ Needs Fix |
| REQ-03 | implementing | ❌ Needs Fix |
| REQ-04 | implementing | ❌ Needs Fix |
| REQ-05 | implementing | ❌ Needs Fix |

---

## Summary

**Overall**: ❌ Not Ready

**Spec-anchored check**: 0/18 ACs fully satisfied with spec-anchored test evidence (18 gaps across P1–P5)
**Sensor**: 4/6 mutations killed, 2 survived (`M2` in `writer_handlers.go:245`, `M4` in `auth-store.ts:59`)
**Gate**: `internal/...` 25/25 pkgs passed (`internal/mcp` 209 passed), `cmd/mem` passed (129.9s), `viewer` typecheck/test(103)/lint/build(163.222 B gzip-9) passed; Playwright E2E 6/6 passed (via Coordinator)

**What works**:
- `isCodeRepositoryTarget` bloqueia gravação direta em disco para `memory_write_note` quando `repository` explícito != `repo_central`/`central` (`cortex_handlers_test.go:354`).
- `preprocessWikilinks` (`wikilinks.ts`) tem suíte unitária fiel com 27 casos espelhando o parser Go (M5 morto).
- `useViewerStore` gerencia `activeRepoId` e `activeScope` (`viewer-store.test.ts:72`, M6 morto).
- Bundle de produção da viewer compila em `163.222` bytes gzip-9, dentro do orçamento de `163.840` bytes.

**Issues found**:
1. **P1 (Imutabilidade e Propostas)**: Propostas vivem só em RAM (`Server.proposals`), sem persistência no PostgreSQL (`repo_central`), sem `target_files` validado relativo, sem bloqueio para `repository=""` com `defaultVaultRoot="."`, sem teste para `append`/`compile` (M2 sobreviveu), e sem teste para o banner em `/notes`.
2. **P2 (Paths Relativos e `cerebro_path`)**: Indexadores Go (`cmd/mem/main.go`, `internal/compiler/sync.go`, `internal/watcher/indexer.go`) ainda gravam paths absolutos do SO no SQLite/PostgreSQL; `cerebro_path` não foi implementado.
3. **P4 (PIN Auth)**: Zero testes unitários ou E2E cobrem login/erro/form/bloqueio por PIN (M4 sobreviveu); rótulo do botão é `"Bloquear"` em vez de `"Bloquear e Sair"`.
4. **P3 (Editor FrankMD)**: Toolbar em `notes.tsx` não possui H1, Bullet List, Task List nem Blockquote; zero testes exercitam modos, toolbar, salvamento (`Ctrl+S`/`Salvar`) ou modal `"Nova Nota"`.
5. **P5 (Nomenclatura & Escopo)**: `"Cofre Central"` ainda aparece na CLI/backend/testes; `"Cérebro Central"` ausente; `AppSidebar` desmontada; `/graph` usa `"Repositório (Código)"` em vez de `"Repositório Local"`.

**Next steps**: Rotear Fix 1..Fix 4 para implementação, rodar gates Go + Vitest + E2E cobrindo os cenários faltantes, e re-despachar o Verifier independente.
