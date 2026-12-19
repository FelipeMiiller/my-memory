# Feature: plugin-pwa-split-offline

- **Spec ID**: `plugin-pwa-split-offline`
- **Created**: 2026-12-04
- **Owner**: Felipe Miiller
- **Source**: ADR-074 (Aceito), ADR-075 (Aceito)
- **Related**: ADR-074 · ADR-075 · ADR-070 · ADR-071 · ADR-073 · ADR-069 · ADR-064 · ADR-056 · ADR-041 · ADR-009
- **Scope desta spec**: **Slice 1 — Separação**. As Slices 2–4 estão descritas em "Roadmap das Slices Futuras" e não são executadas aqui.

---

## Problem Statement

O `viewer/` produz **um único bundle** (`viewer/dist/`) que atende três superfícies ao mesmo tempo: a SPA servida pelo transporte HTTP do MCP (ADR-059), o **Side Panel** da extensão MV3 (ADR-070) e a aba cheia da extensão. A única distinção entre elas é um desvio de runtime em `viewer/src/routes/index.tsx:37` (`window.location.protocol === "chrome-extension:"` → navega para `/cortex`), que **não remove** as rotas `/notes`, `/graph`, `/code` e `/drift` do bundle do plugin.

Dessa sobreposição decorrem quatro problemas medidos:

1. **Superfícies sobrepostas.** O Side Panel expõe cinco rotas para uma função que é *captura + chat*. O editor Markdown, o grafo e o Code Graph são código morto dentro do plugin — e pesam no orçamento de 160 kB gzip-9, que hoje está em ~163.314 B de 163.840 B (99,7% cheio).
2. **Não existe PWA.** `viewer/public/` contém apenas o `manifest.json` MV3, `background.js` e `content-script.js`. Não há `manifest.webmanifest` nem service worker: a SPA não é instalável e não lê notas sem rede (ADR-074 §3).
3. **O chat não tem conceito de anotação.** O Cortex captura a página, o chat responde e a proposta vira `.md` — mas o card de proposta (`viewer/src/components/cortex-assistant.tsx:1029-1145`) **não tem campo para vincular a um documento existente**. O usuário não consegue "buscar documento ou gerar outro": o `GET /api/cortex/notes/wikilinks` e a tool `memory_search` existem no backend e não estão acessíveis a partir da captura.
4. **Anotação avulsa penaliza o Health Score.** A contagem de órfãos do `mem doctor` (`internal/store/doctor.go:257`) exclui apenas `docs/adr/`, `.specs/`, `.agents/skills/`, `.memory/` e `.github/`. Uma anotação em `notes/capturas/` sem aresta conta como órfã, e a fórmula `orphanRatio × 40` (teto 30) degrada o Cérebro em até 30 pontos — capturar é punido.

A ADR-074 (Aceito) decide a separação em duas superfícies e a ADR-075 (Aceito) decide o contrato da anotação. Esta spec executa a **Slice 1** dessas decisões.

---

## Out of Scope

| Item | Motivo |
| :--- | :--- |
| **Autenticação no transporte HTTP** (token, allowlist de `Origin`, rate limit, fail-closed em bind não-loopback) | É a **Slice 2**. A Slice 1 mantém as duas superfícies em `localhost`, compatível com o estado atual. Nenhuma exposição à internet é feita nesta slice. |
| **Leitura offline** (`GET /api/cortex/notes/content`, `persistQueryClient`, outbox de escrita) | É a **Slice 3**. Depende do endpoint REST cacheável, que não existe. |
| **Sync com Google Drive (OAuth)** e **`mem note rename`** com reescrita de wikilinks | É a **Slice 4**. Envolve credenciais OAuth e identidade canônica do nó (ADR-066). |
| **Chrome Prompt API** para sumarização local no plugin | É a **Slice 4**. Não substitui o LLM do servidor para o chat. |
| **`POST /api/cortex/sessions/{id}/to-note`** (materializar conversa inteira como nota) | É distinto da anotação de captura. Fica na Slice 4. |
| **Multi-tenant** (`repo_id` na sessão, escopo por tool MCP) | A ADR-074 não decide multi-tenant: o uso previsto é pessoal. |
| **Remover o `viewer/`** ou reescrever a SPA | Não há reescrita. A base de código é **compartilhada**; só a *superfície* muda. |
| **Telas 6/7/8 do plugin** (editor, grafo, code graph) | São, por definição, da PWA. O plugin é captura + chat. |

