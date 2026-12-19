# Validation: plugin-pwa-split-offline

- **Spec**: `.specs/features/plugin-pwa-split-offline/spec.md`
- **Tasks**: `.specs/features/plugin-pwa-split-offline/tasks.md`
- **ADRs**: ADR-074 (Aceito) §1 e §3 · ADR-075 (Aceito)
- **Data**: 2026-12-05
- **Branch**: `develop` · **Base**: `178687b` · **Diff**: working tree (sem commit)
- **Verifier**: Independent Verifier (author != verifier) — **3ª rodada (final)**, executada sobre a entrega com R1 e R2 corrigidos. Nenhum arquivo do repositório foi alterado por esta auditoria, exceto este relatório.

## Validation: PASS

**Result**: PASS

Escopo verificado: os **31 critérios de aceite** (AC-01-01 … AC-06-04) da Slice 1, re-derivados de forma independente por comando e por `arquivo:linha`; o **sensor de discriminação** (11 mutações em worktree temporário fora do repositório — **11 mortas, 0 sobreviventes**); os **15 gates** de execução; a coerência entre spec, ADRs e `docs/adr/README.md`; e a **investigação de causa-raiz do resíduo R5**, que é respondida explicitamente na §6.

> [!important]
> **Veredito é PASS.** Todos os **31 ACs** passam, todos os **15 gates** passam e o sensor de discriminação mata **11 de 11** mutações. **R1** (correção extra de escopo do autocomplete sem teste) foi **corrigido e re-verificado por mim**: os mutantes **M10** e **M11** agora morrem. **R2** (números publicados) foi **corrigido**: as cinco places que publicam números estão coerentes com o método do CI. Restam **R3** e **R4** como dívida **Minor** não corrigida (decisão do coordenador), e **R5**, que — após investigação — **não é imputável a esta entrega** (ver §6).

---

## 1. Resumo da entrega verificada

| Superfície | Artefato | Rotas | gzip-9 (método CI) | Teto | Folga |
| :--- | :--- | :--- | ---: | ---: | ---: |
| **Plugin Chrome (MV3)** | `viewer/dist/` | `/cortex` | **133.276 B** | 163.840 B (160 kB) | 30.564 B |
| **PWA** | `viewer/dist-pwa/` | `/`, `/cortex`, `/notes`, `/graph`, `/code`, `/drift` | **164.284 B** | 176.128 B (172 kB) | 11.844 B |

Método: `gzip -9` (zlib nível 9, cabeçalho GNU com `FNAME`) reproduzido byte a byte sobre `dist/assets/*.js` e `dist-pwa/assets/*.js` — o mesmo cálculo do job `frontend` do CI (`.github/workflows/ci.yml:495-519`). O corpo deflate isolado mede **133.258 B** (plugin) e **164.266 B** (PWA). O build é **determinístico**: execuções repetidas produzem o mesmo hash (`index-DBwXK9NA.js` / `index-CNc95tE4.js`) — o novo arquivo de teste **não** altera o bundle.

O plugin ficou **31 kB gzip mais leve** que o bundle único que o continha, porque deixou de carregar o editor Markdown, o grafo, o Code Graph e o Drift.

---

## 2. Critérios de aceite (31 ACs, re-derivados)

