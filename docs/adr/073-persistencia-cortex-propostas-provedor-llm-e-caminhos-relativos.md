# ADR-073: Persistência Unificada de Cortex/Propostas, Configuração de Provedor LLM no Banco e Caminhos Estritamente Relativos

* Status: accepted
* Decisores: Felipe Miiller
* Data: 2026-11-26
* Requisito / Origem: [[docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md|ADR-069]], [[docs/adr/071-agente-ia-navegador-cortex-chrome-extension-mcp-e-memoria.md|ADR-071]], [[docs/adr/072-integracao-playwright-automacao-background-e-testes-e2e-extensao-chrome.md|ADR-072]]

---

## Contexto e Declaração do Problema

Auditorias independentes das features `chrome-extension-cortex-assistant` e `mcp-markdown-immutability-and-cerebro` revelaram lacunas estruturais entre as decisões arquiteturais e a implementação:

1. **Estado Volátil em RAM**: Os endpoints `/api/cortex/*` (`sessions`, `tasks`, `memory`, `config`) e as propostas da [[docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md|ADR-069]] (`Server.proposals`) operavam em mapas e slices em memória, perdendo histórico e propostas entre reinícios do servidor.
2. **Chat Sem Roteamento Real e Sem Provedor Persistido**: `POST /api/cortex/chat` respondia com eco estático, sem invocar tools MCP reais nem ler uma configuração persistida de provedor LLM no banco de dados.
3. **Caminhos Absolutos no Índice**: Os indexadores (`cmd/mem`, `internal/compiler/sync.go`, `internal/watcher/indexer.go`) persistiam caminhos absolutos do SO em `documents(id, path)` e iniciavam handlers MCP com `vaultRoot = "."` sem `cerebro_path`.
4. **Nomenclatura Residual**: Referências de interface ainda exibiam `"FrankMD"` (usado apenas como referência visual externa) e termos legados como `"Cofre Central"`.

---

## Opções Consideradas

### Opção A: Persistência apenas em YAML/env vars e `localStorage` do navegador
Manter `CortexState` em RAM no Go, gravar credenciais de LLM em arquivo YAML/env var e armazenar histórico no `localStorage` da extensão. **Rejeitada:** quebra consistência multi-sessão com o PostgreSQL/SQLite, expõe risco de vazamento de chaves em dotfiles e não persiste propostas de revisão no Cérebro.

### Opção B: Persistência SQLite/PostgreSQL + Roteador Híbrido MCP/LLM + Caminhos POSIX Relativos (Escolhida)
Centralizar o estado do Cortex, a configuração do provedor LLM e as propostas de alteração no banco de dados unificado (SQLite e PostgreSQL), com normalização obrigatória de caminhos relativos e limpeza nominal do editor.

---

## Decisão Tomada

1. **Tabelas Unificadas no SQLite (`internal/db/schema.go`) e PostgreSQL (`internal/store/postgres.go`)**:
   - **`cortex_config`**: Armazena autonomia (`assisted`, `confirmation`, `autonomous`), `playwright_enabled`, domínios permitidos/bloqueados e **configuração do provedor LLM no banco de dados** (`llm_provider`, `llm_base_url`, `llm_model`, `llm_api_key`, `updated_at`). Por segurança, `GET /api/cortex/config` mascara `llm_api_key` e nenhum log registra segredos; `PUT /api/cortex/config` persiste valores novos preservando a chave existente quando o campo vier vazio ou mascarado.
   - **`cortex_sessions`, `cortex_tasks`, `cortex_memory`**: Persistem sessões de chat (`title`, `archived`, `messages`), tarefas multi-etapa (`steps`) e entradas das 4 camadas de memória (`user`, `task`, `context`, `operational`). Mapas em RAM permanecem apenas como fallback em testes isolados sem `*sql.DB`.
   - **`note_proposals`**: Persiste propostas geradas pela [[docs/adr/069-imutabilidade-de-arquivos-pelo-mcp-caminhos-relativos-e-cerebro-no-github.md|ADR-069]] (`id`, `repository`, `target_files`, `operation`, `title`, `heading`, `content`, `status`, `created_at`) no PostgreSQL (`repo_central`) e no SQLite, rejeitando escrita direta em código quando `repository` for vazio em raiz de código.
2. **Motor Híbrido em `POST /api/cortex/chat`**: Combina um roteador determinístico de tools MCP (`memory_search`, `memory_doctor`, `memory_get_hubs`, `memory_find_path` e proposta de edição ADR-069 para `repo_*`) com cliente HTTP opt-in (OpenAI-compatible / Ollama) alimentado pela linha ativa em `cortex_config`.
3. **Caminhos Estritamente Relativos e `cerebro_path`**: Toda gravação em `documents(id, path)` e `target_files` usa exclusivamente caminho POSIX relativo à raiz do repositório (`filepath.ToSlash(relPath)`). Indexação e `mem doctor --fix` migram ou removem linhas antigas com caminhos absolutos do SO. Operações físicas no Cérebro resolvem caminhos relativos contra `cerebro_path` (`central_vault.path` / flag `--cerebro-path`).
4. **Nomenclatura Canônica de Produto**: Remover o nome `"FrankMD"` da interface web, rotas de código, READMEs, specs ativas e guias — denominando o componente **Editor Markdown** / **Editor de Notas** (preservando FrankMD apenas em `docs/REFERENCES.md` e ADRs históricos como referência anterior) — e adotar exclusivamente `"Cérebro Central"`, `"Cérebro (Obsidian)"` e `"Repositório Local"`.

---

## Consequências

* **Positivas**: Reinícios do daemon MCP preservam sessões, memória de longo prazo, provedor LLM configurado na UI e fila de propostas; índices SQLite/PostgreSQL tornam-se portáveis entre Windows/Linux/macOS e multi-máquina.
* **Negativas / Trade-offs**: Repositórios já indexados exigem reindexação pontual (`mem index`) para migrar identificadores absolutos legados; tokens de LLM armazenados no banco dependem do isolamento de permissões locais da instância SQLite/PostgreSQL e mascaramento estrito na API HTTP.
