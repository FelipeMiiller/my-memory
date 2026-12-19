# ADR-074: Plugin de Captura e PWA de Ingestão como Superfícies Separadas, com Autenticação, OAuth e Leitura Offline

* Status: Aceito
* Decisores: Felipe Miiller
* Data: 2026-11-28
* Requisito / Origem: [[docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md|ADR-069]], [[docs/adr/070-extensao-chrome-smart-capture-e-chat-jarvis.md|ADR-070]], [[docs/adr/071-agente-ia-navegador-cortex-chrome-extension-mcp-e-memoria.md|ADR-071]], [[docs/adr/073-persistencia-cortex-propostas-provedor-llm-e-caminhos-relativos.md|ADR-073]], [[docs/adr/021-servidor-mcp-com-transporte-http-sse.md|ADR-021]], [[docs/adr/050-threat-model-owasp-llm-top-10-aplicado-ao-mymemory.md|ADR-050]]
* Spec: `.specs/features/plugin-pwa-split-offline/`

---

## Contexto e Declaração do Problema

O produto atual tem **uma única superfície web** (`viewer/`) que atende a três usos diferentes ao mesmo tempo: a SPA servida pelo transporte HTTP do MCP, o Side Panel da extensão MV3, e (de forma implícita) o painel de métricas. Isso produziu quatro problemas medidos:

1. **Sobreposição de superfícies**: o Side Panel da extensão expõe as cinco rotas (`/cortex`, `/notes`, `/graph`, `/code`, `/drift`), mas a extensão é um **agente de captura no navegador** (Smart Capture de HTML + chat auxiliar); a ingestão do Cérebro e a leitura de repositórios pertencem a outra superfície. Hoje a única distinção é um `if (window.location.protocol === "chrome-extension:")` que redireciona para `/cortex` (`viewer/src/routes/index.tsx:37`).

2. **Ausência de autenticação no transporte HTTP**: o transporte não tem token, API key nem allowlist de `Origin`. O inventário de controles da [[docs/adr/059-spa-react-vite-em-viewer-servida-pelo-mcp.md|ADR-059]] já registra "Autenticação ❌ nenhuma", "Rate limit ❌", "allowlist de Origin ❌". Medido nesta rodada contra o servidor em execução: `PUT /api/cortex/config` sem credencial é aceito e persistido (permite redirecionar `llm_base_url` e, com isso, exfiltrar a chave do provedor de LLM pelo header `Authorization: Bearer` emitido em `internal/mcp/cortex_chat.go:709`); e `POST /mcp` com `Origin: https://site-malicioso.example` recebe `Access-Control-Allow-Origin: *` e executa `memory_search` de verdade, devolvendo dados do vault. Com `llm_provider` ativo, a ausência de auth é um caminho de vazamento de segredo.

3. **Não há PWA instalável nem leitura offline**: `viewer/public/` contém apenas `manifest.json` (MV3, com `side_panel`), `background.js` e `content-script.js`. Não há `manifest.webmanifest`, não há service worker, e portanto não há instalabilidade nem leitura de notas sem rede. O `memory_read_note` é servido por `POST /mcp` (JSON-RPC), que **não é cacheável** por service worker.

4. **Persistência de arquivo não implementada**: a ADR-069 decide o Cérebro em repositório GitHub privado com sincronização "Obsidian Git", mas o botão "Sincronização com GitHub" na UI (`viewer/src/components/settings-dialog.tsx:201`) apenas persiste `githubRepo`/`githubToken`/`githubBranch` em `localStorage` — não existe implementação de `push` (busca por `git push` / `api.github.com` / `/contents/` em `internal/`, `cmd/` e `viewer/src/` não retorna qualquer chamada de rede). É UI que promete e não cumpre.

Além disso, o usuário busca um **segundo cérebro** ("meu-segundo-cerebro") em outra máquina, com duas exigências simultâneas: (a) servidor online que gerencie os arquivos; (b) **continuar lendo os `.md` quando a internet cair**.

