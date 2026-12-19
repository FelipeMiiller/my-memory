# Feature: plugin-pwa-split-auth — Tasks (Slice 2 — Autenticação)

## Test Coverage Matrix

| Layer | Test type | File | Status |
| :--- | :--- | :--- | :--- |
| Auth — token, 401, tempo constante | unit | `internal/mcp/auth_test.go` | Planejado |
| Auth — allowlist de `Origin` | unit/http | `internal/mcp/http_server_test.go` | Planejado |
| Rate limit — 429 e `Retry-After` | unit | `internal/mcp/ratelimit_test.go` | Planejado |
| Config — precedência flag > env > config | unit | `internal/config/config_test.go` | Planejado |
| Fail-closed em bind não-loopback | unit | `cmd/mem/mcp_start_test.go` | Planejado |
| Cliente — header `Authorization` | unit | `viewer/src/lib/mcp-client.test.ts` | Planejado |
| Cliente — 401 orientado ao usuário | unit | `viewer/src/components/settings-dialog.test.tsx` | Planejado |

---

## Gate Check Commands

```bash
# 1. Gate Backend Go
go test -count=1 ./internal/mcp/... ./internal/config/... ./cmd/mem/...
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

### Phase 1: Resolução do token

```
T1 -> T2
T2 -> T3
```

### Phase 2: Verificação no transporte

```
T3 -> T4
T3 -> T5
T4 -> T6
```

### Phase 3: Cliente e fechamento

```
T4 -> T7
T6 -> T7
T7 -> T8
```

---

## Task Breakdown

### T1: `mcp.auth_token` e `mcp.allowed_origins` no config

- [ ] T1

**Where**: `internal/config/config.go`
**Depends on**: none
**Tests**: `internal/config/config_test.go`
**Gate**: `go test -count=1 ./internal/config/...`

### T2: Flag `--api-key` e env `MEM_AUTH_TOKEN` com precedência

- [ ] T2

**Where**: `cmd/mem/main.go`
**Depends on**: T1
**Tests**: `cmd/mem/mcp_start_test.go`
**Gate**: `go test -count=1 ./cmd/mem/...`

### T3: Resolução do token e fail-closed em bind não-loopback

- [ ] T3

**Where**: `internal/mcp/auth.go`
**Depends on**: T2
**Tests**: `internal/mcp/auth_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`

### T4: Middleware de autenticação no mux

- [ ] T4

**Where**: `internal/mcp/http_server.go`
**Depends on**: T3
**Tests**: `internal/mcp/auth_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`

### T5: Allowlist de `Origin` no `withCORS`

- [ ] T5

**Where**: `internal/mcp/http_server.go`
**Depends on**: T3
**Tests**: `internal/mcp/http_server_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`

### T6: Rate limit por token

- [ ] T6

**Where**: `internal/mcp/ratelimit.go`
**Depends on**: T4
**Tests**: `internal/mcp/ratelimit_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`

### T7: Token no cliente (plugin e PWA) e orientação de 401

- [ ] T7

**Where**: `viewer/src/lib/mcp-client.ts`
**Depends on**: T4, T6
**Tests**: `viewer/src/lib/mcp-client.test.ts`
**Gate**: `npm --prefix viewer run test`

### T8: Documentação, migração de config e quality gate

- [ ] T8

**Where**: `docs/CLI_GUIDE.md`
**Depends on**: T7
**Tests**: `viewer/e2e/app.spec.ts`
**Gate**: `go test -count=1 ./... && npm --prefix viewer run build`