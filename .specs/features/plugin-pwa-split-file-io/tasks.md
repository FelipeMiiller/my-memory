# Feature: plugin-pwa-split-file-io — Tasks (Slice 5 — Importação/Exportação com Arrastar e Soltar)

> **Escopo desta execução:** Slice 5 da ADR-074/ADR-076 — portabilidade de arquivo no PWA: arrastar-e-soltar, importação (`.md`, `.txt`, `.canvas`, `.json`), exportação (nota e multi-seleção), e alinhamento da premissa de cofre oculto (D-4).
> **Pré-requisitos:** Slice 1 (`plugin-pwa-split-offline`) — PWA e editor Markdown funcionais.
> **Fora de escopo:** Slice 4 (sync com Drive) — esta spec só **alinha a premissa** D-2/D-3 da Slice 4 com o ADR-076.

## Test Coverage Matrix

| Layer | Test type | File | Status |
| :--- | :--- | :--- | :--- |
| Plano de importação — caminhos, pastas, formatos | unit | `viewer/src/lib/import-plan.test.ts` | Planejado |
| Plano de importação — colisão de nome e sufixos | unit | `viewer/src/lib/import-plan.test.ts` | Planejado |
| Detecção de nota do Obsidian (`.json`) | unit | `viewer/src/lib/import-plan.test.ts` | Planejado |
| Exportação — nome do arquivo e conteúdo | unit | `viewer/src/lib/note-export.test.ts` | Planejado |
| Exportação — múltiplas notas | unit | `viewer/src/lib/note-export.test.ts` | Planejado |
| Dropzone — aceita/rejeita drop e sinaliza | unit | `viewer/src/components/file-dropzone.test.tsx` | Planejado |
| Diálogo de conflito — 3 ações | unit | `viewer/src/components/import-conflict-dialog.test.tsx` | Planejado |
| Importação em lote (MCP) | unit/http | `internal/mcp/writer_handlers_test.go` | Planejado |
| Validação de `.canvas` | unit | `internal/canvas/canvas_test.go` | Planejado |
| Alinhamento de premissa da Slice 4 | none | — | n/a (doc) |
| Documentação e quality gate | none | — | n/a (doc) |

---

## Gate Check Commands

```bash
# 1. Gate Backend Go
go test -count=1 ./internal/mcp/... ./internal/canvas/...
go build -v -o bin/mem.exe ./cmd/mem
gofmt -l .

# 2. Gate Frontend
cd viewer
npm run typecheck
npm run test
npm run build:pwa
npm run build:plugin
```

> **Orçamento de gzip (mesmos tetos do CI):** plugin ≤ 163.840 B · PWA ≤ 176.128 B. O custo novo desta slice é **PWA-only** (o dropzone e a exportação não entram no plugin). Se o bundle do PWA estourar o teto, mover o importador para **lazy import** (`React.lazy`) — ele só é usado na rota `/notes`, que já é lazy.

---

## Execution Plan

### Phase 1: Núcleo de arquivo (puro, sem UI)

```
T1 -> T2
T2 -> T3
```

### Phase 2: Backend de escrita em lote

```
T3 -> T4
```

### Phase 3: UI de importação

```
T4 -> T5
T4 -> T6
T5 -> T6
```

### Phase 4: UI de exportação

```
T3 -> T7
```

### Phase 5: Alinhamento da Slice 4 e fechamento

```
T6 -> T8
T7 -> T8
T8 -> T9
```

---

## Task Breakdown


- [x] T1
### T1: Planejador de importação — caminhos, pastas e formatos

**Where**: `viewer/src/lib/import-plan.ts`
**Depends on**: none
**Tests**: `viewer/src/lib/import-plan.test.ts`
**Gate**: `npm --prefix viewer run test`

> Funções puras, sem DOM: recebe a lista de arquivos soltos (nome, tamanho, tipo) e a pasta de destino; devolve o plano (caminho de destino por arquivo, formato detectado, motivo da rejeição). **Valida e normaliza todo caminho** — rejeita `..`, caminho absoluto e barra invertida (ADR-076 §Consequências).


- [x] T2
### T2: Detecção de formato — `.md`, `.txt`, `.canvas`, `.json` (Obsidian)

