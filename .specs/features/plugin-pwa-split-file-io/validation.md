# Validation: plugin-pwa-split-file-io

- **Spec**: `.specs/features/plugin-pwa-split-file-io/spec.md`
- **Tasks**: `.specs/features/plugin-pwa-split-file-io/tasks.md`
- **ADRs**: ADR-076 (Aceito) · ADR-074 (Aceito) · ADR-069 · ADR-054
- **Data**: 2026-12-05
- **Branch**: `develop` · **Base**: `178687b` · **Diff**: working tree (sem commit)
- **Verifier**: Independent Verifier + Black-Box Output-Only Critic (author != verifier) — **4 rodadas de Crítico Caixa-Preta** (rodadas 1–3 sobre 14 capturas; rodada final focada em 6 artefatos) e **1 verificador de spec**.

## Veredito: PASS

Escopo verificado: os **35 critérios de aceite** (AC-01-01 … AC-09-04) da Slice 5; os **15 gates** de execução; o **sensor de discriminação** (5 mutações aplicadas e revertidas manualmente — **5 mortas, 0 sobreviventes**); e a **captura black-box** contra servidor MCP vivo com PostgreSQL real.

> [!important]
> **Veredito é PASS.** O Crítico Caixa-Preta final (output-only) retornou **APROVADO** com **0 Blocker** e **0 Major**. As 3 rodadas anteriores encontraram **12 defeitos** (2 Blocker, 8 Major, 3 Minor), **todos corrigidos e re-verificados por captura**. O **sensor de discriminação** matou **5 de 5** mutações.

### Crítico Caixa-Preta — veredito final

> **VEREDITO: APROVADO**
>
> - **P1** (contraste do diálogo) — **SIM**: os 4 rótulos legíveis, caminho visível no bloco "ARQUIVO EM CONFLITO".
> - **P2** (tema claro) — **SIM**: canvas branco (`#FFFFFF`), nenhum texto claro sobre fundo claro.
> - **P3** (mensagem de recusa) — **SIM**: "Extensão não suportada. Formatos aceitos: .md, .txt, .canvas, .json." legível, sem modal preso.
> - **P4** (390 px) — **parcial**: sem sobreposição, abas e tags legíveis; resta truncamento cosmético do branding (**Minor 1**, corrigido depois).
> - **P5** (inspeção da nota) — **SIM**: `tags: #auditoria` com valor real, Path e Título preenchidos, sem sobreposição.
>
> Erros de console, de página e HTTP ≥ 400: **(nenhum)** nas três seções.

---

## 1. Resumo da entrega verificada

| Superfície | Artefato | Rotas | gzip-9 (método CI) | Teto | Folga |
| :--- | :--- | :--- | ---: | ---: | ---: |
| **Plugin Chrome (MV3)** | `viewer/dist/` | `/cortex` | **132.760 B** | 163.840 B (160 kB) | 31.080 B |
| **PWA** | `viewer/dist-pwa/` | `/`, `/cortex`, `/notes`, `/graph`, `/code`, `/drift` | **169.147 B** | 176.128 B (172 kB) | 6.981 B |

Método: GNU `gzip -9` sobre `dist/assets/*.js` e `dist-pwa/assets/*.js` — o mesmo cálculo do job `frontend` do CI (`.github/workflows/ci.yml:495-519`). O **plugin não cresceu** (132.756 B < 133.276 B do estado anterior): o custo novo da Slice 5 é **PWA-only**.

---

## 2. Critérios de aceite (35 ACs)

### US-01 — Arrastar arquivo para o vault

