# Feature: plugin-pwa-split-sync-curation

- **Spec ID**: `plugin-pwa-split-sync-curation`
- **Created**: 2026-12-04
- **Owner**: Felipe Miiller
- **Source**: ADR-074 (Aceito) §4, §5, §6, §7 · documento de arquitetura "PWA Markdown + Google Drive + Backend"
- **Related**: ADR-074 · ADR-075 · ADR-069 · ADR-073 · ADR-046 · ADR-066 · ADR-044 · ADR-057 · ADR-064
- **Slice**: **4 de 4** — Sync de arquivo, curadoria e alívio de LLM
- **Pré-requisitos**: Slice 2 (`plugin-pwa-split-auth`) **e** Slice 3 (`plugin-pwa-split-offline-reading`).

---

## Problem Statement

Quatro lacunas separadas, herdadas de decisões anteriores que nunca chegaram à implementação:

1. **A UI de "Sincronização com GitHub" promete e não cumpre.** O botão em `viewer/src/components/settings-dialog.tsx` persiste `githubRepo`/`githubToken`/`githubBranch` em `localStorage`. Não existe `push`: uma busca por `git push` / `api.github.com` / `/contents/` em `internal/`, `cmd/` e `viewer/src/` **não retorna nenhuma chamada de rede**.
2. **A conversa do chat não vira nota.** A ADR-074 §4 decidiu `POST /api/cortex/sessions/{id}/to-note`, mas ele não existe. O dono pediu: *"deixar toda a nossa conversa de chat como anotação"*.
3. **Não há como renomear uma nota sem quebrar wikilinks.** A identidade canônica do nó é `documents.id` (ADR-066). Renomear o arquivo sem reescrever os `[[wikilinks]]` produz links rompidos.
4. **O vault não sobrevive à máquina.** O Cérebro é a pasta `G:\My Drive\central-memory` — sincronizada pelo cliente desktop do Google Drive, acessível pelo Obsidian, mas **sem espelho em nuvem para a segunda máquina** (o "segundo cérebro" do dono), e sem semântica de conflito quando dois dispositivos editam.

O documento de arquitetura "PWA Markdown + Google Drive + Backend" acrescenta a **mecânica** que faltava: OAuth persistente com `refresh_token`, idempotência por `clientOperationId`, delta incremental via `changes.list`, outbox com `syncStatus` por item e resolução de conflito sem perda. **A parte que ele propõe como destino — o `appDataFolder` — é rejeitada** (ver "Opção A rejeitada").

---

## Opção A rejeitada: `appDataFolder` (espaço oculto do Google Drive)

O documento propõe `spaces: "appDataFolder"` + escopo `drive.appdata`, com o objetivo declarado de *"não poluir a interface visível do Google Drive"*.

**Rejeitada**, por três restrições da própria API (registradas na ADR-074 §Opções A, com a doc oficial do Google) e uma incompatibilidade de produto:

| Restrição | Efeito no produto |
| :--- | :--- |
| Itens no `appDataFolder` **são apagados na desinstalação do aplicativo** | O backup some junto com o app |
| **Não podem ser compartilhados nem movidos** para pastas visíveis (e vice-versa) | O **Obsidian não abre** o cofre — ele não é o app que o criou |
| Só o aplicativo que os criou tem acesso | O Drive do **celular não mostra** nada |
| Escopo `drive.appdata` | Restringe ao `appDataFolder` — o **mesmo** lugar onde o Obsidian não chega |

O requisito registrado do dono (ADR-074 D-2/D-4) é o **mesmo vault** acessível de duas máquinas, com o Obsidian como editor. O `appDataFolder` é incompatível com isso — é uma preferência de privacidade que o documento não concilia com o requisito.

**O que foi aproveitado do documento**: a mecânica de sync (OAuth persistente, idempotência, delta, outbox, conflito) é **melhor** que a da ADR-074 §5 e entra nesta spec. O destino, não.

---

## Decisões do Dono (2026-12-05)

