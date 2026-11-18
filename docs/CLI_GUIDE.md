---
title: "Guia da Linha de Comando (CLI)"
category: skill
summary: "Referência completa de comandos, sintaxe, flags e exemplos práticos para o executável mem (CLI do My-Memory)."
tags: [cli, skill]
---

# Guia da Linha de Comando (CLI)

O executável `mem` fornece uma interface direta para indexação e consulta semântica da base de conhecimento.

---

## ⚡ Instalação e Compilação

### 1. Instalador Automático One-Liner (Recomendado)

O My-Memory fornece scripts de instalação automática que detectam o sistema operacional e a arquitetura, baixam o binário pré-compilado das Releases oficiais do GitHub, validam a integridade criptográfica **SHA-256** e adicionam o comando ao `PATH` do usuário sem exigir privilégios de administrador:

#### Windows (PowerShell)
```powershell
irm https://raw.githubusercontent.com/FelipeMiiller/my-memory/main/scripts/install.ps1 | iex
```

Parâmetros suportados no Windows:
* `-Version <vX.Y.Z>`: Instala uma versão específica da release (ex: `-Version v1.2.0`).
* `-InstallDir <caminho>`: Define o diretório de destino (padrão: `$env:USERPROFILE\.mem\bin`).
* `-NoPath`: Não altera o PATH do registro nem da sessão.
* `-Force`: Sobrescreve o binário existente.

#### Linux e macOS (POSIX Shell)
```bash
curl -fsSL https://raw.githubusercontent.com/FelipeMiiller/my-memory/main/scripts/install.sh | sh
```

Parâmetros suportados no Linux/macOS:
* `--version <vX.Y.Z>` / `-v`: Instala uma versão específica da release.
* `--dir <caminho>` / `-d`: Define o diretório de destino (padrão: `~/.local/bin` ou `/usr/local/bin` se root).
* `--no-path`: Não sugere inclusão no PATH.
* `--force` / `-f`: Sobrescreve o binário existente.

### 2. Instalação via Go Toolchain
```bash
go install github.com/FelipeMiiller/my-memory/cmd/mem@latest
```

### 3. Compilação do Código-Fonte
Para compilar o binário em Go localmente:

```bash
# Na raiz do projeto:
go build -o bin/mem.exe ./cmd/mem
```

---

## 📖 Comandos Disponíveis

### 1. `mem init [--repo <slug>] [--db <caminho>] [--force] [--vscode] [--copilot] [--cursor] [--all] [<pasta>]`
Inicializa um novo vault criando a pasta `.memory/` e gerando o arquivo de configuração declarativa `config.yaml` com comentários explicativos:
* `--repo`: Slug do repositório/vault (padrão: inferido do Git ou `local/vault`).
* `--db`: Caminho do banco SQLite padrão (padrão: `memory.db`).
* `--force`: Sobrescreve arquivos caso já existam.
* `--vscode`: Gera `.vscode/mcp.json` configurado para integração com o VS Code e Copilot Chat via MCP.
* `--copilot`: Gera `.github/copilot-instructions.md` com instruções obrigatórias de contexto para o GitHub Copilot.
* `--cursor`: Gera `.cursor/mcp.json` para o Cursor IDE.
* `--all`: Gera todas as configurações de IDE acima de uma só vez.

**Exemplos:**
```bash
# Inicialização básica (apenas .memory/config.yaml):
./bin/mem.exe init --repo "empresa/meu-vault"

# Inicialização com integração completa para VS Code e GitHub Copilot:
./bin/mem.exe init --vscode --copilot

# Inicialização universal para todas as IDEs suportadas:
./bin/mem.exe init --all
```

---

### 2. `mem index [<pasta>] [--dir <pasta>] [--force] [--no-prune] [--repo <slug>] [--db <arq>] [--postgres <url>] [--storage=<sqlite|postgres>] [--code-ast[=true|false]]`
Percorre recursivamente os arquivos do vault respeitando as regras declarativas de `include` e `exclude`:
* **Auto-scoping**: Se `<pasta>` for omitida, descobre automaticamente a raiz do vault procurando `.memory/config.yaml` de forma ascendente.
* Salva os metadados do documento e hash criptográfico SHA-256 no banco.
* Poda automaticamente notas deletadas do disco (`PruneDeletedDocuments`). Use `--no-prune` para preservar registros ausentes.
* Extrai os `[[wikilinks]]` e `#tags` inserindo as arestas de relacionamento no grafo.
* Pula automaticamente diretórios de sistema (`.git`, `node_modules`, `vendor`, `.obsidian`, `.trash`, `.memory`) via `filepath.SkipDir`.
* Gera os embeddings de 384 dimensões via provider embutido (`paraphrase-multilingual-MiniLM-L12-v2`, ADR-035).
* Insere no `sqlite-vec` (vetor completo) e no `chunks_turboquant` (comprimido em 4-bits).
* **Code stage (code graph, ADR-061)**: roda por padrão **quando há escopo de código configurado** (a seção `code:` do `.memory/config.yaml`, com `code.include`/`code.exclude` separados do `include`/`exclude` de notas). A flag `--code-ast=false` desliga o estágio; `--code-ast=true` liga mesmo sem escopo configurado. Sem escopo de código configurado, o comportamento é exatamente o de antes: só o pipeline Markdown. O code graph é gravado no **engine configurado** (PostgreSQL quando o vault está no PostgreSQL, SQLite quando está no SQLite) e **falha do code stage não derruba** o `mem index`.
* **Arquivo de código nunca vira nota**: mesmo que o `include` global de notas case com um `.go`, o pipeline Markdown o ignora — o dono do código é o code stage.
* **Tolerância a falha por documento** (ISSUE-032): se a gravação de **um** documento falhar — por exemplo, o erro de protocolo `26000`/`08P01` do pooler transacional no Postgres — o `mem index` **não aborta a indexação**. Ele avisa (`Aviso: falha ao gravar documento "<arquivo>" (<erro>); documento fica de fora do índice`) e segue para o próximo documento. O documento que falhou **não** conta como indexado e **não** é podado pelo `--prune` (continua na lista de documentos ativos). O relatório final quantifica e nomeia quem ficou de fora: `⚠️  Documentos que falharam e ficaram de fora do índice (1):` seguido de `🎉 Concluído! 3 documentos processados no PostgreSQL (2 indexados, 0 em cache, 0 podados, 1 falhos).` O contrato é do **comando**, não do driver: o caminho SQLite se comporta igual. Erro de nível de varredura (ex.: diretório ilegível) continua abortando com `Erro durante a indexação: ...`.

**Exemplo:**
```bash
# Executando no diretório do vault (auto-scoping ativo):
./bin/mem.exe index

# Ou especificando uma pasta explicitamente:
./bin/mem.exe index C:/meu-vault-obsidian
# Sem podar arquivos ausentes:
./bin/mem.exe index --no-prune ./docs
# Forçando o code stage, mesmo sem escopo de código no config:
./bin/mem.exe index --code-ast=true
```

---

### 3. `mem watch [--debounce <ms>] [--interval <ms>] [--db <arq>] [--postgres <url>] [--repo <slug>] [<pasta>]`
Monitora continuamente alterações de arquivos Markdown no vault em tempo real:
* **Detecção Automática**: Identifica criação, modificação e deleção de notas Markdown em segundo plano sem necessidade de CGO.
* **Debouncing Amortecido**: Agrupa rajadas de salvamento contínuo (padrão: 500ms) executadas por editores de código e pelo Obsidian para evitar recomputar embeddings redundantes.
* **Reindexação Cirúrgica**: Processa exclusivamente o arquivo alterado (documento, arestas, chunks e embeddings), sem reindexar o restante do vault.
* **Purga Automática**: Deleta instantaneamente do índice notas que foram removidas do disco.
* **Encerramento Gracioso**: Suporta encerramento seguro via `Ctrl+C` (`SIGINT`/`SIGTERM`).

**Exemplo:**
```bash
# Iniciar monitoramento em tempo real no vault atual:
./bin/mem.exe watch

# Customizando intervalo de polling e janela de debounce:
./bin/mem.exe watch --debounce 300 --interval 500
```

---

### 4. `mem hook <install|uninstall> [--force] [<pasta>]`
Gerencia a instalação do Git Pre-Commit Hook para garantir integridade do índice de conhecimento antes de cada commit:
* `install`: Localiza a pasta `.git/hooks` e grava o script executável `pre-commit` assinado pelo My-Memory.
* Protege hooks de outros linters existentes, exigindo `--force` apenas se houver conflito com ferramentas externas.
* `uninstall`: Remove de forma limpa e idempotente o hook pre-commit instalado pelo My-Memory.

**Exemplo:**
```bash
# Instalar o hook pre-commit no repositório atual:
./bin/mem.exe hook install

# Forçar instalação sobrescrevendo hooks desconhecidos:
./bin/mem.exe hook install --force

# Desinstalar o hook:
./bin/mem.exe hook uninstall
```

---

### 5. `mem search "<pergunta>" [--level l0|l1|l2] [--category resource|memory|skill] [--tag <tag>] [--mode hybrid|vector|fts] [--links] [--decay] [--half-life 30] [--decay-weight 0.3]`
Realiza a busca híbrida via Reciprocal Rank Fusion (RRF) combinando texto exato FTS5/tsvector, vetores semânticos k-NN, Progressive Context Loading e expansão de grafo:
* `--level <l0|l1|l2>`: Define a densidade de contexto do resultado:
  * `l0`: Micro-abstract cirúrgico (1 a 2 frases, ~30-50 tokens) com deduplicação por documento e sem despejo de texto bruto (*Zero File Reads*).
  * `l1`: Overview estrutural padrão com metadados, resumo L0, trecho relevante e conexões do grafo.
  * `l2`: Detalhes completos e conteúdo integral.
* `--category <resource|memory|skill>`: Filtra por taxonomia de conhecimento (recursos técnicos, memórias de regras/hábitos ou habilidades operacionais).
* `--tag <tag>`: Filtra por tag do Obsidian (paridade com `obsidian search tag:X`). Casa a tag **e as descendentes** — `--tag projeto` traz `projeto/alpha`, a mesma semântica do `tag:inbox` do Obsidian, que casa `#inbox` e `#inbox/to-read`. Combina com `--category`, `--decay` e `--mode`: todos os filtros valem ao mesmo tempo. O filtro é **push-down** na consulta (entra nos mesmos pontos em que entra o filtro de categoria), e não um filtro pós-fusão. Tag fora do formato do Obsidian (ex: `1984`, só numérica) é erro de uso.
* `--mode`: Escolhe entre `hybrid` (padrão, fusão RRF), `vector` (apenas semântico k-NN) ou `fts` (apenas texto exato).
* `--decay`: Ativa o decaimento temporal exponencial ponderado (ADR-015) para priorizar notas **mais recentemente editadas** no ranking final. A ordenação temporal usa o `mtime` do arquivo, não o instante da indexação (ADR-057) — um `mem index` em vault inteiro não iguala mais o score temporal de todas as notas.
* `--half-life <dias>`: Tempo de meia-vida da curva em dias (padrão: 30.0 dias).
* `--decay-weight <w>`: Peso do decaimento entre 0.0 (sem efeito) e 1.0 (decaimento máximo) com piso assintótico $(1 - w)$ (padrão: 0.3).
* `--links`: exibe deep links acionáveis (Obsidian e VS Code) abaixo de cada resultado.
* Realiza a **expansão de grafo** via SQL recursivo para trazer notas estruturalmente conectadas.

> [!NOTE]
> A CLI **não** tem flag `--include-code`: o fan-in de símbolos de código na busca
> híbrida é exposto pela tool MCP `memory_search` com o argumento `include_code`
> (default `false`), e pela CLI dedicada `mem code-search` (seção 25). Sem a flag,
> o ranking é **idêntico** ao de antes — a fonte `code` só entra no RRF quando
> pedida.

**Exemplos:**
```bash
# 1. Busca padrão L1:
./bin/mem.exe search "como funciona o fluxo de autenticacao?"

# 2. Busca cirúrgica L0 (ultracompacta para Agentes e triagem rápida):
./bin/mem.exe search "protocolos" --level l0

# 3. Busca filtrada por categoria (apenas regras e condutas do agente):
./bin/mem.exe search "agentes" --level l0 --category memory

# 4. Busca por habilidades operacionais (deploy, comandos e procedimentos):
./bin/mem.exe search "deploy" --level l0 --category skill

# 5. Busca com decaimento temporal agressivo (meia-vida de 15 dias, peso 0.5):
./bin/mem.exe search --decay --half-life 15 --decay-weight 0.5 "decisoes de arquitetura"

# 6. Filtrando por repositório ou conectando ao PostgreSQL:
./bin/mem.exe search --postgres "postgres://user:pass@localhost:5432/memory?sslmode=disable" --repo "meu-org/meu-projeto" "fluxo de autenticacao"

# 7. Exibindo deep links (Obsidian / VS Code) abaixo de cada resultado:
./bin/mem.exe search --links "cache incremental"

# 8. Busca filtrada por tag do Obsidian (casa a tag e as descendentes):
./bin/mem.exe search --tag projeto "arquitetura"

# 9. Tag combinada com outra flag de filtro:
./bin/mem.exe search --tag projeto/alpha --category resource "decisoes"
```

> [!NOTE]
> `--tag` sem valor é erro de uso: o comando imprime o uso e sai com código
> diferente de zero, em vez de buscar sem o filtro pedido. Vale para `--tag` sem
> argumento, para `--tag=` e para `--tag ""`. O mesmo vale para uma tag
> que não segue o formato do Obsidian (só numérica, com espaço ou com pontuação).