---

## Assumptions & Open Questions

| Premissa / Questão | Escolha Adotada | Racional | Confirmada? |
| :--- | :--- | :--- | :--- |
| Como o build distingue as duas superfícies? | Variável de ambiente `VITE_SURFACE` (`plugin` \| `pwa`), lida no `vite.config.ts` | A ADR-074 §1 fixa `VITE_SURFACE`. A flag é resolvida **no build**, não em runtime — assim o bundle do plugin não carrega o código do PWA. | Sim |
| Como o bundle do plugin fica sem as rotas do PWA? | Duas árvores de rotas geradas: `src/routes/` (PWA, 6 rotas) e `src/plugin-routes/` (plugin, 2 rotas), ambas versionadas | O `@tanstack/router-plugin` gera a árvore a partir de `routesDirectory`. Duas pastas = dois bundles **garantidamente** separados, sem depender de tree-shaking de `import.meta.env` (que não elimina efeitos colaterais de módulo como `createFileRoute()`). | Sim |
| O `manifest.webmanifest` precisa de Content-Type especial no Go? | Sim — `application/manifest+json` registrado explicitamente no handler estático | `mime.TypeByExtension(".webmanifest")` devolve `""` no Go; sem registro explícito o Chrome recusa a instalação. | Sim |
| O PWA usa `vite-plugin-pwa`? | **Não.** Service worker e manifesto são escritos à mão, sem dependência nova | O orçamento gzip-9 está em 99,7% (163.314 B / 163.840 B). O Workbox adicionaria peso ao bundle e não cabe. A Slice 1 precisa de um SW simples (precache do shell + network-first), que cabe em algumas linhas. | Sim |
| Anotação avulsa conta como órfã no `mem doctor`? | **Não** — `notes/capturas/` passa a ser excluído da contagem, por caminho | ADR-075 D-3. Capturar não pode degradar o Health Score do Cérebro. A exclusão é por caminho, não por estado. | Sim |
| A anotação pode ser vinculada a um documento existente? | Sim, **opcional** — campo no card de proposta com autocomplete por `GET /api/cortex/notes/wikilinks` | ADR-075 D-2. A aresta é criada pelo parâmetro `relations` de `memory_write_note`, já suportado pelo writer (materializado como `[[rel:links_to:TARGET]]`, de forma idempotente). | Sim |
| A origem da captura fica no corpo da nota? | Não — vai para o frontmatter (`source`, `captured_at`) | ADR-075 D-4. `mergeFrontmatter` preserva chaves desconhecidas (ISSUE-013), então `source`/`captured_at` sobrevivem à gravação sem alteração no backend Go. | Sim |
| O chat da PWA e o do plugin compartilham a mesma implementação? | Sim — `CortexAssistant` é o mesmo componente nas duas superfícies | O usuário pediu "os dois têm que ter chat com inteligência artificial". Divergir criaria duas implementações do contrato `/api/cortex/chat` para manter. | Sim |
| O shell e a barra de navegação são compartilhados entre as superfícies? | **Não.** Cada superfície tem `__root.tsx`, topbar, entry e roteador próprios; só os *pieces* (providers, error boundary, chat, biblioteca de cliente) são compartilhados | Separar o chrome é o ponto: o plugin não deve carregar o código de navegação do PWA (Notas, Grafo, Code Graph, Drift), que é justamente o peso morto que o ADR-074 §1 quer eliminar. | Sim |
| O que acontece com o `manifest.json` MV3 no bundle da PWA? | Não é copiado para a PWA, e vice-versa | Os dois manifestos são **mutuamente exclusivos** por natureza (ADR-074 §1). O MV3 usa `side_panel`/`background.service_worker`; o PWA usa `start_url`/`display`/`icons`. | Sim |
| O orçamento de gzip é o mesmo para as duas superfícies? | **Não** — 160 kB para o plugin e 172 kB para a PWA | Medido: o plugin fica em ~133 kB (folga de 31 kB), a PWA em ~164 kB. O renderizador `@tanstack/markdown` — que existe **só** na PWA — custa 8.373 B gzip isoladamente. Com um teto único de 160 kB, a PWA ficaria com 59 bytes de folga: qualquer linha nova quebraria o CI. A ADR-074 já registrava essa pressão (o teto era de 163.840 B e o bundle já media 163.314 B). O teto do plugin **não muda** — é o artefato que estava inflado. | Sim |