| Critério | Resultado | Evidência re-derivada |
| :--- | :---: | :--- |
| **AC-01-01** (`VITE_SURFACE=plugin` → só `/cortex`) | ✅ PASS | `viewer/src/plugin-routes/routeTree.gen.ts` → `fullPaths: '/cortex'` (única rota). Bundle `dist/assets/index-DBwXK9NA.js`: 0 ocorrências de `backlinks`, `Recarregar grafo`, `Busca de símbolos`, `Entrada e saída`, `Desvio semântico`, `Faixa Git`, `markdown-body`, `Score geral`, `Crítico`, `Unificado`. E2E `viewer/e2e/app.spec.ts:344` **verde** (§4.1) |
| **AC-01-02** (`VITE_SURFACE=pwa` → seis rotas) | ✅ PASS | `viewer/src/routes/routeTree.gen.ts` → `fullPaths: '/' \| '/code' \| '/cortex' \| '/drift' \| '/graph' \| '/notes'` |
| **AC-01-03** (plugin: MV3 sim, webmanifest não) | ✅ PASS | `viewer/dist/` = `background.js`, `content-script.js`, `icon.svg`, `index.html`, `manifest.json` (`"manifest_version": 3`, `side_panel`, `background.service_worker`), `assets/` — **sem** `manifest.webmanifest` **e** sem `sw.js` |
| **AC-01-04** (PWA: webmanifest + sw sim, MV3 não) | ✅ PASS | `viewer/dist-pwa/` = `icon.svg`, `index.html`, `manifest.webmanifest`, `sw.js`, `assets/` — **sem** `manifest.json`, **sem** `background.js`, **sem** `content-script.js` |
| **AC-01-05** (redirecionamento da raiz → `/cortex`) | ✅ PASS | `viewer/src/components/plugin-root.tsx:32` (`pathname === "/" \|\| pathname === "/index.html"`), `viewer/src/components/pwa-root.tsx:31` (`pathname === "/index.html"`). **Prova empírica** (Playwright sobre o build real): PWA em `/index.html` → `http://127.0.0.1:8898/cortex`; PWA em `/` → `http://127.0.0.1:8898/` (Overview, como a spec determina) |
| **AC-01-06** (árvores de rotas versionadas) | ✅ PASS | `viewer/src/routes/routeTree.gen.ts` rastreado e **inalterado** após as duas builds; `viewer/src/plugin-routes/routeTree.gen.ts` presente e versionado com a entrega |
| **AC-01-07** (shell e top bar próprios) | ✅ PASS | `viewer/src/plugin-routes/__root.tsx:12` → `component: PluginRoot`; `viewer/src/components/plugin-root.tsx:9` + `viewer/src/components/plugin-topbar.tsx:18` (sem nenhum botão de rota). Bundle do plugin: 0 ocorrências de `cortex-topbar` |
| **AC-01-08** (entry e roteador próprios) | ✅ PASS | `viewer/src/plugin-main.tsx:11`, `viewer/src/plugin-router.tsx:28`. Contagem **byte a byte** no bundle do plugin: `serviceWorker` = **0**, `navigator.serviceWorker` = **0**, `/sw.js` = **0** → `src/main.tsx` e `src/router.tsx` estão fora do bundle |
| **AC-02-01** (`Content-Type: application/manifest+json`) | ✅ PASS | `internal/mcp/static_server.go:253-254`. Teste `internal/mcp/static_server_test.go:80-105` passa; mutante **M3 morreu**. **End-to-end pelo transporte real**: `GET /manifest.webmanifest` no servidor MCP em execução → `200` · `Content-Type: application/manifest+json` |
| **AC-02-02** (manifesto com `standalone`, `start_url`, `icons`) | ✅ PASS | `viewer/public/pwa/manifest.webmanifest`: `"display": "standalone"`, `"start_url": "/"`, `"scope": "/"`, `icons[]` |
| **AC-02-03** (service worker com precache do shell) | ✅ PASS | `viewer/public/pwa/sw.js:16` (`SHELL`), `:20-24` (`install` → `cache.addAll(SHELL)` → `skipWaiting`); registro **só na PWA**: `viewer/src/main.tsx:23-25`. `GET /sw.js` no transporte real → `200` |
| **AC-02-04** (orçamento gzip por superfície) | ✅ PASS | Plugin **133.276 B** ≤ 163.840 B; PWA **164.284 B** ≤ 176.128 B (§1). Gate do CI mede **os dois** (`.github/workflows/ci.yml:495-519`) |
| **AC-03-01** (chat do plugin → `POST /api/cortex/chat` com `message`, `session_id`, `autonomy`, `page_context`) | ✅ PASS | `viewer/src/lib/cortex-client.ts:103-111`, `:228-232`; `viewer/src/plugin-routes/cortex.tsx:30` → `<CortexAssistant mode="sidepanel" />` |
| **AC-03-02** (mesmo contrato na PWA) | ✅ PASS | `viewer/src/routes/cortex.tsx:26` renderiza o **mesmo** `CortexAssistant`; `viewer/src/lib/cortex-client.ts` é o mesmo módulo nas duas superfícies |
| **AC-03-03** (resposta do provedor de `cortex_config` com `tool_calls` e `proposal`) | ✅ PASS | `internal/mcp/cortex_chat.go` + `internal/mcp/cortex_handlers_test.go` — suíte Go 100% verde (§4, gate 1) |
| **AC-03-04** (degradação p/ roteador determinístico) | ✅ PASS | `viewer/src/components/cortex-assistant.tsx:694-701` (`catch` → fallback) e `:703-715` (`memory_search` / `memory_doctor` / `memory_get_tags`) |
| **AC-03-05** (plugin mantém layout compacto, sem a navegação da PWA) | ✅ PASS | `viewer/src/components/plugin-topbar.tsx` — sem destino de rota. Bundle do plugin: 0 ocorrências de `plugin-routes`, `cortex-topbar` e de todas as strings exclusivas da PWA. **E2E verde**: `viewer/e2e/app.spec.ts:344` (§4.1) |
| **AC-04-01** (card com campos editáveis) | ✅ PASS | `viewer/src/components/cortex-assistant.tsx:1088-1140` — caminho, categoria, tags, sumário e corpo editáveis |
| **AC-04-02** (campo **opcional** "Vincular a um documento", autocomplete por wikilinks) | ✅ PASS | `viewer/src/components/proposal-link-field.tsx:46-48` (rótulo), `:48-52` (`useWikilinks(trimmed, TARGET_REPOSITORY, …)`), `:54-56` (filtro `isLinkableTitle`); backend `internal/mcp/http_server.go:122` → `internal/mcp/cortex_notes.go:85` (`repository`) → `ListDocuments(ctx, repo, "", "")`. **Escopo correto**: a escrita vai para `repo_central` (`cortex-assistant.tsx:552`) e o autocomplete lista **o mesmo vault** (`proposal-link-field.tsx:14`). **Agora coberto por teste**: `viewer/src/components/proposal-link-field.test.tsx` |
| **AC-04-03** (`relations` tipada quando há vínculo) | ✅ PASS | `viewer/src/lib/queries.ts:292` (`NoteRelation`), `:303` (`relations?`), `:328-330` (`relation.relation ?? "links_to"`). Teste `viewer/src/lib/queries.test.tsx:48-76`; mutante **M2 morreu** |
| **AC-04-04** (sem vínculo, a anotação persiste assim mesmo) | ✅ PASS | `viewer/src/lib/queries.ts:324-333` — spread **condicional** → a chave é omitida da chamada. Teste `viewer/src/lib/queries.test.tsx:28-46` |
| **AC-04-05** (anotação indexada em `documents` + `chunks`, status reportado) | ✅ PASS | `internal/mcp/writer_handlers.go:237` → `compiler.WriteAndSyncNoteWithRevision` → `sync.SyncFileWithRoot`. O card exibe o status: `cortex-assistant.tsx:146`, `:557`, `:1185` |
| **AC-04-06** (`source` e `captured_at` no frontmatter) | ✅ PASS | `viewer/src/components/cortex-assistant.tsx:524` e `:527`; `internal/mcp/cortex_chat.go:526-527` |
| **AC-04-07** (aresta única, sem duplicata) | ✅ PASS | `internal/compiler/note.go:302-305` — só acrescenta `[[rel:<tipo>:<alvo>]]` se o corpo não contiver nem `[[rel:…]]` nem `[[alvo]]` |
| **AC-05-01** (anotação em `notes/capturas/` não conta como órfã) | ✅ PASS | `internal/store/doctor.go:272`. Teste `internal/store/doctor_annotation_test.go:87`; mutante **M1 morreu** |
| **AC-05-02** (fórmula do Health Score inalterada) | ✅ PASS | `git diff internal/store/doctor.go` toca **apenas a query** de órfãos; `CalculateHealthScore` (`internal/store/doctor.go:29`) intocada — `orphanRatio × 40`, teto 30 |
| **AC-05-03** (anotação com aresta continua na listagem normal) | ✅ PASS | `internal/store/doctor_annotation_test.go` — `TotalDocuments == 4` **e** `con-1` (conceito fora de `notes/capturas/`) **tem** de continuar na lista de órfãs → exclusão comprovadamente **por caminho** |
| **AC-06-01** (gate de frontend) | ✅ PASS | `npm run typecheck` → exit 0 · `npm run test` → **157/157** (17 arquivos) · `npm run lint` → exit 0 · `npm run build:pwa` → exit 0 · `npm run build:plugin` → exit 0 |
| **AC-06-02** (gate Go + `gofmt`) | ✅ PASS | `go test -count=1 ./...` → **31/31 pacotes**, **0 falhas**, exit 0 · `gofmt -l .` → **lista vazia** |
| **AC-06-03** (documentação: as duas superfícies **e os dois comandos de build**) | ✅ PASS | `README.md` (`build:pwa` ×2, `build:plugin` ×2, `dist-pwa`, `dist/`) · `docs/README.md` (×1, ×1) · `docs/CLI_GUIDE.md` (×1, ×1) · `CHANGELOG.md` (×1, ×1) — **os quatro** arquivos nomeados no AC |
| **AC-06-04** (CI mede os dois bundles) | ✅ PASS | `.github/workflows/ci.yml:465` (`npm run build` → `build:pwa`), `:468` (`npm run build:plugin`), `:495` `budget_plugin=163840`, `:496` `budget_pwa=176128`, `:498` e `:510` os dois laços; `viewer/package.json:11` — `"build": "npm run build:pwa"` |

