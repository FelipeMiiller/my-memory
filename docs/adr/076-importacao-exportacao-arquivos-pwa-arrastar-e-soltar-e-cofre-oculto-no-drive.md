# ADR-076: Importação e Exportação de Arquivos no PWA com Arrastar e Soltar, e Cofre Oculto no Google Drive

* Status: Aceito
* Decisores: Felipe Miiller
* Data: 2026-12-05
* Requisito / Origem: [[docs/adr/074-plugin-captura-pwa-ingestao-autenticacao-e-offline.md|ADR-074]], [[docs/adr/075-anotacao-do-cerebro-persistida-no-banco-com-vinculo-opcional.md|ADR-075]], [[docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md|ADR-069]]
* Spec: `.specs/features/plugin-pwa-split-file-io/`

---

## Contexto e Declaração do Problema

A PWA (Slice 1 da ADR-074) é o **editor Markdown completo** do Cérebro: lê e escreve notas pelo `memory_read_note` / `memory_write_note`, e tem o visualizador de grafo, o código e o drift. Três lacunas surgiram:

1. **Não há portabilidade de arquivo.** Tudo o que o dono tem está preso ao diretório local do vault (`G:\My Drive\central-memory`). Para levar o Cérebro a outra máquina, para um backup, ou para o celular, não há botão de "exportar"; e para trazer material externo (notas de outro vault, arquivos do Drive, um backup antigo) não há "importar" — só a captura de sites pelo plugin.

2. **O transporte por arrastar-e-soltar não existe.** O usuário pediu explicitamente "opção de arrastar". Hoje a única entrada de conteúdo no PWA é o chat do Cortex (que captura **páginas**, não **arquivos**).

3. **O cofre no Google Drive está visível.** A Slice 4 (spec `plugin-pwa-split-sync-curation`) fixou D-2 como *"o app é `owner`; o usuário é `reader`"* — a pasta aparece no Drive e no celular. O dono pediu para **manter oculto**. A decisão tem uma consequência real que precisa ser dita: **sem permissão do usuário, não há resgate manual** — se a conta Google for perdida, os arquivos não podem ser abertos por nenhuma via humana fora da PWA.

Essas três coisas se resolvem juntas: **importação/exportação local com arrastar-e-soltar é a rede de segurança** que torna aceitável um cofre oculto. O backup não depende de acesso manual ao Drive — depende de um clique em "Exportar".

---

## Decisões do Dono (2026-12-05)

| ID | Decisão |
| :--- | :--- |
| **D-1** | **O PWA tem importação e exportação de arquivo**, com **arrastar e soltar**. Arrastar arquivo solto cai na pasta selecionada no editor; **arrastar uma pasta inteira recria a árvore de pastas** no vault. |
| **D-2** | **Formatos aceitos:** `.md`, `.txt`, `.canvas` (JSON Canvas 1.0) e `.json` (nota do Obsidian com frontmatter). A exportação cobre os mesmos formatos. |
| **D-3** | **Conflito de importação:** ao colar em **mesma pasta** onde já existe arquivo de mesmo nome, a UI **pergunta sempre** — *sobrescrever / renomear / pular*. |
| **D-4** | **O cofre fica oculto no Google Drive.** O app é `owner`; o usuário **não** recebe permissão. A pasta **não** aparece no Drive nem no celular. |
| **D-5** | **A portabilidade local (D-1) é a contrapartida do ocultamento (D-4).** O backup e a migração passam a ser **exportação pela PWA**, não acesso ao Drive. |
| **D-6** | **A importação escreve pelo caminho sancionado:** `memory_write_note` no cofre central (`repo_central`). Nunca escrita direta no disco pelo browser, e **nunca** em repositório de código (ADR-069). |

---

## Opções Consideradas

### Opção A: `appDataFolder` (o "espaço oculto" do Google)

O `spaces: "appDataFolder"` é a resposta literal da API do Google para "pasta oculta". **Já rejeitada** na ADR-074 e na spec da Slice 4: itens em `appDataFolder` **são apagados na desinstalação do app**, **não podem ser movidos** para pastas visíveis, e **só o app que os criou** tem acesso. Um backup que desaparece com a desinstalação e que ninguém mais consegue abrir não é backup — é armadilha.

**Rejeitada.** O ocultamento de D-4 é feito por **permissão**, não por espaço de nomes.

### Opção B: `drive.file` + usuário `reader` (o estado atual, ADR-074 D-2)

A pasta aparece no Drive e no celular, somente-leitura. É a opção mais confortável — mas **contradiz D-4** (o dono pediu oculto) e deixa o usuário dependente da interface do Google para o que ele pediu que fosse *invisível*.

**Rejeitada** por D-4.

### Opção C: `drive.file` + app `owner` + usuário **sem** permissão, com importação/exportação local como contrapartida (Escolhida)

O app é o único dono. A pasta **não** aparece no Drive do usuário. O acesso humano acontece **pela PWA**, que importa, exporta e arrasta. A única perda real é o **resgate manual** quando a conta Google se perde — perda que D-1/D-5 reduzem a um botão.

**Escolhida.**

### Opção D: cofre oculto + link web de verificação por e-mail

Alternativa que preserva o resgate: além do backend, o PWA geraria links `webContentLink` com verificação de identidade. **Descartada por ora**: acrescenta fluxo de e-mail, tabela de permissões e superfície de segurança (link = segredo) sem que o dono peça explicitamente por isso. Registrada aqui para que a porta não se feche sem registro.

---

## Decisão Tomada

### 1. Escopo de arquivo (D-1, D-2)

O importador aceita **quatro formatos**:

| Extensão | Tratamento |
| :--- | :--- |
| `.md` | Direto. É o formato nativo do vault. |
| `.txt` | Importado como texto; frontmatter canônico **acrescentado** pelo importador (`category`, `summary`, `tags`, `date`). |
| `.canvas` | JSON Canvas 1.0. Importado como **mapa espacial** — gravado no vault e vinculado a um nó do grafo, não tratado como nota Markdown. |
| `.json` | Nota do Obsidian com frontmatter: o importador detecta o envelope e extrai `content` + `frontmatter` para uma nota `.md` equivalente. |

**Arrastar-e-soltar** é a entrada primária; um **picker de arquivo** equivalente existe como alternativa acessível (teclado, mobile). Ambos alimentam **a mesma** fila de importação — um único caminho de código, dois gatilhos.

**Pastas:** arrastar um diretório recria a árvore relativa dentro da pasta de destino (`vault/notas/2026/12/x.md`). Arquivos soltos caem **na pasta atualmente selecionada** no editor. O importador **cria as pastas que faltarem** — criação de pasta é efeito colateral autorizado da importação, não uma operação de escrita avulsa no vault.

### 2. Conflito de importação (D-3)

Quando o caminho de destino **já existe**, a importação **nunca** sobrescreve silenciosamente. A UI apresenta, **por arquivo**, três escolhas: **sobrescrever** · **renomear** (sufixo `-importado`, `-importado-2`, …) · **pular**. Arquivos **sem** conflito são importados direto, sem interrupção.

A regra é **por arquivo**, não por lote: um paste com 40 arquivos onde 2 conflitam não deve exigir 40 diálogos nem bloquear os 38 restantes.

### 3. Cofre oculto no Drive (D-4, D-5)

O backend cria a pasta no Drive com o app como `owner` e **não** concede permissão ao usuário. Consequências aceitas, explicitamente:

* A pasta **não** aparece no Drive do usuário, nem no Drive mobile.
* O cliente desktop do Google Drive **não sincroniza** essa pasta — o vault **não** é mais espelhado pelo Drive.
* **Não há resgate manual** se a conta Google for perdida. A contrapartida é D-1/D-5: a exportação pela PWA é o caminho de backup.
* O Obsidian **não** abre o cofre (ele depende de permissão de usuário na pasta).

> Esta é uma **mudança de D-2 da ADR-074** e reverte a premissa da Slice 4 de que "o vault continua acessível pelo Obsidian e pelo celular". A Slice 4 precisa ser relida sob este ADR.

### 4. A escrita no vault é pelo caminho sancionado (D-6)

A ADR-069 proíbe que o MCP **modifique** arquivo Markdown de repositório de código e exige proposta explícita para escrita fora do cofre. O cofre central (`repo_central`) é justamente o **destino sancionado** da escrita via `memory_write_note`.

A importação, por ser escrita em massa, **não** grava no disco pelo browser. O caminho é:

1. O browser lê o arquivo (File API) e envia o **conteúdo** ao backend.
2. O backend materializa a nota no cofre central via `memory_write_note` (o mesmo writer transacional, a mesma gravação de frontmatter e o mesmo indexador das capturas).
3. O indexador passa a enxergar a nota — a importação **entra no grafo** como qualquer outra nota.

Consequência: importar uma nota é **indexada** (grafo, embeddings, busca) automaticamente. E um import em repositório de código é **bloqueado** — a guarda de escrita da ADR-069 se aplica igual.

---

## Consequências

**Positivas:**

* O Cérebro deixa de estar preso ao diretório local — exportar é um botão.
* Arrastar uma pasta inteira é o atalho mais curto para "migrar outro vault para cá".
* O cofre some da interface do Google: o dono pediu, e o pedido é atendível sem `appDataFolder`.
* `.canvas` passa a ter entrada oficial no vault, alinhando a PWA ao ADR-054 (paridade de escopo com o Obsidian é o vault).

**Negativas e riscos:**

* **Perda do espelho do Drive.** O vault deixa de ser sincronizado pelo cliente desktop — a sincronização passa a depender da Slice 4 (sync próprio via API).
* **Sem resgate manual** (D-4). Aceito por D-5, mas é o risco mais alto desta ADR e precisa estar visível na UI (o botão de exportar é a saída).
* **Importação em lote é uma operação pesada**: 500 arquivos = 500 chamadas de escrita. O importador precisa ser **idempotente** e **loteável** (a chamada MCP aceitaMultiple notas por requisição, não uma por nota).
* **Criar pastas durante a importação** amplia a superfície de escrita: um `path` malformado pode criar diretório inesperado. O importador **valida e normaliza todo caminho** antes de escrever, rejeitando `..` e caminhos absolutos.

**Dependências:**

* A ADR-074 precisa de revisão: D-2 ("visível, não editável") e D-4 (fonte da decisão do dono sobre "acessível pelo Obsidian e celular") ficam **superadas** por este ADR.
* A spec da Slice 4 (`plugin-pwa-split-sync-curation`) precisa de uma revisão de D-2 e D-3 à luz deste ADR — o texto atual ainda descreve o Drive como visível.
* A ADR-069 (imutabilidade) é tocada: o importador usa o writer sancionado (`memory_write_note` no cofre central) e **não** escreve no disco pelo browser.

---

## Seguimento

* Spec de execução: `.specs/features/plugin-pwa-split-file-io/` — Slice 5 (importação/exportação + arrastar e soltar).
* ADR-074: revisar D-2 e D-4 (superadas por este ADR).
* Spec `plugin-pwa-split-sync-curation` (Slice 4): alinhar D-2/D-3 ao cofre oculto.
* ADR-069: registrar que o importador usa o writer sancionado (`memory_write_note` no cofre central), sem escrita direta em disco.
* Skill `my-memory-format`: registrar o `.canvas` como formato de mapa espacial importável.
