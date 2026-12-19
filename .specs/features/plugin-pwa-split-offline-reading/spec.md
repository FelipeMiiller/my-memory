# Feature: plugin-pwa-split-offline-reading

- **Spec ID**: `plugin-pwa-split-offline-reading`
- **Created**: 2026-12-04
- **Owner**: Felipe Miiller
- **Source**: ADR-074 (Aceito) §3, ADR-044 (outbox idempotente)
- **Related**: ADR-074 · ADR-044 · ADR-059 · ADR-060 · ADR-075 · ADR-009
- **Slice**: **3 de 4** — Leitura offline e escrita em fila
- **Pré-requisito**: Slice 2 (`plugin-pwa-split-auth`) — o cache do vault só pode existir depois que o transporte está autenticado, para que o cache não guarde dados acessível a qualquer um.

---

## Problem Statement

A PWA instalada (Slice 1) **abre**, mas não serve para nada quando a internet cai: o servidor MCP é local (`http://127.0.0.1:38400`), e uma leitura de nota depende dele.

Dois bloqueios concretos:

1. **O endpoint de leitura de nota não é cacheável.** `memory_read_note` é servido por `POST /mcp` (JSON-RPC 2.0). Um `POST` **não** é cacheável por service worker — a especificação HTTP proíbe cache de `POST`, e o Workbox ignora o método. A Slice 1 já instalou o shell em cache; o conteúdo, não.
2. **O cache de queries não persiste.** O `QueryClient` do TanStack vive em memória. Ao recarregar a página offline, `useNoteContent` e `useNotesSummary` voltam ao estado de carregamento e falham — mesmo com o shell em cache, o usuário vê uma tela vazia.

E há um terceiro problema, do lado da escrita: sem rede, **editar uma nota e perder a edição** é pior do que não poder editar.

---

## Out of Scope

| Item | Motivo |
| :--- | :--- |
| **Sincronização com o Drive** | É a Slice 4 (`plugin-pwa-split-sync-curation`). |
| **Cache do grafo** | O grafo é derivado e caro; o Slice 3 entrega o texto das notas, que é o que se lê offline. |
| **Cache de busca (`memory_search`)** | A busca é por definição dependente do índice completo; cachear resultado de busca offline é enganoso. |
| **Service worker do plugin Chrome** | `chrome-extension://` não é contexto seguro; e o plugin fala com o servidor local. |
| **Criptografia do cache local** | O cache vive no perfil do navegador do dono. Fora do escopo do ADR-050 (que segue aberto). |
| **Fila de escrita para repositórios de código** | A ADR-069 só permite escrita em `repo_central`. A outbox respeita isso. |
| **Slice 2 (autenticação)** | Pré-requisito, não escopo. |

---

## Assumptions & Open Questions

| Premissa / Questão | Escolha Adotada | Racional | Confirmada? |
| :--- | :--- | :--- | :--- |
| Como o cache do service worker vê o conteúdo? | Um endpoint REST `GET /api/cortex/notes/content?path=...` | `POST` não é cacheável; `GET` é. O endpoint é o mesmo contrato de leitura, mudando só o transporte. | Sim |
| Onde fica o cache do cliente? | IndexedDB, via `persistQueryClient` do TanStack | O cache do TanStack já existe em memória; `persistQueryClient` o despeja em IndexedDB sem reescrever as queries. | Sim |
| Qual a estratégia de cache do endpoint de conteúdo? | `stale-while-revalidate` | Mostra a última versão conhecida instantaneamente e revalida em segundo plano. | Sim |
| A escrita offline é bloqueada ou enfileirada? | **Enfileirada** (outbox), com o padrão idempotente do ADR-044 | Perder a edição é pior do que editar depois. A outbox reprocessa quando a rede volta. | Sim |
| A outbox é por onde? | `repo_central` **apenas** | A ADR-069 é restritiva por decisão: repositório de código é somente leitura. | Sim |
| A outbox sobrevive a recarga? | Sim — IndexedDB, e a fila é reprocessada no boot | Sem isso, uma edição offline se perde ao fechar a aba. | Sim |
| A escrita na outbox é idempotente? | Sim — chave `(path, conteúdo)` e reenvio do mesmo `if_match` | O ADR-044 já define o padrão de writer atômico + reprojeção idempotente. | Sim |
| O que acontece com um conflito na reprojeção? | O item **permanece na outbox** e é sinalizado | Sobrescrever silenciosamente uma edição concorrente seria perda de dados. | Sim |
| O service worker invalida o cache quando? | No `activate`, e quando o `cacheName` muda (versão no nome) | O `cacheName` versionado invalida sozinho quando o shell muda. | Sim |