**Resultado: 31 PASS · 0 FAIL · 0 NÃO VERIFICÁVEL.**

---

## 3. Sensor de discriminação — 11 mutações, **11 mortas**

Worktree temporário **fora do repositório** (`D:\repo-audit3`, `git worktree add --detach`), com **controle positivo** em cada mutação. Removido ao final (`git worktree remove --force` + `git worktree prune`); diretório apagado do disco e `viewer/node_modules` do repositório principal conferido **intacto** (399 diretórios; **0** pacotes ausentes contra o lockfile de 547, `npm ls --depth=0` limpo).

| # | Mutação | Resultado | Sintoma literal |
| :-- | :--- | :---: | :--- |
| M1 | `internal/store/doctor.go` sem a exclusão `notes/capturas/` | ☠️ **morta** | `doctor_annotation_test.go:87: a anotação em notes/capturas/ foi contada como órfã: capturar não pode degradar o Health Score (ADR-075 D-3)` |
| M2 | `viewer/src/lib/queries.ts` — bloco `relations` removido | ☠️ **morta** | `AssertionError: expected undefined to deeply equal [ { target: 'ADR-074', …(1) } ]` (`queries.test.tsx:66` e `:82`) |
| M3 | `internal/mcp/static_server.go` — tratamento de `.webmanifest` removido | ☠️ **morta** | `static_server_test.go:101: Content-Type inesperado para .webmanifest: "text/plain; charset=utf-8"` |
| M4 | `viewer/src/lib/surface.ts` — `resolveSurface` sempre `"pwa"` | ☠️ **morta** | `surface.test.ts > mapeia "plugin" para a superfície do plugin` |
| M5 | `cortex-assistant.tsx` — spread `relations` removido | ☠️ **morta** | `cortex-assistant.test.tsx > vincula a anotação a um documento existente via \`relations\` (ADR-075)` |
| M6 | `cortex-assistant.tsx` — `source:` fora do frontmatter | ☠️ **morta** | `cortex-assistant.test.tsx > salva a anotação avulsa sem \`relations\` e registra a proveniência no frontmatter (ADR-075)` |
| M7 | `cortex-assistant.tsx` — `captured_at:` fora do frontmatter | ☠️ **morta** | idem M6 |
| M8 | `cortex-assistant.tsx` — `indexStatus` não populado | ☠️ **morta** | idem M6 |
| M9 | `cortex-assistant.tsx` — `ProposalLinkField` nunca recebe o valor | ☠️ **morta** | idem M5 |
| **M10** | `proposal-link-field.tsx` — `TARGET_REPOSITORY` → `undefined` (reverte o **escopo de repositório**) | ☠️ **morta** *(corrigido nesta rodada)* | `proposal-link-field.test.tsx > consulta o repositório onde a anotação será gravada (repo_central)` — `AssertionError: expected undefined to be 'repo_central' // Object.is equality` |
| **M11** | `proposal-link-field.tsx` — filtro `isLinkableTitle` removido (reverte o **filtro de títulos**) | ☠️ **morta** *(corrigido nesta rodada)* | `proposal-link-field.test.tsx > não oferece títulos que não formam um wikilink válido` — `AssertionError: expected <span class="text-white"></span> to be null` |
| — | **Controle positivo** (código restaurado) | ✅ | suíte completa **157/157**, `proposal-link-field.test.tsx` **3/3** |