---

## Decisões do Dono (2026-11-28)

| ID | Decisão |
| :--- | :--- |
| **D-1** | **Provedor de LLM: OpenAI** (ou compatível), configurado em `cortex_config` (ADR-073). A chave permanece no Postgres do servidor e **nunca** no bundle do browser. |
| **D-2** | **Topologia: o próprio `mem.exe` é o backend online**, com autenticação adicionada ao binário. Não há backend web separado. O `mem.exe` continua sendo também o servidor local do plugin. |
| **D-3** | **Persistência: Postgres para tudo** (índice, conteúdo, sessões, config). O `.md` no Google Drive é **espelho de arquivo**, não a fonte de verdade no banco. |
| **D-4** | **Não usar `appDataFolder` do Google Drive** como cofre de arquivos. Usar pasta normal do Drive (já configurada: `central_vault.path` → `G:\My Drive\central-memory`), preservando compatibilidade com o Obsidian. `appDataFolder` fica como *adapter* opcional de backup, não como cofre. |

---

## Opções Consideradas

### Opção A: `appDataFolder` do Google Drive como cofre de arquivos
Pasta oculta no Drive, escopo OAuth `drive.appdata` **não sensível**, custo de storage zero, invisível na interface do Drive. **Rejeitada:** a documentação oficial do Google estabelece três travas que quebram requisitos já decididos — (i) *"The application data folder is deleted when a user uninstalls your app"* (o backup some com a desinstalação); (ii) *"You can't share files or folders inside the application data folder"* (impede abrir no Obsidian, contradizendo a ADR-069); (iii) *"Only the application that created the data in the `appDataFolder` can access it"* (o `mem.exe` e o cliente web precisariam de credenciais OAuth distintas). Ver também ADR-046: um adapter opcional só entra com critério de promoção explícito.

### Opção B: Backend web novo e separado (Go), com `mem.exe` permanecendo local
O PWA falaria com um serviço web dedicado (Postgres + Drive API, auth, multi-tenant por `repo_id`); o `mem.exe` continuaria apenas em `localhost`. **Rejeitada pelo dono** (D-2) em favor de reutilizar o `mem.exe`, aceitando-se a adição de autenticação ao binário. Registrado o trade-off: o `mem.exe` tem acesso total ao disco, ao Git e ao Postgres do dono, portanto a superfície de rede do binário passa a ser uma decisão de segurança de primeira ordem — e não pode ser mitigada apenas por reverse proxy.

### Opção C: Plugin e PWA como superfícies separadas sobre o `mem.exe` com auth, PWA instalável e leitura offline (Escolhida)

---

## Decisão Tomada

### 1. Duas superfícies, uma base de código

O `viewer/` passa a produzir **dois bundles** a partir da mesma base, distinguidos por uma flag de build `VITE_SURFACE` (`plugin` | `pwa`):

| Superfície | Bundle | Rotas | Papel |
| :--- | :--- | :--- | :--- |
| **Plugin (MV3)** | `viewer/dist/` | `/cortex` apenas | Agente de captura: Smart Capture do HTML da aba + chat auxiliar que usa o `page_context` sanitizado. Escrita permitida **somente** no Cérebro (`repo_central`), conforme a ADR-069. |
| **PWA** | `viewer/dist-pwa/` | `/cortex`, `/notes`, `/graph`, `/code`, `/drift` | Editor e ingestão do Cérebro + leitura de repositórios **somente leitura** (a guarda `isReadOnlyRepo` em `viewer/src/routes/notes.tsx:164` já existe e é preservada). |

Os dois `manifest.json` são **mutuamente exclusivos** por natureza: o MV3 usa `side_panel`/`background.service_worker`; o PWA usa `start_url`/`display`/`icons`. Nenhum `manifest.webmanifest` pode ser reutilizado do MV3.