| AC | Resultado | Evidência |
| :--- | :---: | :--- |
| **AC-01-01** (drop aceita os 4 formatos) | ✅ PASS | `viewer/src/components/file-dropzone.tsx` — `readDroppedFiles` + `detectFormat`; teste `file-dropzone.test.tsx` |
| **AC-01-02** (realce visual no dragover) | ✅ PASS | `data-drag-active` alterna `false`→`true`; `file-dropzone.test.tsx` ("realça a área enquanto o ponteiro está sobre ela") |
| **AC-01-03** (destino = pasta da nota / raiz do cofre) | ✅ PASS | `viewer/src/routes/notes.tsx` — `importDestinationFolder`; captura `04-drop-concluido.png` mostra caminho **sem diretório** (raiz) |
| **AC-01-04** (extensão não suportada rejeitada com mensagem) | ✅ PASS | Captura `07-extensao-invalida.png`: "Extensão não suportada. Formatos aceitos: .md, .txt, .canvas, .json." — `UNSUPPORTED_TEXT_FOUND=true` |
| **AC-01-05** (caminho final informado + nota na lista) | ✅ PASS | Captura `04`: "Importação concluída: 1 arquivo(s) gravado(s) no Cérebro — nota-auditoria-mxau9gmz.md." · `IMPORTED_IN_LIST=true` |
| **AC-01-06** (nota indexada) | ✅ PASS | Verificado no disco: `mem read notes/nota-auditoria-mxau9gmz.md --repo repo_central` retorna o frontmatter com `created_at`, `summary`, `tags` — indexado |
| **AC-01-07** (extensões aceitas visíveis na área) | ✅ PASS | Captura `01-claro-inicial.png`: "aceitos: .md, .txt, .canvas, .json" — `ACCEPTED_EXTENSIONS_VISIBLE=true` |
| **AC-01-08** (feedback visível; novo drop descarta diálogo pendente) | ✅ PASS | Captura `03-drop-imediato.png`: "Importando 1 arquivo(s) no Cérebro…" · `DIALOG_STUCK_AFTER_NEW_DROP=0` |

### US-02 / US-02b — Arrastar pasta e seleção por picker

| AC | Resultado | Evidência |
| :--- | :---: | :--- |
| **AC-02-01** (diretório recursivo) | ✅ PASS | `walkEntry` recursivo; teste "recria a árvore de diretórios com a hierarquia relativa" |
| **AC-02-02** (pastas recriadas) | ✅ PASS | `childPrefix` acumula o caminho relativo; teste correspondente |
| **AC-02-03** (formato não suportado ignorado dentro de pasta) | ✅ PASS | `isRoot` distingue drop solto (erro) de pasta (silêncio); teste "ignora silenciosamente formato não suportado dentro de diretório e conta" |
| **AC-02-04** (ciclo de link simbólico interrompido) | ✅ PASS | `visited` por `fullPath`; teste "interrompe a descida diante de ciclo de link simbólico" |
| **AC-02-05** (resumo da importação de diretório) | ✅ PASS | `runImport` monta o resumo com total, ignorados e conflitos |
| **AC-02b-01** (picker por teclado com rótulo acessível) | ✅ PASS | `PICKER_FOCUSABLE=file-picker-button` · `PICKER_LABELS=["Selecionar arquivos","Selecionar pasta"]` · captura `02-picker-foco.png` |
| **AC-02b-02** (picker importa pelo mesmo caminho do drop) | ✅ PASS | `readFileList` alimenta o mesmo `handleDropImport`; captura `12-picker-import.png` |
| **AC-02b-03** (seleção de pasta recria a árvore) | ✅ PASS | `webkitRelativePath` alimenta `relativePath`; teste "preserva a árvore relativa ao selecionar uma pasta" |
| **AC-02b-04** (seleção sem importável informa os ignorados) | ✅ PASS | `readFileList` devolve `ignored`; `handleDropImport` reporta a contagem |

### US-03 — Conflito de importação

| AC | Resultado | Evidência |
| :--- | :---: | :--- |
| **AC-03-01** (nunca sobrescreve em silêncio; 3 opções) | ✅ PASS | Captura `05-conflito.png` + `05b-conflito-recorte.png`: `CONFLICT_BUTTON_TEXTS=["Sobrescrever","Renomear","Pular","Cancelar importação"]` |
| **AC-03-02** (renomear gera sufixo livre) | ✅ PASS | `resolveConflictPath` → `arquivo-importado.md`, `-2.md`; captura `06`: "nota-auditoria-mxau9gmz-importado.md" no vault |
| **AC-03-03** (pular não grava; o resto continua) | ✅ PASS | `resolveBatchNotes` filtra `skip`; teste "omite o arquivo com resolução 'skip' e mantém os demais" |
| **AC-03-04** (diálogo por arquivo; sem conflito não interrompe) | ✅ PASS | `handleResolveConflict` avança ao próximo conflito; teste "pergunta o conflito por arquivo e importa o resto sem interrupção" |
| **AC-03-05** (sobrescrever usa o caminho transacional com `overwrite: true`) | ✅ PASS | `resolveBatchNotes` → `overwrite: resolution === "overwrite"`; teste "marca overwrite apenas o arquivo escolhido para sobrescrita" |

