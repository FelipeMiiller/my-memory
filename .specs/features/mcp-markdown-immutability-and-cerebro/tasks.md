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
| Editor FrankMD & Split View | unit | `viewer/src/lib/wikilinks.test.ts` | Concluído |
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

### Phase 4: Editor de Notas FrankMD-Style

```text
T7 -> T8
```

### Phase 5: Testes E2E e Quality Gates Finais

```text
T9 -> T10
```

---

## Task Breakdown

### Phase 1: Governança, Regras Canônicas e ADR-069

### T1: Registro do ADR-069 e Regras Canônicas

**Where**: `docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md`
**Depends on**: none
**Tests**: none
**Gate**: `mem doctor` / encoding UTF-8 sem BOM e links válidos (também atualiza `AGENTS.md` e `.agents/rules/repo-relative-paths-and-mcp-immutability.md`)

### T2: Registro de Prior Art e Referências (FrankMD & Obsidian Git)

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

### Phase 4: Editor de Notas FrankMD-Style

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