Open questions: none.

---

## User Stories

### US-01: Duas superfícies a partir da mesma base de código

Como dono do Cérebro,
Quero que o plugin e a PWA sejam artefatos separados, construídos do mesmo código,
Para que cada um carregue apenas o que precisa e possa evoluir sem arrastar o outro.

**Acceptance Criteria**:

1. WHEN o build é executado com `VITE_SURFACE=plugin` THEN o bundle gerado SHALL conter a rota `/cortex` e SHALL NOT conter as rotas `/notes`, `/graph`, `/code` nem `/drift`.
2. WHEN o build é executado com `VITE_SURFACE=pwa` THEN o bundle gerado SHALL conter as seis rotas `/`, `/cortex`, `/notes`, `/graph`, `/code` e `/drift`.
3. WHEN o bundle do plugin é empacotado THEN ele SHALL conter `manifest.json` (MV3), `background.js` e `content-script.js` e SHALL NOT conter `manifest.webmanifest`.
4. WHEN o bundle da PWA é publicado THEN ele SHALL conter `manifest.webmanifest` e `sw.js` e SHALL NOT conter `manifest.json` (MV3), `background.js` nem `content-script.js`.
5. WHEN o plugin é carregado em `/` ou `/index.html` THEN o roteador SHALL redirecionar para `/cortex`, e WHEN a PWA é carregada em `/index.html` THEN o roteador SHALL redirecionar para `/cortex`.
6. WHEN o build da PWA é executado THEN a árvore de rotas gerada SHALL ser versionada em `viewer/src/routes/routeTree.gen.ts`, e WHEN o build do plugin é executado THEN a árvore gerada SHALL ser versionada em `viewer/src/plugin-routes/routeTree.gen.ts`.
7. WHEN o bundle do plugin é empacotado THEN ele SHALL ter **shell e barra de navegação próprios** (`src/plugin-routes/__root.tsx` + `src/components/plugin-topbar.tsx`) e SHALL NOT importar o shell ou a barra de navegação da PWA (`src/routes/__root.tsx` + `src/components/cortex-topbar.tsx`).
8. WHEN o bundle do plugin é empacotado THEN ele SHALL ter **entry e roteador próprios** (`src/plugin-main.tsx` + `src/plugin-router.tsx`) e SHALL NOT importar `src/main.tsx` nem `src/router.tsx`.

### US-02: PWA instalável e servida com o Content-Type correto

Como usuário do Cérebro em outra máquina,
Quero instalar a viewer como aplicativo e continuar lendo minhas notas,
Para que o Cérebro esteja disponível mesmo fora do ambiente de desenvolvimento.

**Acceptance Criteria**:

1. WHEN o cliente requisita `/manifest.webmanifest` ao servidor MCP THEN a resposta SHALL ter `Content-Type: application/manifest+json`.
2. WHEN o navegador serve a PWA em contexto seguro THEN o `manifest.webmanifest` SHALL declarar `display: standalone`, `start_url` e `icons`.
3. WHEN a PWA é carregada em contexto seguro THEN o navegador SHALL registrar um service worker que faz *precache* do shell da aplicação.
4. WHEN o build da PWA ou do plugin é gerado THEN o total de `dist/assets/*.js` comprimido com `gzip -9` SHALL ser menor ou igual ao teto **da própria superfície**: 163.840 B (160 kB) para o plugin e 176.128 B (172 kB) para a PWA.

### US-03: Chat com inteligência artificial nas duas superfícies

Como usuário que pesquisa na web e no cofre,
Quero conversar com a IA no plugin e na PWA,
Para que a inteligência seja a mesma, com o mesmo contrato e as mesmas ferramentas.

**Acceptance Criteria**:

1. WHEN o usuário envia uma mensagem no chat do plugin THEN o cliente SHALL chamar `POST /api/cortex/chat` com `message`, `session_id`, `autonomy` e o `page_context` capturado da aba ativa.
2. WHEN o usuário envia uma mensagem no chat da PWA THEN o cliente SHALL chamar `POST /api/cortex/chat` com o mesmo contrato de payload.
3. WHEN um provedor de LLM está configurado em `cortex_config` THEN a resposta do chat SHALL ser produzida pelo provedor configurado e SHALL incluir `tool_calls` e `proposal` quando aplicável.
4. WHEN o endpoint `/api/cortex/chat` está indisponível THEN o chat SHALL degradar para o roteador determinístico local sem perder a composição da mensagem.
5. WHEN o chat é renderizado no plugin THEN a interface SHALL manter o layout compacto do Side Panel e SHALL NOT renderizar a barra de navegação do PWA.

### US-04: Anotação com vínculo opcional a documento (ADR-075)

Como curador do Cérebro,
Quero salvar a captura como anotação e, se quiser, vinculá-la a um documento que já existe,
Para que a anotação não precise nascer órfã e o trabalho de conectar fique a um clique.

**Acceptance Criteria**:

1. WHEN o Cortex propõe uma anotação THEN o card SHALL exibir campos editáveis de caminho relativo, categoria, tags, sumário e corpo.
2. WHEN o card de proposta é renderizado THEN ele SHALL exibir um campo **opcional** "Vincular a um documento", cujo autocomplete consulta `GET /api/cortex/notes/wikilinks`.
3. WHEN o usuário escolhe um documento no campo de vínculo THEN a gravação SHALL enviar `relations: [{ "target": "<alvo>", "relation": "links_to" }]` para `memory_write_note`.
4. WHEN o usuário **não** escolhe documento THEN a gravação SHALL ocorrer **sem** `relations` e a anotação SHALL ser persistida assim mesmo.
5. WHEN a anotação é gravada THEN ela SHALL estar indexada no banco (`documents` e `chunks`) e o card SHALL reportar o status da indexação devolvido pela tool.
6. WHEN a anotação é gravada THEN o frontmatter resultant SHALL conter `source` (URL de origem) e `captured_at` (instante da captura).
7. WHEN a anotação é gravada com `relations` THEN o corpo resultant SHALL conter exatamente uma referência ao alvo, e WHEN o corpo já a contiver THEN o writer SHALL NOT duplicá-la.

### US-05: Anotação avulsa não degrada o Health Score

Como dono de um Cérebro que captura todos os dias,
Quero que capturar não seja punido pelo diagnóstico,
Para que o Health Score continue medindo saúde do conhecimento e não volume de capturas.

**Acceptance Criteria**:

1. WHEN `mem doctor` roda sobre um repositório que contém notas em `notes/capturas/` THEN essas notas SHALL NOT ser contadas em `orphan_notes`.
2. WHEN a lista de caminhos *by-design* excluídos da contagem de órfãos muda THEN a fórmula do Health Score (`orphanRatio × 40`, teto 30) SHALL permanecer inalterada.
3. WHEN uma anotação em `notes/capturas/` possui aresta de saída THEN ela SHALL continuar constando da listagem normal de notas do vault.

### US-06: Documentação e gates

