# Feature: plugin-pwa-split-file-io

- **Spec ID**: `plugin-pwa-split-file-io`
- **Created**: 2026-12-05
- **Owner**: Felipe Miiller
- **Source**: ADR-076 (Aceito) · documento de arquitetura "PWA Markdown + Google Drive + Backend" · pedido direto do dono ("deixa a opção de importa e exporta arquivo no PWA ... opção de arrastar")
- **Related**: ADR-074 · ADR-075 · ADR-076 · ADR-069 · ADR-054 · ADR-064
- **Slice**: **5** — Portabilidade de arquivo no PWA (importação, exportação, arrastar e soltar)
- **Pré-requisitos**: Slice 1 (`plugin-pwa-split-offline`) — a PWA e o editor Markdown já existem e são funcionais.

---

## Problem Statement

A PWA é o editor Markdown completo do Cérebro (leitura/escrita via `memory_read_note` / `memory_write_note`, grafo, código, drift). Quatro lacunas medidas:

1. **Não há exportação.** Todo o conteúdo do Cérebro está preso ao diretório local do vault (`G:\My Drive\central-memory`). Não existe caminho de UI para levar o vault a outro lugar — para um backup, para outra máquina, para o celular. O usuário pediu: *"deixa a opção de importa e exporta arquivo no pwa"*.

2. **Não há importação.** Só existe a captura de **páginas** pelo plugin Chrome. Trazer material externo (notas de outro vault, um backup antigo, arquivos soltos do Drive) exige edição manual arquivo por arquivo.

3. **Não há arrastar-e-soltar.** O pedido foi explícito: *"opcao de arastar"*. Hoje a única entrada de conteúdo na PWA é o chat do Cortex, e ela captura páginas — não arquivos.

4. **O cofre no Drive está visível.** A spec da Slice 4 fixou D-2 como *"o app é `owner`; o usuário é `reader`"*. O dono pediu **oculto** (ADR-076 D-4). A contrapartida é a portabilidade local: sem ela, ocultar o cofre removeria o resgate manual.

O `.canvas` (JSON Canvas 1.0) é o mapa espacial do vault e hoje só existe como **saída** (`memory_export_canvas`). Não há entrada: um mapa exportado não volta.

---

## Decisões do Dono (2026-12-05) — ADR-076

| ID | Decisão |
| :--- | :--- |
| **D-1** | Importação e exportação de arquivo no PWA, com **arrastar e soltar**. Arquivo solto cai na pasta selecionada; **arrastar uma pasta recria a árvore** no vault. |
| **D-2** | Formatos: `.md`, `.txt`, `.canvas` (JSON Canvas 1.0), `.json` (nota do Obsidian com frontmatter). Exportação cobre os mesmos. |
| **D-3** | Conflito (mesma pasta, nome existente): a UI **pergunta sempre** — *sobrescrever / renomear / pular*. |
| **D-4** | O cofre fica **oculto no Google Drive**: app `owner`, usuário sem permissão. |
| **D-5** | A portabilidade local é a **contrapartida** do ocultamento (D-4). |
| **D-6** | A importação escreve pelo caminho sancionado: `memory_write_note` no cofre central. |

---

## Out of Scope

| Item | Motivo |
| :--- | :--- |
| **Escrita direta no disco pelo browser** | D-6: passa por `memory_write_note` (writer transacional + indexador). |
| **Importação em repositório de código** | ADR-069: escrita bloqueada fora do cofre central. |
| **Fusão / merge de conteúdo no conflito** | D-3: sobrescrever / renomear / pular. Sem CRDT (ADR-074 §Out of Scope). |
| **Exportar o vault inteiro em ZIP** | Requer empacotamento server-side; fora do escopo desta slice. Exporta-se **nota a nota** e **seleção múltipla**. |
| **Sincronização com o Drive** | Slice 4 (`plugin-pwa-split-sync-curation`). |
| **D-4 (cofre oculto) implementado aqui** | É a Slice 4 que constrói o sync; esta spec só **alinha** a premissa. |
| **OCR / PDF → Markdown** | Nenhum parser de PDF no repo. |
| **Importar `.docx` / `.html`** | Nenhum conversor; escopo limitado a texto e formatos próprios do vault (D-2). |

---

## Assumptions & Open Questions