| ID | Decisão |
| :--- | :--- |
| **D-1** | **Destino: pasta normal do Drive + escopo `drive.file`.** O `appDataFolder` fica rejeitado (Opção A). O vault continua acessível pelo Obsidian e pelo celular. |
| **D-2** | **O app é `owner`; o usuário NÃO recebe permissão.** O cofre fica **oculto** no Drive — não aparece no Drive nem no celular — e **não** editável pela interface do Google. O editor único é a PWA. O app, como dono, continua gravando via `files.update`. **⚠️ Superada pela ADR-076 (2026-12-05)**, que troca "usuário `reader`" por "usuário sem permissão" (D-4). Consequência aceita: **não há resgate manual** se a conta Google for perdida — a contrapartida é a exportação local da Slice 5 (ADR-076 D-1/D-5). |
| **D-3** | **Consequência de D-2 a resolver: o caminho de escrita via Obsidian deixa de existir** — tanto com `reader` (sincroniza somente-leitura) quanto, agora, **sem permissão** (não sincroniza). Se o Obsidian **precisar** continuar gravando, D-2 cai para `role: "writer"` e a proteção contra divergência passa a ser a resolução de conflito do sync (§US-04). |
| **D-4** | **OAuth de usuário único.** O dono é único (ADR-074: uso pessoal). O `refresh_token` é **um só**, guardado criptografado — **sem** tabelas de usuários, sessões multi-tenant ou fluxo de autorização por conta. |
| **D-5** | **Backend como orquestrador** (não *token broker*): o `refresh_token` nunca sai do servidor. O PWA fala só com o backend. |
| **D-6** | **Escopo `drive.file`** (acesso mínimo aos arquivos criados pelo app), **não** `drive.appdata`. |

---

## Out of Scope

| Item | Motivo |
| :--- | :--- |
| **Multi-tenant / múltiplos usuários do Google** | D-4: o dono é único. Um `refresh_token` só, em config. |
| **TTS / saída por voz** | A ADR-070 exclui: o Cortex responde em texto Markdown. |
| **Embeddings no browser** | A Chrome Prompt API não expõe embeddings. A geração vetorial permanece no Go (ADR-003/ADR-035). |
| **App móvel nativo** | A Prompt API exige desktop; o acesso do celular é pelo **Drive** (leitura). |
| **Sincronização de repositórios de código** | Só o Cérebro (`repo_central`) sincroniza. |
| **Resolução automática de conflito** | Divergência gera **cópia de conflito** (`<nota>.conflito-<timestamp>.md`) — nunca sobrescreve silenciosamente. |
| **CRDT / merge de texto** | Cópia de conflito é suficiente para uso pessoal. |
| **Slices 2 e 3** | Pré-requisitos, não escopo. |

---

## Assumptions & Open Questions

| Premissa / Questão | Escolha Adotada | Racional | Confirmada? |
| :--- | :--- | :--- | :--- |
| Onde os arquivos ficam no Drive? | **Pasta normal** (`central_vault.path`), escopo `drive.file` | D-1: mantém Obsidian e celular. O `appDataFolder` é invisível ao Obsidian. | Sim |
| Quem pode editar no Drive? | **O app é `owner`; o usuário não recebe permissão** (cofre oculto) | ADR-076 D-4 (2026-12-05), que **supera** a D-2 original ("usuário `reader`"). O dono pediu explicitamente manter oculto. | Sim |
| O Obsidian continua gravando? | **Não** — com o cofre oculto, o cliente desktop não sincroniza a pasta. Decisão **pendente** (D-3): se o Obsidian precisar voltar, D-2 cai para `role: "writer"`. | A ADR-076 assume editor único (PWA). A portabilidade fica garantida pela exportação local da Slice 5. | **Pendente — decisão do dono** |
| O `refresh_token` fica onde? | No **config/secret store** do backend, **criptografado em repouso** | D-4: usuário único. É a credencial mais valiosa do sistema. | Sim |
| O repo já criptografa segredo em repouso? | **Não** — a `llm_api_key` está em texto claro em `cortex_config.llm_api_key` | O documento exige criptografia; o repo não tem. Um PR de criptografia de segredos em repouso **cobre os dois** (chave do LLM e `refresh_token`). | Sim |
| Como a idempotência de criação é garantida? | `appProperties.localId` gravado no Drive + índice local `localId → driveId` | `localId` é o UUID gerado pelo PWA; um retry encontra o `localId` em `appProperties` e não chama `files.create` de novo. | Sim |
| Como o delta é calculado? | `changes.list` com `spaces: "drive"` + `startPageToken`/`pageToken` persistidos | Mudança incremental sem relistar o Drive inteiro. O `startPageToken` **expira** e precisa ser renovado. | Sim |
| Onde fica a fila offline? | IndexedDB no PWA, com `syncStatus` por item | `synced` · `pending_create` · `pending_update` · `pending_delete` · `conflict`. | Sim |
| Quando o sync dispara? | Debounce (1,5–3 s após digitação) · evento `online` · `visibilitychange` · manual | O `Background Sync API` tem suporte inconsistente (Safari/iOS) e **não** pode ser o único gatilho. | Sim |
| O `md5Checksum` serve como hash de comparação? | Sim, mas só para arquivos **uploaded** | Para arquivos criados pelo Google Docs, `md5Checksum` é nulo — precisa de `modifiedTime` + hash local. | Sim |
| O backend precisa de autenticação antes? | **Sim** — a Slice 2 é pré-requisito | O transporte HTTP hoje é anônimo (`Access-Control-Allow-Origin: *`). Um backend que fala com o Drive do dono não pode ser anônimo. | Sim |