### 3.1 Sensor do gate de tipos (re-verificado)

`npm run typecheck` = `tsc -b --force`, com `viewer/tsconfig.node.json` incluindo `e2e`. Discriminação com controle dos dois lados:

| Cenário | Resultado |
| :--- | :--- |
| `tsc --noEmit` (script antigo) **com** erro de tipo deliberado em `e2e/pwa.spec.ts` | exit **0**, **nenhum erro** — prova que o script antigo não checava nada |
| `tsc -b --force` **com** o mesmo erro | `e2e/pwa.spec.ts(66,7): error TS2322: Type 'string' is not assignable to type 'number'.` — exit **2** |
| `tsc -b --force` **sem** o erro | exit **0** |

---

## 4. Gates executados

| # | Gate | Comando | Resultado |
| :-- | :--- | :--- | :--- |
| 1 | Suíte Go completa | `go test -count=1 ./...` | ✅ **31/31 pacotes** (30 `ok` + `viewer/node_modules/flatted/golang/pkg/flatted` `[no test files]`), **0 falhas**, exit 0 |
| 2 | Build Go | `go build -v -o bin/mem.exe ./cmd/mem` | ✅ exit 0 · smoke `my-memory dev (commit: none, built: unknown, go: go1.27.0, windows/amd64)` |
| 3 | Formatação Go | `gofmt -l .` | ✅ **lista vazia** |
| 4 | Tipos do frontend | `npm run typecheck` (`tsc -b --force`) | ✅ exit 0 |
| 5 | Testes do frontend | `npm run test` | ✅ **157/157**, **17 arquivos**, exit 0 |
| 6 | Lint do frontend | `npm run lint` | ✅ exit 0 |
| 7 | Builds das duas superfícies | `npm run build:pwa` · `npm run build:plugin` | ✅ exit 0 / exit 0 · **determinístico** (hashes idênticos a execuções anteriores) |
| 8 | Orçamento gzip-9 | §1 | ✅ PLUGIN **133.276 B** ≤ 163.840 (folga 30.564) · PWA **164.284 B** ≤ 176.128 (folga 11.844) |
| 9 | Conteúdo dos bundles | listagem de `dist/` e `dist-pwa/` | ✅ §2, AC-01-03 / AC-01-04 |
| 10 | Árvores de rotas | `routeTree.gen.ts` | ✅ plugin: **só** `/cortex` · PWA: **as seis** |
| 11 | Sensor de discriminação | §3 | ✅ **11 mutações, 11 mortas** |
| 12 | Vazamento entre superfícies | contagem byte a byte | ✅ plugin: **0** em `backlinks`, `Recarregar grafo`, `Busca de símbolos`, `Entrada e saída`, `Desvio semântico`, `Faixa Git`, `markdown-body`, `Score geral`, `Crítico`, `Unificado`, `serviceWorker`, `/sw.js` · PWA: **0** em `plugin-topbar`, `plugin-router`, `plugin-routes`, `side_panel`, `service_worker` |
| 13 | Validadores das 4 specs | `validate_spec.py` · `validate_tasks.py` · `validate_state.py` | ✅ `validate_spec` **0 erros / 0 warnings** · `validate_tasks` **0 erros / 0 warnings** · `validate_state` **0 erros** para a feature executada (as 3 slices de roadmap → 1 erro cada, por desenho — ver R4) |
| 14 | Gate do CI | `.github/workflows/ci.yml` | ✅ `npm run build` é alias de `build:pwa` (`viewer/package.json:11`); o job `frontend` roda as duas builds e mede **os dois** tetos |
| 15 | Coerência spec/ADR/docs | ADR-074 · ADR-075 · `docs/adr/README.md` · `AGENTS.md` | ✅ ADR-074 `Status: Aceito` (`:3`) com **os dois tetos** em `:122` e os números do CI em `:122` · ADR-075 `Status: Aceito` (`:3`) · `docs/adr/README.md` lista as duas como `Aceito` · `AGENTS.md:179` declara os dois tetos e a afirmação "os mesmos tetos do job `frontend` do CI e da spec da feature" é **verdadeira** |