Open questions: none.

---

## User Stories

### US-01: Leitura de nota disponível offline

Como usuário do Cérebro em uma viagem de avião,
Quero abrir a PWA e ler minhas notas sem internet,
Para que o conhecimento esteja comigo.

**Acceptance Criteria**:

1. WHEN o cliente pede o conteúdo de uma nota e a rede está disponível THEN o servidor SHALL responder `GET /api/cortex/notes/content?path=<caminho>` com `200` e o corpo Markdown.
2. WHEN a rede está indisponível e a nota foi lida antes THEN o service worker SHALL servir a última versão cacheada do conteúdo.
3. WHEN a rede está indisponível e a nota **nunca** foi lida THEN a UI SHALL apresentar um estado de "indisponível offline" e **não** um erro genérico.
4. WHEN o caminho pedido não existe no vault THEN a resposta SHALL ser `404` com corpo JSON de erro.
5. WHEN o endpoint é servido THEN ele SHALL exigir o mesmo token das demais rotas de leitura (Slice 2).

### US-02: Cache do cliente persistido

Como usuário que fecha e reabre a PWA,
Quero que as notas já lidas continuem disponíveis,
Para que o cache não evapore a cada recarga.

**Acceptance Criteria**:

1. WHEN o `QueryClient` é criado THEN ele SHALL estar configurado com `persistQueryClient` sobre IndexedDB, com `gcTime` maior ou igual ao `maxAge` do cache.
2. WHEN o cache persistido é carregado no boot THEN as queries de notas (`useNoteContent`, `useNotesSummary`) SHALL ser hydrateadas **antes** da primeira renderização de dados.
3. WHEN o `buster` de versão muda THEN o cache persistido anterior SHALL ser descartado, e não reidratado.
4. WHEN o navegador não suporta IndexedDB THEN a aplicação SHALL funcionar sem persistência, degradando para o cache em memória.

### US-03: Escrita offline em fila

Como usuário que anota longe de casa,
Quero escrever mesmo sem internet e não perder o texto,
Para que a ideia não se perca.

**Acceptance Criteria**:

1. WHEN uma escrita é solicitada e a rede está indisponível THEN a escrita SHALL ser enfileirada na outbox persistida, e a UI SHALL informar que ela está pendente.
2. WHEN a rede volta THEN a outbox SHALL ser reprocessada em ordem de inserção.
3. WHEN a escrita enfileirada é reprocessada com sucesso THEN o item SHALL ser removido da outbox e a UI SHALL refletir o estado salvo.
4. WHEN a escrita enfileirada falha com `409 Conflict` (revisão divergente) THEN o item SHALL **permanecer** na outbox e a UI SHALL sinalizar o conflito, sem sobrescrever.
5. WHEN a escrita enfileirada é reprocessada THEN ela SHALL usar o mecanismo idempotente do ADR-044, de modo que reprocessar o mesmo item não crie duplicata.

### US-04: Limites da fila

Como dono do vault,
Quero saber que a fila não cresce sem parar,
Para que o armazenamento do navegador não seja consumido.

**Acceptance Criteria**:

1. WHEN a outbox ultrapassa o limite configurado THEN o item **mais antigo** SHALL ser descartado e a UI SHALL avisar que houve descarte.
2. WHEN a outbox é reprocessada com sucesso THEN o contador de pendências SHALL ser zerado.
3. WHEN a aplicação inicia THEN ela SHALL tentar reprocessar a outbox pendente, se houver rede.

---

## Requirement Traceability

| Requirement ID | Acceptance Criteria | Component / Path | Status |
| :--- | :--- | :--- | :--- |
| REQ-01 | AC-01-01, AC-01-02, AC-01-03, AC-01-04, AC-01-05 | `internal/mcp/cortex_notes.go`, `internal/mcp/http_server.go` | pending |
| REQ-02 | AC-02-01, AC-02-02, AC-02-03, AC-02-04 | `viewer/src/main.tsx`, `viewer/src/lib/queries.ts` | pending |
| REQ-03 | AC-03-01, AC-03-02, AC-03-03, AC-03-04, AC-03-05 | `viewer/src/lib/outbox.ts` | pending |
| REQ-04 | AC-04-01, AC-04-02, AC-04-03 | `viewer/src/lib/outbox.ts`, `viewer/src/components/notes.tsx` | pending |