Open questions: **D-3 — o Obsidian continua sendo editor?** (decisão do dono, ver D-3). A ADR-076 assume **editor único (PWA)**; o cofre oculto torna o Obsidian inacessível.

---

## User Stories

### US-01: OAuth persistente e sessão contínua

Como dono do Cérebro,
Quero conectar o Google uma única vez e nunca mais pensar nisso,
Para que o vault sincronize sem interrupção.

**Acceptance Criteria**:

1. WHEN o usuário autoriza o app THEN o backend SHALL exigir `access_type=offline` e `prompt=consent` no pedido inicial, para obter o `refresh_token`.
2. WHEN o `access_token` expira ou está a menos de 60 s de expirar THEN o backend SHALL renová-lo silenciosamente com o `refresh_token`, sem interação do usuário.
3. WHEN o `refresh_token` é persistido THEN ele SHALL estar **criptografado em repouso** e nunca SHALL aparecer em log, resposta HTTP ou payload da API.
4. WHEN o usuário revoga o acesso THEN o backend SHALL reportar o estado "desconectado" na UI, sem erro cru, e SHALL oferecer reconectar.
5. WHEN o escopo OAuth é solicitado THEN ele SHALL ser `drive.file` — e **not** `drive.appdata`.

### US-02: Estrutura de pastas e arquivos no Drive

Como curador do vault,
Quero que a hierarquia de pastas do Cérebro exista no Drive,
Para que o espelho seja navegável.

**Acceptance Criteria**:

1. WHEN o backend cria uma pasta THEN ele SHALL usar `mimeType: "application/vnd.google-apps.folder"` com `parents: [<id do pai>]`.
2. WHEN o backend lista o Drive THEN ele SHALL pedir `spaces: "drive"` e recuperar `id`, `name`, `mimeType`, `parents`, `modifiedTime`, `md5Checksum` e `appProperties`.
3. WHEN o backend grava um `.md` THEN ele SHALL usar `text/markdown` e preservar o mesmo `fileId` em atualizações (`files.update`).
4. WHEN o app cria um arquivo THEN o usuário SHALL **não** receber permissão e o app SHALL permanecer `owner` (D-2, conforme ADR-076 D-4).
5. WHEN a UI de sync apresenta o cofre oculto THEN ela SHALL **avisar que não há resgate manual** caso a conta Google seja perdida, apontando a exportação local da PWA como a contrapartida (ADR-076 D-4/D-5, AC-08-02 da Slice 5).

### US-03: Sincronização idempotente

Como usuário que edita offline e reconecta,
Quero que a sincronização não duplique nada,
Para que repetir a operação seja segura.

**Acceptance Criteria**:

1. WHEN o PWA cria um arquivo offline THEN ele SHALL gerar um `localId` (UUID) e gravá-lo em `appProperties` no Drive.
2. WHEN o backend processa uma criação com `localId` já mapeado THEN ele SHALL **not** chamar `files.create` de novo, e SHALL devolver o `driveId` existente.
3. WHEN o `localId` não está no índice local THEN o backend SHALL procurar por `appProperties` no Drive antes de criar.
4. WHEN a mesma operação é reprocessada THEN o resultado final SHALL ser idêntico ao de uma execução única.

### US-04: Delta incremental e resolução de conflito

Como usuário com dois dispositivos,
Quero que o servidor traga só o que mudou e nunca perca uma edição,
Para que os dispositivos convijam.

**Acceptance Criteria**:

1. WHEN o backend sincroniza THEN ele SHALL usar `changes.list` com `spaces: "drive"` e persistir `startPageToken`/`pageToken` por usuário.
2. WHEN o `startPageToken` expira THEN o backend SHALL renovar a listagem por completo **sem** sobrescrever arquivo nenhum.
3. WHEN um arquivo mudou localmente **e** remotamente desde a última sincronização THEN o servidor SHALL gravar a versão conflitante como arquivo irmão (`<nota>.conflito-<timestamp>.md`) e SHALL NOT sobrescrever silenciosamente.
4. WHEN um arquivo é excluído no PWA THEN a exclusão SHALL ser propagada ao Drive por `files.delete`.

### US-05: Outbox offline no PWA

Como usuário que anota longe de casa,
Quero que as edições fiquem pendentes e subam sozinhas,
Para que eu não perca trabalho.