| Premissa / Questão | Chosen default | Rationale | Confirmada? |
| :--- | :--- | :--- | :--- |
| Onde o arquivo importado é gravado? | **Na pasta selecionada no editor**; se nenhuma estiver selecionada, na **raiz do cofre** | O usuário escolhe o destino antes de arrastar; é o comportamento previsível de um gerenciador de arquivos. A raiz é o escopo real do vault (o índice lista notas de `.agents/`, `SKILL`, etc. na raiz). | Sim |
| Arrastar um diretório cria as pastas? | **Sim** — a árvore relativa é recriada sob a pasta de destino | O dono confirmou explicitamente ("sim-criar-pastas"). Sem isso, a hierarquia se perde. | Sim |
| O que acontece quando o nome já existe na mesma pasta? | **Diálogo por arquivo**: sobrescrever / renomear / pular | D-3. A pergunta é **por arquivo**, não por lote: 40 arquivos com 2 conflitos não podem gerar 40 diálogos nem bloquear os outros 38. | Sim |
| A exportação é de uma nota ou do vault inteiro? | **Uma nota (botão no editor) e multi-seleção na lista de documentos** | Exportar o vault inteiro exige empacotamento; o usuário pediu "exporta arquivo", não "exporta vault". | Sim |
| O `.canvas` importado vira nota Markdown? | **Não** — vira **mapa espacial** gravado no vault e vinculado ao grafo | O `.canvas` é um mapa de nós/arestas; converter para texto perderia a estrutura. O formato já tem canonização (`internal/canvas/`). | Sim |
| `.json` é lido como nota do Obsidian ou como JSON genérico? | **Detecção**: se tiver `content` + `frontmatter`, é nota do Obsidian; senão, é rejeitado com mensagem explícita | Aceitar JSON arbitrário produziria lixo no vault. | Sim |
| A importação de `.txt` recebe frontmatter? | **Sim** — o importador acrescenta `category`, `summary`, `tags`, `date` canônicos | Sem frontmatter a nota fica sem taxonomia e o grafo perde o sinal (ADR-056, ADR-064). | Sim |
| Como a escrita é feita? | **`memory_write_note` no `repo_central`** — o writer transacional existente | D-6 / ADR-069: único caminho sancionado; garante indexação e revisão. | Sim |
| A importação é em lote ou nota a nota? | **Em lote**: a tool MCP aceita `notes[]` e grava todas em uma transação | 500 arquivos = 500 chamadas HTTP seria impraticável. | Sim |
| O `.canvas` importado é indexado como documento? | **Não** — o `.canvas` é materializado e vinculado a um nó; os nós/edges entram no grafo pelo mecanismo existente | O indexador de notas é Markdown; o grafo de canvas tem caminho próprio (`internal/canvas/`). | Sim |
| Frontmatter existente no `.md` importado é preservado? | **Sim** — o `mergeFrontmatter` existente (ISSUE-013) preserva chaves desconhecidas | Não se perde taxonomia do autor ao importar. | Sim |

Open questions: none

---

## User Stories

### US-01: Arrastar arquivo para o vault

Como curador do Cérebro,
Quero arrastar um arquivo para dentro do editor,
Para que material externo entre no meu cérebro sem abrir cada arquivo.

**Acceptance Criteria**:

1. WHEN o usuário arrasta um arquivo `.md`, `.txt`, `.canvas` ou `.json` sobre o editor THEN a aplicação SHALL aceitar o drop e iniciar a importação daquele arquivo.
2. WHEN o drop ocorre THEN a aplicação SHALL exibir um alvo visual de drop ativo (realce) enquanto o ponteiro estiver sobre a área de importação.
3. WHEN o arquivo solto é importado THEN ele SHALL ser gravado na **pasta atualmente selecionada** no editor; e, se nenhuma nota estiver selecionada, na **raiz do cofre**.
4. WHEN um arquivo com extensão não suportada é solto THEN a aplicação SHALL **rejeitá-lo** com mensagem explícita informando as extensões aceitas, e SHALL NOT gravá-lo.
5. WHEN a importação de um arquivo é concluída THEN a aplicação SHALL informar o caminho final gravado e a nota SHALL **aparecer na lista de documentos** do editor.
6. WHEN a importação é concluída THEN a nota importada SHALL estar **indexada** (presente em `documents` e `chunks`), como qualquer nota escrita por `memory_write_note`.
7. WHEN a aplicação importa THEN ela SHALL **informar as extensões aceitas** na própria área de importação, sem exigir tentativa-e-erro para descobri-las.
8. WHEN a importação é recusada ou concluída THEN a mensagem de retorno SHALL estar **visível na tela**, mesmo com um diálogo de conflito aberto — e um novo drop SHALL **descartar** o diálogo pendente anterior, para não deixar estado preso.

### US-02: Arrastar uma pasta inteira

