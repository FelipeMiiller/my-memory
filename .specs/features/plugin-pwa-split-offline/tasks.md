# Feature: plugin-pwa-split-offline — Tasks (Slice 1 — Separação)

> **Escopo desta execução:** Slice 1 da ADR-074 (superfície dupla, PWA instalável) + ADR-075 (anotação persistida no banco com vínculo opcional).
> **Slices 2–4** (autenticação, offline, sync do Drive) estão no roadmap da `spec.md` e **não** são executadas aqui.

## Test Coverage Matrix

| Layer | Test type | File | Status |
| :--- | :--- | :--- | :--- |
| Build / superfícies | build | `viewer/vite.config.ts` (assert de assets por superfície) | Concluído |
| Rotas por superfície | unit | `viewer/src/lib/surface.test.ts` | Concluído |
| Anotação — campo de vínculo | unit | `viewer/src/components/proposal-link-field.test.tsx` | Concluído |
| Anotação — contrato de escrita | unit | `viewer/src/lib/queries.test.tsx` | Concluído |
| Anotação — card de proposta | unit | `viewer/src/components/cortex-assistant.test.tsx` | Concluído |
| Anotação — órfãos *by-design* | unit | `internal/store/doctor_annotation_test.go` | Concluído |
| PWA — Content-Type do manifesto | unit/http | `internal/mcp/static_server_test.go` | Concluído |
| Frontend — regressão | unit | `viewer/src/**/*.test.ts(x)` (suíte existente) | Concluído |

---

## Gate Check Commands

```bash
# 1. Gate Backend Go (doctor + static server)
go test -count=1 ./internal/store/... ./internal/mcp/...
go build -v -o bin/mem.exe ./cmd/mem
gofmt -l .

# 2. Gate Frontend (viewer/) — typecheck, testes e os DOIS bundles
cd viewer
npm run typecheck
npm run test
npm run build:pwa
npm run build:plugin
```

---

## Execution Plan

### Phase 1: Contrato de superfície (build + rotas)

```
T1 -> T2
T1 -> T3
T1 -> T3b
T2 -> T4
T3 -> T4
T3b -> T4
```

### Phase 2: Anotação (ADR-075)

```
T1 -> T5
T5 -> T6
T4 -> T7
T6 -> T7
```

### Phase 3: PWA instalável e quality gate

```
T4 -> T8
T7 -> T9
T7 -> T10
T8 -> T10
T9 -> T10
```

---

## Task Breakdown

### T1: Flag de superfície `VITE_SURFACE` e resolução de assets por build

- [x] T1

**Where**: `viewer/vite.config.ts`
**Depends on**: none
**Tests**: `viewer/src/lib/surface.test.ts`
**Gate**: `npm --prefix viewer run build:pwa && npm --prefix viewer run build:plugin`

### T2: Árvore de rotas do plugin (`src/plugin-routes/`)

- [x] T2

**Where**: `viewer/src/plugin-routes/`
**Depends on**: T1
**Tests**: `viewer/src/lib/surface.test.ts`
**Gate**: `npm --prefix viewer run build:plugin`

### T3: Topbar do plugin (`plugin-topbar.tsx`) próprio

- [x] T3

**Where**: `viewer/src/components/plugin-topbar.tsx`
**Depends on**: T1
**Tests**: `viewer/src/components/cortex-topbar.test.tsx`
**Gate**: `npm --prefix viewer run test`

### T3b: Shell da PWA e pieces compartilhados (`app-shell.tsx` → `app-providers.tsx`)

- [x] T3b

**Where**: `viewer/src/components/app-providers.tsx`
**Depends on**: T1
**Tests**: `viewer/src/components/cortex-topbar.test.tsx`
**Gate**: `npm --prefix viewer run test`

### T4: Shell próprio do plugin e redirecionamento da raiz para `/cortex`

- [x] T4

**Where**: `viewer/src/plugin-routes/__root.tsx`
**Depends on**: T2, T3, T3b
**Tests**: `viewer/src/lib/surface.test.ts`
**Gate**: `npm --prefix viewer run typecheck`

### T5: `relations` no contrato de escrita da nota

- [x] T5

**Where**: `viewer/src/lib/queries.ts`
**Depends on**: T1
**Tests**: `viewer/src/lib/queries.test.tsx`
**Gate**: `npm --prefix viewer run test`

### T6: Campo "vincular a um documento" no card de proposta

- [x] T6

**Where**: `viewer/src/components/cortex-assistant.tsx`
**Depends on**: T5
**Tests**: `viewer/src/components/cortex-assistant.test.tsx`
**Gate**: `npm --prefix viewer run test`

### T7: Proveniência no frontmatter e status de indexação no card

- [x] T7

**Where**: `viewer/src/components/cortex-assistant.tsx`
**Depends on**: T4, T6
**Tests**: `viewer/src/components/cortex-assistant.test.tsx`
**Gate**: `npm --prefix viewer run test`

### T8: Manifesto PWA, service worker e Content-Type no Go

- [x] T8

**Where**: `internal/mcp/static_server.go`
**Depends on**: T4
**Tests**: `internal/mcp/static_server_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`

### T9: Anotações como *by-design* na contagem de órfãos

- [x] T9

**Where**: `internal/store/doctor.go`
**Depends on**: T7
**Tests**: `internal/store/doctor_annotation_test.go`
**Gate**: `go test -count=1 ./internal/store/...`

### T10: Documentação, CI com os dois bundles e quality gate final

- [x] T10

**Where**: `docs/CLI_GUIDE.md`
**Depends on**: T7, T8, T9
**Tests**: `viewer/e2e/app.spec.ts`
**Gate**: `go test -count=1 ./... && npm --prefix viewer run build`