### 4.1 E2E (Playwright) — linha de base comparada

| Arquivo | HEAD (baseline) | 1ª rodada | **3ª rodada (final)** |
| :--- | :--- | :--- | :--- |
| `viewer/e2e/app.spec.ts` | 6 failed / 1 passed (7 testes) | 4 failed / 1 passed | **3 failed / 2 passed** (5 testes) |
| `viewer/e2e/pwa.spec.ts` | (inexistente) | 3 testes, não executáveis | 3 testes, **não executáveis** (R3) |

Os 3 testes que ainda falham (`:135`, `:171`, `:371`) **já falhavam no baseline do HEAD** — são pré-existentes e não foram introduzidos pela entrega. O teste **"deve expor APENAS /cortex"** (`app.spec.ts:344`), criado nesta entrega, **passa**.

---

## 5. Correções da rodada anterior — verificação uma a uma

| ID | Correção | Verificado | Evidência |
| :--- | :--- | :---: | :--- |
| D1 | ADR-074 declara os dois tetos | ✅ | `docs/adr/074-…:122` — "**160 kB (163.840 B) para o plugin** e **172 kB (176.128 B) para a PWA**" + a medição que os motivou |
| D2 | Regra 8 do `AGENTS.md` por superfície | ✅ | `AGENTS.md:179` — e a afirmação "os mesmos tetos do job `frontend` do CI e da spec da feature" é **verdadeira** |
| D3 | Guarda de navegação da PWA → `/index.html` | ✅ | `viewer/e2e/pwa.spec.ts:92`, `:263`, `:372` — satisfazível por construção (prova Playwright: `/index.html` → `/cortex`). Execução: **NÃO VERIFICÁVEL** aqui (R3) |
| D4 | `extensionId` removido + `e2e/` no gate de tipos | ✅ | 0 ocorrências de `extensionId`; `viewer/tsconfig.node.json` → `"include": […, "e2e"]`; sensor em §3.1 |
| D5 | `goto` de `/notes` com `.catch` | ✅ | `viewer/e2e/app.spec.ts:364`; **o teste passa** (`app.spec.ts:344`) |
| D6 | Os quatro arquivos documentam as duas superfícies **e os dois comandos** | ✅ | `README.md` (×2, ×2) · `docs/README.md` (×1, ×1) · `docs/CLI_GUIDE.md` (×1, ×1) · `CHANGELOG.md` (×1, ×1) |
| D7 | `validation.md` escrito por um Verificador independente | ✅ | **este arquivo** — separação `author != verifier` exigida por `.agents/skills/spec-driven/SKILL.md:124` e `validate_state.py:225` |
| D8 | Teste não discriminante removido e mesclado | ✅ | `internal/store/doctor_annotation_test.go` — mutante **M1 morre** (§3) |
| D9 | Caminhos de teste corrigidos | ✅ | `.specs/features/plugin-pwa-split-offline/tasks.md` |
| D10 | `validate_state.py` | ⚠️ parcial | Verde para a feature executada; as 3 slices de roadmap seguem sem `validation.md` (R4) |
| D11 | `fetch` do SW com `.catch` que devolve o shell | ✅ | `viewer/public/pwa/sw.js:85-88` |
| D12 | Números publicados remedidos | ✅ | **133.276 B** (plugin) e **164.284 B** (PWA) nas cinco places, **0** números antigos remanescentes (§1 e §4, gate 8) |
| **R5-b** | Mitigação do vetor de amplificação: `tsbuildinfo` movido para fora de `node_modules` | ✅ | `viewer/tsconfig.app.json` e `viewer/tsconfig.node.json` → `"tsBuildInfoFile": "./.tsbuildinfo/…"`; `viewer/.gitignore:11` → `+.tsbuildinfo/`. **Medido**: `npm run typecheck` escreve **0 arquivos** sob `viewer/node_modules` (0 modificados, 0 novos, 0 removidos) e `viewer/node_modules/.tmp` **deixou de existir**. Ver §6.5 |
| **R1** | Correção extra de escopo ganhou teste próprio | ✅ | `viewer/src/components/proposal-link-field.test.tsx` (3 casos). Mutantes **M10** e **M11** agora **morrem** com os erros literais registrados em §3; controle **157/157** |
| Extra | Filtro de títulos que não formam wikilink válido | ✅ | `proposal-link-field.tsx:23` — `isLinkableTitle` rejeita `#`, `|` e `]`; premissa no parser Go: `internal/parser/wikilinks.go:144` (`|` = alias) e `:154` (`#` = âncora). **Coberto por M11** |