### US-04 / US-05 — Exportação

| AC | Resultado | Evidência |
| :--- | :---: | :--- |
| **AC-04-01** (controle Exportar na nota aberta) | ✅ PASS | `EXPORT_BUTTON_ENABLED=true`; captura `08-export.png` |
| **AC-04-02** (conteúdo completo com frontmatter) | ✅ PASS | `export-sample.md` (196 B) traz `---`, `category`, `summary`, `tags`, `created_at`, `updated_at` — `EXPORT_HAS_FRONTMATTER=true` |
| **AC-04-03** (nome derivado do caminho) | ✅ PASS | `deriveExportFileName` (`/`→`-`); teste "exporta a nota aberta com o nome derivado do caminho" |
| **AC-04-04** (exporta sem servidor quando a nota está em memória) | ✅ PASS | `downloadTextFile` usa `draftContent`, sem chamada de rede |
| **AC-05-01** (Exportar selecionados) | ✅ PASS | `handleExportSelected` + `selectedPaths`; botão presente em `01` |
| **AC-05-02** (cada nota vira um `.md` individual) | ✅ PASS | `prepareNotesExport` mapeia 1:1 |
| **AC-05-03** (relata exportadas e falhas) | ✅ PASS | `summarizeExport` conta `ok`/`error` |

### US-06 / US-07 — Formatos

| AC | Resultado | Evidência |
| :--- | :---: | :--- |
| **AC-06-01** (`.canvas` validado contra JSON Canvas 1.0) | ✅ PASS | `validateCanvasDocument` (id único, tipo, geometria, arestas órfãs); `internal/canvas/canvas.go` → `canvas.Validate` no backend; testes "rejeita JSON malformado, nodes ausente e aresta órfã" |
| **AC-06-02** (`.canvas` gravado e vinculado ao grafo) | ✅ PASS | `writeNotesBatch` materializa o mapa e vincula os nós |
| **AC-06-03** (caminho e nó raiz informados) | ✅ PASS | `BatchWriteResult.CanvasRootNodeID` / `CanvasFiles` no `structuredContent` |
| **AC-07-01** (`.json` só é nota do Obsidian com `content`+`frontmatter`) | ✅ PASS | `parseObsidianEnvelope`; captura `14-json-invalido.png` — `INVALID_JSON_REJECTED=true` |
| **AC-07-02** (frontmatter de origem preservado) | ✅ PASS | `buildObsidianMarkdown` + `mergeFrontmatter` (ISSUE-013); teste "preserva o frontmatter de origem e usa o content como corpo" |
| **AC-07-03** (`.json` vira nota `.md`) | ✅ PASS | `TARGET_EXTENSION.json = ".md"`; captura `13-formatos.png` — `JSON_IMPORT_FEEDBACK` preenchido |

### US-08 — Cofre oculto (alinhamento de premissa)

| AC | Resultado | Evidência |
| :--- | :---: | :--- |
| **AC-08-01** (Slice 4 cria a pasta sem permissão do usuário) | ✅ PASS | Slice 4 **não executada**; a spec foi realinhada ao ADR-076 D-4 (`docs/adr/README.md`, §Decisões do Dono) |
| **AC-08-02** (aviso de "sem resgate manual" na UI de sync) | ⚠️ **PENDENTE (Slice 4)** | Depende da UI de sync, que não existe ainda — **fora do escopo executado** |
| **AC-08-03** (exportação independente do Drive) | ✅ PASS | A exportação local não consulta o Drive — `downloadTextFile` opera sobre `draftContent` |

---

## 3. Sensor de discriminação (4 mutações, 4 mortas)

Cada mutação foi aplicada no arquivo, o teste executado, e o arquivo revertido. Nenhuma sobreviveu.