Como mantenedor do repositório,
Quero que a separação esteja documentada e coberta por gates automáticos,
Para que as duas superfícies não voltem a se misturar sem ninguém perceber.

**Acceptance Criteria**:

1. WHEN o código da viewer é alterado THEN `npm --prefix viewer run typecheck`, `npm --prefix viewer run test` e `npm --prefix viewer run build` SHALL passar.
2. WHEN o backend Go é alterado THEN `go test -count=1 ./...` e `gofmt -l .` SHALL passar, com `gofmt -l .` devolvendo lista vazia.
3. WHEN a documentação é conferida THEN `README.md`, `docs/README.md`, `docs/CLI_GUIDE.md` e `CHANGELOG.md` SHALL descrever as duas superfícies e o comando de build de cada uma.
4. WHEN o pipeline de CI roda THEN o job `frontend` SHALL medir o orçamento gzip-9 do bundle da PWA **e** do bundle do plugin.

---

## Roadmap das Slices Futuras

Estas slices **não** são executadas por esta spec. Estão aqui para fixar a ordem e o pré-requisito de cada uma.

| Slice | Escopo | Pré-requisito | ADR |
| :--- | :--- | :--- | :--- |
| **Slice 2 — Autenticação** | Token no transporte HTTP (precedência flag > env > config), comparação em tempo constante, allowlist de `Origin`, rate limit, **fail-closed** quando o bind não é loopback | Slice 1 | ADR-074 §2, ADR-050 |
| **Slice 3 — Offline** | `GET /api/cortex/notes/content` cacheável, `persistQueryClient` (IndexedDB), outbox de escrita idempotente | Slice 2 | ADR-074 §3, ADR-044 |
| **Slice 4 — Sync e Curadoria** | Adapter de sync do Google Drive (OAuth `drive.file`), `mem note rename` com reescrita de wikilinks, Chrome Prompt API no plugin, `POST /api/cortex/sessions/{id}/to-note` | Slice 3 | ADR-074 §5, §6, §7 |

> [!warning]
> **A Slice 2 é pré-requisito de qualquer exposição do `mem.exe` fora de loopback.** Enquanto ela não existir, o inventário de controles da ADR-059 ("Autenticação ❌ nenhuma") permanece verdadeiro e o binário não deve ser exposto à internet.

---

## Requirement Traceability

| Requirement ID | Acceptance Criteria | Component / Path | Status |
| :--- | :--- | :--- | :--- |
| REQ-01 | AC-01-01, AC-01-02, AC-01-03, AC-01-04, AC-01-05, AC-01-06, AC-01-07, AC-01-08 | `viewer/vite.config.ts`, `viewer/src/plugin-routes/`, `viewer/src/routes/`, `viewer/src/components/plugin-topbar.tsx` | in tasks |
| REQ-02 | AC-02-01, AC-02-02, AC-02-03, AC-02-04 | `internal/mcp/static_server.go`, `viewer/public/pwa/manifest.webmanifest`, `viewer/public/pwa/sw.js` | in tasks |
| REQ-03 | AC-03-01, AC-03-02, AC-03-03, AC-03-04, AC-03-05 | `viewer/src/components/cortex-assistant.tsx`, `viewer/src/lib/cortex-client.ts` | in tasks |
| REQ-04 | AC-04-01, AC-04-02, AC-04-03, AC-04-04, AC-04-05, AC-04-06, AC-04-07 | `viewer/src/components/cortex-assistant.tsx`, `viewer/src/lib/queries.ts`, `viewer/src/lib/cortex-client.ts` | in tasks |
| REQ-05 | AC-05-01, AC-05-02, AC-05-03 | `internal/store/doctor.go` | in tasks |
| REQ-06 | AC-06-01, AC-06-02, AC-06-03, AC-06-04 | `.github/workflows/ci.yml`, `README.md`, `docs/README.md`, `docs/CLI_GUIDE.md`, `CHANGELOG.md` | in tasks |
