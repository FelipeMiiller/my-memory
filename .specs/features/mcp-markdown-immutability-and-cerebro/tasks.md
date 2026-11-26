# Feature: mcp-markdown-immutability-and-cerebro — Tasks

## Execution Protocol (MANDATORY -- do not skip)

- Execution is **strictly sequential** — each task consumes the artifacts of the previous one.
- Every task must satisfy its **Done when** checklist and its **Gate** before the next task starts.
- The frontend gate lives in `viewer/`: `npm run typecheck`, `npm run test`, `npm run build`.
- Bundle budget check: the main bundle in `viewer/dist/assets/index-*.js` must strictly satisfy $\le 163.840$ bytes (160 kB gzip -9).
- The Go gate (`go build ./cmd/mem && go vet ./...`) must remain 100% green.

---

## Test Coverage Matrix

| Layer | Test type | File | Status |
| :--- | :--- | :--- | :--- |
| ADR & Regras de Conduta | doc | `docs/adr/069-*.md`, `AGENTS.md` | Concluído |
| Referências Arquiteturais | doc | `docs/REFERENCES.md` | Concluído |
| Store de Autenticação e Configurações | unit | `viewer/src/store/auth-store.ts` | Concluído |
| Dialog de Configurações Protegido | component | `viewer/src/components/settings-dialog.tsx` | Concluído |
| Editor FrankMD & Split View | component/route | `viewer/src/routes/notes.tsx` | Concluído |
| Testes E2E (Playwright) | e2e | `viewer/e2e/app.spec.ts` | Concluído |
| Build e Budget do Bundle | gate | `viewer/dist/assets/index-*.js` | Concluído |

---

## Gate Check Commands

```bash
# Validação Go
go build -v -o bin/mem.exe ./cmd/mem

# Validação Frontend
cd viewer
npm run typecheck
npm run test
npm run build
python -c "import gzip, glob; f = glob.glob('dist/assets/index-*.js')[0]; gz = gzip.compress(open(f, 'rb').read(), 9); print('Gzip -9:', len(gz), 'Budget: 163840', 'Pass:', len(gz) <= 163840)"
```

---

## Execution Plan

### Phase 1: Governança, Regras Canônicas e ADR-069

- [x] **T1: Registro do ADR-069 e Regras Canônicas**
  - **Arquivo**: `docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md`, `AGENTS.md`, `.agents/rules/repo-relative-paths-and-mcp-immutability.md`
  - **Done when**: Regras 10 e 11 formalizadas, ADR-069 aprovado em formato MADR, índice de ADRs atualizado.
  - **Gate**: Arquivos UTF-8 sem BOM, links internos válidos.

- [x] **T2: Registro de Prior Art e Referências (FrankMD & Obsidian Git)**
  - **Arquivo**: `docs/REFERENCES.md`
  - **Done when**: Inclusão das seções 1.9 (`akitaonrails/FrankMD`) e 1.10 (`denolehs/obsidian-git`) e atualização da matriz de refinamento arquitetural.
  - **Gate**: Formatação Markdown consistente e URLs verificadas.

---

### Phase 2: Nomenclatura Cérebro e Backend Go

- [x] **T3: Nomenclatura "Cérebro (Obsidian)" no Backend Go**
  - **Arquivo**: `cmd/mem/main.go`
  - **Done when**: Substituição formal de "Cofre Central (Obsidian)" por "Cérebro (Obsidian)" nas respostas do MCP e CLI.
  - **Gate**: `go build -v -o bin/mem.exe ./cmd/mem` sem erros.

---

### Phase 3: Autenticação de Configurações e Shell Frontend

- [x] **T4: Store de Autenticação e Configurações Sensíveis**
  - **Arquivo**: `viewer/src/store/auth-store.ts`
  - **Done when**: Estado de autenticação por PIN mestre, persistência de configurações do GitHub (repo, token, branch, autoSync) com mascaramento e logout.
  - **Gate**: TypeScript typecheck verde.

- [x] **T5: Diálogo de Configurações com Validação de PIN**
  - **Arquivo**: `viewer/src/components/settings-dialog.tsx`
  - **Done when**: Tela de bloqueio com PIN mestre, validação de erro, formulário completo de GitHub e permissões MCP.
  - **Gate**: Validação visual e acessibilidade.

- [x] **T6: Integração no Layout Root e Sidebar**
  - **Arquivo**: `viewer/src/routes/__root.tsx`, `viewer/src/components/app-sidebar.tsx`, `viewer/src/store/viewer-store.ts`
  - **Done when**: Botão de Configurações com ícone de cadeado na sidebar, modal renderizado no root, badges atualizados para "Cérebro (Obsidian)".
  - **Gate**: `npm --prefix viewer run typecheck`.

---

### Phase 4: Editor de Notas FrankMD-Style

- [x] **T7: Rota de Notas com Split View, Toolbar e Nova Nota**
  - **Arquivo**: `viewer/src/routes/notes.tsx`
  - **Done when**: Modos Leitura / Split / Editor, live preview com `@tanstack/markdown` e wikilinks, atalhos de formatação (Bold, Italic, H1, H2, Callouts, Wikilinks), atalho Ctrl+S para `memory_write_note`, modal de Nova Nota e banner para propostas de alteração do repositório.
  - **Gate**: `npm --prefix viewer run build`.

- [x] **T8: Atualização de Nomenclatura na Rota de Grafo**
  - **Arquivo**: `viewer/src/routes/graph.tsx`
  - **Done when**: Botão de escopo atualizado para "Cérebro (Obsidian)" e descrição alinhada com ADR-068 e ADR-069.
  - **Gate**: Testes unitários do grafo passando.

---

### Phase 5: Testes E2E e Quality Gates Finais

- [x] **T9: Suíte de Testes E2E (Playwright)**
  - **Arquivo**: `viewer/e2e/app.spec.ts`
  - **Done when**: Cenários de teste automatizados cobrindo:
    1. Desbloqueio e autenticação do diálogo de configurações por PIN.
    2. Navegação e edição de notas no modo Split View.
    3. Separação de escopo no Grafo ("Cérebro" vs "Repositório").
  - **Gate**: `npm --prefix viewer run test:e2e` executando sem falhas.

- [x] **T10: Verificação de Orçamento de Bundle e Quality Gate Completo**
  - **Done when**:
    1. `npm --prefix viewer run typecheck` passa com 0 erros.
    2. `npm --prefix viewer run test` passa 100% dos testes unitários.
    3. `npm --prefix viewer run build` compila com bundle JS $\le 163.840$ bytes gzip -9.
    4. `go build` compila sem warnings.