---

## 6. Resposta ao resíduo R5 — **não é regressão desta entrega**

R5 foi levantado na 2ª rodada como "possível amplificação do resíduo pelo `tsc --noEmit` → `tsc -b --force`". **Investigado com experimento controlado. Conclusão: é defeito pré-existente em `internal/ci` e NÃO é imputável a esta entrega.** Além disso, a **única parcela que era imputável** — o `tsc -b --force` gravando dentro de `viewer/node_modules` — **foi mitigada pelo implementador entre as rodadas** (§6.5) e está **verificada por medição**: o gate de tipos não escreve mais nada sob `viewer/node_modules`.

**6.1 O código frágil não foi tocado pela entrega**

`git diff --stat -- internal/ci/` → **vazio**. `internal/ci/ci.go` e `internal/ci/ci_test.go` são **byte-idênticos ao HEAD**. A entrega não pode ter introduzido o bug.

**6.2 Mecanismo — reproduzido sem nenhum npm/tsc envolvido**

O gatilho é o **próprio teste do pacote**:

- `internal/ci/ci_test.go:92-97` cria `viewer/node_modules/mmciprobe/pkg/twopkg/` com `a.go` (`package alpha`) e `b.go` (`package beta`) — **dois `package` conflitantes** — e apaga a árvore no `t.Cleanup`.
- Durante essa janela, um `go list -e ./...` concorrente pode encontrar a pasta como **irresolvível** e **emitir o texto do padrão `./...`** no stdout — **exit 0, stderr vazio**. Capturado byte a byte:
  ```
  30: github.com/FelipeMiiller/my-memory/viewer/node_modules/flatted/golang/pkg/flatted
  31: ./...          ← placeholder do match irresolvível
  ```
