---
title: "Guia de Integração e Uso do My-Memory para Agentes de IA"
category: memory
summary: "Guia definitivo para desenvolvedores e Agentes de IA sobre integração, configuração de ambiente e consumo das ferramentas MCP."
tags: [agents, ai, mcp, integration, memory]
---

# Guia de Integração e Uso do My-Memory para Agentes de IA

Este documento é o guia definitivo para desenvolvedores e **Agentes de IA** (Antigravity, Cursor, Claude Code, GitHub Copilot, Windsurf, Roo Code, etc.) sobre como instalar, inicializar, configurar e utilizar o **My-Memory** como motor de memória semântica e relacional de contexto em qualquer repositório.

---

## 📌 Sumário
1. [Como o Agente sabe que deve usar o My-Memory?](#1-como-o-agente-sabe-que-deve-usar-o-my-memory)
2. [Trecho Pronto para Inserir no `AGENTS.md` ou Regras](#2-trecho-pronto-para-inserir-no-agentsmd-ou-regras)
3. [Ciclo de Inicialização do Vault (`.memory/`)](#3-ciclo-de-inicialização-do-vault-memory)
4. [Configuração de Ambiente e Modelos de IA (`.env`)](#4-configuração-de-ambiente-e-modelos-de-ia-env)
5. [Configuração Declarativa de Escopo (`config.yaml`)](#5-configuração-declarativa-de-escopo-configyaml)
6. [Manual de Comandos do CLI (`mem <comando>`)](#6-manual-de-comandos-do-cli-mem-comando)
7. [Ferramentas do Servidor MCP para IAs](#7-ferramentas-do-servidor-mcp-para-ias)
   - [7.1 `structuredContent`: a segunda camada da resposta](#71-structuredcontent-a-segunda-camada-da-resposta)
   - [7.2 URL servida vs. caminho em disco](#72-url-servida-vs-caminho-em-disco)
8. [Detecção de Desatualização & Staleness Banners](#8-detecção-de-desatualização--staleness-banners)

---

## 1. Como o Agente sabe que deve usar o My-Memory?

Agentes autônomos de IA **não adivinham** a existência de ferramentas em um repositório sem um ponto de entrada textual. No ecossistema moderno de desenvolvimento assistido por IA, todo agente lê arquivos de inicialização do projeto antes do primeiro prompt:

- **Antigravity / Claude Code / Agentes de Terminal**: Lêm o [`AGENTS.md`](../AGENTS.md) ou `CLAUDE.md` na raiz.
- **Cursor IDE**: Lê `.cursorrules` ou arquivos na pasta `.cursor/rules/`.
- **GitHub Copilot**: Lê `.github/copilot-instructions.md`.
- **Windsurf**: Lê `.windsurfrules`.

Portanto, para que o agente saiba que deve checar se a pasta `.memory/` existe e inicializá-la, basta adicionar a diretriz descrita na próxima seção no arquivo de regras do seu repositório.

---

## 2. Trecho Pronto para Inserir no `AGENTS.md` ou Regras

Copie e cole o trecho abaixo no seu [`AGENTS.md`](../AGENTS.md), `.cursorrules` ou `.github/copilot-instructions.md`:

````markdown
<!-- COPIAR A PARTIR DAQUI -->
## 🧠 Memória do Repositório (My-Memory)

Este repositório utiliza o **My-Memory** como motor de contexto semântico, relacional e busca híbrida.

### 1. Verificação de Inicialização Obrigatória
Ao iniciar qualquer tarefa neste repositório:
1. Verifique se o diretório `.memory/` ou o arquivo `.memory/config.yaml` existe.
2. Se **NÃO existir**:
   - Execute no terminal: `mem init` (ou `go run ./cmd/mem init`).
   - O comando gerará de forma segura:
     - `.memory/config.yaml`: Escopo de pastas e banco de dados.
     - `.memory/.gitignore`: Protege credenciais e bancos locais.
     - `.memory/.env.example`: Modelo de variáveis de ambiente.
   - Em seguida, execute `mem index` para alimentar a base.

### 2. Diretrizes de Uso da Memória pelo Agente
1. **Consulte antes de modificar**: Antes de refatorar código ou criar novas funcionalidades, execute `memory_search` (ou `mem search "<tema>"`) para verificar decisões de arquitetura e notas existentes.
2. **Avalie o Raio de Impacto (Blast Radius)**: Ao modificar ou renomear arquivos e conceitos críticos, use `memory_get_impact` (ou `mem impact <id>`) para analisar dependentes diretos e reversos.
3. **Persista Conhecimento Atômico**: Após tomar decisões ou implementar novas features, utilize `memory_write_note` para salvar a síntese no vault com `[[wikilinks]]`.
<!-- ATÉ AQUI -->
````

---

## 3. Ciclo de Inicialização do Vault (`.memory/`)

O comando de inicialização padrão é:

```bash
mem init
```

### O que o `mem init` faz:
1. Cria a pasta `.memory/` na raiz do projeto (convenção definitiva).
2. Atribui um identificador criptográfico imutável `repo_id` (formato `repo_<12-hex-chars>`).
3. Cria `.memory/config.yaml` limpo com escopo de pastas (`docs/**/*.md`, `specs/**/*.md`, `README.md`) e **sem blocos de credenciais de banco de dados** (Zero-Credentials no Git).
4. Registra automaticamente o repositório no catálogo global `~/.memory/config.yaml`.
5. Cria `.memory/.gitignore` para garantir que arquivos `.env` e bancos `.db` não sejam commitados no Git.
6. Cria `.memory/.env.example` com modelos de conexão para PostgreSQL e IA de indexação.
7. **Garantia de Segurança:** Se `.memory/config.yaml` já existir, o comando preserva a configuração e o `repo_id` existente, a menos que você passe `--force`.

### Flags Opcionais do `mem init`:
```bash
# Inicializar em pasta específica
mem init ./caminho/do/vault

# Gerar integração automática com MCP para VS Code Copilot e Cursor
mem init --all

# Forçar sobrescrita de configurações existentes
mem init --force
```

---

## 4. Configuração de Ambiente e Modelos de IA (`.env`)

Para ativar configurações personalizadas de banco ou modelos de IA, copie o arquivo de exemplo:

```bash
cp .memory/.env.example .memory/.env
```

Edite o arquivo `.memory/.env`:

```env
# ==============================================================================
# My-Memory - Configurações de Ambiente (.memory/.env)
# ==============================================================================

# --- 1. Persistência PostgreSQL com pgvector (Opcional) ---
# Se informada, o My-Memory conecta automaticamente ao PostgreSQL em todos os comandos:
MY_MEMORY_PG_URL=postgres://postgres:postgres@localhost:5432/my_memory?sslmode=disable
# MY_MEMORY_REPO=FelipeMiiller/my-memory

# --- 2. Provider de Embeddings (modelo embutido, ADR-035) ---
# O modelo é o embutido paraphrase-multilingual-MiniLM-L12-v2 (384 dimensões).
# Estas duas variáveis apontam para artefatos locais do runtime ONNX:
# MY_MEMORY_MINILM_MODEL_DIR=/caminho/para/modelos
# MY_MEMORY_ORT_LIB=/caminho/para/onnxruntime.dll

# --- 3. Variáveis de embeddings LEGADAS (aceitas, sem efeito) ---
#MY_MEMORY_EMBED_PROVIDER=ollama
#MY_MEMORY_EMBED_URL=http://localhost:11434
#MY_MEMORY_EMBED_MODEL=nomic-embed-text
#MY_MEMORY_EMBED_DIM=384
```

### ⚠️ Variáveis de embeddings legadas: aceitas, sem efeito

Desde a migração do provider **Ollama → embutido ONNX** (ADR-035), as quatro variáveis abaixo continuam sendo lidas do `.env`, mas **não influenciam nada** em tempo de execução. Elas foram mantidas no `.env.example` para compatibilidade com vaults já existentes.

| Variável | Situação | Motivo |
| :--- | :--- | :--- |
| `MY_MEMORY_EMBED_PROVIDER` | **Inerte** | Não é lida por nenhum ponto do código. `resolveEmbedder` (`cmd/mem/main.go`) sempre constrói o provider embutido. |
| `MY_MEMORY_EMBED_URL` | **Inerte** | Não aponta mais para servidor de embeddings algum. |
| `MY_MEMORY_EMBED_MODEL` | **Inerte** | O modelo é fixo pelo binário. |
| `MY_MEMORY_EMBED_DIM` | **Inerte** | A dimensão é fixa em 384 pelo schema do banco. `internal/store/postgres.go` declara `embedding vector(384)`: honrar um `dimension: 768` geraria um vetor que a coluna não aceita. |

> [!WARNING]
> Não reintroduza `dimension: 768` (nem `1024`) em `config.yaml` ou no `.env`: o valor é aceito, ignorado, e a intenção é enganosa — o vetor gravado terá sempre 384 dimensões.

### 💡 Variáveis do provider embutido (efetivas)

| Variável | Função |
| :--- | :--- |
| `MY_MEMORY_MINILM_MODEL_DIR` | Diretório com os artefatos do modelo (`model_int8.onnx`, `sentencepiece.bpe.model`). Alternativa a `mem embed download`. |
| `MY_MEMORY_ORT_LIB` | Caminho da biblioteca `onnxruntime` quando ela não está no `PATH`. |

Os aliases universais `EMBEDDING_URL`, `OLLAMA_HOST`, `EMBEDDING_MODEL` e `EMBEDDING_DIM` ainda são mapeados para as variáveis `MY_MEMORY_EMBED_*` em `internal/config/env.go` — mas, como acima, o destino é inerte.

### 💡 Modelos

O provider atual é o **`paraphrase-multilingual-MiniLM-L12-v2`** (384 dimensões), multilíngue — escolhido por desempenho adequado em PT-BR. O `all-MiniLM-L6-v2` foi descartado por ser English-only (`language: en`). Modelos externos de terceiros (BAAI BGE-M3, Mixedbread mxbai-embed-large) não são suportados: o schema do banco é `vector(384)` e não há mais caminho de rede para servi-los.

---

## 5. Configuração Declarativa de Escopo (`config.yaml`)

O arquivo `.memory/config.yaml` define as regras de varredura e persistência:

```yaml
version: 1
repository: "FelipeMiiller/my-memory"
vault_name: "Knowledge Vault"

# Pastas e arquivos a serem indexados (Globs)
include:
  - "docs/**/*.md"      # Documentações em docs/
  - "specs/**/*.md"     # Especificações em specs/
  - ".specs/**/*.md"    # Especificações técnicas em .specs/
  - "README.md"         # Arquivo raiz

# Pastas ignoradas
exclude:
  - ".git/**"
  - "node_modules/**"
  - "vendor/**"
  - ".obsidian/**"
  - ".trash/**"
  - ".memory/**"

storage:
  engine: "sqlite"                 # "sqlite" ou "postgres"
  sqlite_path: ".memory/memory.db" # Banco local
  postgres_url: "postgres://postgres:postgres@localhost:5432/my_memory?sslmode=disable"

embedding:
  provider: "builtin"             # único valor com efeito (ADR-035)
  # model: omitido — o modelo é fixo (paraphrase-multilingual-MiniLM-L12-v2)
  # url: omitido — o provider embutido não faz chamada de rede
  # dimension: NÃO altere — fixo em 384 pelo schema do banco (vector(384))
```

---

## 6. Manual de Comandos do CLI (`mem <comando>`)

| Comando | Descrição | Exemplo de Uso |
| :--- | :--- | :--- |
| `mem init` | Inicializa a pasta `.memory/` com `repo_id`, templates e zero-credentials. | `mem init` |
| `mem setup` | Assistente interativo global (~/.memory/config.yaml) para cofre central e banco. | `mem setup` |
| `mem central` | Audita e inicializa o Cofre Central de Conhecimento (Global Brain). | `mem central status` / `mem central bootstrap` |
| `mem repos` | Lista todos os repositórios federados registrados no catálogo global. | `mem repos` |
| `mem index` | Varre as notas, calcula hash SHA-256 e gera embeddings com cache incremental. | `mem index` *(ou `mem index --force`)* |
| `mem status` | Audita sincronização, repo_id imutável e conectividade do cofre central. | `mem status` *(ou `mem status --json`)* |

### 6.1 Seleção de Storage (ADR-040)

A partir da v1.4.0, o `mem` decide automaticamente onde gravar/consultar dados. **Default: SQLite local em `<repoDir>/.memory/memory.db`** (auto-scope). Postgres+pgvector (central vault) é **opt-in** via config global ou flag.

**Matriz de decisão:**

| Sinal | Storage escolhido |
|---|---|
| `--storage=sqlite` flag | SQLite local, ignora Postgres global |
| `--storage=postgres` flag + URL | Postgres, exige URL via `--postgres` ou config |
| `--postgres <url>` flag | Postgres+pgvector |
| `--db <path>` flag | SQLite no path especificado |
| `storage.engine: postgres` + `postgres_url` no global | Postgres+pgvector (central vault) |
| `storage.engine: sqlite` + `sqlite_path` no global | SQLite no path do config |
| `MY_MEMORY_PG_URL` / `POSTGRES_URL` / `DATABASE_URL` | Postgres+pgvector |
| `MY_MEMORY_FORCE_SQLITE=1` | SQLite local mesmo com Postgres global (CI/sandbox) |
| Nenhum acima + `.memory/` existe | SQLite em `<repoDir>/.memory/memory.db` |
| Nenhum acima + `.memory/` ausente | Erro pedindo `mem init` |

**Anti-split-brain:** quando Postgres é detectado de fonte não-flag (env/config) e SQLite local existe em `.memory/memory.db`, o CLI emite log visível antes de conectar no Postgres:

```
ℹ️  Postgres detectado no config/env. Central vault será usado.
ℹ️  SQLite local em /path/.memory/memory.db será ignorado nesta sessão.
```

**Exemplos práticos:**

```bash
# Default zero-config (SQLite local)
mem index

# Forçar SQLite local mesmo com Postgres global (CI/sandbox)
mem index --storage=sqlite

# Usar Postgres explicitamente
mem index --postgres "postgres://user:pass@host:5432/mem"

# Erro explícito se faltar URL
mem index --storage=postgres
# → "--storage=postgres exige --postgres <url> ou storage.postgres_url no config"
```

Mais detalhes em `docs/CLI_GUIDE.md` seção "Seleção de Storage".
| `mem search` | Busca híbrida federada (Local + Central via RRF) com anotação de proveniência. | `mem search "como funciona o cache SHA-256?"` |
| `mem inspect` | Inspetor cirúrgico em 3 colunas: in-links (dependências), nó central e out-links. | `mem inspect "docs/ARCHITECTURE.md"` |
| `mem path` | Descoberta de rotas e menor caminho ponderado por custos epistêmicos entre dois nós. | `mem path "auth" "redis"` |
| `mem impact` | Analisa o raio de destruição (*Blast Radius*) e dependentes reversos de um nó. | `mem impact "internal/db/graph.go" --depth 2` |
| `mem doctor` | Audita o grafo em busca de dead links, notas órfãs, self-loops e **chunks sem vetor real** (ausentes ou com vetor zero — cada um custa 2 pontos do Health Score, ADR-013). | `mem doctor` *(ou `mem doctor --fix`)* |
| `mem hubs` | Lista nós centrais por grau estrutural ou PageRank ponderado. | `mem hubs --algorithm pagerank --top 10` |
| `mem clusters` | Detecta comunidades conceituais e módulos temáticos via algoritmo LPA. | `mem clusters --json` |
| `mem insights` | Descobre conexões conceituais inesperadas (alta similaridade sem links diretos). | `mem insights --limit 5` |
| `mem graph view` | Abre no navegador o visualizador interativo de grafo na SPA React (ADR-068). | `mem graph view` |
| `mem note create` | Cria uma nova nota atômica com frontmatter padronizado e indexação instantânea. | `mem note create concepts/cache.md --title "Cache"` |
| `mem note append` | Anexa uma seção estruturada a uma nota existente com sincronização atômica. | `mem note append concepts/cache.md --header "Invalidação"` |
| `mem compile` | Síntese de fragmentos recuperados em uma nota consolidada (*Compile-not-Retrieve*). | `mem compile --topic "autenticação" --out auth.md` |
| `mem watch` | Monitora continuamente o sistema de arquivos e reindexa notas em tempo real. | `mem watch --debounce 500` |
| `mem hook install` | Instala Git pre-commit hook para indexação automática prévia ao commit. | `mem hook install` |
| `mem pack` | Empacota subgrafo conexo centrado em nota raiz com controle rígido de tokens. | `mem pack "docs/auth.md" --max-tokens 3000` |
| `mem open` | Abre nota local ou federada (`memory://`) diretamente no Obsidian ou VS Code com cursor opcional na linha. | `mem open "memory://central/standards/oauth2" --app obsidian` |
| `mem drift` | Diagnostica desvio entre commits de código e documentação (Semantic Drift). | `mem drift --since HEAD~5 --strict` |
| `mem code-index` | Indexa símbolos e arestas de código no code graph do vault de repositório, com o backend em Go puro (sem CGO, sem build tag). Roda também dentro do `mem index` quando há escopo de código configurado (ADR-061). | `mem code-index --json` |
| `mem code-search` | Busca híbrida de símbolos com boost RRF 2× em `qualified_name` (CA-05). | `mem code-search "Parser.Parse" --kind=function` |
| `mem code-graph` | Vizinhança recursiva de um símbolo via CTE sobre `code_edges`, com o tipo da aresta e o ponto de chamada. | `mem code-graph internal/parser.Parser.Parse --depth 2` |
| `mem code-stats` | Distribuição por linguagem/kind e arquivos órfãos sem símbolos. | `mem code-stats --json` |
| `mem lesson` | Registra uma lição aprendida no cofre central (nota Markdown com `category: memory` + `summary`) e indexa na hora. Falha com erro claro se o cofre central não estiver configurado (ADR-061). | `mem lesson "Cache incremental" --summary "só reindexa o que mudou"` |
| `mem tags` | Inventário de tags do vault, uma por linha, com a contagem de documentos de cada uma — inclui a tag órfã (ADR-055). | `mem tags --counts --sort=count` |
| `mem tag <nome>` | Quantas notas carregam a tag — casa a tag **e as descendentes**, como o `tag:` do Obsidian (ADR-055). | `mem tag projeto --verbose` |
| `mem search --tag <tag>` | Filtra a busca por tag do Obsidian (push-down na consulta, combinável com `--category`/`--decay`/`--mode`) (ADR-055). | `mem search --tag projeto "arquitetura"` |
| `mem mcp` | Inicia o servidor MCP via stdio (para IDEs) ou HTTP/SSE com federação RRF. | `mem mcp --port 38400` |
| `mem install` | Auto-wiring zero-touch: injeta o servidor `my-memory` na configuração MCP dos clientes de IA **instalados** (Claude Desktop, Cursor, VS Code, Windsurf) e **pula** os ausentes, sem criar arquivo nem diretório para eles (ADR-026). | `mem install --dry-run` *(flags em `docs/CLI_GUIDE.md`, seção 19)* |

---

## 7. Ferramentas do Servidor MCP para IAs

Quando o `my-memory` roda como servidor MCP (`mem mcp`), o Agente de IA tem acesso direto às seguintes ferramentas:

| Ferramenta MCP | Quando o Agente deve chamar | Parâmetros Principais |
| :--- | :--- | :--- |
| `memory_search` | Sempre que precisar recuperar contexto semântico, arquitetural ou regras (retorna proveniência `[local]` e `[central]`). | `query` (string), `limit` (int), `mode` ("hybrid" \| "vector" \| "fts") |
| `memory_get_neighbors` | Para inspecionar dependências e conexões diretas de um arquivo ou conceito (com flag `is_federated: true` em conexões cross-vault). | `node_id` (string), `max_depth` (int), `format` ("text" \| "json") |
| `memory_get_impact` | Antes de refatorar, excluir ou renomear nós para avaliar o raio de destruição. | `node_id` (string), `depth` (int) |
| `memory_get_clusters` | Para entender a divisão macro de módulos e domínios do repositório. | `min_size` (int) |
| `memory_get_hubs` | Para identificar as notas e arquivos mais centrais e influentes do sistema. | `top` (int), `algorithm` ("pagerank" \| "degree") |
| `memory_get_insights` | Para obter métricas topológicas globais (densidade, diâmetro, nós isolados). | (nenhum obrigatório) |
| `memory_doctor` | Para verificar a integridade estrutural do grafo e detectar links quebrados. | `fix` (bool) |
| `memory_write_note` | Para criar notas conceituais com backlinks após implementar features. | `path`, `title`, `content`, `tags` |
| `memory_append_section`| Para adicionar exemplos, testes ou logs a uma nota existente. | `path`, `header`, `content` |
| `memory_compile_note` | Para consolidar tópicos dispersos em uma síntese única com fontes. | `topic`, `out_path`, `limit` |
| `memory_visualize_graph`| Para renderizar o grafo de conhecimento em HTML standalone interativo. Com o transporte HTTP ativo, devolve a **URL servida** do artefato e o caminho em disco. | `root_node`, `depth` |
| `memory_export_canvas` | Para exportar subgrafo para o formato visual Obsidian JSON Canvas 1.0. | `root_node` (string), `out_path` (string), `depth` (int) |
| `memory_inspect_node` | Para inspeção cirúrgica em 3 colunas (in-links, nó e out-links com sinalização cross-vault) com zero file reads. | `node_id` (string), `max_content_length` (int) |
| `memory_find_path` | Para rastrear a cadeia de dependências ou menor caminho epistêmico entre dois nós. | `source` (string), `target` (string), `max_depth` (int), `directed` (bool), `mode` ("epistemic" \| "hops") |
| `memory_pack_context` | Para extrair e empacotar um subgrafo conexo com limite rígido de tokens em prompt único. | `root_node` (string), `max_depth` (int), `max_tokens` (int), `direction` ("both" \| "outbound" \| "inbound") |
| `memory_open_node` | Para gerar links acionáveis (`obsidian://`, `vscode://`) ou solicitar abertura de nota local ou federada (`memory://`) no editor. | `node_id` (string), `app` ("obsidian" \| "vscode" \| "system"), `line` (int), `action` ("links_only" \| "open") |
| `memory_get_drift` | Para identificar desvios entre código recente e notas, além de código órfão sem decisões. | `since` (string), `threshold` (float), `include_uncovered` (bool) |
| `memory_code_search` | Para localizar símbolos de código (funções, classes, structs) por nome/linguagem/kind com boost RRF 2× em `qualified_name` (CA-10, ADR-061). Roda com o backend Go puro — não exige build especial — e lê o code graph do engine configurado. | `query` (string), `language` (string opcional), `kind` (string opcional), `limit` (int opcional) |
| `memory_code_neighbors` | Para inspecionar o sub-grafo estrutural (in+out) de um símbolo até `depth` hops via CTE recursivo (CA-11, ADR-061). A resposta traz proveniência (`epistemic_status`), confiança (`confidence`), o ponto de chamada (`call_site_file`/`call_site_line`) e os documentos que citam o símbolo (ponte `references_code`). | `symbol` (string), `depth` (int opcional, padrão 1, máx 5) |
| `memory_search` (com `include_code`) | Estende a busca híbrida existente para que `code_symbols` participem do fan-in RRF como fonte lexical real quando `include_code=true` (default `false` — sem a flag, o ranking é idêntico ao de antes). | `query` (string), `include_code` (bool opcional) |
| `memory_search` (com `tag`) | Filtra a busca por tag do Obsidian — casa a tag **e as descendentes** (ADR-055). | `query` (string), `tag` (string opcional) |
| `memory_get_tags` | Para descobrir a taxonomia de tags do vault antes de filtrar uma busca — devolve cada tag com a contagem de documentos, inclusive a tag órfã (ADR-055). | `path` (string opcional), `repository` (string opcional) |
| `memory_get_tag` | Para saber quais notas carregam uma tag — casa a tag **e as descendentes** (ADR-055). | `name` (string), `repository` (string opcional) |

### 7.1 `structuredContent`: a segunda camada da resposta

Toda resposta `tools/call` tem hoje **duas camadas**:

| Camada | Campo | Para quem |
|---|---|---|
| Texto legível | `content[]` (blocos `text`) | humano e LLM que lê a resposta como prosa |
| Payload estruturado | `structuredContent` | **cliente de máquina** — a viewer, um script, um validador |

O `structuredContent` é definido pelo **MCP spec 2025-06-18**, e a
implementação Go do My-Memory **não o tinha**: a resposta era só texto. Ele
foi adicionado de forma **aditiva** — as tools que não o preenchem continuam
emitindo exatamente o mesmo JSON, porque o campo é omitido quando vazio
(`internal/mcp/handlers.go`).

> [!important]
> **A forma do payload é o JSON tags do tipo Go, e isso é a fonte da verdade.**
> Não existe um schema paralelo: o `structuredContent` é a serialização do
> próprio tipo Go devolvido pelo handler. Para saber o contrato exato de uma
> tool, leia a struct em `internal/mcp/` — os `json:"..."` tags **são** o
> contrato. A viewer replica essa forma em `viewer/src/lib/schemas.ts` com
> `zod/mini`, e é a validação de frente que garante que as duas não divirjam.

As **doze** tools que preenchem o campo:

| Tool | `structuredContent` |
|---|---|
| `memory_doctor` | `{total_documents, total_chunks, total_edges, total_nodes, health_score, missing_mtime_count, dead_links[], orphan_notes[], self_loops[], desynced_chunks[]}` — `health_score` é **anulável**: quando o score não se aplica, a chave **não viaja** no payload (o vault não tem documentos indexados, então a métrica não tem denominador — ISSUE-019). Ausência **não** é 0 e **não** é 100. |
| `memory_get_hubs` | `[{id, name, in_degree, out_degree, total_degree}]` (grau) ou `[{id, name, score, rank, in_degree, out_degree}]` (PageRank) |
| `memory_get_clusters` | lista de clusters com modularidade e memberships |
| `memory_get_insights` | `[{source_id, source_name, target_id, target_name, similarity, reason}]` |
| `memory_get_drift` | relatório de drift (desvio, órfãos, blast radius) |
| `memory_list_files` | `[{id, path, title, mtime, size}]` |
| `memory_read_note` | `{path, title, content}` |
| `memory_note_outline` | `[{level, text}]` |
| `memory_file_metadata` | `{path, title, size, mtime}` |
| `memory_visualize_graph` | `{url?, path?, total_nodes, total_edges, hub_count, density, nodes[], edges[]}` (ADR-068) |
| `memory_get_tags` | `[{tag, key, count, resolved_doc_id?, resolved_title?}]` |
| `memory_get_tag` | `{tag, key, count, documents[], resolved_doc_id?, resolved_title?}` |

**Regra de ouro para o agente:** se você é um cliente de máquina, use o
`structuredContent` e **não** raspe o texto. O texto é a camada legível, e
raspar `content[].text` é parsing frágil que quebra quando a redação muda.

### 7.2 URL servida na SPA vs. dados estruturados (ADR-068)

`memory_visualize_graph` entrega os nós, arestas e métricas topológicas para renderização
na SPA React ou exportação JSON e devolve:

| Campo | Significado |
|---|---|
| `url` | URL **clicável** da rota `/graph` na SPA React (`http://127.0.0.1:38400/graph`) |
| `nodes` | Lista de nós formatados com `id`, `title`, `type`, `pagerank`, `in_degree`, `out_degree`, `color` e comunidade |
| `edges` | Lista de arestas formatadas com `source`, `target`, `relation`, `epistemic_status` e `weight` |

> [!tip]
> **A URL é o que tira a fricção "caminho não é clicável".** Um caminho absoluto
> só faz sentido na máquina onde o processo roda; uma URL funciona em qualquer
> cliente que alcance a porta. O texto da resposta repete as duas informações
> (`- **Arquivo HTML**` e `- **URL Servida**`) para o agente que só lê prosa.

> [!warning]
> **A fricção que sobrou: a URL só existe com o transporte HTTP ativo.** No
> modo `stdio` (o padrão do `mem mcp`), não há porta, não há URL — a tool
> devolve **só** o `path`, **sem erro**. A degradação é silenciosa por
> desenho: quem chama em stdio recebe um caminho e segue com ele, sem tratamento
> de erro. Se o agente precisa de uma URL, ele precisa subir o servidor HTTP
> (`mem mcp --port 38400`) — o `structuredContent` da tool deixa isso explícito,
> porque o campo `url` simplesmente não aparece.

---

## 8. Detecção de Desatualização & Staleness Banners

Para evitar alucinações decorrentes de notas editadas no disco sem reindexação (`Context Drift`), o My-Memory inclui um detector ativo com cache em memória (TTL 3s).

### Comportamento do Banner MCP
Quando o agente invoca ferramentas de consulta (`memory_search`, `memory_pack_context`, `memory_find_path`, `memory_inspect_node`, `memory_get_impact`, etc.) e o índice está desatualizado em relação aos arquivos em disco, a resposta inclui automaticamente um aviso não-bloqueante no topo:


```markdown
> ⚠️ **Staleness Warning**: O índice de memória está desatualizado em relação aos arquivos no disco (3 arquivo(s) pendente(s): 2 modificado(s), 1 novo(s), 0 deletado(s)). As respostas abaixo podem refletir um estado anterior. Execute `mem index` ou inicie `mem watch`.
```

### O que o Agente de IA deve fazer ao ver este aviso?
1. Se a tarefa envolver tomada de decisão de alta precisão (ex: refatoração crítica, checagem de regras de negócio), execute `mem index` ou inicie `mem watch`, ou recomende ao usuário executá-lo.
2. Não descarte a resposta: o conteúdo retornado reflete a versão anteriormente indexada e continua sendo útil como contexto histórico ou estrutural preliminar.

---

## 9. Imutabilidade de Markdown pelo MCP e Caminhos Relativos (Regras 10 e 11)

### 9.1 Imutabilidade dos Arquivos `.md` do Repositório (Regra 10)
O servidor MCP e os Agentes de IA **NÃO DEVEM** modificar ou sobrescrever diretamente os arquivos `.md` versionados do repositório de código. Em vez disso:
- O agente/MCP cria uma **Nota de Proposta / Revisão** no PostgreSQL (Cérebro, escopo `repo_central`).
- A nota referencia explicitamente os arquivos `.md` alvo (ex: `target_files: ["docs/adr/001-sqlite.md"]`), contendo a proposta, contexto e justificativa.
- Essa proposta aparece na interface web da viewer com banner visual para aprovação humana antes de qualquer mesclagem nos arquivos locais.

### 9.2 Caminhos Estritamente Relativos ao Repositório (Regra 11)
Todo e qualquer caminho de arquivo (`path`) registrado em notas, metadados, links e consultas **DEVE SER OBRIGATORIAMENTE RELATIVO À RAIZ DO REPOSITÓRIO** (ex.: `docs/adr/001-sqlite.md`, `cmd/mem/main.go`).
- **NUNCA** utilize caminhos locais absolutos do sistema operacional (`D:\repository\...`, `C:\Users\...`). Caminhos absolutos mudam entre computadores, quebrando a integridade do grafo e a portabilidade multi-ambiente.
- A configuração do MCP define unicamente o diretório raiz do Cérebro (`cerebro_path`); caminhos complementares são resolvidos dinamicamente (`filepath.Join(cerebroPath, relPath)`).

---

## Conclusão

Com essas diretrizes no repositório e o arquivo `.memory/config.yaml` ativo, qualquer Agente de IA opera com **visão total do grafo de conhecimento**, sem alucinar dependências e mantendo a documentação sincronizada em tempo real.