---

### 6. `mem search -tq "<pergunta>"` (Modo TurboQuant)
Realiza a busca ultrarrápida utilizando os blocos compactados em 4-bits no SQLite:
* Rotaciona o vetor da query via Householder.
* Calcula o produto escalar não-viesado diretamente sobre os BLOBs comprimidos.
* Aplica a mesma expansão de grafo sobre os resultados.

**Exemplo:**
```bash
./bin/mem.exe search -tq "qual a regra para calculo de comissao?"
```

---

### 7. `mem mcp [--port <porta>] [--host <ip>] [--http <addr>] [--cors] [--db <caminho>] [--postgres <url>] [--repo <slug>]`
Inicia o servidor Model Context Protocol (MCP) via **`stdio`** (padrão) ou como **servidor de rede HTTP / Server-Sent Events (SSE)** conforme a especificação oficial da Anthropic (ADR-021):
* **Modo Stdio (Padrão):** Ideal para processos filhos locais gerenciados por Claude Code, Cursor, Windsurf e Antigravity.
* **Modo Servidor de Rede (`--port` ou `--http`):** Permite acesso de agentes remotos, múltiplos clientes paralelos e dashboards web.
* **Endpoints HTTP Disponíveis:**
  * `GET /sse`: Inicia stream Server-Sent Events e emite o evento `endpoint`.
  * `POST /message?sessionId=<uuid>`: Envia requisições JSON-RPC 2.0 associadas à sessão SSE ativa.
  * `POST /mcp`: Chamada JSON-RPC direta (stateless) para scripts rápidos ou `curl`.
  * `GET /health`: Diagnóstico com uptime, ferramentas registradas e status operacional.
* **CORS Habilitado:** `--cors` (padrão: ativo) permite chamadas de navegadores web com preflight `OPTIONS`.

**Exemplos:**
```bash
# 1. Modo Stdio local tradicional:
./bin/mem.exe mcp --db memory.db

# 2. Modo Servidor HTTP/SSE na porta 38400:
./bin/mem.exe mcp --port 38400

# 3. Expondo na rede local para múltiplos agentes:
./bin/mem.exe mcp --host 0.0.0.0 --port 38400 --repo "meu-org/projeto"

# 4. Verificando a saúde via curl:
curl http://localhost:38400/health

# 5. Executando busca via endpoint direto:
curl -X POST http://localhost:38400/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"memory_search","arguments":{"query":"arquitetura"}}}'
```

#### Painel de Métricas servido pelo próprio MCP (ADR-059, ADR-060)

No transporte HTTP, o mesmo binário que serve o protocolo MCP também serve o
**painel de métricas** (a SPA em `viewer/`) e os **artefatos de grafo**. Não há
servidor extra, nem CDN, nem runtime de aplicação: é build estático servido a
partir de uma raiz dedicada.

**Raiz servida:** `<repo>/.mymemory/www/`, com duas subáreas:

| Subárea | Conteúdo | URL |
|---|---|---|
| `app/` | build estático da viewer (`viewer/dist/` copiado por `make viewer`) | `/` |
| `graph/` | artefatos HTML gerados por `memory_visualize_graph` | `/graph/<arquivo>.html` |

A raiz **nunca** é a raiz do vault, e `.mymemory/` fica fora do escopo de
indexação — os artefatos gerados não entram no grafo nem no índice.

```bash
# 1. Compilar a viewer e publicar o build na raiz servida
make viewer

# 2. Subir o MCP com transporte HTTP
./bin/mem.exe mcp --port 38400

# 3. Abrir o painel
# http://127.0.0.1:38400/
```

**Contrato de rotas** (`internal/mcp/static_server.go`) — a ordem é o contrato:

1. resolver e normalizar o path;
2. se escapa da raiz servida → **404**;
3. se é arquivo existente → servir o arquivo;
4. se aceita `text/html` e não é `/graph/` → `app/index.html` com **200**;
5. senão → **404**.

O dispatcher das rotas estáticas é **separado** do `http.ServeMux` do protocolo
(`internal/mcp/http_server.go`): o mux canonicaliza o path e responde **301**
para qualquer `..`, o que esconderia a tentativa de escape da raiz servida.
As quatro rotas do protocolo (`/health`, `/sse`, `/message`, `/mcp`) seguem
intocadas.

> [!warning]
> **Degradação sem build.** Sem `app/index.html` na raiz servida, o painel
> responde **503** com mensagem simples (`viewer nao compilado: rode \`npm run
> build\` em \`viewer/\``) em vez de 404 para cada arquivo. O `/graph/` é
> prefixo **reservado**: um artefato inexistente devolve 404 e **nunca** cai
> no fallback da SPA.

> [!warning]
> **Sem autenticação.** O transporte HTTP do MCP **não tem autenticação** — nem
> token, nem API key, nem allowlist. É uma lacuna **pré-existente**, registrada
> na [ADR-021](adr/021-servidor-mcp-com-transporte-http-sse.md) e na
> [ADR-050](adr/050-threat-model-owasp-llm-aplicado-ao-mymemory.md), **não**
> criada por esta feature. O bind padrão é **loopback** (`127.0.0.1`).
> **Não exponha a porta em uma rede não confiável** sem um reverse proxy com
> autenticação (mTLS ou API key): `--host 0.0.0.0` e `--http 0.0.0.0:38400`
> ignoram o default loopback. O que passa a ser legível dentro do bind é a
> raiz servida — e o artefato de grafo carrega **títulos de nós e conexões** do
> vault.

#### Ferramenta `memory_reconcile` (PostgreSQL)

Reconcilia o **vault (filesystem)** com o **índice PostgreSQL** sem precisar reindexar
tudo — a limpeza antes só existia como efeito colateral de `mem index --prune`, que
reconstrói o índice inteiro e regenera embeddings.

| Argumento | Tipo | Padrão | Descrição |
|---|---|---|---|
| `dry_run` | boolean | **`true`** | Só relata os candidatos, sem escrever no banco. Só um `false` explícito executa as remoções. |
| `repository` | string | repositório padrão do servidor | Repositório cujo índice será reconciliado. |
| `root_dir` | string | raiz detectada pelo servidor | Vault a varrer. Precisa existir e ser um diretório. |
| `confirm` | boolean | `false` | Força a aplicação quando há muito mais arquivo em disco do que documento no índice. |

**Categorias do relatório:**

| Categoria | Significado | Remove? |
|---|---|---|
| ✅ Presentes | No disco e no banco | Não |
| 🗑️ Ausentes no disco | No banco, sem arquivo no disco | **Sim** (é o objetivo) |
| 🆕 No disco, fora do banco | Arquivo indexável sem linha no banco | Não |
| 🚫 Fora do índice por exclusão | Arquivo existe mas a configuração o exclui (ex.: `catalog-skills/**`) | **Nunca** |

**Guardas de segurança** (a ferramenta apaga dados — todas abortam antes de qualquer escrita):

1. `root_dir` inexistente, ilegível ou que não é um diretório → erro.
2. Config do vault ausente → erro.
3. **Varredura do disco com 0 arquivos indexáveis → erro.** Um vault não montado ou
   um Google Drive desconectado não pode virar "o banco tem 316 documentos, portanto
   apague 316".
4. Se `NotIndexed > Present` em um vault com ≥ 50 documentos presentes, a remoção é
   **suspensa** até vir `confirm=true`.
5. Toda remoção é registrada em log com `id` e `path`.
6. `catalog-skills/**` é material bruto: estar fora do índice é o estado correto, e
   nunca entra na lista de remoção.

**Exemplo (dry-run via endpoint HTTP):**
```bash
curl -X POST http://localhost:38400/mcp \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"memory_reconcile","arguments":{"repository":"central-memory","dry_run":true}}}'
```

---

### 8. `mem export [--canvas <nota>] [--html <saida.html>] [--depth 1] [--out <arquivo>]`
Exporta o grafo relacional para **JSON Canvas 1.0 (`.canvas`)** do Obsidian ou para uma página **HTML/SVG interativa standalone**:
* Modo Canvas: Gera arquivo `.canvas` para abrir diretamente no Obsidian.
* Modo HTML (`--html`): Gera página web standalone com simulação de física de forças, busca em tempo real e painel lateral de detalhes.

**Exemplos:**
```bash
# Exportar subgrafo para Obsidian JSON Canvas:
./bin/mem.exe export --canvas "Arquitetura" --depth 2 --out "mapa_arquitetura.canvas"

# Exportar grafo completo para página HTML interativa:
./bin/mem.exe export --html "grafo_completo.html"
```

---

### 9. `mem doctor [--fix] [--events] [--vault <caminho>] [--db <caminho>] [--postgres <url>] [--storage sqlite|postgres] [--repo <slug>]`
Audita a saúde do grafo e tabelas relacionais de conhecimento:
* Identifica **Dead Links** (wikilinks apontando para notas inexistentes) em **três categorias** (ADR-063): **rompido** (não existe em disco nem no índice), **fora do índice por decisão** (existe em disco, mas fora do escopo de indexação do vault) e **não verificável** (a raiz do vault é desconhecida ou ilegível). Só o link **rompido** e o **não verificável** penalizam o Health Score, e a rotina `--fix` **nunca** apaga uma aresta cujo alvo existe em disco.
* Identifica **Notas Órfãs** (documentos sem conexões de entrada ou saída).
* Identifica **Self-Loops** (notas apontando reflexivamente para si mesmas).
* Identifica **Chunks sem vetor real** — o chunk indexado sem provider de embedding, que é gravado **sem embedding** (`embedding` NULL no Postgres; **nenhuma** linha em `chunks_vec` **nem** em `chunks_turboquant` no SQLite) ou com o **vetor zero**. O `Issue` diz qual dos dois casos é, e cada chunk custa **2 pontos** do Health Score (ADR-013, teto 15).
* Identifica **Ortografia** (termos em português escrito sem acento — ISSUE-017, em [`.specs/ISSUES.md`](../.specs/ISSUES.md)).
* Calcula o **Health Score** (0 a 100) — **só se aplica a um vault com documentos indexados**. Sem nenhum documento indexado a métrica não tem denominador, e o relatório diz **"não se aplica"** em vez de anunciar uma nota máxima: um vault nunca indexado não é um vault doente (ISSUE-019). Rode `mem index` para popular o vault e medir a saúde do grafo.
* A flag `--fix` remove automaticamente conexões mortas e loops conhecidos.
* A flag `--events` acrescenta uma seção **Events** com a saúde do `event_runtime` (ADR-043): tamanho do buffer, último `sequence_id` e erros de escrita.

**Exemplo:**
```bash
./bin/mem.exe doctor
# Auditando e reparando anomalias no grafo:
./bin/mem.exe doctor --fix
# Auditoria do grafo + saúde do event_runtime:
./bin/mem.exe doctor --events
```

#### As três categorias de link (ADR-063)

O doctor confere cada link suspeito **contra o disco do vault** antes de chamá-lo de
morto. A raiz do vault é resolvida nesta precedência:

| Ordem | Origem | Quando vale |
| :---: | :--- | :--- |
| 1 | flag `--vault <caminho>` | sempre — resolve o caso do Postgres sem cópia local |
| 2 | **catálogo do repositório auditado** (`~/.memory/config.yaml`) | quando o `repo_id` auditado tem vault declarado |
| 3 | `central_vault.path` do config global | **só** para o cofre central |
| 4 | diretório de trabalho atual | último recurso |

O catálogo entra **antes** do `central_vault.path` de propósito: auditar um
`repo_xxx` contra os arquivos do cofre central mediria a coisa errada.

O alvo do wikilink é resolvido por **match exato** (case-insensitive, nunca fuzzy)
em quatro chaves: **basename** em qualquer profundidade, **caminho relativo**
(com e sem `.md`), **`title:`** e **`alias:`** do frontmatter. É a semântica do
Obsidian e a do próprio indexador — a identidade de um documento no índice é
`documents.title` (`COALESCE(frontmatter.title, basename)`).

> [!IMPORTANT]
> A checagem em disco é o que separa "quebrado" de "decidido". O material bruto
> do cofre central (`catalog-skills/skills/**`) está **fora do índice por
> decisão** — o `config.yaml` do cofre o exclui do escopo — e as notas destiladas
> o linkam. No Obsidian esses links resolvem; no índice não. Antes da ADR-063 o
> doctor acusava os **138** links como mortos, o Health Score do cofre caía para
> **45/100** e o `mem doctor --fix` apagaria **138** arestas, **125** delas com
> alvo vivo em disco. Medido depois da ADR-063 (Postgres `repo_central`,
> 2026-11-14): **125** fora do índice por decisão (112 por basename, 13 só por
> `title:`) e **13** realmente rompidos (conceitos sem nota).

Se a raiz do vault não for acessível, os links ficam **não verificáveis**: eles
**mantêm** a penalidade (o doctor não tem prova para limpar a suspeita) e o
relatório declara o score **provisório**.

```bash
# Auditoria do cofre central com a raiz explícita:
./bin/mem.exe doctor --storage=postgres --repo repo_central --vault "G:\My Drive\central-memory"
```

#### Seção Ortografia (aviso, ISSUE-017)

Documentos gerados por agentes de IA costumam perder acento. Isso **não** é cosmético: `sao` e `são` tokenizam diferente no FTS5 e no embedding, então uma busca pelo termo correto não encontra o termo digitado.

A verificação varre `title`, `abstract` e o conteúdo dos chunks e reporta os piores casos:

```
 [✍️  Ortografia / Termos sem Acento] (7 documentos afetados)
  ⚠ Aviso: 'sao' e 'são' tokenizam diferente — a busca por um não acha o outro.
  - 003-caching/redis.md: configuracao → configuração (5 trecho(s))
  - performance/latencia.md: tres → três (3 trecho(s))
  ↳ Aviso apenas: não afeta o Health Score.
```

 Características da detecção:
* **A lista de correções é curada** (`internal/store/orthography.go`), não derivada por regex. Um detector genérico corromperia texto válido — `esta` (pronome), `ate`, `ha`, `media` (substantivo) e `sim` são corretos sem acento e **nunca** são reportados, assim como `cache`, `index`, `target` e demais termos técnicos em inglês.
* Só há casamento de **palavra inteira**: `indices` e `notas` não disparam para `indice`.
* São ignorados blocos de código (```` ``` ````), linhas indentadas com 4 espaços, code spans, URLs, `[[wikilinks]]` e chaves de frontmatter — exceto os **valores** de `title` e `summary`, que são texto humano.
* É **apenas aviso**: não soma nem subtrai do Health Score. Perder acento degrada a busca, não corrompe dado — alterar a métrica é decisão de produto, não efeito colateral.

**Exemplo:**
```bash
./bin/mem.exe doctor
# Auditando e reparando anomalias no grafo:
./bin/mem.exe doctor --fix
```

#### Procedimento de reparo do grafo depois da unificação da identidade do nó (ADR-066)

Até a ADR-066, o indexador dava **duas identidades** a cada nota: a **origem** da aresta era gravada com o `documents.id` (o id de path) e o **destino** com o **id de título** (o texto do wikilink). Toda aresta atravessava essa fenda — e o `mem path` não achava caminho no vault real.

A correção do código (o indexador grava o `documents.id` do destino e o `title:` vira o **rótulo** do nó) **não repara o dado já gravado**: o grafo é derivado do disco, e o que já está no banco continua atravessado. O reparo é um **reindex**.

**Estado medido do cofre central (`repo_central`, SQL somente-leitura, 2026-11-15):**

| Métrica | Valor |
| :--- | ---: |
| arestas em `graph_edges` | **40.243** |
| arestas com as **duas** pontas em id de path | **0** |
| nós em `graph_nodes` | **3.601** (401 com id de path · 3.200 de estilo título) |

Ou seja: **0 de 40.243** arestas têm as duas pontas no id de path — nenhuma.

**As queries de verificação** — o numerador (as arestas com as duas pontas em id de documento) e o denominador (as arestas cujo alvo resolve para um documento indexado). Depois do reparo os dois números têm de ser **iguais**:

```sql
-- (1) as arestas com as DUAS pontas em id de documento
SELECT COUNT(*) AS arestas_com_duas_pontas_em_documento
  FROM graph_edges e
  JOIN documents d1 ON d1.repository = e.repository AND d1.id = e.source_id
  JOIN documents d2 ON d2.repository = e.repository AND d2.id = e.target_id
 WHERE e.repository = 'repo_central';

-- (2) as arestas cujo ALVO resolve para um documento indexado
SELECT COUNT(*) AS arestas_com_alvo_em_documento
  FROM graph_edges e
  JOIN documents d ON d.repository = e.repository AND d.id = e.target_id
 WHERE e.repository = 'repo_central';

-- (3) os nós legados SEM GRAU (os que o `--fix` remove): depois do reparo, 0
SELECT COUNT(*) AS nos_legados_sem_grau
  FROM graph_nodes n
 WHERE n.repository = 'repo_central'
   AND n.type <> 'code_symbol'
   AND NOT EXISTS (
       SELECT 1 FROM documents d WHERE d.repository = n.repository AND d.id = n.id
   )
   AND NOT EXISTS (
       SELECT 1 FROM graph_edges e
        WHERE e.repository = n.repository
          AND (e.source_id = n.id OR e.target_id = n.id)
   );
```

O nó legado **com grau** é a representação viva de um link rompido (o alvo que não
resolve para documento indexado continua com o texto do wikilink) — ele **permanece**
por decisão (ADR-063) e é justamente o que o `mem doctor` aponta. Por isso a query (3)
conta só os **sem grau**: são eles, e só eles, que o `--fix` apaga.

**O procedimento** — a ordem importa, porque o `mem doctor` do passo 1 é a linha de base da comparação:

```bash
# 1. BASE: guarde o relatório do doctor (Health Score e links rompidos)
./bin/mem.exe doctor --storage=postgres --repo repo_central --vault "G:\My Drive\central-memory" > doctor-antes.txt

# 2. REINDEX: reconstrói o grafo a partir das notas, já com a identidade única
./bin/mem.exe index "G:\My Drive\central-memory" --storage=postgres --repo repo_central --force

# 3. REMOVE os nós legados de identidade (os de id de título sem grau)
./bin/mem.exe doctor --fix --storage=postgres --repo repo_central --vault "G:\My Drive\central-memory"

# 4. DEPOIS: o mesmo relatório, para comparar, e as queries acima
./bin/mem.exe doctor --storage=postgres --repo repo_central --vault "G:\My Drive\central-memory" > doctor-depois.txt
```

> [!WARNING]
> O reindex **reescreve o grafo** do vault: as arestas são reconstruídas a partir das
> notas em disco. Por isso o passo 1 vem antes — o relatório do `mem doctor` é a linha
> de base — e o `--fix` do passo 3 **apaga** os nós legados de identidade (os que não
> são `documents.id` nem `code_symbol` e estão **sem grau**). Rode o procedimento com o
> vault parado (sem `mem watch` no ar), porque o watcher grava aresta no grafo.

**O que comparar antes e depois:** o **Health Score** e a lista de **links rompidos** do `mem doctor`. O score pode **mudar** — as arestas passam a apontar para documentos, e o alvo que não resolve para um documento indexado continua com o texto do wikilink (é assim que o doctor enxerga o link rompido, ADR-063). O que **não** pode acontecer é o score piorar por link morto novo: o reparo não pode cegar o doctor.

Depois do reparo, a prova de que a rota existe no dado real:

```bash
./bin/mem.exe path "CONTRIBUTING.md" "README.md" --undirected --storage=postgres --repo repo_e4c8f3b1a2d5
# → ✅ Encontrado
```

---

### 10. `mem hubs [--algorithm degree|pagerank] [--damping 0.85] [--iter 30] [--top 10]` e `mem insights`
* `mem hubs`: Exibe os nós centrais do grafo. Suporta ordenação por grau bruto (`--algorithm degree` - padrão) ou por autoridade estrutural iterativa com pesos epistêmicos (`--algorithm pagerank`).
* `mem insights`: Descobre conexões latentes (*Surprising Connections*) entre notas com alta similaridade sem links diretos.

**Exemplo:**
```bash
./bin/mem.exe hubs --top 5
# Calculando nós centrais via PageRank com amortecimento:
./bin/mem.exe hubs --algorithm pagerank --damping 0.85 --iter 30 --top 5
./bin/mem.exe insights --min-similarity 0.75
```

---

### 11. `mem clusters [--min-size 2] [--json] [--db <caminho>] [--postgres <url>] [--repo <slug>]`
Detecta comunidades temáticas e clusters densamente conectados no grafo relacional usando o algoritmo *Weighted Label Propagation Algorithm* (LPA) e calcula a Modularidade Newman-Girvan \(Q\):
* **LPA Ponderado:** Considera os pesos epistêmicos das arestas (`EXTRACTED` 1.0, `INFERRED` 0.6, `TAG` 0.3) com desempate determinístico lexicográfico.
* **Modularidade \(Q\):** Quantifica o grau de coesão e separação estrutural da memória (valores $> 0.3$ indicam forte coesão).
* **Nó Líder e Tipo Dominante:** Identifica automaticamente o nó central com maior PageRank local e a categoria predominante de nota (`concept`, `decision`, etc.).
* `--min-size <N>`: Filtra clusters menores que $N$ nós (padrão: 2, ocultando nós isolados).
* `--json`: Emite o resultado em formato JSON estruturado com métricas globais e array de comunidades.

**Exemplos:**
```bash
# Detectar clusters temáticos com tamanho >= 2:
./bin/mem.exe clusters

# Incluir nós isolados (tamanho 1):
./bin/mem.exe clusters --min-size 1

# Exportar partições e modularidade em JSON:
./bin/mem.exe clusters --json
```

---

### 12. `mem bench`
Executa a suíte de micro-benchmarks quantitativos da biblioteca (TurboQuant 4-bit, fusão RRF, SHA-256 e parsing) com saída tabular detalhada.

**Exemplo:**
```bash
./bin/mem.exe bench
```

---

### 13. `mem note <create|append> [opções] <caminho>`
Cria ou anexa seções em notas atômicas em Markdown com frontmatter YAML limpo e sincronização cirúrgica imediata no banco de dados e grafo:
* `create`: Cria nota atômica com frontmatter (`title`, `type`, `tags`, `aliases`) e corpo Markdown. Rejeita sobrescrita a menos que `--overwrite` seja passado.
* `append`: Anexa texto cirurgicamente antes da próxima seção de mesmo nível ou cria nova seção caso não exista.
* `--if-match <revisão>`: Controle de concorrência otimista (ADR-044). Valida se a revisão atual do documento coincide com a versão esperada (`0` para criação de novo documento). Em caso de divergência, aborta com erro 409 Conflict (`exit code 2`) e registra o evento `conflict.detected` no outbox.

**Exemplo:**
```bash
# Criar nota atômica com validação de versão inicial:
./bin/mem.exe note create --title "Padrão de Autenticação" --tags "auth,security" --type "concept" --if-match 0 concepts/auth.md

# Anexar nova seção garantindo que ninguém editou antes (ex: revisão esperada 1):
./bin/mem.exe note append --heading "## Sessões e Cookies" --if-match 1 concepts/auth.md "Configurar cookies com flags HttpOnly e SameSite=Strict."
```

---

### 14. `mem compile --topic "<termo>" --out "<caminho.md>" [--limit 5] [--mode hybrid|vector|fts]`
Executa o padrão **Compile-not-Retrieve** (Karpathy LLM Wiki): recupera os fragmentos mais relevantes sobre um tópico via busca híbrida e gera uma nota consolidada com seção de síntese e backlinks tipados (`[[rel:derived_from:Doc]]`), sincronizando instantaneamente no grafo.

**Exemplo:**
```bash
./bin/mem.exe compile --topic "decisões de banco de dados e sqlite" --out syntheses/db-decisions.md --limit 5
```

---

### 15. `mem version [--json]`
Exibe a versão do executável, hash Git do commit, data de compilação, versão do Go e arquitetura do sistema operacional. Também acessível através das flags `-v` e `--version`.

**Exemplo:**
```bash
# Saída amigável em texto:
./bin/mem.exe version
# my-memory v1.0.0 (commit: f855dd4, built: 2026-09-13T21:30:00Z, go: go1.23.0, windows/amd64)

# Saída estruturada em JSON (ideal para agentes e scripts):
./bin/mem.exe version --json
```

---

### 16. `mem graph [view|export] [--root <nota>] [--depth 2] [--out <saida.html>] [--engine <default|vis>] [--open]`
Gera e abre no navegador uma visualização interativa do grafo da memória do repositório, em uma página HTML/SVG 100% autocontida (Zero-CDN) com simulação de física de forças:
* **`mem graph view`**: Compila o grafo e abre imediatamente no navegador padrão do sistema.
* **`mem graph export`**: Compila e grava o arquivo HTML no disco sem abrir o navegador (a menos que `--open` seja passado).
* **`--engine <default|vis>`** (ADR-058): Seleciona o motor de renderização:
  - `default`: Renderizador nativo HTML/SVG inline autocontido (Zero-CDN, layout padrão).
  - `vis`: Renderizador baseado em `vis-network` (10.1.2) vendorizado sem CDN, com física ForceAtlas2, estatísticas de modularidade, detalhe lateral e export do par `g.html` + `vis-network.min.js`.
* **Filtro de Subgrafo**: Use `--root <nota>` e `--depth <N>` para isolar a vizinhança de uma nota específica.
* **Recursos da Interface**:
  - Zoom e pan contínuo na tela.
  - Arraste gravitacional interativo de nós.
  - Nós dimensionados pela autoridade estrutural calculada via **PageRank**.
  - Paleta de cores harmoniosa por tipo de nota (`concept`, `decision`, `guide`, `reference`, `synthesis`).
  - Busca instantânea de notas com atenuação visual de nós não correlacionados.
  - Painel lateral retrátil com conexões de entrada/saída e botão direto para abrir no Obsidian (`obsidian://open?file=...`).

**Exemplos:**
```bash
# Visualizar o grafo global completo no navegador padrão:
./bin/mem.exe graph view

# Visualizar subgrafo centrado em uma decisão arquitetural:
./bin/mem.exe graph view --root "decisions/adr-009-busca-hibrida-com-reciprocal-rank-fusion-rrf.md" --depth 2

# Exportar para arquivo específico sem abrir o navegador:
./bin/mem.exe graph export --out "docs/mapa_conhecimento.html"
```

---

### 17. `mem impact <node_id> [--depth 2] [--json] [--db <caminho>] [--postgres <url>] [--repo <slug>]`
Analisa preventivamente o **raio de destruição (*blast radius*)** e o fechamento de dependências reversas antes de alterar arquivos de código ou notas arquiteturais:
* **Travessia Reversa em Camadas:** Identifica todos os documentos e serviços que dependem direta ou indiretamente do nó alvo até a profundidade especificada (`--depth`, padrão: 2).
* **Score de Risco Normalizado (0 a 100):** Pondera a quantidade de nós afetados, a severidade semântica das arestas, o decaimento hiperbólico por profundidade ($1/\text{depth}$) e a autoridade estrutural calculada via **PageRank**.
* **Badges de Severidade Semântica:** Diferencia impactos `[CRITICAL]` (contratos de dependência e implementação direta), `[HIGH]`, `[MEDIUM]` (links conceituais) e `[LOW]`.
* **Detecção de Domínios Cruzados:** Relaciona os clusters temáticos de conhecimento (ADR-022) atingidos pelo raio de destruição.
* **Resolução Canônica Tolerante:** O identificador `<node_id>` aceita caminhos relativos de arquivos (`internal/graph/impact.go`), títulos de notas ou slugs parciais.
* **Formato JSON Estruturado:** Com `--json`, exporta métricas e árvore de dependentes pronta para automações e pipelines CI/CD.

**Exemplos:**
```bash
# Analisar impacto de uma nota central de autenticação (profundidade padrão: 2):
./bin/mem.exe impact "concepts/auth.md"

# Avaliar impacto profundo (até 3 níveis de dependências):
./bin/mem.exe impact "internal/db/database.go" --depth 3

# Exportar relatório de blast radius em JSON:
./bin/mem.exe impact "decisions/adr-001.md" --json
```

---

### 18. `mem inspect <node_id> [--full] [--json] [--db <caminho>] [--postgres <url>] [--repo <slug>]`
Inspeciona cirurgicamente qualquer nó da base de conhecimento e do grafo no padrão **Tríptico Cirúrgico em 3 Colunas** (*Zero File Reads*):
* **Coluna 1 (Conexões de Entrada):** Precedentes estruturais, dependentes reversos e callers diretos (`[[wikilinks]]` e referências que apontam para este nó).
* **Coluna 2 (Foco Central):** Metadados primários, autoridade topológica (**PageRank** normalizado), cluster temático (ADR-022) e corpo textual (resumo cirúrgico ou `--full` para conteúdo integral).
* **Coluna 3 (Conexões de Saída):** Relações downstream, contratos de dependência e links epistêmicos derivados.
* `--full`: Exibe o corpo completo do documento sem truncamento.
* `--json`: Emite o tríptico em formato JSON estruturado para consumo de agentes autônomos.

**Exemplos:**
```bash
# Inspecionar nó por caminho relativo ou título:
./bin/mem.exe inspect "concepts/auth.md"

# Inspecionar nó com corpo textual completo:
./bin/mem.exe inspect "internal/graph/impact.go" --full

# Exportar tríptico em formato JSON:
./bin/mem.exe inspect "decisions/adr-001.md" --json
```

---

### 19. `mem install` `[--target <cliente>] [--dry-run] [--workspace] [--global] [--force] [--db <caminho>] [--repo <slug>]`
Configuração e **Auto-Wiring Zero-Touch** das ferramentas de IA e clientes MCP suportados (**Claude Desktop**, **Cursor IDE**, **VS Code / GitHub Copilot**, **Windsurf**):

> **Atenção:** `mem setup` é **outro comando** — o assistente interativo de cofre central (ADR-033). O auto-wiring é `mem install`.

* **Detecção Automática:** Escaneia o sistema operacional (Windows, macOS, Linux) e o diretório de trabalho atual identificando clientes **instalados** e arquivos de configuração existentes. Cliente **não instalado** é **pulado**: nenhum arquivo e nenhum diretório são criados, e a saída nomeia o cliente pulado e o motivo.
* **Injeção Não-Destrutiva:** Preserva integralmente outros servidores MCP já configurados sob a chave `mcpServers` e gera backups **atômicos** com extensão `.bak` antes de qualquer alteração. O arquivo escrito usa **2 espaços** de indentação e as chaves de topo em **ordem alfabética**.
* **Precedência de Storage (ADR-040):** o payload injetado declara o **engine vencedor** — a saída imprime `Engine: postgres` ou `Engine: sqlite`. Com Postgres, o payload leva `--storage postgres` e **não** leva `--db`; com SQLite, leva `--db <caminho>`. A **URL do Postgres não vai para o arquivo do editor** (o config do workspace é versionado dentro do repositório e a URL pode carregar senha).
* **Auto-Scoping de Vault:** Detecta `.memory/config.yaml` no diretório atual e auto-injeta os argumentos `--db` e `--repo` correspondentes.
* `--dry-run`: Simula a detecção e exibe os fragmentos JSON de payload sem modificar arquivos em disco.
* `--target <cliente>`: Restringe a instalação a um cliente específico. Valores aceitos: `all`, `claude`, `claude-desktop` (sinônimo de `claude`), `cursor`, `vscode` e `windsurf`. Um valor **fora** desse conjunto faz o comando **falhar** (exit ≠ 0), com a lista dos valores aceitos na mensagem.
* `--workspace`: Limita a configuração exclusivamente ao escopo de workspace local (`.cursor/mcp.json`, `.vscode/mcp.json`, etc.).
* `--global`: Limita a configuração aos diretórios globais do usuário/sistema.
* **Mutuamente exclusivos:** `--workspace` e `--global` não podem ser usados juntos — a combinação faz o comando **falhar** (exit ≠ 0), em vez de instalar em todos os escopos.
* `--force`: Permite sobrescrever configurações existentes sem confirmação interativa.

**Exemplos:**
```bash
# Auto-detectar as ferramentas instaladas e configurar automaticamente:
./bin/mem.exe install

# Simular a configuração sem modificar o disco:
./bin/mem.exe install --dry-run

# Configurar exclusivamente o Cursor IDE:
./bin/mem.exe install --target cursor

# O sinônimo documentado do Claude Desktop também funciona:
./bin/mem.exe install --target claude-desktop

# Configurar apenas o workspace atual:
./bin/mem.exe install --workspace
```

---

### 20. `mem path <origem> <destino> [--undirected] [--max-depth 6] [--mode epistemic|hops] [--json] [--db <caminho>] [--postgres <url>] [--repo <slug>]`
Encontra a menor rota e calcula a cadeia de conexões entre dois nós arbitrários no grafo de conhecimento:
* **Ponderação Epistêmica (`--mode epistemic`, padrão):** Pondera arestas inversamente à certeza semântica: conexões explícitas intencionais (`EXTRACTED`, custo $1.0$) têm menor custo do que suposições semânticas (`INFERRED`, custo $1.67$) ou tags (`TAG`, custo $3.33$).
* **Menor Contagem de Saltos (`--mode hops`):** Aplica custo unitário ($1.0$) por aresta, encontrando a rota com o menor número absoluto de nós intermediários.
* **Direcionamento Flexível:** Opera por padrão de forma estritamente causal/direcionada ($A \to B$). A flag `--undirected` ativa a exploração bidirecional ($A \leftrightarrow B$) para descobrir conexões conceituais amplas.
* **Limite de Profundidade:** Restringe a exploração até a profundidade máxima desejada (`--max-depth`, padrão: 6 saltos).
* **Diagrama de Rota ASCII:** Exibe no terminal a sequência de nós, tipos de relação, status e sentido de travessia (`──>` forward ou `<──` reverse).
* **Exportação JSON:** Com a flag `--json`, emite o payload estruturado contendo nós, arestas, saltos e custo acumulado.

**Exemplos:**
```bash
# Descobrir rota epistêmica entre o módulo de autenticação e o redis:
./bin/mem.exe path "concepts/auth.md" "infra/redis.md"

# Encontrar menor caminho bidirecional entre duas notas:
./bin/mem.exe path "ARCHITECTURE" "COMO_FUNCIONA" --undirected --mode hops

# Consultar rota profunda com saída em JSON:
./bin/mem.exe path "decisions/adr-001.md" "decisions/adr-027.md" --max-depth 8 --json
```

---

### 21. `mem pack <nota_raiz> [--depth 2] [--max-tokens 4000] [--direction both] [--out <arquivo>] [--json]`
Empacota um subgrafo de contexto completo e auto-contido centrado em uma nota raiz, consolidando o conteúdo com controle rígido de orçamento de tokens:
* **Orçamento de Tokens (`--max-tokens`, padrão: 4000):** Limita o tamanho total do bundle Markdown gerado, prevenindo estouro de janela de contexto em prompts de IA.
* **Degradação Graciosa em 3 Tiers:**
  - **TierCore (L2):** Nós centrais próximos recebem texto integral.
  - **TierFringe (L0/L1):** Nós periféricos que estourariam o orçamento são resumidos automaticamente através de seus micro-abstracts L0/L1.
  - **TierOmitted:** Nós secundários que não couberem são listados como omitidos, mantendo a rastreabilidade estrutural.
* **Topologia Mermaid:** Incorpora um diagrama visual Mermaid (`graph TD`) representando as relações entre todos os nós incluídos.
* **Gravação em Arquivo (`--out`):** Salva o bundle diretamente no disco, ideal para injeção em prompts ou sub-agentes.
* **Saída JSON (`--json`):** Emite a estrutura de nós, métricas e texto serializados em JSON.

**Exemplos:**
```bash
# Empacotar subgrafo de autenticação com limite de 3000 tokens:
./bin/mem.exe pack "concepts/auth.md" --depth 2 --max-tokens 3000

# Salvar bundle diretamente em arquivo para alimentar um agente:
./bin/mem.exe pack "ARCHITECTURE" --out context_bundle.md

# Obter o subgrafo em formato JSON estruturado:
./bin/mem.exe pack "ARCHITECTURE" --json
```

---

### 22. `mem open <nota_ou_caminho> [--app obsidian|vscode|system] [--line <n>] [--dry-run] [--json]`
Abre diretamente qualquer nota, ADR ou arquivo no editor configurado ou exibe deep links acionáveis:
* **Resolução Flexível de Nó:** Aceita caminho direto no disco, título da nota, identificador canônico no grafo ou wikilink (`[[Nota]]`).
* **Seleção de Aplicativo (`--app`, padrão: definido em `.memory/config.yaml` ou `obsidian`):**
  - `obsidian`: Dispara a URI `obsidian://open?vault=<vault>&file=<rel_path>`.
  - `vscode`: Dispara a URI `vscode://file/<abs_path>[:line]`.
  - `system`: Abre no visualizador padrão do sistema operacional.
* **Foco em Linha (`--line <n>`):** Posiciona o cursor do editor na linha exata indicada.
* **Modo Simulação (`--dry-run`):** Exibe a URI calculada e comando nativo sem disparar processos.
* **Saída Estruturada (`--json`):** Retorna payload com URIs canônicas prontas para scripts.

**Exemplos:**
```bash
# Abrir nota no Obsidian (padrão):
./bin/mem.exe open docs/adr/001-uso-de-sqlite-como-camada-unificada-de-dados.md

# Abrir no VS Code com cursor posicionado na linha 42:
./bin/mem.exe open "Arquitetura Limpa" --app vscode --line 42

# Simulação dry-run para validar o comando a ser executado:
./bin/mem.exe open 001-login --dry-run

# Obter deep links estruturados em JSON:
./bin/mem.exe open 001-login --json
```

---

### 23. `mem drift [--since <faixa>] [--threshold <0.0-1.0>] [--uncovered] [--strict] [--json]`
Analisa o desvio semântico e estrutural entre alterações recentes no histórico do Git e as notas da base de memória:
* **Cruzamento Código-Memória:** Mapeia arquivos de código modificados (`*.go`, `*.py`, `*.ts`, etc.) contra notas e ADRs que os mencionam ou pertencem ao mesmo componente.
* **Cálculo de Drift Score (0 a 100):** Pondera a quantidade de commits posteriores ao `updated_at` da nota, volume de linhas modificadas (+adições/-deleções) e PageRank.
* **Badges de Severidade:** Classifica em `[CRITICAL]` ($\ge 65$), `[HIGH]`, `[MEDIUM]` e `[LOW]`.
* **Detecção de Código Órfão:** Identifica novos módulos ou arquivos de código alterados que não possuem nenhuma nota ou decisão associada no grafo.
* **Flag `--strict` para CI/CD:** Interrompe a execução com código de saída `1` se houver qualquer desvio em nível `CRITICAL`, ideal para GitHub Actions e pré-commits.
* **Saída Estruturada (`--json`):** Exporta métricas, notas defasadas e arquivos órfãos em JSON.

**Exemplos:**
```bash
# Analisar desvio nos últimos 5 commits (padrão):
./bin/mem.exe drift

# Analisar faixa Git customizada e filtrar por threshold mínimo:
./bin/mem.exe drift --since "HEAD~10..HEAD" --threshold 0.30

# Gate rigoroso para pipelines de CI:
./bin/mem.exe drift --strict

# Exportar relatório completo em JSON:
./bin/mem.exe drift --json
```

---

### 24. `mem code-index [--lang=<csv>] [--include=<glob>] [--exclude=<glob>] [--ast-hash[=false]] [--json] [--storage=<sqlite|postgres>] [--db <arq>] [--postgres <url>] [--repo <slug>] [--dir <pasta>] [<pasta>]`

Estágio de **code graph** do vault de repositório (ADR-061): varre os arquivos-fonte do escopo de código, faz o parsing sintático com o **backend em Go puro** e persiste símbolos e arestas nas tabelas `code_*` do engine configurado.

* **Backend em Go puro**: o parser de produção é `internal/codeast/go_parser.go` — usa apenas a stdlib (`go/parser`, `go/ast`, `go/token`). **Não há CGO nem build tag**: o binário padrão já indexa código. A tag `treesitter` continua isolada (`internal/codeast/treesitter_enabled.go`), mas a ADR-047 **não** foi supersedida — o plano de deferral do binding real segue intacto (0 de 3 gatilhos).
* **Escopo de código próprio**: a seleção de arquivos usa a seção `code:` do `.memory/config.yaml` (`code.include` / `code.exclude`), **separada** do `include`/`exclude` global de notas (ADR-061 §4). O `include` global é compartilhado com o pipeline Markdown, e um arquivo de código **nunca** vira nota — mesmo quando o glob global casa com ele.
* **Escopo default**: sem a seção `code:` declarada no config, vale o escopo padrão do backend ativo (um glob por extensão suportada: `go`, `py`, `pyi`, `ts`, `tsx`, `js`, `jsx`, `mjs`, `cjs`, `rs`, `java`, `c`, `h`, `cpp`, `hpp`, `cc`, `hh`, `cxx`, `rb`, `php`, `sh`, `bash`).
* **Arestas estruturais**: `calls` (com o **ponto de chamada** — arquivo:linha da expressão de chamada, não da definição), `imports`, `inherits`, `uses_type` e `references`.
* **Cobertura por linguagem**: as arestas **estruturais** vêm do backend AST, que hoje entende **Go** (`go_parser.go`). As demais linguagens caem no `MockParser` (fallback determinístico, mantido pela ADR-047) e ficam com as arestas `references` por **igualdade de nome** — provenance `INFERRED`, **sem** ponto de chamada. A chave da busca é o `qualified_name` do símbolo quando ele existe, e o `name` quando não: um símbolo do `MockParser` só casa com outro de mesmo nome simples **sem** `qualified_name`, então num código sem nomes duplicados o fallback produz poucas ou nenhuma aresta (ver `ISSUE-030`).
* **Provenance (ADR-011)**: `code_edges.epistemic_status` distingue `EXTRACTED` (resolvido no escopo do pacote) de `INFERRED` (resolvido só por nome). O destino **ambíguo** vai para `code_edges_uncertain` com `confidence` e `reason` — e **nunca** vira aresta resolvida.
* **Cache incremental** via `content_hash` (SHA-256) + `ast_hash` (SHA-256 da tripla `{kind, qualified_name, start_line}` ordenada). Re-roda apenas o que mudou.
* **`--lang <csv>`**: restringe o parsing a um subconjunto (ex.: `--lang=go,py`).
* **`--include` / `--exclude`**: globs que **sobrescrevem** o escopo de código do config (não se somam ao escopo de notas).
* **`--ast-hash[=false]`**: por padrão o `ast_hash` é armazenado; `--ast-hash=false` grava `ast_hash` nulo em `code_files`.
* **`--repo <slug>`**: o code graph é gravado no repositório pedido — o `repository` viaja no contexto até as tabelas `code_*`, e as consultas do code graph são filtradas por ele.
* **`--json`**: emite a saída estruturada (engine, repository e as contagens do code stage) em **JSON puro no stdout**. O boot log vai para o **stderr**, para o cliente conseguir parsear o stdout.
* **`--storage=<sqlite|postgres>`**: respeita a matriz de seleção de storage do ADR-040. O code graph é gravado no **engine configurado** — PostgreSQL quando o vault está no PostgreSQL, SQLite quando está no SQLite. Não há um SQLite local paralelo.
* **`--no-embed` saiu do CLI**: a flag **não existe mais**. Quem usava recebe `flag provided but not defined: -no-embed` e o comando falha. A v1 **não embute** símbolos — a flag era placeholder, sem comportamento.

> [!NOTE]
> O mesmo code stage roda **dentro do `mem index`** (ver seção 2): por padrão quando há escopo de código configurado, desligável com `--code-ast=false`. Falha do code stage **não derruba** o `mem index` — o pipeline Markdown já rodou e permanece intacto.

**Exemplos:**
```bash
# Code graph do repositório atual, no engine configurado:
./bin/mem.exe code-index

# Só um subconjunto de linguagens:
./bin/mem.exe code-index --lang=go,rust ./internal/...

# Auditoria: restringindo o escopo de código (sobrescreve o config):
./bin/mem.exe code-index --include="internal/codeast/**/*.go"

# Saída estruturada para CI (JSON puro no stdout):
./bin/mem.exe code-index --json

# Gravando no repositório pedido:
./bin/mem.exe code-index --repo "meu-org/meu-projeto"
```

---

### 25. `mem code-search "<query>" [--lang=<csv>] [--kind=<symbol_kind>] [--limit=<N>] [--no-code-boost] [--links] [--db <arq>] [--repo <slug>]`

Busca lexical sobre os símbolos do code graph persistido (ADR-061). Cada token da query casa em `name`, `qualified_name` ou `signature`; o resultado é ranqueado por score com **boost 2×** quando a query é exatamente o `qualified_name` do símbolo (CA-05):

* `--lang <csv>`: filtra por linguagem (`go`, `py`, `ts`, etc.).
* `--kind <symbol_kind>`: filtra por tipo de símbolo (`function`, `method`, `class`, `interface`, `struct`, `import`, `constant`, `variable`).
* `--limit <N>`: limite de resultados (padrão: 10).
* `--no-code-boost`: desativa o boost de `qualified_name` para diagnósticos ou testes A/B.
* `--links`: exibe deep links (VS Code / File) ao lado de cada resultado.
* `--db <arq>`: caminho do SQLite local lido (padrão: `memory.db`).

> [!NOTE]
> Este comando ainda lê o **SQLite local** e **ignora** o valor de `--repo` (a flag é aceita e descartada). O filtro por `repository` vale para a gravação (`mem code-index --repo`) e para as tools MCP (`memory_code_search` / `memory_code_neighbors`), que leem o engine configurado.
>
> As mesmas buscas estão expostas como tools MCP: `memory_code_search` e
> `memory_code_neighbors` devolvem o JSON no `content` textual **e** preenchem o
> `structuredContent` do envelope MCP. A resposta dos vizinhos traz a
> **proveniência** (`epistemic_status`), a **confiança** (`confidence`), o
> **ponto de chamada** (`call_site_file`/`call_site_line`) e os **documentos que
> citam o símbolo** (ponte `references_code` entre notas e código).

**Exemplos:**
```bash
# Encontrar todas as funções Go cujo qualified_name contém "Parser":
./bin/mem.exe code-search "Parser" --lang=go --kind=function --limit 20

# Localizar implementações de uma interface:
./bin/mem.exe code-search "Parser.Parse" --lang=go

# Diagnóstico sem boost (RRF puro):
./bin/mem.exe code-search "Database.Open" --no-code-boost
```

---

### 26. `mem code-graph <symbol> [--depth=<N>] [--direction=in|out|both] [--db <arq>] [--repo <slug>]`

Resolve um símbolo (`exact qualified_name` ou fallback `suffix .Name`) e devolve a vizinhança direcionada (in + out) até a profundidade solicitada, usando **CTE recursivo** sobre `code_edges` (ADR-004 / ADR-061):

* `--depth <N>`: profundidade máxima (padrão: 1, máximo: 5).
* `--direction <in|out|both>`: direção da travessia (padrão: `both`).
* `--db <arq>`: caminho do SQLite local lido (padrão: `memory.db`).
* **Markdown table** (único formato de saída): colunas `direction | hop | kind | symbol | file | line`. A coluna `kind` traz o tipo da aresta (`calls`, `imports`, `inherits`, `uses_type`, `references`) e a coluna `line` é a linha da relação no arquivo de origem.

> [!NOTE]
> Este comando **não** possui flag `--json`. A saída é sempre a tabela Markdown; para consumo programático, use `--direction`/`--depth` em conjunto com o filtro `--links` do `mem code-search`, ou leia `code_edges` diretamente. O valor de `--repo` é aceito e descartado — o comando lê o SQLite local.

**Exemplos:**
```bash
# Quem chama Parser.Parse e o que Parser.Parse chama:
./bin/mem.exe code-graph internal/parser.Parser.Parse --depth 2

# Subgrafo profundo, só na direção de chamadas de entrada:
./bin/mem.exe code-graph db.DB.Query --depth 3 --direction in
```

---

### 27. `mem code-stats [--top=<N>] [--json] [--db <arq>] [--repo <slug>]`

Agrega contadores de `code_files`, `code_symbols` e `code_edges` em três visões complementares (CA-09):

* **Distribuição por linguagem**: contagem de arquivos e símbolos por `language` detectado.
* **Distribuição por kind**: histograma de `function`, `class`, `struct`, `interface`, etc.
* **Arquivos órfãos**: lista `code_files` sem nenhum símbolo extraído (sinaliza arquivos de configuração, dados ou gramática não suportada).
* `--top <N>`: limite de linhas por seção (padrão: 20).
* `--json`: emite payload estruturado para painéis e dashboards.
* `--db <arq>`: caminho do SQLite local lido (padrão: `memory.db`).

> [!NOTE]
> O valor de `--repo` é aceito e descartado: o comando lê o SQLite local e agrega o code graph inteiro.

**Exemplos:**
```bash
# Relatório tabular padrão:
./bin/mem.exe code-stats

# Saída JSON para painéis/dashboards:
./bin/mem.exe code-stats --json

# Top 50 por seção:
./bin/mem.exe code-stats --top 50
```

---

### 28. `mem up [--profile <nome>] [--memory-dir <dir>]`

Sobe o **supervisor** `mymemoryd` em segundo plano, que mantém os workers de indexação do vault (ADR-042):

* Lê o lock file em `<memory-dir>/supervisor.lock`.
* Se já houver um lock fresco com PID vivo, imprime `Already running on PID <N>` e sai com código 0 — o comando é **idempotente**, nunca sobe um segundo supervisor.
* Caso contrário, resolve o binário `mymemoryd` (ordem: flag explícita → env `MYMEMORYD_BIN` → irmão do `mem` → `PATH`), executa e espera a linha de *readiness* em stdout.
* Falha em qualquer etapa (binário ausente, handshake incompleto) retorna código != 0 sem deixar lock para trás.

* `--profile <nome>`: perfil de worker sob `<memory-dir>/profiles/` (padrão: `default`). Ver `mem profiles use`.
* `--memory-dir <dir>`: raiz do vault onde vive o `supervisor.lock` (padrão: `.memory`).
* Espera até **5 segundos** pela linha de readiness; expirar conta como falha.

**Exemplos:**
```bash
# Sobe com o perfil default:
./bin/mem.exe up

# Sobe com um perfil de maior paralelismo:
./bin/mem.exe up --profile full

# Idempotente: rodar duas vezes não sobe dois supervisors:
./bin/mem.exe up
```

---

### 29. `mem down [--memory-dir <dir>]`

Derruba o supervisor `mymemoryd` de forma limpa, com escalada de sinal:

* Sem lock, ou com lock inválido/corrompido: imprime `Not running` e sai com código 0.
* Envia **SIGTERM** ao PID e aguarda até **10 segundos** (`StopGrace`).
* Se o processo ainda estiver vivo após a janela, escala para **SIGKILL**.
* Sai com 0 assim que o supervisor termina, ou com 1 se o PID não puder ser sinalizado.

* `--memory-dir <dir>`: raiz do vault onde vive o `supervisor.lock` (padrão: `.memory`).

**Exemplo:**
```bash
./bin/mem.exe down
```

---

### 30. `mem profiles <list|use> [<nome>] [--memory-dir <dir>]`

Gerencia os **perfis de execução** dos workers (ADR-042):

* `list`: lê todo `*.yaml` sob `<memory-dir>/profiles/` e imprime o nome do perfil junto com a contagem efetiva de workers, já resolvida a herança (quando há um perfil pai).
* `use <nome>`: grava o perfil escolhido em `.memory/config.yaml` sob a chave `active_profile`, de modo que os próximos `mem up` o adotem sem precisar de `--profile`.
* Sem subcomando ou com subcomando desconhecido, retorna código 2.

* `--memory-dir <dir>`: raiz do vault onde vive `profiles/` (padrão: `.memory`).

**Exemplos:**
```bash
# Lista os perfis disponíveis:
./bin/mem.exe profiles list

# Torna o perfil "full" o padrão dos próximos `mem up`:
./bin/mem.exe profiles use full
```

---

### 31. `mem logs [<worker_id>] [--limit <N>] [--memory-dir <dir>]`

Lê o log JSON Lines do supervisor em `<memory-dir>/logs/supervisor.jsonl`:

* Abre o arquivo e devolve as últimas entradas cujo payload menciona o `worker_id` solicitado.
* Sem filtro de worker, imprime todas as entradas (útil para auditar o histórico de todos os workers).
* Arquivo ausente: imprime `(no log file)` e sai com código 0 — não é erro.

* `--limit <N>`: número máximo de entradas (padrão: `50`).
* `--memory-dir <dir>`: raiz do vault onde vive `logs/` (padrão: `.memory`).

**Exemplos:**
```bash
# Últimas 50 entradas de todos os workers:
./bin/mem.exe logs

# Filtrando por um worker específico:
./bin/mem.exe logs worker-1 --limit 200
```

---

### 32. `mem events <subcomando> [opções]`

Inspeciona o `event_log` (JSON Lines) do **event runtime** e re-emite eventos para replay (ADR-043):

**Subcomandos:** `tail`, `inspect`, `replay`, `trace`, `last-sequence`, `stats`.

* `mem events tail [--limit <N>] [--session <id>] [--type <glob>]`: imprime os eventos mais recentes do buffer.
  * `--limit <N>`: máximo de eventos impressos (padrão: `20`).
  * `--session <id>`: filtra por `session_id`.
  * `--type <padrão>`: filtra por `event_type` usando glob.
* `mem events inspect <event_id>`: mostra o envelope completo de um evento.
* `mem events replay [--dry-run] [--apply] [--yes]`: reprocessa eventos do buffer.
  * `--dry-run` é o **padrão**: apenas imprime, não despacha para os assinantes.
  * `--apply`: despacha de fato.
  * `--yes`: dispensa o prompt de confirmação (usar junto com `--apply`).
* `mem events trace <event_id>`: reconstrói a cadeia de causação de um evento.
* `mem events last-sequence`: imprime o último `sequence_id` gravado.
* `mem events stats`: contadores do buffer.

> [!WARNING]
> `mem events replay --apply` reemite eventos para os assinantes. Combine com `--yes` apenas em ambiente não-produtivo: a operação é idempotente por `event_id`, mas efeitos colaterais de handlers podem se repetir.

**Exemplos:**
```bash
# Últimos 50 eventos do buffer:
./bin/mem.exe events tail --limit 50

# Só eventos de uma sessão:
./bin/mem.exe events tail --session sess-abc123

# Simulação de replay (não despacha nada):
./bin/mem.exe events replay

# Replay efetivo, sem prompt:
./bin/mem.exe events replay --apply --yes
```

---

### 33. Leitura do vault: `mem files`, `mem folders`, `mem read`, `mem outline`, `mem wordcount`, `mem random`, `mem deadends`, `mem file`, `mem recents`

Nove comandos de leitura do vault (ADR-057), todos consultando **o índice** e nunca o
filesystem. É o que faz eles funcionarem num vault federado cujo conteúdo só existe no
PostgreSQL, sem cópia local do arquivo.

Todos aceitam as flags de seleção de engine, resolvidas na ordem da seção
[Storage](#-seleção-de-storage-adr-040): `--db <caminho>`, `--postgres <url>`,
`--storage sqlite|postgres` e `--repo <slug>`.

| Comando | O que devolve |
| --- | --- |
| `mem files` | Todos os caminhos indexados, em ordem alfabética |
| `mem folders` | Todas as pastas que contêm ao menos um documento indexado |
| `mem read <caminho>` | O Markdown bruto da nota |
| `mem outline <caminho>` | A hierarquia de títulos da nota, com o nível de cada um |
| `mem wordcount <caminho>` | Contagem de palavras e de caracteres da nota |
| `mem random [--json]` | Uma nota sorteada do índice |
| `mem deadends` | Notas com aresta de saída e nenhuma de entrada |
| `mem file <caminho>` | Metadados de arquivo: path, título, tamanho e mtime |
| `mem recents [--limit <N>]` | Documentos ordenados por mtime, do mais novo ao mais antigo |

**Argumento de caminho.** Os comandos que recebem `<caminho>` (`read`, `outline`,
`wordcount`, `file`) aceitam o caminho completo ou apenas o basename. O path exato
vence sempre; sem match exato, o basename casa — e se mais de uma nota tiver esse
nome, o comando **reporta a ambiguidade** listando os candidatos, em vez de escolher
um deles silenciosamente.

#### `mem files [--ext <ext>] [--folder <pasta>]`

* `--ext`: filtra por extensão, sem o ponto (`md` e `.md` são o mesmo pedido).
* `--folder`: filtra por pasta relativa ao vault, casando por segmento de caminho —
  `docs` pega `docs/a.md` e `vault/docs/b.md`, mas **não** pega `docs-old/c.md`.

Extensão ou pasta desconhecida não é erro: o comando sai com zero e lista vazia, como
no Obsidian. "Nenhum arquivo com essa extensão" é uma resposta válida sobre o vault,
não uma falha.

```bash
# Todos os documentos, em ordem alfabética:
./bin/mem.exe files

# Só as ADRs:
./bin/mem.exe files --folder docs/adr

# Só Markdown dentro de docs/:
./bin/mem.exe files --ext md --folder docs
```

#### `mem folders`

Lista as pastas que contêm documentos indexados. As pastas saem do próprio índice: uma
pasta apagada do disco depois da indexação continua listada enquanto o documento
estiver lá.

```bash
./bin/mem.exe folders
```

#### `mem read <caminho>`

Imprime o Markdown bruto da nota. O texto vem de `chunks.content` remontado na ordem
do índice, nunca do disco — por isso a saída bate byte a byte com o que foi indexado.
Caminho ausente do índice sai com código diferente de zero nomeando o caminho pedido.

```bash
./bin/mem.exe read docs/adr/057-mtime-e-metadados-de-arquivo-no-indice.md

# Basename único resolve:
./bin/mem.exe read 057-mtime-e-metadados-de-arquivo-no-indice.md

# Em vault federado, lendo do Postgres:
./bin/mem.exe read --postgres "postgres://user:pass@localhost:5432/memory?sslmode=disable" concepts/auth.md
```

#### `mem outline <caminho>`

Imprime a estrutura de títulos da nota, um por linha, indentada dois espaços por nível
abaixo do primeiro. Só o estilo ATX (`# Título`) é lido, e blocos cercados por ``` são
ignorados: um `# comentário` dentro de um exemplo de código não é título da nota.
Uma nota sem títulos imprime nada e sai com zero.

```bash
./bin/mem.exe outline docs/adr/057-mtime-e-metadados-de-arquivo-no-indice.md
```

#### `mem wordcount <caminho>`

Imprime o tamanho da nota em palavras e caracteres. Caractere é ponto de código, não
byte: uma nota em português tem acentos, e contar byte daria um número que não
corresponde ao que o editor mostra.

```bash
./bin/mem.exe wordcount docs/adr/057-mtime-e-metadados-de-arquivo-no-indice.md
```

#### `mem random [--json]`

Imprime o caminho e o título de uma nota sorteada. Com `--json`, devolve um único
objeto JSON com pelo menos `path` e `title`. Índice vazio sai com código diferente de
zero dizendo que o índice está vazio — nunca um resultado silenciosamente vazio.

```bash
./bin/mem.exe random
./bin/mem.exe random --json
```

#### `mem deadends`

Lista as notas que têm ao menos uma aresta de saída e nenhuma de entrada: são os
caminhos que começam na sua base de conhecimento e não terminam em nada. Uma nota
totalmente isolada **não** aparece, que é a definição do Obsidian.

```bash
./bin/mem.exe deadends
```

#### `mem file <caminho>`

Reporta os metadados de arquivo de uma nota: caminho, título, tamanho em bytes e o
`mtime` da última edição (ADR-057). É o comando que responde "quando essa nota foi
editada pela última vez?".

```bash
./bin/mem.exe file docs/adr/057-mtime-e-metadados-de-arquivo-no-indice.md
```

#### `mem recents [--limit <N>]`

Lista os documentos ordenados por `mtime`, do mais recente ao mais antigo. Documento
com `mtime = 0` — indexado antes de a coluna existir — vai para o **fim** da lista, e
não para o começo.

```bash
./bin/mem.exe recents --limit 10
```

> [!NOTE]
> Quatro destas nove capacidades também estão expostas via MCP, sem shelling out:
> `memory_list_files`, `memory_read_note`, `memory_note_outline` e
> `memory_file_metadata`. As outras cinco — `mem folders`, `mem wordcount`,
> `mem random`, `mem deadends` e `mem recents` — existem **apenas** na CLI:
> ainda não há tool MCP dedicada para elas.

---

> [!NOTE]
> Não existe `mem uninstall` como comando de topo: a remoção do hook é a sub-ação `mem hook uninstall` (ver seção 4). O mesmo vale para `mem install`, que é um comando de topo próprio.

---


### 34. `mem tags` e `mem tag <nome>` — a superfície de tags do Obsidian

Dois comandos de leitura do vault que dão **paridade com o CLI do Obsidian**
(`obsidian tags` e `obsidian tag name=`). As tags são consultáveis porque a
indexação grava cada tag do documento na tabela `document_tags` (ADR-055), **antes**
da resolução fuzzy — inclusive a tag órfã, a que não nomeia nenhuma nota. Essa tag
continua **não** virando aresta no grafo (ADR-041): ela é consultável, não é nó.

Os dois aceitam as flags de seleção de engine (`--db`, `--postgres`, `--storage`,
`--repo`), resolvidas na ordem da seção [Storage](#-seleção-de-storage-adr-040).

| Comando | O que devolve |
| --- | --- |
| `mem tags` | Uma tag por linha, em ordem alfabética |
| `mem tags --counts` | `tag<TAB>contagem` — quantos documentos carregam cada tag |
| `mem tags --sort=count` | A mesma lista, ordenada por contagem decrescente; empate desempata pela tag como ela é exibida |
| `mem tags --file <caminho>` | Só as tags do documento desse caminho |
| `mem tags --folder <pasta>` | Só as tags dos documentos sob essa pasta |
| `mem tags --total` | Só a quantidade de tags distintas |
| `mem tags --json` | O inventário em JSON |
| `mem tag <nome>` | A contagem de documentos que carregam a tag |
| `mem tag <nome> --verbose` | A contagem e a lista de documentos |
| `mem tag <nome> --total` | Só a contagem |
| `mem tag <nome> --json` | Nome, contagem, documentos e documento resolvido |

A terceira superfície da mesma taxonomia é o **filtro da busca**:
`mem search --tag <tag>` restringe os resultados aos documentos que carregam a tag
e as descendentes — ver a [seção 5](#5-mem-search-pergunta---levell0l1l2---category-resourcememoryskill---tag-tag----mode-hybridvectorfts---links---decay---half-life-30---decay-weight-03).

#### Regras que valem para os dois

- **Case-insensitive.** As tags do Obsidian não distinguem maiúsculas: `#Tag` e
  `#TAG` são a mesma tag. O inventário mostra **uma** entrada, com o casing com que
  a tag foi criada primeiro.
- **Hierarquia.** `mem tag projeto` conta `projeto` **e** `projeto/alpha` — a mesma
  semântica do `tag:inbox` do Obsidian, que casa `#inbox` e `#inbox/to-read`. O
  inventário (`mem tags`) lista as tags **literais**: `projeto/alpha` aparece como
  entrada própria.
- **Tag órfã aparece.** A tag que não nomeia nenhuma nota continua listada, porque é o
  que o Obsidian lista. A resolução (`resolved_doc_id`) é a extensão do My-Memory:
  ela aponta para o `documents.id` da nota que a tag nomeia.
- **A resolução por nome é aproximada.** O My-Memory casa a tag com o título de uma
  nota por *fuzzy*: a tag precisa aparecer no título, em qualquer ordem de palavras.
  Uma tag curta pode então resolver para uma nota que ela não pretendia nomear — a
  tag `p` casa com o título "Alpha". A aresta `tagged_as` do grafo tem o mesmo
  comportamento (pré-existente à superfície de tags); o `resolved_doc_id` apenas
  torna o resultado visível no inventário e no MCP. Para uma resolução exata, use
  o título completo da nota como tag.
- **Filtro que não casa não é erro.** O comando sai com zero e lista vazia.
- **Nome da tag sem valor é erro de uso.** `mem tag` sem `<nome>` imprime o uso e sai
  com código diferente de zero.
- **A ordem depende da flag, e é sempre determinística.** Sem `--sort`, o
  inventário sai na ordem da chave canônica (a ordem do engine). Com
  `--sort=count`, sai por contagem decrescente e, no empate, pela tag como ela
  é exibida. São duas ordens diferentes para o mesmo vault — por isso a
  comparação entre as duas listas não é feita posicionalmente.

```bash
# O inventário completo:
./bin/mem.exe tags

# As tags mais usadas:
./bin/mem.exe tags --counts --sort=count

# As tags de uma nota:
./bin/mem.exe tags --file docs/adr/055-semantica-de-tag-consultavel-sem-nos-mortos.md

# Uma tag e suas descendentes:
./bin/mem.exe tag projeto --verbose

# O inventário em JSON:
./bin/mem.exe tags --json
```

> [!NOTE]
> As tags só existem no índice **depois** de uma indexação. Um vault indexado antes
> desta feature precisa de `mem index` para ter as tags — a tabela é criada ao abrir
> o índice, mas as linhas são populadas na indexação.

---

### 35. `mem lesson <título> [--title "<título>"] [--summary "<resumo>"] [--content "<texto>"] [--file <arquivo>] [--tags "t1,t2"] [--tag <tag>] [--folder <pasta>] [--overwrite]`

Grava uma **lição aprendida** no **cofre central** (vault central) como nota Markdown puro, e indexa na hora (ADR-061). É o lado de *aprendizagem* do modelo de dois conceitos de memória: o cofre central guarda o que a IA aprendeu; o vault de repositório guarda o code graph.

* **Destino**: o cofre central resolvido pela configuração global (`~/.memory/config.yaml`, campo `central_vault.path` — ADR-040). A nota é gravada na pasta `lessons/` por padrão (configurável com `--folder`).
* **Formato**: Markdown puro com frontmatter `category: memory` e `summary` (recuperação L0) — o `summary` é o que o agente lê primeiro. O restante do frontmatter (`title`, `tags`, `aliases`, `created_at`, `updated_at`) é preenchido pelo mesmo construtor que o `mem note` usa.
* **Indexação imediata**: a nota é indexada no cofre central assim que é gravada — a lição fica buscável no mesmo comando.
* **Título**: o argumento posicional (`mem lesson "Título"`) ou a flag `--title`.
* **`--summary "<resumo>"`**: resumo curto da lição (recuperação L0). Se omitido, é derivado do corpo e, na falta dele, do título.
* **`--file <arquivo>`**: lê o corpo da lição de um arquivo Markdown.
* **`--content "<texto>"`**: corpo da lição inline. Sem `--content` e sem `--file`, o corpo vem do **stdin**.
* **`--tags "t1,t2"` / `--tag <tag>`**: tags da lição — a forma separada por vírgula e a flag repetível se acumulam.
* **`--folder <pasta>`**: pasta dentro do cofre central onde a lição é gravada (padrão: `lessons`).
* **`--overwrite`**: sobrescreve a nota se o arquivo já existir.
* **`--storage=<sqlite|postgres>` / `--db <arq>` / `--postgres <url>` / `--repo <slug>`**: overrides de storage. O repositório padrão do cofre central é `repo_central`. Precedência: **flag > variável de ambiente > config** (ADR-040) — com `--storage=sqlite --db=<arquivo>` a lição vai para o SQLite indicado e a `MY_MEMORY_PG_URL` do ambiente é ignorada, sem tocar no Postgres.

> [!WARNING]
> A lição **nunca** cai no vault do repositório. Sem cofre central resolvido
> (`central_vault.path` ausente na configuração global, ou apontando para um
> diretório inexistente), o comando **falha com erro claro e código de saída
> diferente de zero** — gravar a lição no lugar errado é pior do que não gravar.

**Exemplos:**
```bash
# Lição com resumo próprio:
./bin/mem.exe lesson "Cache incremental só reindexa o que mudou" \
  --summary "O cache SHA-256 evita reindexar notas inalteradas" \
  --content "Use o content_hash como chave de cache; o ast_hash cobre só o código."

# Corpo vindo de um arquivo, com tags:
./bin/mem.exe lesson "Boa prática de commit" --file notas/boas-praticas.md \
  --tags "git,processo" --tag "convenção"

# Corpo pelo stdin (piping):
echo "A lição learned" | ./bin/mem.exe lesson "Lição aprendida"

# Outra pasta dentro do cofre central:
./bin/mem.exe lesson "Padrão de arquitetura" --folder "standards/architecture"
```

---

### 36. `mem embed <download|doctor>` — os artefatos do provider semântico

O provider de embedding embutido (ADR-035) precisa de **três arquivos no disco**, e nenhum comando os trazia antes desta versão:

| Artefato | Caminho padrão | Tamanho |
| :--- | :--- | ---: |
| Modelo (ONNX int8) | `~/.memory/models/paraphrase-multilingual-MiniLM-L12-v2/model_int8.onnx` | 118.054.609 B |
| Tokenizer (SentencePiece) | `~/.memory/models/paraphrase-multilingual-MiniLM-L12-v2/sentencepiece.bpe.model` | 5.069.051 B |
| Biblioteca do ONNX Runtime 1.29.0 | `~/.memory/models/onnxruntime/onnxruntime.dll` (`.so` no Linux, `.dylib` no macOS) | ~16 MB |

Sem eles, o `mem index` **continua funcionando**, mas indexa sem vetor e a busca semântica não tem o que comparar.

**`mem embed download`** baixa os três artefatos para o diretório de modelos:

```bash
mem embed download
# 📥 Baixando os artefatos do provider builtin...
#    ⬇ /home/usuario/.memory/models/paraphrase-multilingual-MiniLM-L12-v2/model_int8.onnx
#    ⬇ /home/usuario/.memory/models/paraphrase-multilingual-MiniLM-L12-v2/sentencepiece.bpe.model
#    ⬇ /home/usuario/.memory/models/onnxruntime/onnxruntime.dll
# ✅ Provider pronto.
```

* **Integridade**: o tamanho de cada arquivo é conferido contra o valor publicado pelo upstream **antes** do rename final, e o pacote do ONNX Runtime tem o sha256 verificado. O download vai para um temporário no mesmo diretório e só então entra no lugar — uma falha **não deixa arquivo parcial**.
* **Falha explícita**: o erro nomeia a **URL tentada** e o **destino**, e o comando sai com código diferente de zero.
* **Reentrante**: um artefato já válido no destino **não** é baixado de novo — o instalador pode rodar o comando numa máquina que já tem o provider.
* **Origem**: o modelo vem do repositório ONNX da Xenova e o tokenizer do repositório original da sentence-transformers; a biblioteca vem da release oficial do ONNX Runtime. As revisões são fixadas por **commit**, não por `main` — o vetor gravado no índice depende do arquivo exato, e o Epoch cobre o nome e a dimensão, não o conteúdo.
* **Override de caminho**: `MY_MEMORY_MINILM_MODEL_DIR` muda o diretório do modelo e `MY_MEMORY_ORT_LIB` o da biblioteca. O instalador imprime o diretório que o download **realmente usou**, não um caminho fixo.

**`mem embed doctor`** diagnostica o ambiente — provider ativo, caminhos, dimensão e a presença de cada artefato:

```bash
mem embed doctor
# 🔍 Provider de embedding
#
#    Provider:         builtin (ONNX MiniLM)
#    Dimensão:         384
#    Modelo:           /home/usuario/.memory/models/paraphrase-multilingual-MiniLM-L12-v2/model_int8.onnx
#    Tokenizer:        /home/usuario/.memory/models/paraphrase-multilingual-MiniLM-L12-v2/sentencepiece.bpe.model
#    Biblioteca ORT:   /home/usuario/.memory/models/onnxruntime/onnxruntime.dll
#
#    Artefatos:
#      ✔ .../model_int8.onnx — presente (118054609 bytes)
#      ✔ .../sentencepiece.bpe.model — presente (5069051 bytes)
#      ✔ .../onnxruntime.dll — presente (16149344 bytes)
#
#    Status: ATIVO
```

* **Não quebra quando falta provider**: sem provider o comando **relata** `Status: INDISPONÍVEL — <motivo>` e sai com **código 0** — quem chama (o instalador, um script) decide o que fazer com um provider ausente. Já `mem search --mode vector` sem provider continua sendo erro de uso (código ≠ 0).
* **Diagnóstico de ambiente**: não toca no vault e não precisa de notas indexadas.

> [!NOTE]
> O instalador (`install.ps1` / `install.sh`) já chama `mem embed download` depois de instalar o binário. Se o download falhar (sem rede), a instalação **não** é abortada — o aviso diz qual comando rodar depois.

---

## 🗄️ Seleção de Storage (ADR-040)

O `mem` decide automaticamente onde armazenar e consultar dados, seguindo uma matriz de detecção em cascata. SQLite local é o **default**; Postgres+pgvector (central vault) é **opt-in** via config ou flag.

### Ordem de resolução (do mais prioritário ao menos)

**Precedência de storage (ADR-040):** flag CLI > variável de ambiente > config (global ou local) > SQLite auto-scope; a fonte que vence é registrada em log (`storage: <engine> (fonte: <origem>)`).

1. **Flag CLI explícita**
   - `--db <path>` → SQLite no path especificado
   - `--postgres <url>` → Postgres+pgvector na URL
   - `--storage=sqlite` ou `--storage=postgres` → força engine (EARS-4/5 do ADR-040)

2. **Variáveis de ambiente**
   - `MY_MEMORY_PG_URL`, `POSTGRES_URL`, `DATABASE_URL` → Postgres+pgvector
   - `MY_MEMORY_FORCE_SQLITE=1` → SQLite local mesmo com Postgres global (CI/sandbox)

3. **Config explícito**
   - `storage.engine: sqlite` + `storage.sqlite_path` no YAML global (`~/.memory/config.yaml`)
   - `storage.engine: postgres` + `storage.postgres_url` no YAML global

4. **Auto-detecção (default)**
   - Se `.memory/` existe no repo → SQLite em `<repoDir>/.memory/memory.db` (auto-scope)
   - Caso contrário → erro pedindo `mem init` (sem fallback silencioso pra CWD)

> [!NOTE]
> `mem code-index` e `mem code-graph` resolvem o engine pelo **config** (`storage.engine`), não pela variável de ambiente: o code stage não pode ser redirecionado pelo ambiente. A flag `--storage` continua vencendo tudo.

### Matriz de cenários

| Cenário | Comportamento |
|---|---|
| `mem index` em repo sem config | DB criado em `.memory/memory.db` (zero-friction) |
| `~/.memory/config.yaml` declara Postgres | Log "Postgres detectado" + vault remoto, ignora SQLite local |
| Flag `--storage=sqlite` mesmo com Postgres global | SQLite local forçado, ignora global |
| Flag `--storage=postgres` sem URL | Erro: "exige --postgres <url> ou storage.postgres_url" |
| Sem `.memory/`, sem global, sem flag | Erro pedindo `mem init` (sem fallback CWD) |

### Anti-split-brain

Quando o vault central (Postgres) é detectado via config/env e o usuário tem SQLite local em `.memory/memory.db`, o CLI emite log visível:

```
ℹ️  Postgres detectado no config/env. Central vault será usado.
ℹ️  SQLite local em /path/.memory/memory.db será ignorado nesta sessão.
```

Isso evita que o usuário grave dados no lugar errado sem perceber.

Além disso, **toda** inicialização de storage registra a **fonte que venceu** (no **stderr** — o stdout do `--json` continua puro):

```
storage: postgres (fonte: MY_MEMORY_PG_URL)
storage: postgres (fonte: config global)
storage: sqlite (fonte: flag --storage=sqlite)
```

O rótulo diz *qual* origem ganhou — é o que impede que um config de teste seja ignorado em silêncio e o binário vá para o Postgres real. A URL e as credenciais **nunca** entram no log.

### Migração entre engines

- **SQLite → Postgres**: rode `mem export` para snapshot, configure Postgres, rode `mem import` (quando implementado).
- **Postgres → SQLite**: rode `mem export`, configure SQLite local, importe.

Para migration scripts automatizados, ver `.agents/scripts/migrate-config-to-global.sh` (Spec 041, fora do escopo atual).


## 🔍 Status e Detecção de Desatualização (`mem status`)

O comando `mem status` realiza uma auditoria instantânea entre os arquivos físicos no disco e os documentos indexados no banco (SQLite ou PostgreSQL), identificando discrepâncias temporais e drift de contexto:

```bash
# Verificar status de sincronização do vault atual:
./bin/mem.exe status

# Exportar status estruturado em JSON para automações ou scripts:
./bin/mem.exe status --json

# Verificar um vault específico ou banco customizado:
./bin/mem.exe status --dir ./notas --db .memory/memory.db
```

### Exemplo de Saída:
```text
=== Status de Integridade e Sincronização do Vault ===
Diretório do Vault: C:\repository\my-memory
Repositório:        FelipeMiiller/my-memory
Arquivos no Disco:  41
Arquivos Indexados: 38
Status:             ⚠️ DESATUALIZADO (Stale)
Diferenças:         5 modificado(s), 2 novo(s), 1 removido(s)

Arquivos Modificados (5):
  • README.md
  • docs/AGENT_INTEGRATION_GUIDE.md
  • docs/CLI_GUIDE.md
  • docs/adr/028-staleness-banners-e-deteccao-de-desatualizacao.md

Arquivos Novos (2):
  • docs/adr/029-context-packager.md
  • specs/novas-regras.md

Arquivos Removidos do Disco (1):
  • rascunhos/antigo.md

💡 Recomendação: Execute 'mem index' para sincronizar o grafo e embeddings.
```

Quando o índice está perfeitamente sincronizado com o disco:
```text
Status:             ✅ ATUALIZADO (Fresh)
Todos os arquivos elegíveis estão devidamente sincronizados com o grafo e embeddings.
```

---

## ⚙️ Configuração Declarativa do Vault (`.memory/config.yaml`)

O My-Memory suporta configuração declarativa por projeto ou vault de notas. Ao executar qualquer comando, o binário procura recursivamente de baixo para cima por `.memory/config.yaml`, `.mem.yaml` ou `.mem.json`.

### Exemplo de `.memory/config.yaml`:
```yaml
version: 1
repository: "minha-org/vault-conhecimento"
vault_name: "Knowledge Vault"

# Padrões glob de arquivos a indexar
include:
  - "**/*.md"

# Padrões glob de arquivos e pastas ignorados
exclude:
  - ".git/**"
  - "node_modules/**"
  - "vendor/**"
  - ".obsidian/**"
  - ".trash/**"
  - ".memory/**"

# Escopo de CÓDIGO do vault de repositório (ADR-061) — separado do
# include/exclude de NOTAS acima. Sem esta seção, o `mem index` não roda o
# code stage. Com ela declarada e sem `code.include`, o code stage fica off.
code:
  include:
    - "**/*.go"
    - "**/*.py"
  exclude:
    - "vendor/**"
    - "**/*_test.go"

# Persistência
storage:
  engine: "sqlite"          # "sqlite" ou "postgres"
  sqlite_path: "memory.db"

# Embeddings
embedding:
  provider: "builtin"        # único valor com efeito (ADR-035)
  # model, url e dimension são fixos: vetores de 384 dimensões pelo schema do banco

# Preferências padrão de busca
search:
  mode: "hybrid"            # "hybrid", "vector" ou "fts"
  limit: 5
  k: 60
  decay: false              # Decaimento temporal por data de edição do arquivo
  half_life: 30.0           # Meia-vida em dias
  decay_weight: 0.3         # Peso do decaimento
  use_turbo: false          # TurboQuant 4-bit

# Monitoramento em tempo real (mem watch)
watcher:
  debounce_ms: 500          # Janela de amortecimento para agrupar rajadas
  interval_ms: 1000         # Intervalo de polling periódico
```

### 🏆 Ordem de Precedência (Prioridade):

**Precedência de storage (ADR-040):** flag CLI > variável de ambiente > config (global ou local) > SQLite auto-scope; a fonte que vence é registrada em log (`storage: <engine> (fonte: <origem>)`).

1. **Flags de Terminal**: (`--mode`, `--limit`, `--decay`, `--repo`, `--db`, etc.)
2. **Variáveis de Ambiente**: (`MY_MEMORY_PG_URL`, `MY_MEMORY_REPO`, `MY_MEMORY_CENTRAL_VAULT`)
3. **Configuração Local do Repositório**: (`.memory/config.yaml`)
4. **Configuração Global do Usuário**: (`~/.memory/config.yaml`)
5. **Defaults de Código**: (`DefaultConfig()`)

---

## 🔐 Gestão de Secrets (Postgres URL, API Keys)

> [!warning]
> **Nunca passe credenciais via flag `--postgres <url>` em produção.** A URL aparece em:
> - Shell history (PowerShell `Get-History`, bash `~/.bash_history`)
> - Process list durante execução (`Get-Process mem`)
> - Logs de sistema se o CLI crashar antes do sanitizer aplicar

A forma segura é usar **variável de ambiente** (recomendado) ou `.memory/.env` (por-repo).

### Ordem de resolução de URL (ADR-040 + segurança)

**Precedência de storage (ADR-040):** flag CLI > variável de ambiente > config (global ou local) > SQLite auto-scope; a fonte que vence é registrada em log (`storage: <engine> (fonte: <origem>)`).

1. **Flag CLI `--postgres <url>`** — Útil em testes, **evitar em produção**
2. **Variável de ambiente** (prioridade alta, fora do shell history):
   - `MY_MEMORY_PG_URL` (custom, preferido)
   - `POSTGRES_URL` (convenção)
   - `DATABASE_URL` (Postgres standard)
3. **`storage.postgres_url`** em `~/.memory/config.yaml` global
4. **`storage.postgres_url`** em `.memory/config.yaml` local (override)

### Variáveis de ambiente persistentes (Windows)

**Escopo User** (persiste entre reboots, só pra você, sem admin):

```powershell
[Environment]::SetEnvironmentVariable(
    "MY_MEMORY_PG_URL",
    "postgres://USER:PASSWORD@HOST:5432/DBNAME?sslmode=require",
    "User"
)
```

Verificar:
```powershell
[Environment]::GetEnvironmentVariable("MY_MEMORY_PG_URL", "User")
```

**Escopo Machine** (todos os usuários, requer admin):

```powershell
[Environment]::SetEnvironmentVariable("MY_MEMORY_PG_URL", "...", "Machine")
```

**Via GUI:** Configurações → Sistema → Sobre → Configurações avançadas do sistema → Variáveis de ambiente → Novo (User) → `MY_MEMORY_PG_URL`.

### Variáveis de ambiente em sessão única (Linux/macOS)

```bash
export MY_MEMORY_PG_URL="postgres://USER:PASSWORD@HOST:5432/DBNAME?sslmode=require"
mem index
```

### Arquivo `.memory/.env` (por-repo)

Para setup isolado por repo (não compartilhado entre projetos):

```bash
cp .memory/.env.example .memory/.env
# Editar .env com credenciais reais
```

`.env` está no `.gitignore` — seguro contra commit acidental.

> [!warning]
> **Ordem de precedência dos arquivos `.env`:** a busca sobe do diretório de
> trabalho até a raiz do Git e, em cada nível, testa **`.memory/.env` antes de
> `.env`**. Ou seja, um `.memory/.env` na raiz do repositório vence um `.env`
> na mesma pasta. Como `LoadDotEnvFile` injeta as variáveis com `os.Setenv`
> **sempre que a variável ainda não está definida**, um `.env` encontrado aqui
> sobrescreve um ambiente previamente limpo — é por isso que a suíte de testes
> desliga a descoberta (ver abaixo).

### Desligar a descoberta de `.env` (`MY_MEMORY_SKIP_DOTENV`)

| Variável | Valores | Efeito |
|---|---|---|
| `MY_MEMORY_SKIP_DOTENV` | `1`, `true`, `yes`, `on` | `FindAndLoadDotEnv` não lê nenhum arquivo `.env` e não injeta nada no ambiente |

Útil em **dois** cenários:

1. **Testes automatizados** — `cmd/mem/main_test.go` liga a variável no
   `TestMain`. Sem ela, o primeiro comando que chama `resolveConfig()`
   reencontra o `.memory/.env` do repositório e repõe `MY_MEMORY_PG_URL` /
   `DATABASE_URL` com a URL real, e todos os testes passam a ler o Postgres do
   desenvolvedor em vez do banco temporário (ISSUE-016). Como a variável é
   herdada pelos processos filhos, isolar só o processo de teste não basta —
   os `mem.exe` executados pela suíte nasceriam com o vazamento.
2. **Sandbox / CI** — para garantir que nenhum `.env` em um diretório ancestral
   redirecione o storage, sem precisar reordenar o filesystem.

Não afeta a precedência de `--storage=sqlite|postgres`: o opt-out só desliga a
**descoberta de arquivos**, não as flags nem a config YAML.

### Sanitização automática de URLs em logs

`internal/store/sanitize.go::sanitizePostgresURL` mascara `user:password@host` → `***@host` em mensagens de erro. Hostname ainda pode aparecer (vem do DNS resolver do Go), mas credenciais são protegidas.

Exemplo de erro sanitizado:

```
Erro ao conectar no PostgreSQL: erro ao conectar no postgres 
(url=postgres://***@db.internal:5432/my_memory?sslmode=require): 
dial tcp: lookup db.internal: no such host
```

> [!tip]
> **Recomendação operacional**: prefira env var de sistema (User scope) + `.env` em CI/sandbox. URL no `config.yaml` só quando compartilhada entre múltiplas máquinas via dotfiles/sync.

### Migração entre métodos

| De | Para | Comando |
|---|---|---|
| `--postgres <url>` (em scripts) | env var | `[Environment]::SetEnvironmentVariable(...)` uma vez |
| `.memory/.env` | env var global | Extrair do .env → SetEnvironmentVariable; remover entrada do .env |
| `~/.memory/config.yaml` postgres_url | env var | Remover do YAML; CLI detecta env var antes do YAML |


## 🏛️ Federação e Cofre Central de Conhecimento (`mem setup`, `mem central`, `mem repos`)

O My-Memory implementa uma arquitetura federada corporativa conectando um **Cofre Central de Conhecimento** (Global Brain sincronizado no Google Drive, OneDrive ou nuvem) e **Cofres de Projeto** (satélites de código local):

### 1. Assistente Interativo Global (`mem setup`)
Executa o assistente guiado para configurar suas preferências em `~/.memory/config.yaml` (fonte soberana de verdade herdada por todos os seus projetos locais):

```bash
# Modo interativo com prompts amigáveis:
mem setup

# Modo não-interativo via linha de comando:
mem setup --central "~/Google Drive/Meu Drive/KnowledgeVault" --engine sqlite --yes
```

Parâmetros suportados:
* `--central <pasta>`: Caminho da pasta do Cofre Central no host.
* `--engine <sqlite|postgres>`: Motor de banco de dados unificado ("ou tudo PostgreSQL, ou tudo SQLite").
* `--postgres-url <url>`: URL de conexão unificada com pgvector.
* `--mcp-port <porta>`: Porta padrão do servidor MCP HTTP/SSE (padrão: 8080).
* `--yes`: Executa em modo silencioso sem confirmação interativa.

### 2. Gestão do Cofre Central (`mem central`)
Audita e inicializa o Cofre Central virgem com estrutura canônica completa e templates para Obsidian:

```bash
# Verificar status de conexão e saúde do cofre central:
mem central status

# Inicializar estrutura canônica em cofre central virgem:
mem central bootstrap
```

O comando de bootstrap cria automaticamente:
* **11 Pastas Canônicas**: `standards/`, `architecture/`, `security/`, `infrastructure/`, `operations/`, `data/`, `ai-agents/`, `domain/`, `guides/`, `templates/` e `staging/`.
* **Templates Prontos**: Modelos de ADR (MADR), RFC, Runbook de Operações e Especificação EARS em `templates/`.
* **MOC Inicial (`README.md`)**: Mapa de conteúdo com `[[wikilinks]]` prontos para navegação no Obsidian Desktop/Mobile.
* **Isolamento de Dados**: Banco SQLite armazenado em `.memory/storage/memory.db` para não poluir as notas visíveis.

### 3. Catálogo Global de Repositórios (`mem repos`)
Exibe todos os projetos locais registrados e rastreados pelo My-Memory:

```bash
mem repos
```

**Auditoria de identidade (ISSUE-028).** O `id` do catálogo global é a chave
que casa o repositório com o override de storage por repositório
(`matchesID || matchesPath`). Quando os dois divergem, o casamento passa a
depender **só do caminho** — e um repositório clonado ou movido perde o
override **em silêncio**. Por isso o `mem repos` compara, para cada entrada, o
`id` do catálogo com o `repo_id` declarado no `.memory/config.yaml` do path
registrado:

| Situação | Marcador | Saída |
| :--- | :--- | :--- |
| `id` do catálogo **igual** ao `repo_id` do disco | ✅ | normal, **exit 0** |
| Entrada **sem** vault inicializado no path | ⚠️ | normal, **exit 0** (não há `repo_id` para comparar) |
| Vault sem `repo_id` declarado | ⚠️ | normal, **exit 0** (não há contra o que comparar) |
| `id` do catálogo **diferente** do `repo_id` do disco | ❌ | **erro explícito** e **exit ≠ 0** |

Na divergência, o comando imprime os dois valores, o path, o arquivo de config
lido e a ação: alinhar `repositories[].id` no catálogo global com o `repo_id`
do disco — que é a fonte da verdade (o `repo_id` é persistido no
`.memory/config.yaml` e **não** muda com a mudança de pasta).

A auditoria é estritamente **read-only**: o `mem repos` não escreve no catálogo
global nem no vault.

### 4. Zero-Credentials no Git & Identidade Imutável (`repo_id`)
* Cada repositório recebe um identificador criptográfico imutável (`repo_id: repo_<12-hex-chars>`) gerado automaticamente no `mem init`.
* O `.memory/config.yaml` local **nunca** armazena senhas, URLs de banco ou caminhos absolutos do host, garantindo que o versionamento via Git seja 100% limpo e seguro para commits públicos ou equipes corporativas.

### 5. Navegação em Editores e Wikilinks Federados (`mem open`)
Abre notas locais ou notas federadas cross-vault no editor de preferência do usuário (Obsidian, VS Code ou aplicativo padrão do sistema operacional):

```bash
# Abrir nota local no aplicativo padrão ou configurado:
mem open "docs/architecture.md"

# Abrir nota em linha específica no VS Code:
mem open "docs/spec.md" --app vscode --line 42

# Abrir nota canônica do Cofre Central no Obsidian:
mem open "memory://central/standards/oauth2" --app obsidian

# Abrir nota em repositório satélite registrado no catálogo global:
mem open "memory://payments-service/docs/api" --app vscode

# Simular comando de abertura sem executar processo (dry-run):
mem open "memory://central/architecture/pgvector" --dry-run

# Obter links canônicos e metadados de resolução em JSON estruturado:
mem open "memory://central/standards/oauth2" --json
```

Parâmetros suportados:
* `--app <obsidian|vscode|system>`: Define o aplicativo alvo da abertura (padrão: `obsidian`).
* `--line <número>`: Posiciona o cursor na linha indicada (suportado no VS Code).
* `--dry-run`: Simula a abertura e exibe comando de SO e URI gerada sem iniciar o editor.
* `--json`: Retorna objeto JSON com campos `uri`, `vault`, `file`, `path`, `deep_link` e `is_federated: true`.

### 6. Modo de Embedding: Vetorial vs Fallback FTS

O `mem index` e o `mem search --mode hybrid` usam o provider **embutido** `paraphrase-multilingual-MiniLM-L12-v2` (384 dimensões, ADR-035). Não há endpoint remoto configurável. O fallback léxico dispara apenas quando esse provider não está disponível — binário compilado sem a tag `onnx`, ou artefatos do modelo ausentes:

* **Indexação continua funcionando** — cada chunk é armazenado com vetor zero (`make([]float32, embedder.EmbeddingDim)`); FTS5 indexa normalmente e TurboQuant comprime perfeitamente (vetor zero comprime sem perda).
* **Um aviso por execução** — o `mem index` imprime **uma** linha consolidada, não uma por documento:
  `Provider vetorial indisponível: N documento(s) indexado(s) SEM VETOR — a busca semântica não funciona para eles.`
  A linha nomeia a **tag ausente** (`onnx`) e a consequência, e o código de saída continua **0**.
* **Search híbrido declara o fallback** — a saída diz `Resultado apenas LEXICAL — ... Esta busca NÃO usou similaridade vetorial`, e as fontes RRF mostram `[fts:1]` sem a fonte `vector`.
* **Resultados ainda funcionam**: FTS5 + RRF + expansão de grafo retornam resultados relevantes, só perdem o ranqueamento semântico.
* Para voltar ao modo semântico completo: baixe os artefatos com `mem embed download`, confirme com `mem embed doctor` e reindexe o vault.

> [!IMPORTANT]
> O binário oficial **já vem com a tag `onnx`** — o release compila com `-tags "sqlite_fts5 onnx"` e a CI tem um job que compila e testa o provider sob essa tag. Se o seu binário avisa que a tag falta, ele foi compilado à mão: recompile com `-tags "sqlite_fts5 onnx"` (precisa de toolchain C/CGO) ou baixe o artefato do release.

Comportamento garantido pelos commits [`33feb1d`](../../commit/33feb1d) (`fix(index): fallback to FTS chunk indexing when embedding generation is offline`) e [`a6147e1`](../../commit/a6147e1) (`fix(index): aviso consolidado quando o provider semântico está ausente`). Documentação completa em [`docs/CENTRAL_VAULT.md` — Seção 4](CENTRAL_VAULT.md#4-modos-de-embedding-vetorial-vs-fallback).