### 2. Autenticação no próprio `mem.exe` (D-2)

O transporte HTTP deixa de ser anônimo:

- **Flag/config**: `mcp.auth_token` no config global (`~/.memory/config.yaml`) e/ou flag `--api-key`, com precedência **flag > env (`MEM_AUTH_TOKEN`) > config**. Ausência de token configurado com bind não-loopback é **erro de inicialização (fail-closed)**, nunca servidor anônimo.
- **Verificação**: header `Authorization: Bearer <token>` comparado em **tempo constante** (`crypto/subtle.ConstantTimeCompare`), applied a **todas** as rotas mutáveis e de leitura (`/mcp`, `/api/cortex/*`).
- **`Origin` allowlist**: `Access-Control-Allow-Origin` deixa de ser `*` quando há allowlist configurada; `*` permanece apenas para o modo loopback sem token (compatibilidade com o plugin local).
- **Rate limit** por token e por IP nas rotas de chat e escrita.
- **A extensão carrega o token**: o plugin MV3 o obtém de `chrome.storage` (comando de configuração no popup) e o envia como `Authorization`. O fallback `http://localhost:8080` de `mcpBaseUrl()` (`viewer/src/lib/mcp-client.ts:68`) continua funcionando em modo local.
- **PWA**: o token é prompt no primeiro acesso e guardado em `localStorage`/`chrome.storage` da PWA.

> [!warning]
> A ADR-050 permanece `Proposed`. Esta decisão **não** a substitui: o vetor "MCP — transporte" (Origin spoofing, token passthrough) permanece parcialmente aberto e a spec deve declarar explicitamente o que **não** fecha.

### 3. PWA instalável e leitura offline (service worker + cache de dados)

- **`manifest.webmanifest` + service worker** gerados por `vite-plugin-pwa` (Workbox) no bundle da PWA: *precache* do shell (`/assets/*`), *network-first* para a API. Service worker exige **contexto seguro** (`https://` ou `localhost`).
- **Content-Type do manifesto**: Go não conhece `.webmanifest` (`mime.TypeByExtension(".webmanifest")` retorna `""`), e `http.ServeContent` (`internal/mcp/static_server.go:231`) não serviria o manifesto com o tipo correto — o Chrome recusa instalar sem `application/manifest+json`. O handler estático **registra o tipo explicitamente**.
- **CSP**: a baseline de `internal/mcp/static_server.go:38` tem `connect-src 'self'`, que bloqueia a PWA ao falar com o backend em outra origem. A allowlist de `connect-src` passa a incluir a origem do backend configurada.
- **Cache de dados**: a leitura de nota precisa ser servida por **GET** para ser cacheável (o `POST /mcp` JSON-RPC não é). Duas camadas complementares:
  - **`GET /api/cortex/notes/content?path=...`** — endpoint REST de leitura de conteúdo, cacheável pelo Workbox com `stale-while-revalidate`.
  - **`persistQueryClient` do TanStack Query** (IndexedDB) — persiste o cache de queries já existente (`useNoteContent`, `useNotesSummary` em `viewer/src/lib/queries.ts:148`), com `gcTime ≥ maxAge` e `buster` de versão.
- **Fila de escrita offline**: edições feitas offline vão para uma **outbox** no IndexedDB e são reprocessadas quando a rede volta, reusando o padrão de outbox idempotente da ADR-044 (writer atômico + reprojeção idempotente). A escrita permanece sujeita à guarda da ADR-069 (só `repo_central` grava em disco).

### 4. Conversa como nota

O `POST /api/cortex/chat` persiste a sessão em `cortex_sessions` (ADR-073). Falta a peça que o dono chamou de "deixar toda a nossa conversa de chat como anotação":