- `internal/ci/ci.go:133-136` trata **qualquer** linha que não seja o módulo ou prefixada por ele como **erro duro** → `pacote "./..." fora do modulo "github.com/FelipeMiiller/my-memory"`, e os 4 testes de `internal/ci` que chamam `Packages()` passam a falhar de forma intermitente.
- **Reprodução isolada**: ciclo de vida do probe **sem npm e sem tsc** → anomalia observada. Com `go list -e ./...` sob churn agressivo de `viewer/node_modules` (25 iterações) → **0 anomalias**.

**6.3 O `tsc -b --force` não é o gatilho — medido**

| Medição | Resultado |
| :--- | :--- |
| Diretórios criados/removidos por `npm run typecheck` (`tsc -b --force`) sob `viewer/node_modules` | **0 / 0** — só reescreve `node_modules/.tmp/*.tsbuildinfo` no lugar |
| Diretórios criados/removidos por `npm run test` (vitest) e por `npm run build:pwa` (vite) | **0 / 0** |
| `go test ./internal/ci/` concorrente com `tsc -b --force` | **verde** |
| `go test ./internal/ci/` concorrente com vitest | **verde** |
| `go list -e ./...` sob churn agressivo de `viewer/node_modules` (25 ×) | **0 anomalias** |
| Ciclo de vida do probe **sem npm/tsc** | **anomalia reproduzida** |

Conclusão: a co-esquelação observada na 2ª rodada foi **coincidência de agenda**, não causa. A fragilidade é **intrínseca a `internal/ci`**.

**6.4 Correção mínima sugerida (repo, fora do escopo da Slice 1)**

Em `internal/ci/ci.go:133-136`, tratar o placeholder como o que ele é — um *match irresolvível*, não um pacote de outro módulo — em vez de erro duro:

```go
if imp != module {
    if !strings.HasPrefix(imp, module+"/") {
        if strings.HasPrefix(imp, "./") { // placeholder do padrão expandido
            continue
        }
        return nil, fmt.Errorf("pacote %q fora do modulo %q", imp, module)
    }
    imp = strings.TrimPrefix(imp, module+"/")
}
```

Alternativa equivalente: fazer o teste usar um diretório-probe que o `go list` não consiga classificar como pertencente ao módulo (por exemplo, com o próprio `go.mod`), de modo que a pasta nunca entre na expansão do padrão `./...`.

> [!note]
> **Esta correção NÃO foi aplicada.** O escopo desta entrega é a Slice 1; `internal/ci` é pré-existente e intocado por ela. Tratar a fragilidade — e, se for o caso, dar à suíte E2E uma porta configurável — é matéria de uma spec própria.

### 6.5 Mitigação do vetor de amplificação — aplicada pelo implementador entre as rodadas 2 e 3

A única parcela de R5 que **era** imputável a esta entrega — o fato de `tsc -b --force` gravar dentro de `viewer/node_modules`, enquanto `internal/ci` percorre essa mesma árvore — **foi eliminada**:

| Onde | Antes | Depois |
| :--- | :--- | :--- |
| `viewer/tsconfig.app.json` | `"tsBuildInfoFile": "./node_modules/.tmp/tsconfig.app.tsbuildinfo"` | `"tsBuildInfoFile": "./.tsbuildinfo/tsconfig.app.tsbuildinfo"` |
| `viewer/tsconfig.node.json` | `"tsBuildInfoFile": "./node_modules/.tmp/tsconfig.node.tsbuildinfo"` | `"tsBuildInfoFile": "./.tsbuildinfo/tsconfig.node.tsbuildinfo"` (+ `"lib": ["ES2023", "DOM"]`, exigido pelas specs E2E) |
| `viewer/.gitignore:11` | — | `+.tsbuildinfo/` |

**Medido depois da mitigação:** `npm run typecheck` (`tsc -b --force`) escreve sob `viewer/node_modules` → **0 arquivos modificados, 0 novos, 0 removidos**; `viewer/node_modules/.tmp` **deixa de existir**; o `tsbuildinfo` passa a cair em `viewer/.tsbuildinfo/` (gitignored). O frontend **não toca mais** `viewer/node_modules` durante o gate de tipos.

Re-verificado sob a nova configuração: `npm run typecheck` exit **0** · `npm run lint` exit **0** · `npm run test` **157/157** (17 arquivos) · `npm run build:pwa` e `npm run build:plugin` exit **0**, com os **mesmos hashes** (`index-DBwXK9NA.js` / `index-CNc95tE4.js`) — a mitigação **não** move o bundle.