**Where**: `viewer/src/lib/import-plan.ts`
**Depends on**: T1
**Tests**: `viewer/src/lib/import-plan.test.ts`
**Gate**: `npm --prefix viewer run test`

> `.json` só é aceito se tiver `content` + `frontmatter` (envelope do Obsidian); caso contrário, rejeitado com mensagem explícita (AC-07-01). `.canvas` é validado contra o schema JSON Canvas 1.0.


- [x] T3
### T3: Exportação — nome de arquivo e download de nota

**Where**: `viewer/src/lib/note-export.ts`
**Depends on**: T2
**Tests**: `viewer/src/lib/note-export.test.ts`
**Gate**: `npm --prefix viewer run test`

> Deriva o nome do caminho (`docs/adr/075-x.md` → `docs-adr-075-x.md`), preserva o frontmatter no conteúdo exportado, e funciona **sem rede** quando a nota já está em memória (AC-04-04).


- [x] T4
### T4: Importação em lote no MCP

**Where**: `internal/mcp/writer_handlers.go`
**Depends on**: T3
**Tests**: `internal/mcp/writer_handlers_test.go`
**Gate**: `go test -count=1 ./internal/mcp/...`

> Estende `memory_write_note` com um modo lote (`notes[]`) que grava todas as notas em **uma transação** pelo writer existente (ADR-076 D-6, ADR-044). Rejeita escrita em repositório de código (ADR-069). Para `.canvas`, materializa o arquivo e vincula o mapa ao grafo.


- [x] T5
### T5: Dropzone — arrastar e soltar

**Where**: `viewer/src/components/file-dropzone.tsx`
**Depends on**: T4
**Tests**: `viewer/src/components/file-dropzone.test.tsx`
**Gate**: `npm --prefix viewer run test`

> `dragover`/`dragleave`/`drop` com realce visual (AC-01-02), recursão de diretório com **detecção de ciclo de link simbólico** (AC-02-04), e rejeição explícita de extensão não suportada em drop solto (AC-01-04).


- [x] T6
### T6: Diálogo de conflito e integração no editor

**Where**: `viewer/src/components/import-conflict-dialog.tsx`
**Depends on**: T4, T5
**Tests**: `viewer/src/components/import-conflict-dialog.test.tsx`
**Gate**: `npm --prefix viewer run test`

> Diálogo **por arquivo** com *sobrescrever / renomear / pular* (AC-03-01..05). Integrar em `viewer/src/routes/notes.tsx`: destino = pasta da nota selecionada; sem seleção, raiz do cofre.


- [x] T7
### T7: Controle de exportação no editor e multi-seleção

**Where**: `viewer/src/routes/notes.tsx`
**Depends on**: T3
**Tests**: `viewer/src/lib/note-export.test.ts`
**Gate**: `npm --prefix viewer run test`
> Botão **Exportar** no cabeçalho do editor (nota aberta) e **Exportar selecionados** na lista de documentos (AC-05-01..03).


- [x] T8
### T8: Alinhar a premissa de cofre oculto (D-4) na Slice 4

**Where**: `.specs/features/plugin-pwa-split-sync-curation/spec.md`
**Depends on**: T6, T7
**Tests**: none
**Gate**: `python .agents/skills/spec-driven/scripts/validate_spec.py .specs/features/plugin-pwa-split-sync-curation/spec.md --root .`

> Reword D-2/D-3 da Slice 4 à luz do ADR-076: o cofre **não** concede permissão ao usuário, e o aviso de "sem resgate manual" entra na UI de sync (AC-08-01..03). **Sem código de sync nesta task** — a Slice 4 executa depois.


- [x] T9
### T9: Documentação, ADR e quality gate

**Where**: `docs/adr/README.md`
**Depends on**: T8
**Tests**: none
**Gate**: `go test -count=1 ./... && npm --prefix viewer run build`

> Indexar o ADR-076 em `docs/adr/README.md`; atualizar `README.md`, `docs/CLI_GUIDE.md` (se a CLI ganhar comando) e `CHANGELOG.md`; rodar o quality gate completo (`.agents/rules/always-quality-gate.md`).