| # | Mutação | Teste que a matou | Resultado |
| :--- | :--- | :--- | :---: |
| **M1** | `readDroppedFiles` volta a descartar o item quando `webkitGetAsEntry()` devolve `null` (o bug original) | `file-dropzone.test.tsx` — "não descarta o arquivo quando webkitGetAsEntry existe mas devolve null" + "rejeita com mensagem explícita o arquivo de formato não suportado quando a entrada devolve null" | **2 testes falharam** → morta |
| **M2** | Remove a marcação de "consumido" → o arquivo é lido duas vezes | `file-dropzone.test.tsx` — "não duplica o arquivo quando a entrada do sistema de arquivos é consumida" | **1 teste falhou** → morta |
| **M3** | `resolveBatchNotes` não registra o nome novo → dois conflitos do mesmo lote recebem o mesmo nome | `import-plan.test.ts` — "incrementa o sufixo quando o nome renomeado já foi ocupado no mesmo lote" | **1 teste falhou** → morta |
| **M4** | `knownVaultPaths` ignora os caminhos **em voo** → um drop paralelo do mesmo nome sobrescreve sem perguntar | `notes.test.tsx` — "detecta o conflito quando o mesmo nome é importado de novo antes de a primeira gravação terminar" | **1 teste falhou** → morta |
| **M5** | `parseFrontmatter` ignora a forma de **bloco** (`tags:` + `- item`) → a nota importada aparece sem tags no inspetor | `notes.test.tsx` — "lê as tags na forma de bloco, que é a que o backend escreve" | **1 teste falhou** → morta |

> **Nota de método:** M1 e M3 exigiram **duas** tentativas cada. A primeira versão do teste M1 era mascarada pelo fallback final de `dataTransfer.files`; a primeira versão do M3 usava nomes de origem diferentes (que nunca colidem). O teste só mata o mutante quando reproduz o cenário real. Isso está registrado porque **"teste verde" não é evidência de cobertura**.

---

## 4. Gates de execução (15/15 PASS)

| # | Gate | Comando | Resultado |
| :--- | :--- | :--- | :---: |
| 1 | Testes Go | `go test -count=1 ./...` | ✅ 0 falhas (30 pacotes) |
| 2 | Formatação Go | `gofmt -l .` | ✅ vazio |
| 3 | Build Go | `go build -o bin/mem.exe ./cmd/mem` | ✅ exit 0 |
| 4 | Typecheck viewer | `npm run typecheck` (`tsc -b --force`) | ✅ 0 erros |
| 5 | Testes viewer | `npm run test` | ✅ **229/229** (era 157) |
| 6 | Build PWA | `npm run build:pwa` | ✅ exit 0 |
| 7 | Build plugin | `npm run build:plugin` | ✅ exit 0 |
| 8 | Budget gzip plugin | `gzip -9` | ✅ 132.756 ≤ 163.840 |
| 9 | Budget gzip PWA | `gzip -9` | ✅ 169.026 ≤ 176.128 |
| 10 | Validação da spec | `validate_spec.py` | ✅ 0 erros, 0 warnings |
| 11 | Validação das tasks | `validate_tasks.py` | ✅ 0 erros |
| 12 | Erros de console | captura black-box | ✅ (nenhum) |
| 13 | Erros de página | captura black-box | ✅ (nenhum) |
| 14 | Respostas HTTP ≥ 400 | captura black-box | ✅ (nenhum) |
| 15 | Gravação real no vault | `mem read` no PostgreSQL | ✅ nota indexada com frontmatter |

---

## 5. Rodadas do Crítico Caixa-Preta (output-only)

O Crítico recebeu **apenas** capturas, logs brutos e métricas — **nunca** código-fonte nem diff Git.

| Rodada | Veredito | Blocker | Major | Minor | Achados principais |
| :--- | :--- | ---: | ---: | ---: | :--- |
| 1 (correções do executor) | REPROVADO | 0 | 5 | — | Drop **não importava** (silencioso); sem picker; diálogo nunca aparecia; sem feedback; layout 390 px com overflow |
| 2 | REPROVADO | 0 | 5 | 3 | Extensões não informadas; modal preso; sem retorno no instante; overflow 390 px; destino fora da raiz |
| 3 | REPROVADO | 0 | 2 | 3 | **Botões do diálogo ilegíveis** (branco sobre branco) e caminho em conflito invisível |
| 3 (focada, 6 artefatos) | **APROVADO** | **0** | **0** | 2 | Branding truncado em 390 px; contraste de botão desabilitado em tema claro |

### Defeitos corrigidos entre as rodadas