> [!important]
> Com a mitigação, o R5 restante é **exclusivamente** a fragilidade pré-existente de `internal/ci` (§6.1–§6.3), que **não** depende de npm, de `tsc` nem de nenhum artefato desta entrega. **R5 deixa de ter qualquer parcela imputável à Slice 1.**

---

## 7. Dívida residual (não bloqueante)

### 🟡 R3 — **Minor** · suíte E2E ainda vermelha; a spec da PWA não é executável neste ambiente

Os 3 testes pré-existentes de `app.spec.ts` (`:135`, `:171`, `:371`) continuam falhando — **pré-existentes no HEAD** (baseline: 6 falhas) e **fora do escopo desta entrega**; o CI não executa E2E (nenhum passo `playwright`/`test:e2e` em `ci.yml`). Os 3 testes de `viewer/e2e/pwa.spec.ts` **não puderam ser executados aqui**: exigem um servidor MCP em `http://localhost:8080` e a PWA publicada em `.mymemory/www/app/`; a porta 8080 desta máquina está ocupada por um serviço **alheio** (Adminer) e o teste fixa a porta por constante (`pwa.spec.ts:3`), que esta auditoria não pode alterar. **A correção D3 foi verificada por construção**: a asserção agora mira `${MCP_BASE}/index.html` (`:92`, `:263`, `:372`), e o comportamento `"/index.html" → "/cortex"` foi provado empiricamente com Playwright sobre o build real (§2, AC-01-05). **Status: NÃO VERIFICÁVEL por execução neste ambiente**; verificável por qualquer máquina com a porta 8080 livre. *Melhoria de 1 linha para uma spec própria: tornar `MCP_BASE` configurável por variável de ambiente.*

### 🟡 R4 — **Minor** · `validate_state.py` sai com 1 erro nas 3 slices de roadmap

`.specs/features/plugin-pwa-split-auth/`, `plugin-pwa-split-offline-reading/` e `plugin-pwa-split-sync-curation/` não têm `validation.md` — **por desenho**, são slices **não executadas** (o escopo desta entrega é a Slice 1). O cross-check **repo-wide** passa com **0 erros**; o gate de estado, aplicado às 4 specs, reporta 1 erro por slice de roadmap. *Correção mínima: o gate de estado deve ser aplicado apenas a features executadas, ou o validador deve reconhecer um marcador `status: planned`.*

### 🟡 R5 — **Minor, pré-existente e NÃO imputável a esta entrega** · fragilidade de `internal/ci`

Ver §6, com a investigação completa, a reprodução isolada e a correção mínima proposta. **Não bloqueia a entrega** e **não é regressão dela**: `internal/ci` é byte-idêntico ao HEAD. A parcela que era imputável (o `tsc -b --force` gravando sob `viewer/node_modules`) **foi mitigada** — ver §6.5.

---

## 8. Verificações de ambiente e integridade do repositório

- ✅ **Nenhum arquivo do repositório foi alterado por esta auditoria**, exceto este `validation.md`. `git status --porcelain` devolve **57 entradas**. A linha de base desta rodada (capturada às 07:21:4x) tinha 56; a 57ª é `M viewer/tsconfig.app.json`, **escrita pelo implementador às 07:21:53** — a mitigação do vetor de amplificação de R5 (§6.5), aplicada na fronteira de início desta sessão e portanto **posterior** à minha captura de linha de base. Nenhuma outra diferença; nenhuma escrita minha no repositório além deste `validation.md`.
- ✅ `gofmt -l .` vazio **após** todas as operações.
- ✅ Worktree temporário `D:\repo-audit3` **removido**: saiu de `git worktree list` e do disco; a junction `node_modules` foi removida com `cmd rmdir` (sem `/s`), e `viewer/node_modules` do repositório principal foi conferido **intacto** — **0** pacotes ausentes contra o lockfile (547 declarados) e `npm ls --depth=0` limpo.
- ✅ Artefatos de build (`viewer/dist/`, `viewer/dist-pwa/`) e `viewer/test-results/` são gitignored; `viewer/test-results/` foi removido. `bin/mem.exe` é gitignored (`.gitignore:2`).
- ✅ O servidor MCP usado nas provas end-to-end foi encerrado (`mem.exe` restantes: **0**). `.mymemory/www/app/` é raiz gerada e gitignored (`.gitignore`: `.mymemory/`), regenerada por `make viewer`.
- ⚠️ Os worktrees em `D:\.minimax\scratch\subagents\*` são pré-existentes e não foram tocados.