Como usuário que migra outro vault,
Quero arrastar um diretório e ver a hierarquia preservada,
Para que a estrutura do material original não se perca.

**Acceptance Criteria**:

1. WHEN o usuário arrasta um diretório sobre o editor THEN a aplicação SHALL percorrer o diretório recursivamente e SHALL importar todos os arquivos de formato suportado encontrados.
2. WHEN um diretório é importado THEN a aplicação SHALL **criar as pastas correspondentes** sob a pasta de destino, preservando a árvore relativa do diretório de origem.
3. WHEN a recursão encontra um arquivo de formato não suportado THEN a aplicação SHALL **ignorá-lo silenciosamente** (diferente do drop solto, que é erro explícito) e SHALL reportar a contagem de ignorados no resumo final.
4. WHEN a recursão encontra um **ciclo de link simbólico** THEN a aplicação SHALL detectá-lo e SHALL interromper a descida, sem laço infinito.
5. WHEN a importação de um diretório é concluída THEN a aplicação SHALL exibir um resumo com o total importado, o total ignorado e o total com conflito.

### US-02b: Selecionar arquivo ou pasta sem arrastar

Como usuário que não pode arrastar (teclado, celular, leitor de tela),
Quero escolher os arquivos por um controle de seleção,
Para que a importação não dependa de um gesto que eu não consigo fazer.

**Acceptance Criteria**:

1. WHEN a rota `/notes` é renderizada THEN a aplicação SHALL apresentar um controle de **seleção de arquivo** e um de **seleção de pasta**, ambos operáveis por teclado e com rótulo acessível.
2. WHEN o usuário seleciona arquivos THEN a aplicação SHALL importá-los pelo **mesmo caminho de código** do arrastar-e-soltar, produzindo o mesmo resultado observável.
3. WHEN o usuário seleciona uma pasta THEN a aplicação SHALL **recriar a árvore de pastas** sob a pasta de destino, preservando o caminho relativo de cada arquivo.
4. WHEN a seleção não contém nenhum arquivo importável THEN a aplicação SHALL **informar** a contagem de ignorados, em vez de falhar em silêncio.

### US-03: Conflito de importação

Como curador que não quer perder trabalho,
Quero decidir o que fazer quando o nome já existe,
Para que nada seja sobrescrito sem a minha ordem.

**Acceptance Criteria**:

1. WHEN o caminho de destino já existe no vault THEN a aplicação SHALL **nunca** sobrescrevê-lo silenciosamente, e SHALL apresentar as opções **sobrescrever**, **renomear** e **pular**.
2. WHEN o usuário escolhe **renomear** THEN a aplicação SHALL gerar um nome livre mantendo o sufixo original — `arquivo-importado.md`, `arquivo-importado-2.md`, `arquivo-importado-3.md` — incrementando até encontrar um nome livre.
3. WHEN o usuário escolhe **pular** THEN o arquivo conflictivo SHALL **not** ser gravado e os demais arquivos do lote SHALL continuar sendo importados.
4. WHEN a aplicação apresenta o diálogo de conflito THEN ela SHALL fazê-lo **por arquivo**, e os arquivos **sem** conflito SHALL ser importados sem interrupção.
5. WHEN o usuário escolhe **sobrescrever** THEN a gravação SHALL ocorrer pelo mesmo caminho transacional de `memory_write_note` com `overwrite: true`, preservando o controle de revisão (ADR-044).

### US-04: Exportar nota

Como usuário que quer uma cópia local,
Quero baixar a nota que estou editando,
Para que eu tenha um arquivo portável.

**Acceptance Criteria**:

1. WHEN a nota está aberta no editor THEN a aplicação SHALL oferecer um controle **Exportar** que baixa a nota como arquivo `.md`.
2. WHEN a exportação de uma nota ocorre THEN o arquivo baixado SHALL conter o **conteúdo completo** da nota, incluindo o frontmatter, exatamente como está no vault.
3. WHEN a exportação de uma nota ocorre THEN o nome do arquivo baixado SHALL ser derivado do **caminho da nota**, substituindo `/` por `-`, e preservando a extensão `.md`.
4. WHEN a exportação ocorre THEN a aplicação SHALL **not** exigir conexão com o servidor quando a nota já está carregada em memória.

### US-05: Exportar múltiplas notas

Como curador que migra de volta,
Quero exportar várias notas de uma vez,
Para que o material saia do Cérebro num único gesto.

**Acceptance Criteria**:

