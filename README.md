# 🧠 My-Memory

> **Transforme qualquer repositório ou vault Markdown em uma memória autoconsciente (*Repository Brain*) para você e seus Agentes de IA.**

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![SQLite](https://img.shields.io/badge/SQLite-Unified_Engine-003B57?style=flat&logo=sqlite)](https://sqlite.org/)
[![sqlite-vec](https://img.shields.io/badge/sqlite--vec-Vector_Search-4169E1?style=flat)](https://github.com/asg017/sqlite-vec)
[![Paper](https://img.shields.io/badge/ICLR_2026-TurboQuant-FF6F00?style=flat)](https://arxiv.org/abs/2504.19874)
[![MCP](https://img.shields.io/badge/MCP-Model_Context_Protocol-8A2BE2?style=flat)](https://modelcontextprotocol.io/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

---

## 💡 Por que o My-Memory?

Agentes de IA (Claude Code, Cursor, Antigravity, GitHub Copilot, Windsurf) sofrem com limites de contexto e alucinações relacionais quando navegam em projetos grandes:
1. **Perda de Contexto:** Não é viável enviar centenas de arquivos para a janela de contexto sem estourar tokens e aumentar custos.
2. **Dependências Quebradas:** A IA altera um módulo sem saber quais componentes dependem dele no grafo.
3. **Decisões Esquecidas:** A IA refatora código ignorando decisões de arquitetura (ADRs) documentadas no passado.

O **My-Memory** resolve isso unificando **busca vetorial**, **grafo de conhecimento** e **busca léxica** em uma camada unificada de altíssima performance, acessível diretamente via terminal ou pelo **Model Context Protocol (MCP)**.

---

## ⚡ Pilares Arquiteturais (10 Pilares)

```
                                [ Arquivos Markdown / Notas ]
                                              │
                         ┌────────────────────┴────────────────────┐
                         ▼                                         ▼
             [ Parser [[wikilinks]] & #tags ]            [ Chunking Semântico ]
                         │                                         │
                         ▼                                         ▼
               ( graph_nodes & edges )                  [ Embeddings Embutidos ]
                         │                             (MiniLM multilíngue, 384d)
                         │                                         │
                         │                         ┌───────────────┴───────────────┐
                         │                         ▼                               ▼
                         │                 [ sqlite-vec ]                 [ TurboQuant 4-bit ]
                         │                 (float32 k-NN)               (32 Reflexões Householder
                         │                         │                        + Bit-Packing)
                         │                         │                               │
                         ▼                         ▼                               ▼
       ┌───────────────────────────────────────────────────────────────────────────────────────┐
       │                              SQLite Local (memory.db)                                 │
       │  • documents         • chunks_vec (vec0)          • graph_nodes                       │
       │  • chunks            • chunks_turboquant (4-bit)  • graph_edges                       │
       │  • chunks_fts (BM25) • event_log (outbox)         • document_tags                     │
       └───────────────────────────────────────────────────────────────────────────────────────┘
                                                   ▲
                                                   │
                         ┌─────────────────────────┴─────────────────────────┐
                         ▼                                                   ▼
            [ CLI: mem search [-tq] ]                           [ Servidor MCP: mem mcp ]
             (Desenvolvedor no terminal)                           (Claude Code, Cursor, IAs)
```

1. **📦 SQLite Unificado & PostgreSQL Opcional:** Sem dependências pesadas (sem Neo4j, sem Pinecone, sem Elasticsearch). Armazena documentos, tabela virtual `sqlite-vec`, índice léxico `FTS5 (BM25)` e conexões de grafo em um arquivo local único ou em PostgreSQL corporativo com `pgvector`.
2. **🔬 TurboQuant (Google DeepMind, ICLR 2026):** Implementação pioneira em Go da quantização de 4-bits com 32 reflexões ortogonais de Householder ($R^T R = I$). Reduz o consumo vetorial em **~87%** (de 1.536 para 196 bytes por chunk) mantendo fidelidade $> 99\%$.
3. **🕸 Grafo Estilo Obsidian via SQL Recursivo:** Extrai conexões explícitas de notas (`[[links]]` e `#tags` — as tags só viram aresta quando o nome da tag casa com o título de uma nota, para não criar nós mortos, ADR-041; identidade canônica unificada em `documents.id`, ADR-066), permitindo travessias relacionais, detecção de comunidades (LPA) e análise de raio de impacto em microssegundos.
4. **🔌 Model Context Protocol (MCP) Nativo:** Conecta-se diretamente aos assistentes de codificação de IA via `stdio` (JSON-RPC 2.0) ou rede HTTP/SSE, expondo 26 ferramentas de busca, expansão e governança cognitiva.
5. **🏛️ Federação, Cofre Central e Wikilinks Cross-Vault:** Vincula um Cofre Central de padrões corporativos (Google Drive / OneDrive para Obsidian) a repositórios satélites com `repo_id` criptográfico imutável, catálogo global (`~/.memory/config.yaml`), zero-credentials no Git, busca híbrida federada via RRF e protocolo canônico universal `memory://<repo>/<path>` para resolução transparente de wikilinks cross-vault em editores e MCP.
6. **🌳 Code Graph do Vault de Repositório (ADR-061):** o *code graph* do repositório — parser sintático em **Go puro** (`go/parser` + `go/ast` + `go/token` da stdlib: sem CGO, sem build tag, o binário padrão já indexa código). Símbolos em `code_files`/`code_symbols` e arestas **estruturais** em `code_edges` — `calls` (com o **ponto de chamada**, arquivo:linha da expressão de chamada), `imports`, `inherits`, `uses_type` e `references`. Cada aresta carrega **proveniência** (`epistemic_status`: `EXTRACTED` quando resolvida no escopo do pacote, `INFERRED` quando resolvida só por nome) e `confidence`; o destino ambíguo vai para `code_edges_uncertain` com a razão e **nunca** vira aresta resolvida (ADR-011). As arestas **estruturais** vêm do backend AST, que hoje entende **Go**; as demais linguagens seguem no fallback determinístico da ADR-047, com arestas `references` por **igualdade de nome** (`INFERRED`) — sem ponto de chamada, e só quando outro símbolo tem o mesmo nome simples. O grafo é gravado no **engine configurado** (PostgreSQL quando o vault está no PostgreSQL, SQLite quando está no SQLite) e filtrado por `repository` (`repo_id`), como o grafo de notas. Superfície: `mem code-index`/`code-search`/`code-graph`/`code-stats` e as tools MCP `memory_code_search`/`memory_code_neighbors`, com boost RRF 2× em `qualified_name`. O ADR-047 (tree-sitter) **não** foi supersedido — o plano de deferral do binding real segue intacto.
7. **🖥️ Painel de Métricas da Memória (`viewer/`):** SPA React 19 + Vite 8 que **o próprio MCP serve** — sem processo extra, sem CDN, sem runtime de aplicação (ADR-059, ADR-060, ADR-067). Cinco visões: Health Score e prontidão, hubs e comunidades do grafo, leitura de notas com `[[wikilinks]]` navegáveis, drift semântico e o **code graph** (rota `/code`: símbolos de um repositório e seus vizinhos estruturais, com o tipo da aresta e o ponto de chamada). Build estático local, publicado em `.mymemory/www/app/` com barreira honesta de 404 para assets e negociação de protocolo.
8. **🏷️ Superfície de Tags do Obsidian:** A tag deixa de ser descartada na indexação e vira **dado consultável**: a tabela `document_tags` guarda cada tag do documento, inclusive a órfã, gravada **antes** da resolução fuzzy (ADR-055). A superfície expõe `mem tags` (inventário), `mem tag <nome>` (a tag e suas descendentes), `mem search --tag <tag>` (filtro push-down da busca) e as tools MCP `memory_get_tags` e `memory_get_tag`. A aresta `tagged_as` do grafo continua sendo criada **só** para as tags resolvidas — a tabela não reinstala o nó morto que a ADR-041 eliminou.
9. **🩺 Doctor com Discriminação Tripla de Links (ADR-063):** o `mem doctor` confere cada link suspeito **contra o disco do vault** e classifica em **três** categorias — **rompido** (não existe em disco nem no índice), **fora do índice por decisão** (existe em disco, mas fora do escopo de indexação, como o material bruto do cofre central) e **não verificável** (a raiz do vault é desconhecida ou ilegível). Só o rompido e o não verificável penalizam o Health Score, e o `--fix` **nunca** apaga uma aresta cujo alvo existe em disco — a rotina de correção consome a **mesma** lista que o relatório mostra. Superfície: `mem doctor [--vault <caminho>]` e a tool MCP `memory_doctor`.
10. **✍️ Memory Writer Atômico com Outbox e Concorrência Otimista (ADR-044):** Garante atomicidade transacional e crash-safety na criação e alteração de notas (`mem note create`/`append` e tools `memory_write_note`/`append_section`). Controle de revisão monotônico em `documents.revision`, suporte a concorrência otimista via `--if-match <revisão>` (rejeitando edições concorrentes com status `409 Conflict`) e outbox transacional (`event_log`) emitindo eventos `memory.committed` e `conflict.detected`.
11. **🛡️ Imutabilidade pelo MCP, Editor Markdown e Cérebro no GitHub (ADR-069):** O servidor MCP opera de forma imutável em relação aos `.md` do código-fonte, gerando notas de proposta e revisão no PostgreSQL (Cérebro). Todos os caminhos de arquivos são estritamente relativos à raiz do repositório (`path`). A viewer React oferece ambiente de escrita (*filesystem-first*) com Live Split-Preview, atalhos ricos de Markdown e diálogo de configurações protegido por autenticação mestre PIN para sincronização com repositório privado no GitHub (padrão Obsidian Git).

---

## 📊 Eficiência TurboQuant (Google DeepMind, ICLR 2026)

Para um vetor de 384 dimensões (`paraphrase-multilingual-MiniLM-L12-v2`, provider embutido — ADR-035):

| Formato | Precisão | Bytes / Chunk | Redução de Espaço | Fidelidade Angular |
| :--- | :--- | :--- | :--- | :--- |
| **Float32 Padrão** | 32-bit float | 1.536 bytes | Linha de Base | 100.0% |
| **Int8 Clássico** | 8-bit int | 384 bytes | ~75.0% | ~95.0% (sensível a outliers) |
| **TurboQuant 4-bit** | 4-bit packed | **196 bytes** | **~87.2%** | **> 99.0%** (ortogonalmente protegido) |

---

## ⚡ Instalação Rápida (1 Comando)

Instale a versão oficial compilada do **My-Memory** em segundos, com integridade criptográfica **SHA-256** verificada e configuração automática de PATH (sem requerer Go instalado):

#### Windows (PowerShell)
```powershell
irm https://raw.githubusercontent.com/FelipeMiiller/my-memory/main/scripts/install.ps1 | iex
```

#### Linux & macOS (POSIX Shell)
```bash
curl -fsSL https://raw.githubusercontent.com/FelipeMiiller/my-memory/main/scripts/install.sh | sh
```

> **Opção via Go Toolchain:** Se você possui Go $\ge$ 1.22 instalado:
> ```bash
> go install github.com/FelipeMiiller/my-memory/cmd/mem@latest
> ```

> [!NOTE]
> O instalador também busca os **artefatos do provider semântico** (modelo MiniLM + tokenizer + biblioteca do ONNX Runtime, ~134 MB) com `mem embed download`. O binário oficial já vem compilado com a tag `onnx`; se você compila à mão, use `-tags "sqlite_fts5 onnx"` (precisa de toolchain C/CGO) — sem a tag, a busca vetorial não funciona.

---

## 🚀 Início Rápido (Quickstart)

### 1. Inicializar o Vault no seu Projeto
Na pasta raiz do seu repositório de código ou vault de notas:
```bash
mem init
```
*(Gera a pasta `.memory/` com `repo_id`, escopo de pastas, `.gitignore` seguro e registra no catálogo global)*.

### 2. Configurar Cofre Central e Preferências Globais (Opcional)
```bash
mem setup
```
*(Assistente interativo que conecta seu Google Drive/OneDrive e grava em `~/.memory/config.yaml`)*.

### 3. Auto-Configurar Clientes de IA
```bash
mem install
```
*(Configura automaticamente Claude Desktop, Cursor, VS Code e Windsurf para se conectarem ao seu vault via MCP)*.

### 4. Indexar e Buscar
```bash
# Indexar notas com cache incremental SHA-256
mem index

# Busca híbrida federada (Local + Central via RRF)
mem search "como funciona o cache incremental?"
```

### 4.1. Provider de Embedding

O binário oficial já vem **compilado com o provider semântico** (MiniLM multilíngue, 384d — ADR-035). O que ele não traz é o modelo e a biblioteca do ONNX Runtime: o instalador já os baixa. Para diagnosticar ou completar:

```bash
# Diagnostica o ambiente: provider ativo, caminhos, dimensão e presença de cada artefato
mem embed doctor

# Baixa o que estiver faltando (modelo + tokenizer + ONNX Runtime)
mem embed download
```

Sem o provider, o `mem index` continua funcionando em modo léxico — mas avisa, em **uma** linha por execução, quantos documentos ficaram sem vetor, e a busca declara que o resultado é apenas lexical. O chunk sem provider é gravado **sem vetor** (nada em `chunks_vec`, nada em `chunks_turboquant`): o `mem doctor` passa a listar esses chunks como **sem vetor real** — ausentes **ou** com vetor zero — e a busca vetorial não devolve chunk sem similaridade de verdade.

### 5. Indexar o Code Graph e Registrar Lições
```bash
# Code graph do repositório (símbolos + arestas estruturais).
# Roda dentro do `mem index` quando há escopo de código no .memory/config.yaml,
# ou de forma cirúrgica:
mem code-index --json

# Registrar uma lição aprendida no cofre central (a memória de aprendizagem):
mem lesson "Cache incremental só reindexa o que mudou" \
  --summary "O cache SHA-256 evita reindexar notas inalteradas"
```

### 6. Criar e Anexar Notas com Concorrência Otimista (ADR-044)
```bash
# Criar nota atômica com frontmatter padronizado e validação de versão inicial:
mem note create --title "Padrão de Autenticação" --tags "auth,security" --if-match 0 concepts/auth.md

# Anexar nova seção garantindo que a revisão esperada é 1 (rejeita concorrência com 409 Conflict):
mem note append --heading "## Sessões e Cookies" --if-match 1 concepts/auth.md "Configurar cookies seguros."
```

> [!note]
> O My-Memory separa **dois conceitos de memória** (ADR-061): o **Cofre Central**,
> onde vive a aprendizagem (notas Markdown Obsidian, como as lições do
> `mem lesson`), e o **Vault de Repositório**, onde vive o code graph do código
> (`mem code-index`). O motor é o mesmo em ambos — busca híbrida FTS + TurboQuant
> + RRF, `epistemic_status`, PageRank e blast radius.

---

## 🖥️ Painel de Métricas da Memória (`viewer/`)

O mesmo binário que serve o MCP também serve um **painel web local**. Não é um
aplicativo desktop nem um servidor extra: é build estático, servido pelo
transporte HTTP do MCP a partir de `.mymemory/www/`, sem CDN e sem origem
remota (ADR-059, ADR-060).

```bash
# 1. Compilar a viewer e publicar o build na raiz servida
make viewer

# 2. Subir o MCP com transporte HTTP
./bin/mem.exe mcp --port 38400
```

Abra **http://127.0.0.1:38400/**.

| Visão | O que mostra | Tools MCP |
| :--- | :--- | :--- |
| **Overview** | Prontidão do servidor e Health Score do grafo, com dead links, órfãs e self-loops | `GET /health`, `memory_doctor` |
| **Grafo** | Hubs por grau e por PageRank, comunidades detectadas por LPA com modularidade, e conexões latentes | `memory_get_hubs`, `memory_get_clusters`, `memory_get_insights` |
| **Notas** | Lista indexada com filtro, estrutura de títulos, metadados de arquivo e **leitura da nota com `[[wikilinks]]` navegáveis**. Editor Markdown com **importação** (arrastar-e-soltar ou picker de arquivo/pasta) e **exportação** (nota aberta e multi-seleção) | `memory_list_files`, `memory_read_note`, `memory_note_outline`, `memory_file_metadata`, `memory_write_note` (modo lote `notes[]`) |
| **Drift** | Documentação defasada, código sem cobertura, blast radius e caminho entre dois nós | `memory_get_drift`, `memory_get_impact`, `memory_find_path` |
| **Código** | Símbolos de um repositório e seus vizinhos estruturais, com o **tipo da aresta** (`calls`, `imports`, `inherits`, `uses_type`, `references`) e o **ponto de chamada** | `memory_code_search`, `memory_code_neighbors` |

### 📥 Importação e exportação de arquivo (ADR-076)

A rota `/notes` da PWA é **portátil**: material de fora entra e o Cérebro sai.

| Operação | Como |
| :--- | :--- |
| **Importar arquivo** | Arraste um arquivo sobre a área de drop **ou** use **Selecionar arquivos**. Formatos: `.md`, `.txt`, `.canvas` (JSON Canvas 1.0) e `.json` (nota do Obsidian). |
| **Importar pasta** | Arraste um diretório **ou** use **Selecionar pasta**. A **árvore de pastas é recriada** no vault. |
| **Destino** | A pasta da nota aberta; sem nota aberta, a raiz do cofre (`notes/`). |
| **Conflito de nome** | O diálogo pergunta **por arquivo**: *sobrescrever* · *renomear* (`arquivo-importado.md`) · *pular*. **Nunca** há sobrescrita silenciosa. |
| **Exportar** | **Exportar** baixa a nota aberta; **Exportar selecionados** baixa cada nota selecionada, com o nome derivado do caminho (`docs/adr/075-x.md` → `docs-adr-075-x.md`). |

A escrita passa pelo caminho sancionado: `memory_write_note` em **modo lote**
(`notes[]`), uma transação, com indexação automática — a nota importada entra no
grafo como qualquer outra. O `.txt` recebe frontmatter canônico; o `.json` do
Obsidian preserva o frontmatter de origem; o `.canvas` é validado contra o
schema JSON Canvas 1.0 e vinculado ao grafo.

O botão **Abrir grafo interativo** em cada visão invoca `memory_visualize_graph`
e abre a URL servida do artefato — a mesma que o agente recebe. Consulte [`viewer/README.md`](viewer/README.md) para a documentação técnica detalhada da SPA.

> [!warning]
> O transporte HTTP do MCP **não tem autenticação** (lacuna pré-existente,
> registrada na ADR-021 e na ADR-050). O bind padrão é loopback
> (`127.0.0.1`). **Não exponha a porta em uma rede não confiável** sem um
> reverse proxy com autenticação.

---

## 📚 Navegação da Documentação

Para mergulhar nos detalhes operacionais, matemáticos e de integração, consulte os guias dedicados:

| Guia | Para quem é | Descrição |
| :--- | :--- | :--- |
| 📖 [**`COMO_USAR.md`**](COMO_USAR.md) | **Desenvolvedores** | Manual prático de comandos CLI, exemplos de busca, configuração de PostgreSQL/SQLite e monitoramento em tempo real. |
| 🔍 [**`COMO_FUNCIONA.md`**](COMO_FUNCIONA.md) | **Engenheiros & Arquitetos** | Explicação profunda da arquitetura, matemática do TurboQuant, algoritmo RRF, CTEs recursivas e ciclo de vida do cache. |
| 🤖 [**`AGENT_INTEGRATION_GUIDE.md`**](docs/AGENT_INTEGRATION_GUIDE.md) | **Agentes de IA & Integrações** | Como integrar o My-Memory com Cursor, Claude Code, Copilot e Antigravity via MCP e regras `AGENTS.md`. |
| 🏛 [**`docs/adr/`**](docs/adr/README.md) | **Decisões de Engenharia** | 67 Registros de Decisão de Arquitetura (ADRs) documentados no formato padrão MADR (o slot 052 está reservado e vazio). |
| 🖥️ [**`viewer/README.md`**](viewer/README.md) | **Engenheiros de Frontend** | Arquitetura da SPA React 19/Vite 8, rotas TanStack, integração HTTP/SSE com MCP e quality gates. |
| 🧠 [**`docs/concepts/architecture.md`**](docs/concepts/architecture.md) | **Engenheiros** | Stub conceitual: visão arquitetural consolidada (camadas, decisões centrais, ADRs relacionados). |
| 🧪 [**`docs/BENCHMARKS.md`**](docs/BENCHMARKS.md) | **Engenheiros de Performance** | Metodologia, resultados consolidados e como reproduzir benchmarks (TurboQuant, RRF, indexação, grafo). |
| 🔗 [**`docs/REFERENCES.md`**](docs/REFERENCES.md) | **Pesquisadores & Curiosos** | Projetos de referência (CodeGraph, Cursor, etc.) e matriz de refinamento arquitetural. |
| 🏗 [**`docs/REPOSITORY_BRAIN.md`**](docs/REPOSITORY_BRAIN.md) | **Integradores** | Como integrar My-Memory em qualquer projeto + convention de Concept Stubs (Spec 042). |

### 📜 Documentos do Repositório

| Doc | Descrição |
| :--- | :--- |
| 🤝 [CONTRIBUTING.md](CONTRIBUTING.md) | Como contribuir (Conventional Commits, testes, PR workflow). |
| 📜 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) | Pacto de convivência da comunidade. |
| 🛡 [SECURITY.md](SECURITY.md) | Política de reporte e versões suportadas. |
| 📄 [LICENSE](LICENSE) | Licença MIT. |

---

## 🤖 Ferramentas MCP para Assistentes de IA

Quando executado como servidor MCP (`mem mcp`), o My-Memory disponibiliza 26 ferramentas para o ecossistema de IA:

> [!tip]
> **Duas camadas na mesma resposta.** Dezesseis ferramentas devolvem, além do
> texto legível, o campo **`structuredContent`** — o payload estruturado definido pelo
> MCP spec 2025-06-18 (ADR-060, ADR-067). O texto serve ao humano e ao LLM; o `structuredContent` serve ao
> cliente de máquina, que valida o JSON em vez de raspar texto. A forma do payload segue as
> **JSON tags do tipo Go** (`internal/mcp/handlers.go`), com normalização anti-null garantindo arrays vazios.
> Tools que não o preenchem emitem exatamente o mesmo JSON de antes — o campo é omitido
> quando vazio.
>
> Ferramentas com `structuredContent` (16): `memory_doctor`, `memory_get_hubs`,
> `memory_get_clusters`, `memory_get_insights`, `memory_get_drift`,
> `memory_list_files`, `memory_read_note`, `memory_note_outline`,
> `memory_file_metadata`, `memory_visualize_graph`, `memory_get_tags`,
> `memory_get_tag`, `memory_code_search`, `memory_code_neighbors`,
> `memory_get_impact` e `memory_find_path`.

- `memory_search`: Busca híbrida (RRF) unificando FTS, vetores e grafo com decaimento temporal opcional, que ordena por **tempo de edição** do arquivo (ADR-057). Aceita `include_code: true` (default `false`) para que os símbolos de `code_symbols` participem do fan-in RRF como fonte lexical real (com boost CA-05 em `qualified_name`) — sem a flag, o ranking é **idêntico** ao de antes; e `tag` (ADR-055) para filtrar por tag do Obsidian — a tag e as descendentes.
- `memory_get_neighbors`: Expansão recursiva de nós e dependências conectadas via SQL recursivo (CTEs) com marcação `is_federated: true`.
- `memory_find_path`: Descoberta do caminho mais curto entre duas notas via BFS bidirecional com pesos epistêmicos (emite `structuredContent` tipado; ADR-067).
- `memory_get_impact`: Análise de raio de destruição (*Blast Radius*) e dependentes reversos com risk scoring (emite `structuredContent` tipado; ADR-067).
- `memory_get_clusters`: Detecção de comunidades e módulos temáticos via LPA ponderado e modularidade Q.
- `memory_get_hubs`: Identificação de God Nodes e nós líderes por grau ou PageRank ponderado.
- `memory_get_insights`: Métricas globais da topologia da base de conhecimento (densidade, componentes, isolados).
- `memory_inspect_node`: Inspeção cirúrgica de nós (in-links, out-links com sinalização cross-vault, chunks quantizados e status).
- `memory_doctor`: Auditoria de integridade do grafo com detecção de dead links e notas órfãs. Também reporta quantos documentos foram indexados antes do metadado `mtime` existir, e **quais chunks estão sem vetor real** (ausentes ou com vetor zero) — cada um deles custa 2 pontos do Health Score (ADR-013). Os links saem nas **três** categorias da ADR-063 — **rompido**, **fora do índice por decisão** e **não verificável** — com as mesmas contagens da CLI, e o score vem marcado como **provisório** quando algum link não pôde ser verificado.
- `memory_list_files` *(ADR-057)*: Lista os documentos indexados em ordem alfabética, com filtros opcionais de extensão e pasta.
- `memory_read_note` *(ADR-057)*: Devolve o Markdown bruto de uma nota pelo caminho do vault, sem fragmentar em chunks.
- `memory_note_outline` *(ADR-057)*: Retorna a estrutura de títulos de uma nota com o nível de cada heading, ignorando blocos de código.
- `memory_file_metadata` *(ADR-057)*: Retorna path, title, size em bytes e `mtime` da última edição de uma nota.
- `memory_get_tags` *(ADR-055)*: Lista as tags do vault com a contagem de documentos que carregam cada uma — inclusive a tag órfã, que não nomeia nenhuma nota. Aceita `path` para devolver só as tags de um documento.
- `memory_get_tag` *(ADR-055)*: Consulta uma tag e devolve a contagem e a lista das notas que a carregam — casa a tag **e as descendentes**, como o `tag:` do Obsidian.
- `memory_reconcile`: Reconciliação do vault com o índice PostgreSQL sem reindexar — remove só documentos cujo arquivo sumiu do disco (`dry_run` por padrão, aborta se o vault não existir ou se a varredura do disco retornar 0 arquivos).
- `memory_get_drift`: Auditoria de desvio semântico e divergência entre código e documentação.
- `memory_write_note` *(ADR-018, ADR-044)*: Criação de notas atômicas estruturadas com sincronização e indexação instantâneas. Suporta controle de concorrência otimista (`if_match`) rejeitando divergências com 409 Conflict e outbox transacional de eventos (`memory.committed` / `conflict.detected`). Também aceita o **modo lote** (`notes[]`) da ADR-076: N notas gravadas em **uma única transação** pelo writer transacional, com `.canvas` validado contra o schema JSON Canvas 1.0 e vinculado ao grafo.
- `memory_append_section` *(ADR-018, ADR-044)*: Adição atômica de seções a notas existentes com auto-linking, suporte a `if_match` e outbox transacional.
- `memory_compile_note`: Síntese de fragmentos recuperados (*Compile-not-Retrieve*) para economia de contexto.
- `memory_pack_context`: Empacotamento de orçamento de contexto de tokens (Tier L0/L1/L2) com subgrafos Mermaid.
- `memory_visualize_graph`: Exportação de visualizador interativo em HTML/SVG standalone com física de forças. Devolve a **URL servida** do artefato (`http://127.0.0.1:38400/graph/<arquivo>.html`) e o **caminho em disco**; sem transporte HTTP ativo devolve só o caminho, sem erro (ADR-059, ADR-060).
- `memory_export_canvas`: Exportação bidirecional para o padrão Obsidian JSON Canvas 1.0 (.canvas).
- `memory_open_node`: Abertura cirúrgica de notas locais e canônicas federadas (`memory://`) no editor via deep links de IDE.
- `memory_code_search` *(ADR-061, ADR-047, CA-10)*: Busca estruturada de símbolos de código com filtros `language` e `kind`, ranqueada por boost RRF 2× em `qualified_name`. Roda com o **backend Go puro** — não exige build especial — e lê o code graph do engine configurado, filtrado por `repository`.
- `memory_code_neighbors` *(ADR-061, ADR-047, CA-11)*: Sub-grafo estrutural (in+out) de um símbolo até `depth` hops via CTE recursivo sobre `code_edges`. A resposta traz **proveniência** (`epistemic_status`: `EXTRACTED`/`INFERRED`), **confiança** (`confidence`) e o **ponto de chamada** (`call_site_file`/`call_site_line`) de cada relação — e os **documentos que citam o símbolo**, graças à ponte `references_code` entre notas e código no grafo único.

---

## 📁 Estrutura do Repositório

```text
my-memory/
├── cmd/mem/            # Ponto de entrada CLI (init, index, search, inspect, impact, drift, note, mcp, etc.)
├── internal/
│   ├── autowire/       # Injeção e sugestão automática de wikilinks em Markdown
│   ├── canvas/         # Conversor e exportador para formato JSON Canvas 1.0 (.canvas)
│   ├── codeast/        # Parser de código em Go puro (stdlib), arestas estruturais, cache SHA-256/ast_hash e sub-grafo de código (ADR-061)
│   ├── compiler/       # Compilador semântico de contexto, síntese sob demanda e sync engine com writer atômico
│   ├── config/         # Configuração declarativa, descoberta de vault e variáveis de ambiente
│   ├── db/             # Schemas SQLite, virtual tables sqlite-vec e queries recursivas CTE
│   ├── deeplink/       # Integração e deep linking com editores (VS Code, Cursor, Obsidian)
│   ├── drift/          # Análise de divergência semântica e staleness entre git e documentação
│   ├── embedder/       # Provider embutido ONNX (paraphrase-multilingual-MiniLM-L12-v2, 384d) e resolução do embedder
│   ├── event_runtime/  # Runtime canônico de eventos, envelope padronizado e outbox transacional (ADR-043)
│   ├── federation/     # Federação multirrepositório, RRF e resolução de URIs canônicas memory://
│   ├── graph/          # Algoritmos de grafo (LPA, modularidade Q, PageRank, Blast Radius, Inspector)
│   ├── graphview/      # Visualizadores de grafo HTML/SVG clássico e vis-network 10.1.2 vendorizado (ADR-058)
│   ├── mcp/            # Servidor Model Context Protocol com 26 tools (stdio + HTTP/SSE) e serving estático da viewer (ADR-059/067)
│   ├── parser/         # Extração de wikilinks, tags, metadados e chunking
│   ├── policy/         # Motor declarativo de regras de acesso e políticas operacionais (ADR-042/ADR-044)
│   ├── repo/           # Scanner de arquivos do repositório respeitando escopo e gitignore
│   ├── staleness/      # Rastreamento de desatualização temporal de notas e links quebrados
│   ├── store/          # Camada de armazenamento unificada e suporte a PostgreSQL com pgvector
│   ├── turboquant/     # Rotações ortogonais de Householder e quantização de 4-bit
│   ├── watcher/        # File watcher em segundo plano com debouncing inteligente
│   └── writer/         # Memory writer atômico, outbox transacional, precondição de revisão e projeções (ADR-044)
├── docs/               # Documentação técnica detalhada e 67 ADRs
├── viewer/             # SPA do painel de métricas (React 19 + Vite 8 + TanStack), build estático servido pelo MCP
├── COMO_USAR.md        # Manual prático passo a passo para o usuário
├── COMO_FUNCIONA.md    # Explicação detalhada da arquitetura e funcionamento interno
├── AGENTS.md           # Regras operacionais para Agentes de IA
└── README.md           # Apresentação geral do projeto
```

---

## 🧪 Validação e Testes

O My-Memory conta com cobertura de testes unitários e de integração em todos os mais de 28 pacotes Go:

```bash
# Executar todos os testes do repositório
go test -count=1 ./...

# Executar testes com relatório de cobertura
go test -v -cover ./internal/turboquant/... ./internal/graph/... ./internal/parser/...
```

A viewer tem **duas superfícies**, com bundles separados (ADR-074 §1):

| Superfície | Comando de build | Bundle | Rotas |
| :--- | :--- | :--- | :--- |
| **PWA** — editor Markdown, grafo do Cérebro, Code Graph, Drift | `npm --prefix viewer run build:pwa` | `viewer/dist-pwa/` | `/`, `/cortex`, `/notes`, `/graph`, `/code`, `/drift` |
| **Plugin Chrome (MV3)** — captura de sites + chat com IA | `npm --prefix viewer run build:plugin` | `viewer/dist/` | `/cortex` |

O `make viewer` publica a PWA em `.mymemory/www/app/`; o `make viewer-plugin` gera o pacote da extensão.

### Importação e exportação de arquivos (ADR-076)

A rota `/notes` da PWA tem **arrastar-e-soltar** para importar material externo
e **exportação** para levar notas para fora do Cérebro:

| Ação | Como funciona | Formatos |
| :--- | :--- | :--- |
| **Importar** | Arraste arquivos ou uma pasta inteira sobre o editor. Arquivo solto cai na **pasta da nota selecionada** (raiz do cofre sem seleção); pasta arrastada **recria a árvore** de pastas. | `.md`, `.txt`, `.canvas`, `.json` (nota do Obsidian) |
| **Exportar** | Botão **Exportar** no cabeçalho do editor baixa a nota aberta; **Exportar selecionados** baixa as notas marcadas na lista. | `.md` |

- **Conflito de nome** (mesma pasta, nome existente): a UI pergunta **por
  arquivo** — *sobrescrever*, *renomear* (`arquivo-importado.md`,
  `arquivo-importado-2.md`, …) ou *pular*. Os arquivos sem conflito são
  importados sem interrupção.
- A gravação é **sempre** pelo caminho sancionado (`memory_write_note` no
  `repo_central`), em lote e em uma única transação — nunca escrita direta
  em disco pelo browser, nunca em repositório de código (ADR-069).
- O `.canvas` é validado contra o schema **JSON Canvas 1.0** antes de ser
  gravado, e os arquivos que ele referencia são vinculados ao grafo.

A viewer tem gate próprio: `npm run typecheck && npm run test && npm run build:pwa && npm run build:plugin` em
`viewer/`, com orçamento de gzip **por superfície**: **160 kB** para o plugin e **172 kB** para a PWA (job `frontend` do CI).

---

## 📄 Licença

Distribuído sob a licença [MIT](LICENSE).
