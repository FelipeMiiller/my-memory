# Feature: plugin-pwa-split-sync-curation — Tasks (Slice 4 — Sync e Curadoria)

> **Escopo desta execução:** Slice 4 da ADR-074 — sync de arquivo com o Google Drive (pasta normal + `drive.file`, D-1), curadoria do vault e alívio de LLM no plugin.
> **Pré-requisitos:** Slice 2 (`plugin-pwa-split-auth`, autenticação do transporte) e Slice 3 (`plugin-pwa-split-offline-reading`, outbox + cache).
> **Bloqueio em D-3:** a decisão "o Obsidian continua sendo editor?" precisa estar respondida antes de T4 (permissões do Drive), porque muda o papel de `role`.

## Test Coverage Matrix

| Layer | Test type | File | Status |
| :--- | :--- | :--- | :--- |
| OAuth — refresh token criptografado | unit | `internal/oauth/drive/token_test.go` | Planejado |
| OAuth — renovação silenciosa | unit | `internal/oauth/drive/token_test.go` | Planejado |
| Drive — estrutura de pastas e permissões | unit | `internal/oauth/drive/drive_test.go` | Planejado |
| Drive — `changes.list` e delta | unit | `internal/sync/sync_test.go` | Planejado |
| Sync — idempotência por `localId` | unit | `internal/sync/sync_test.go` | Planejado |
| Sync — cópia de conflito | unit | `internal/sync/sync_test.go` | Planejado |
| Outbox do PWA | unit | `viewer/src/lib/outbox.test.ts` | Planejado |
| Sessão → nota | unit/http | `internal/mcp/cortex_handlers_test.go` | Planejado |
| `mem note rename` | unit | `cmd/mem/note_test.go` | Planejado |
| Prompt API no plugin | unit | `viewer/src/lib/prompt-api.test.ts` | Planejado |
| Segredo em repouso (chave do LLM + refresh token) | unit | `internal/secret/secret_test.go` | Planejado |

---

## Gate Check Commands

```bash
# 1. Gate Backend Go
go test -count=1 ./internal/oauth/... ./internal/sync/... ./internal/secret/... ./internal/mcp/... ./cmd/mem/...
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

### Phase 1: Segredo em repouso (pré-requisito de tudo)

```
T1 -> T2
```

### Phase 2: OAuth e Drive

```
T2 -> T3
T3 -> T4
T4 -> T5
```

### Phase 3: Sync e outbox

```
T5 -> T6
T5 -> T7
T6 -> T7
T6 -> T8
T7 -> T8
```

### Phase 4: Curadoria e alívio de LLM

```
T8 -> T9
T8 -> T10
T9 -> T11
T10 -> T11
```

---

## Task Breakdown

### T1:


- [ ] T1

### T1: Criptografia de segredos em repouso (`internal/secret/`)


**Where**: `internal/secret/secret.go`
**Depends on**: none
**Tests**: `internal/secret/secret_test.go`
**Gate**: `go test -count=1 ./internal/secret/...`

> O repo **não** criptografa segredo em repouso hoje: a `llm_api_key` está em texto claro em `cortex_config.llm_api_key`. Este PR cria a primitiva e **migra a chave do LLM** para ela — o mesmo mecanismo guarda o `refresh_token` do Drive (T3). Sem ele, o requisito "criptografado em repouso" do documento de arquitetura não tem onde morar.

### T2:


- [ ] T2

### T2: Migrar a `llm_api_key` para o secret store


**Where**: `internal/store/cortex.go`
**Depends on**: T1
**Tests**: `internal/store/cortex_test.go`
**Gate**: `go test -count=1 ./internal/store/...`

### T3:


- [ ] T3

### T3: OAuth do Google (usuário único) e renovação silenciosa


**Where**: `internal/oauth/drive/token.go`
**Depends on**: T2
**Tests**: `internal/oauth/drive/token_test.go`
**Gate**: `go test -count=1 ./internal/oauth/...`

> Escopo `drive.file` (D-6), `access_type=offline` + `prompt=consent`, `refresh_token` criptografado no secret store (D-4), renovação 60 s antes da expiração, estado "desconectado" quando o usuário revoga.

### T4:


- [ ] T4

### T4: Cliente do Drive — pastas, arquivos e permissões


**Where**: `internal/oauth/drive/drive.go`
**Depends on**: T3
**Tests**: `internal/oauth/drive/drive_test.go`
**Gate**: `go test -count=1 ./internal/oauth/...`

> `spaces: "drive"`, `mimeType` de pasta, `text/markdown`, `files.update` preservando `fileId`, permissão do usuário como `reader` e o app como `owner` (D-2).

### T5:


- [ ] T5

### T5: Índice `localId → driveId` e idempotência de criação


**Where**: `internal/sync/sync.go`
**Depends on**: T4
**Tests**: `internal/sync/sync_test.go`
**Gate**: `go test -count=1 ./internal/sync/...`

### T6:


- [ ] T6

### T6: Delta via `changes.list` e cópia de conflito


**Where**: `internal/sync/sync.go`
**Depends on**: T5
**Tests**: `internal/sync/sync_test.go`
**Gate**: `go test -count=1 ./internal/sync/...`

### T7:


- [ ] T7

### T7: Outbox no IndexedDB com `syncStatus` por item


**Where**: `viewer/src/lib/outbox.ts`
**Depends on**: T5, T6
**Tests**: `viewer/src/lib/outbox.test.ts`
**Gate**: `npm --prefix viewer run test`

### T8:


- [ ] T8

### T8: Gatilhos de sync e indicador de estado na PWA


**Where**: `viewer/src/lib/sync-triggers.ts`
**Depends on**: T6, T7
**Tests**: `viewer/src/lib/sync-triggers.test.ts`
**Gate**: `npm --prefix viewer run test`

> Debounce de 1,5–3 s · evento `online` · `visibilitychange` · sincronização manual · indicador `Sincronizado` / `Sincronizando...` / `Offline / Pendente`. O `Background Sync API` **não** pode ser o único gatilho (Safari/iOS).

### T9:


- [ ] T9

### T9: `POST /api/cortex/sessions/{id}/to-note`


**Where**: `internal/mcp/cortex_chat.go`
**Depends on**: T8
**Tests**: `internal/mcp/cortex_handlers_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`

### T10:


- [ ] T10

### T10: Botão "Salvar conversa como nota" no chat


**Where**: `viewer/src/components/cortex-assistant.tsx`
**Depends on**: T8
**Tests**: `viewer/src/components/cortex-assistant.test.tsx`
**Gate**: `npm --prefix viewer run test`

### T11:


- [ ] T11

### T11: `mem note rename`, Prompt API, documentação e quality gate


**Where**: `cmd/mem/note.go`
**Depends on**: T9, T10
**Tests**: `viewer/src/lib/prompt-api.test.ts`
**Gate**: `go test -count=1 ./... && npm --prefix viewer run build`
