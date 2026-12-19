# Feature: plugin-pwa-split-offline-reading — Tasks (Slice 3 — Offline)

## Test Coverage Matrix

| Layer | Test type | File | Status |
| :--- | :--- | :--- | :--- |
| Backend — `GET /api/cortex/notes/content` | unit/http | `internal/mcp/cortex_handlers_test.go` | Planejado |
| Frontend — cache persistido | unit | `viewer/src/lib/query-persistence.test.ts` | Planejado |
| Frontend — outbox de escrita | unit | `viewer/src/lib/outbox.test.ts` | Planejado |
| Frontend — service worker (estratégia de cache) | unit | `viewer/src/lib/sw-cache-policy.test.ts` | Planejado |
| Service worker — contrato | e2e | `viewer/e2e/app.spec.ts` | Planejado |

---

## Gate Check Commands

```bash
# 1. Gate Backend Go
go test -count=1 ./internal/mcp/...
go build -v -o bin/mem.exe ./cmd/mem
gofmt -l .

# 2. Gate Frontend
cd viewer
npm run typecheck
npm run test
npm run build:pwa
npm run build:plugin
```

---

## Execution Plan

### Phase 1: Endpoint de leitura cacheável

```
T1 -> T2
```

### Phase 2: Cache do cliente e service worker

```
T2 -> T3
T3 -> T4
```

### Phase 3: Outbox de escrita

```
T4 -> T5
T5 -> T6
T6 -> T7
```

---

## Task Breakdown

### T1: `GET /api/cortex/notes/content`

- [ ] T1

**Where**: `internal/mcp/cortex_notes.go`
**Depends on**: none
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`

### T2: Rota registrada com os demais endpoints do Cérebro

- [ ] T2

**Where**: `internal/mcp/http_server.go`
**Depends on**: T1
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`

### T3: `persistQueryClient` com IndexedDB

- [ ] T3

**Where**: `viewer/src/components/app-providers.tsx`
**Depends on**: T2
**Tests**: `viewer/src/lib/query-persistence.test.ts`
**Gate**: `npm --prefix viewer run test`

### T4: Estratégia de cache do service worker para o endpoint de conteúdo

- [ ] T4

**Where**: `viewer/public/pwa/sw.js`
**Depends on**: T3
**Tests**: `viewer/src/lib/sw-cache-policy.test.ts`
**Gate**: `npm --prefix viewer run test`

### T5: Outbox persistida de escrita

- [ ] T5

**Where**: `viewer/src/lib/outbox.ts`
**Depends on**: T4
**Tests**: `viewer/src/lib/outbox.test.ts`
**Gate**: `npm --prefix viewer run test`

### T6: Integração da outbox com o editor de notas

- [ ] T6

**Where**: `viewer/src/routes/notes.tsx`
**Depends on**: T5
**Tests**: `viewer/src/routes/notes.test.tsx`
**Gate**: `npm --prefix viewer run test`

### T7: Documentação, limites da fila e quality gate

- [ ] T7

**Where**: `docs/CLI_GUIDE.md`
**Depends on**: T6
**Tests**: `viewer/e2e/app.spec.ts`
**Gate**: `go test -count=1 ./... && npm --prefix viewer run build`