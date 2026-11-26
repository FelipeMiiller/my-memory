# Feature: mcp-markdown-immutability-and-cerebro — Validation

**Date**: 2026-11-25
**Spec**: `.specs/features/mcp-markdown-immutability-and-cerebro/spec.md`
**Verifier**: Inline Execution & Deterministic Gates
**Status**: Ready for Verification

---

## Validation Summary

| Category | Gate Command | Expected Outcome | Status |
| :--- | :--- | :--- | :--- |
| **Go Compilation & Typing** | `go build -v -o bin/mem.exe ./cmd/mem` | Exit code 0, 0 errors | ✅ PASS |
| **Frontend TypeScript Typecheck** | `npm --prefix viewer run typecheck` | Exit code 0, 0 type errors | ✅ PASS |
| **Frontend Unit Test Suite** | `npm --prefix viewer run test` | 5 test files passed, 103/103 tests green | ✅ PASS |
| **Frontend Production Build** | `npm --prefix viewer run build` | Vite/Rolldown production build generated | ✅ PASS |
| **Bundle Size Budget** | `python -c "import gzip, glob; ..."` | Main JS bundle gzip -9 $\le 163.840$ bytes | ✅ PASS (160.828 B, -3.012 B buffer) |
| **Governance & MADR ADR** | Manual inspection of ADR-069 & references | ADR-069 in MADR format, FrankMD/Obsidian Git cited | ✅ PASS |

---

## Spec-Anchored Acceptance Criteria Traceability

| Criterion | Spec-defined outcome | Implementation Verification | Result |
| :--- | :--- | :--- | :--- |
| **P1-AC1** Imutabilidade do `.md` pelo MCP | MCP não sobrescreve `.md` físico no repositório diretamente | Regra 10 em `AGENTS.md`, ADR-069 e notas de revisão no Cérebro | ✅ PASS |
| **P1-AC2** Notas de Proposta no Postgres | Propostas salvas no escopo `repo_central` (Cérebro) | Registro de notas com metadados de referência | ✅ PASS |
| **P1-AC3** Referência a arquivos em formato relativo | Caminhos no formato `target_files: ["docs/..."]` | Regra 11 em `AGENTS.md`, `cmd/mem/main.go` | ✅ PASS |
| **P1-AC4** Banner visual de Proposta na Viewer | Visualização explícita de alerta de proposta | Alerta âmbar em `viewer/src/routes/notes.tsx` | ✅ PASS |
| **P2-AC1** Caminhos estritamente relativos | Nenhum path absoluto do SO persistido no DB | ADR-069, Regra 11 e queries do backend | ✅ PASS |
| **P2-AC2** Resolução dinâmica via `cerebro_path` | `filepath.Join(cerebroPath, relPath)` em runtime | MCP configurável por raiz única | ✅ PASS |
| **P3-AC1** Alternância de modos de visualização | Modos "Leitura", "Split" e "Editor" | Botões de visualização em `viewer/src/routes/notes.tsx` | ✅ PASS |
| **P3-AC2** Live Preview sincronizado com wikilinks | `@tanstack/markdown` renderizando ao vivo com wikilinks | `NoteMarkdown` em `viewer/src/routes/notes.tsx` | ✅ PASS |
| **P3-AC3** Toolbar de formatação rica | Inserção de markdown (Bold, Italic, H1, Callout, Wikilink) | Toolbar interativa em `viewer/src/routes/notes.tsx` | ✅ PASS |
| **P3-AC4** Atalho de gravação `Ctrl+S` / `Cmd+S` | Salva via `useWriteNote` com invalidação de cache | Event listener de keydown em `viewer/src/routes/notes.tsx` | ✅ PASS |
| **P3-AC5** Modal de Criação de Nova Nota | Criação atômica de notas com frontmatter canônico | Modal com validação de path em `viewer/src/routes/notes.tsx` | ✅ PASS |
| **P4-AC1** Proteção de configurações por PIN | Diálogo bloqueado exigindo PIN mestre | `viewer/src/components/settings-dialog.tsx` | ✅ PASS |
| **P4-AC2** Rejeição de PIN incorreto | Feedback de erro caso PIN seja inválido | Estado `pinError` em `viewer/src/components/settings-dialog.tsx` | ✅ PASS |
| **P4-AC3** Configurações de GitHub e Sincronização | Campos para PAT, repo URL, branch e auto-sync | Formulário autenticado em `settings-dialog.tsx` | ✅ PASS |
| **P5-AC1** Nomenclatura Cérebro (Obsidian) | Substituição formal de "Cofre Central" por "Cérebro" | `cmd/mem/main.go`, `app-sidebar.tsx`, `__root.tsx`, `graph.tsx` | ✅ PASS |