- **Endpoint `POST /api/cortex/sessions/{id}/to-note`** que materializa a sessão em `.md` no Cérebro, com frontmatter canônico (`category`, `summary`, `tags`, `date`) e o transcript como corpo.
- **Gatilho duplo**: botão explícito "Salvar conversa como nota" no chat **e** opção de materialização automática ao arquivar a sessão.
- O conteúdo **não** é gravado direto em repositório de código (ADR-069); a gravação no Cérebro passa pelo fluxo de proposta já existente.

### 5. Sync de arquivo com o Google Drive (D-3, D-4)

O `mem.exe` ganha um **adapter de sync** que materializa os `.md` do Cérebro numa pasta normal do Google Drive (não `appDataFolder`):

- **OAuth**: `golang.org/x/oauth2/google` + `google.golang.org/api/drive/v3`. O `goth` (markbates/goth) foi considerado e **rejeitado para este caso**: ele é um provedor OAuth de sessão em cookie, orientado a *login de usuário web*, e não a *sync de arquivos*; o provider `google` do goth assenta sobre `golang.org/x/oauth2` de qualquer forma.
- **Escopo**: `https://www.googleapis.com/auth/drive.file` (acesso mínimo aos arquivos criados pelo app).
- **Sync incremental**: `files.list` com `spaces=drive`, `fields=id,name,md5Checksum,modifiedTime`; compara o `md5Checksum` remoto com o hash local; baixa/apenas o que mudou; grava com `files.update` (PATCH) preservando o `fileId`.
- **Escrita local-first**: grava em disco primeiro, sincroniza em segundo plano (debounce), nunca sincroniza a cada tecla.
- **Conflito**: divergência de hash gera **cópia de conflito** (`<nota>.conflito-<timestamp>.md`) — nunca sobrescreve silenciosamente.
- **ADR-069 permanece**: o destino primário continua sendo o repositório GitHub privado do Cérebro; o Google Drive é **adapter adicional** atrás da mesma interface `SyncAdapter` (`listRemote`/`pullFile`/`pushFile`), não um substituto.

### 6. Provedor de LLM no plugin (Prompt API) — alívio opcional

O Chrome Prompt API está disponível em extensões desde o Chrome 138 (*Intent to Ship*), roda **local** (sem custo de token) e é multimodal. O plugin pode usá-la para resumo/extração do HTML capturado, aliviando o servidor. **Restrições registradas**: exige desktop (Windows 10/11, macOS 13+, Linux, ChromeOS), **não funciona em mobile**, e o Chrome built-in **não expõe embeddings** — portanto a geração vetorial **permanece no Go** (ADR-003/ADR-035), sem alívio possível no browser.

### 7. `mem note rename` com reescrita de wikilinks

O `rename` de nota não existe. Como o nó do grafo tem identidade canônica por `documents.id` (ADR-066), renomear um arquivo sem reescrever os `[[wikilinks]]` que apontam para ele produz links rompidos. O comando `mem note rename` executa a renomeação e a reescrita de referências **na mesma transação do índice**, com o destravamento do doctor (ADR-063) reportando corretamente o que não resolve.

---

## Consequências

