# Phase 1 — test checklist for the next AI / Felipe local test

Branch: `memory-phase1`. Specs live outside repo (audit workspace); direction:
Memory only, MinIO = raw Markdown source (versioned), Postgres = index only,
embedded ONNX MiniLM (never Ollama), proposals disabled in phase 1.

## Already verified (no Docker in the authoring environment)
- `go vet` + `go test ./internal/auth/ ./internal/indexer/ ./cmd/mem/` (PWA test) pass.
- `go build ./cmd/mem` ok; smoke: `/healthz` 200, PWA index served, login/CSRF flow.
- Argon2id hash generation (`mem hash-password`) ok. Bootstrap shell syntax ok.
- Compose YAML validated. NOT tested against real Postgres/MinIO/ONNX in container.

## Test locally, in order
1. `./bootstrap` — creates `secrets/` (gitignored), asks PWA password, writes Argon2id hash.
   Requires Go on PATH for `go run ./cmd/mem hash-password`.
2. `docker compose up --build` — app + Postgres (pgvector) + MinIO + minio-init.
   Watch: image build downloads ONNX model/runtime (`mem embed download`),
   viewer `npm ci && npm run build:pwa`, Go build `-tags onnx` CGO.
3. Health: `curl localhost:8080/healthz` and `/readyz` (Postgres ping + MinIO versioning).
   Container must become `healthy` (wget healthcheck).
4. PWA: open `http://localhost:8080/` — index loads, SPA route refresh works,
   missing asset returns real 404.
5. Auth: login with bootstrap password (session cookie HttpOnly + CSRF token),
   wrong password 401, logout without CSRF 403, with CSRF 204.
6. Migrations: 12 tables exist (`documents, chunks, graph_nodes, graph_edges,
   document_tags, document_properties, index_jobs, proposals, audit_log,
   sessions, mcp_tokens, schema_migrations`); restart app — no re-apply, checksum ok.
7. Note write: `PUT /api/notes/teste.md` (session+CSRF) → object `notes/teste.md`
   in MinIO bucket `memory` with version_id + metadata sha256/source=pwa;
   `documents` row pending→indexed; `index_jobs` done.
8. Indexer (ONNX embedded): chunks rows with `vector(384)`, norm ≈1, FTS populated;
   tags/properties/graph_nodes/graph_edges rewritten; edit note → new MinIO version,
   generation increments, old pending job superseded.
9. Read: `GET /api/notes/teste.md` returns raw Markdown + ETag/version headers.
   Invalid path (`../x.md`, no `.md`, `_system/x.md`) 400; >1MiB 413.
10. MCP token: `DATABASE_URL=... mem token create felipe read`, `list`, `revoke <id>`;
    `POST /mcp` without Bearer 401, with token 503 (placeholder, tools are next phase),
    revoked token 401. Token stored only as SHA-256 hash, prefix `mm_`.
11. Failure modes: stop MinIO → `/readyz` 503; disable bucket versioning → app refuses boot;
    remove ONNX artifacts → indexer off, jobs stay pending (never wrong model).

## Known gaps / next phase
- `/mcp` is a 503 placeholder: read tools + proposals are later phases.
- `PROPOSALS_ENABLED=false` in compose.
- CI deferred by Felipe. Old code (SQLite/vault/federation/plugin) not yet pruned.