**Acceptance Criteria**:

1. WHEN o usuário edita offline THEN a operação SHALL entrar numa outbox no IndexedDB com `syncStatus` por item.
2. WHEN a rede volta THEN a outbox SHALL ser reprocessada em ordem de inserção.
3. WHEN a reprocessação falha com conflito THEN o item SHALL permanecer na outbox com `syncStatus = "conflict"` e a UI SHALL sinalizar.
4. WHEN a PWA inicia THEN ela SHALL agendar o reprocessamento se houver rede.

### US-06: Conversa como anotação

Como usuário que researches no chat do Cortex,
Quero transformar a conversa inteira em uma nota do Cérebro,
Para que o raciocínio fique disponível fora do navegador.

**Acceptance Criteria**:

1. WHEN o usuário clica em "Salvar conversa como nota" THEN o servidor SHALL materializar a sessão em `.md` no Cérebro, com frontmatter canônico (`category`, `summary`, `tags`, `date`) e o transcript como corpo.
2. WHEN a sessão é arquivada THEN o servidor SHALL oferecer a materialização automática da conversa como nota.
3. WHEN a conversa é materializada THEN a nota SHALL ser indexada no banco e o chat SHALL mostrar o caminho do arquivo criado.
4. WHEN o conteúdo é materializado THEN ele SHALL **not** ser gravado direto em repositório de código — a gravação no Cérebro passa pelo fluxo de proposta (ADR-069).

### US-07: `mem note rename` com reescrita de wikilinks

Como curador que reorganiza o vault,
Quero renomear uma nota sem quebrar as ligações,
Para que o grafo continue íntegro.

**Acceptance Criteria**:

1. WHEN `mem note rename` é executado THEN o comando SHALL renomear o arquivo e reescrever os `[[wikilinks]]` que apontam para ele, **na mesma transação** do índice.
2. WHEN a reescrita falha em parte THEN o comando SHALL reverter a operação inteira e reportar o erro.
3. WHEN o doctor roda depois de um rename THEN ele SHALL NOT reportar dead link para a nota renomeada.
4. WHEN o destino do rename já existe THEN o comando SHALL recusar a operação e **not** sobrescrever o arquivo existente.

### US-08: Alívio de LLM com a Chrome Prompt API

Como usuário que captura muitas páginas,
Quero que o resumo da captura seja feito localmente,
Para que eu não pague tokens por isso.

**Acceptance Criteria**:

1. WHEN a Prompt API está disponível e o usuário habilitou o alívio THEN o sumário da captura SHALL ser gerado **localmente**, sem chamada ao provedor de LLM do servidor.
2. WHEN a Prompt API não está disponível THEN o sumário SHALL ser gerado pelo servidor, como hoje.
3. WHEN a Prompt API gera o sumário THEN a resposta do servidor de LLM SHALL **not** ser acionada para o mesmo resumo.
4. WHEN a Prompt API é usada THEN a UI SHALL informar que o resumo foi feito localmente.
5. WHEN a captura é indexada THEN a geração vetorial SHALL permanecer no Go — a Prompt API não expõe embeddings.

---

## Requirement Traceability

| Requirement ID | Acceptance Criteria | Component / Path | Status |
| :--- | :--- | :--- | :--- |
| REQ-01 | AC-01-01, AC-01-02, AC-01-03, AC-01-04, AC-01-05 | `internal/oauth/drive/`, `internal/config/config.go` | pending |
| REQ-02 | AC-02-01, AC-02-02, AC-02-03, AC-02-04, AC-02-05 | `internal/oauth/drive/drive.go`, `viewer/src/components/sync-settings.tsx` | pending |
| REQ-03 | AC-03-01, AC-03-02, AC-03-03, AC-03-04 | `internal/sync/sync.go` | pending |
| REQ-04 | AC-04-01, AC-04-02, AC-04-03, AC-04-04 | `internal/sync/sync.go` | pending |
| REQ-05 | AC-05-01, AC-05-02, AC-05-03, AC-05-04 | `viewer/src/lib/outbox.ts` | pending |
| REQ-06 | AC-06-01, AC-06-02, AC-06-03, AC-06-04 | `internal/mcp/cortex_chat.go`, `viewer/src/components/cortex-assistant.tsx` | pending |
| REQ-07 | AC-07-01, AC-07-02, AC-07-03, AC-07-04 | `cmd/mem/note.go`, `internal/compiler/rename.go` | pending |
| REQ-08 | AC-08-01, AC-08-02, AC-08-03, AC-08-04, AC-08-05 | `viewer/src/lib/prompt-api.ts` | pending |