* **Positivas**: o plugin deixa de expor cinco rotas para uma função; o PWA vira instalável e lê o Cérebro sem rede; a exposição à internet deixa de ser anônima; a UI de "Sincronização com GitHub" deixa de ser promessa vazia; a conversa do chat vira materializável em `.md`; o usuário tem um segundo cérebro acessível de outra máquina.
* **Negativas / Trade-offs**:
  - **D-2 é a decisão de maior risco**: o `mem.exe` exposto à internet tem acesso total ao disco, ao Git e ao Postgres do dono. A autenticação deixa de ser "recomendada" e passa a ser **pré-requisito de inicialização** quando o bind não é loopback. A mitigação por reverse proxy **não** substitui a auth no binário, porque o proxy é uma camada externa e o binário continua escutando.
  - O `appDataFolder` fica de fora do caminho principal: o Cérebro no Drive fica **visível** na interface do Drive (o usuário pediu "invisível", mas a invisibilidade custa compatibilidade com o Obsidian e sobrevive à desinstalação).
  - A duplicação de bundles (plugin/PWA) implica dois artefatos de build e **orçamentos de gzip-9 próprios**: **160 kB (163.840 B) para o plugin** e **172 kB (176.128 B) para a PWA**. A medição que motivou a distinção: o plugin carrega apenas `/cortex` e mede **133.276 B**, enquanto a PWA carrega as seis rotas — incluindo o renderizador `@tanstack/markdown`, que sozinho custa **8.373 B** e existe só nela — e mede **164.284 B**. Um teto único de 160 kB deixaria a PWA com folga negativa.
  - Service worker exige HTTPS: a exposição online precisa de TLS, e o `connect-src` da CSP precisa ser alargado explicitamente para a origem do backend.
  - O `mem note rename` toca a identidade canônica do grafo (ADR-066) e precisa de transação atômica no índice.
  - Um segundo tenant no mesmo `mem.exe` exigiria `repo_id` na sessão e revisão de escopo das tools MCP — hoje o `default_repo` é global. A ADR-074 **não** decide multi-tenant: o uso previsto é pessoal (um dono, vários repositórios).

---

## Seguimento

A execução é fatiada em **slices** na spec `.specs/features/plugin-pwa-split-offline/`. Cada slice é executada e validada por inteiro antes da seguinte; as slices podem ser adiadas sem quebrar as anteriores.

| Slice | Escopo | Spec | Pré-requisito |
| :--- | :--- | :--- | :--- |
| **Slice 1 — Separação** | Superfície dupla (`VITE_SURFACE`), dois bundles, PWA instalável (`manifest.webmanifest` + service worker), fluxo de anotação com vínculo opcional | `.specs/features/plugin-pwa-split-offline/` | — |
| **Slice 2 — Autenticação** | Token no transporte HTTP (flag > env > config), comparação em tempo constante, allowlist de `Origin`, rate limit, fail-closed em bind não-loopback | `.specs/features/plugin-pwa-split-auth/` | Slice 1 (o PWA precisa do token antes de ser exposto) |
| **Slice 3 — Offline** | `GET /api/cortex/notes/content` cacheável, `persistQueryClient` (IndexedDB), outbox de escrita idempotente | `.specs/features/plugin-pwa-split-offline-reading/` | Slice 2 |
| **Slice 4 — Sync e Curadoria** | Adapter de sync do Google Drive, `mem note rename` com reescrita de wikilinks, Prompt API no plugin, sessão → nota | `.specs/features/plugin-pwa-split-sync-curation/` | Slice 3 |

> [!note]
> Cada slice tem a **sua própria** spec e o **seu próprio** `tasks.md`, com numeração de tarefas independente. A numeração global T1–T11 desta ADR foi substituída pelas slices: uma numeração única atravessando quatro specs seria ambígua e não verificável por máquina.

> [!warning]
> **A Slice 2 é pré-requisito de qualquer exposição do `mem.exe` à internet.** O inventário de controles da [[docs/adr/059-spa-react-vite-em-viewer-servida-pelo-mcp.md|ADR-059]] registra "Autenticação ❌ nenhuma" e a allowlist de `Origin` ausente; enquanto a Slice 2 não existir, o binário **não deve** ser exposto fora de loopback. A Slice 1 mantém as duas superfícies em `localhost`, o que é compatível com o estado atual.

O conceito de **anotação** (persistência no banco, vínculo opcional a documento, proveniência no frontmatter) foi decidido à parte na [[docs/adr/075-anotacao-do-cerebro-persistida-no-banco-com-vinculo-opcional.md|ADR-075]].

* ADRs relacionadas a revisar no mesmo ciclo: ADR-059 (inventário de controles — a linha "Autenticação ❌" passa a "✅" na Slice 2), ADR-050 (vetor de transporte), ADR-046 (adapter de sync opcional), ADR-075 (anotação).