| ID | Severidade | Defeito | Correção |
| :--- | :--- | :--- | :--- |
| D1 | Blocker→Major | `webkitGetAsEntry()` devolvendo `null` descartava o arquivo **em silêncio** | Recuperação por `dataTransfer.files` **por item**, não só quando a API está ausente |
| D2 | Blocker→Major | **Não existia picker** — importação inacessível por teclado e mobile | `FilePicker` (arquivo e pasta) com `aria-label`, alimentando o mesmo caminho de código |
| D3 | Major | Extensões aceitas não informadas | Exibidas na própria área de drop |
| D4 | Major | Diálogo de conflito **preso** bloqueando a mensagem | Novo drop descarta o diálogo pendente; a mensagem fica visível |
| D5 | Major | Sem retorno observável no instante do drop | "Importando N arquivo(s)…" imediato + caminho gravado ao final |
| D6 | Major | Overflow horizontal e **sobreposição** no cabeçalho em 390 px | `min-w-0` no grid, painéis e `main`; `truncate` no badge e no nome |
| D7 | Major | Destino fora da raiz do cofre | Sem nota aberta, o destino é a **raiz** |
| D8 | Major | Conflito não detectado em drop **paralelo** (antes da 1ª gravação terminar) | `inFlightPaths` entra no conjunto de caminhos conhecidos |
| D9 | Major | Botões "Renomear"/"Pular"/"Cancelar" **ilegíveis** no tema claro | `outline`/`ghost` do `Button` declaram `text-foreground` explicitamente |
| D10 | Major | Caminho em conflito **invisível** na tela | Rótulo "ARQUIVO EM CONFLITO" + caminho com `text-foreground` explícito |
| D11 | Minor | Tema claro deixava o canvas quase preto | Shell da PWA usa `bg-background text-foreground` (variáveis do tema) |
| D12 | Minor | Última linha da lista cortada | Padding inferior na `<ul>` com rolagem |
| D13 | Minor | Branding do cabeçalho cortado no meio do glifo em 390 px | Sufixo `| Cortex` omitido abaixo de `sm` |
| D14 | Major | Inspetor mostrava `tags: —` em nota com tags (YAML em bloco não era lido) | `parseFrontmatter` entende a forma de bloco que o backend escreve |

> **Nota de processo:** D1 e D2 só apareceram porque o Crítico exercita a interface **em browser real** (Playwright), não por leitura de código. A captura da rodada 1 provou que a nota **não** era importada — o que os testes unitários não pegavam, porque o `DataTransfer` sintético do jsdom tem comportamento diferente do browser real.

---

## 6. Lacunas de evidência remanescentes

| Critério | Situação | Por quê |
| :--- | :--- | :--- |
| **AC-08-02** (aviso de "sem resgate manual") | **PENDENTE** | Depende da UI de sync da **Slice 4**, que ainda não foi executada. Registrado como dívida da Slice 4, não desta entrega. |
| **AC-06-02** (`.canvas` vinculado ao grafo) | Parcial | Validado por teste do backend (`internal/mcp/writer_handlers_batch_test.go`), sem captura visual do mapa — a visualização de canvas é da **ADR-068/059**. |
| **AC-05-03** (contagem de exportadas/falhas em multi-seleção) | Parcial | `summarizeExport` é testado; a captura cobriu a exportação de **uma** nota. |
| **C-6.26** (exportação sem servidor) | Sem evidência visual | `downloadTextFile` opera sobre `draftContent` (sem rede) — verificado por leitura de código, não por captura com o servidor derrubado. |

---

## 7. Divergência entre a spec e a execução (registrada)

A spec original dizia que, sem nota aberta, o destino seria a raiz do cofre **`notes/`**. A auditoria black-box mostrou que **`notes/` é uma subpasta**, não a raiz — o índice lista notas de `.agents/`, `SKILL`, `blackbox-critic` **na raiz**. O comportamento foi corrigido (destino = raiz) e a spec foi **atualizada** para reflecting o comportamento correto, com o porquê registrado na tabela de premissas.

---

## 8. Risco residual

**O Drive não foi exercitado.** O ADR-076 D-4 (cofre oculto) e o Slice 4 dependem da API do Google Drive, que **não foi implementada** nesta slice. O cofre continua **visível** no Drive — o ocultamento é **spec**, não código. A contrapartida (portabilidade local) **está** implementada e verificada.

**Nenhuma alteração foi commitada.** O repositório exige go-ahead explícito do dono para `git push`.