1. WHEN o usuário seleciona múltiplos documentos na lista THEN a aplicação SHALL oferecer **Exportar selecionados**.
2. WHEN a exportação de múltiplas notas ocorre THEN cada nota SHALL ser baixada como um arquivo `.md` individual, com nome derivado do caminho relativo.
3. WHEN a exportação de múltiplas notas ocorre THEN a aplicação SHALL reportar quantas notas foram exportadas e quantas falharam.

### US-06: Importar `.canvas` como mapa espacial

Como usuário que trabalha com mapas espaciais,
Quero reimportar um mapa exportado,
Para que o mapa volte a ser navegável.

**Acceptance Criteria**:

1. WHEN o usuário importa um arquivo `.canvas` THEN a aplicação SHALL validar o JSON contra o schema **JSON Canvas 1.0** antes de gravar, e SHALL rejeitar um documento inválido com mensagem explícita.
2. WHEN um `.canvas` válido é importado THEN ele SHALL ser gravado no vault como arquivo `.canvas` e os nós/arestas referenciados SHALL ser **vinculados ao grafo** pelo mecanismo existente de canvas.
3. WHEN a aplicação importa um `.canvas` THEN ela SHALL informar o **caminho do arquivo gravado** e o **nó raiz** do mapa.

### US-07: Importar nota do Obsidian (`.json`)

Como usuário que migra do Obsidian,
Quero trazer um export JSON do Obsidian,
Para que minha taxonomia venha junto.

**Acceptance Criteria**:

1. WHEN o usuário importa um `.json` THEN a aplicação SHALL inspecionar o envelope e SHALL tratá-lo como nota do Obsidian **somente** se contiver `content` e `frontmatter`; caso contrário, SHALL rejeitá-lo com mensagem explícita.
2. WHEN uma nota do Obsidian é importada THEN o `frontmatter` de origem SHALL ser **preservado** (chaves desconhecidas inclusas) e mesclado com o frontmatter canônico.
3. WHEN a nota do Obsidian é importada THEN o `content` SHALL ser gravado como o corpo da nota `.md` no vault.

### US-08: Cofre oculto no Drive (alinhamento de premissa)

Como usuário que quer o Cérebro fora da interface do Google,
Quero que a pasta do cofre não apareça no meu Drive,
Para que o Google mostre só o que é do Google.

**Acceptance Criteria**:

1. WHEN a spec da Slice 4 construir o sync THEN o backend SHALL criar a pasta do cofre com o app como `owner` e SHALL **not** conceder permissão ao usuário.
2. WHEN o cofre está oculto THEN a aplicação SHALL apresentar, na UI de sync, o aviso de que **não há resgate manual** caso a conta Google seja perdida.
3. WHEN o usuário exporta notas THEN a exportação local SHALL funcionar **independentemente** do estado de conexão com o Drive — a portabilidade local não depende do sync.

---

## Requirement Traceability

| Requirement ID | Acceptance Criteria | Component / Path | Status |
| :--- | :--- | :--- | :--- |
| REQ-01 | AC-01-01, AC-01-02, AC-01-03, AC-01-04, AC-01-05, AC-01-06, AC-01-07, AC-01-08 | `viewer/src/components/file-dropzone.tsx`, `viewer/src/routes/notes.tsx` | pending |
| REQ-02 | AC-02-01, AC-02-02, AC-02-03, AC-02-04, AC-02-05 | `viewer/src/lib/import-plan.ts`, `viewer/src/lib/import-plan.test.ts` | pending |
| REQ-09 | AC-02b-01, AC-02b-02, AC-02b-03, AC-02b-04 | `viewer/src/components/file-dropzone.tsx`, `viewer/src/components/file-dropzone.test.tsx` | pending |
| REQ-03 | AC-03-01, AC-03-02, AC-03-03, AC-03-04, AC-03-05 | `viewer/src/components/import-conflict-dialog.tsx` | pending |
| REQ-04 | AC-04-01, AC-04-02, AC-04-03, AC-04-04 | `viewer/src/lib/note-export.ts` | pending |
| REQ-05 | AC-05-01, AC-05-02, AC-05-03 | `viewer/src/routes/notes.tsx` | pending |
| REQ-06 | AC-06-01, AC-06-02, AC-06-03 | `internal/mcp/writer_handlers.go`, `internal/canvas/` | pending |
| REQ-07 | AC-07-01, AC-07-02, AC-07-03 | `viewer/src/lib/import-plan.ts` | pending |
| REQ-08 | AC-08-01, AC-08-02, AC-08-03 | `internal/oauth/drive/`, `viewer/src/components/sync-settings.tsx` | pending |
