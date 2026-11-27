package db

const Schema = `
-- Documentos principais
CREATE TABLE IF NOT EXISTS documents (
    id TEXT PRIMARY KEY,
    path TEXT NOT NULL UNIQUE,
    title TEXT,
    updated_at INTEGER NOT NULL,
    mtime INTEGER NOT NULL DEFAULT 0,
    size INTEGER NOT NULL DEFAULT 0,
    content_hash TEXT,
    embed_epoch TEXT,
    abstract TEXT,
    category TEXT DEFAULT 'resource'
);

-- Chunks textuais para busca fina
CREATE TABLE IF NOT EXISTS chunks (
    id TEXT PRIMARY KEY,
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    chunk_index INTEGER NOT NULL,
    content TEXT NOT NULL
);

-- Full-Text Search com FTS5 nativo
CREATE VIRTUAL TABLE IF NOT EXISTS chunks_fts USING fts5(
    chunk_id UNINDEXED,
    content,
    tokenize = 'porter unicode61'
);

-- Busca Vetorial via sqlite-vec padrão (dimensão 384 float32 = 1536 bytes)
CREATE VIRTUAL TABLE IF NOT EXISTS chunks_vec USING vec0(
    chunk_id TEXT PRIMARY KEY,
    embedding float[384]
);

-- Busca Vetorial Ultracompacta via TurboQuant (4-bit = 384 bytes por chunk)
CREATE TABLE IF NOT EXISTS chunks_turboquant (
    chunk_id TEXT PRIMARY KEY REFERENCES chunks(id) ON DELETE CASCADE,
    scale REAL NOT NULL,
    data BLOB NOT NULL
);

-- Grafo: Nós e Arestas
CREATE TABLE IF NOT EXISTS graph_nodes (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL,       -- 'note', 'tag', 'concept'
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS graph_edges (
    source_id TEXT NOT NULL REFERENCES graph_nodes(id) ON DELETE CASCADE,
    target_id TEXT NOT NULL REFERENCES graph_nodes(id) ON DELETE CASCADE,
    relation TEXT NOT NULL,   -- 'links_to', 'implements', 'tagged_as'
    epistemic_status TEXT NOT NULL DEFAULT 'EXTRACTED', -- 'EXTRACTED', 'INFERRED'
    weight REAL NOT NULL DEFAULT 1.0,
    PRIMARY KEY (source_id, target_id, relation)
);
CREATE INDEX IF NOT EXISTS idx_edges_target ON graph_edges(target_id);

-- Event Log (ADR-043): substrato durável do event_runtime
-- sequence monotônico + event_id único garantem ordem causal e idempotência de retry.
CREATE TABLE IF NOT EXISTS event_log (
    sequence INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id TEXT UNIQUE NOT NULL,
    schema_version INTEGER NOT NULL DEFAULT 1,
    event_type TEXT NOT NULL,
    aggregate_id TEXT NOT NULL,
    revision INTEGER,
    payload BLOB NOT NULL,
    headers BLOB NOT NULL,
    created_at TEXT NOT NULL,
    acked_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_event_log_aggregate ON event_log(aggregate_id);
CREATE INDEX IF NOT EXISTS idx_event_log_unacked ON event_log(sequence) WHERE acked_at IS NULL;

-- Cursor per-subscriber: ponto de retomada crash-safe de cada projeção/dispatcher.
CREATE TABLE IF NOT EXISTS projection_cursor (
    projection_name TEXT PRIMARY KEY,
    last_sequence INTEGER NOT NULL,
    updated_at TEXT NOT NULL
);

-- Code AST (ADR-047): tabelas code_* para indexação estruturada de código-fonte
-- via tree-sitter. Persistidas no mesmo memory.db (coerente com ADR-001).
CREATE TABLE IF NOT EXISTS code_files (
    id INTEGER PRIMARY KEY,
    repository TEXT NOT NULL DEFAULT 'default',
    path TEXT NOT NULL UNIQUE,
    language TEXT NOT NULL,
    size_bytes INTEGER NOT NULL,
    content_hash TEXT NOT NULL,
    ast_hash TEXT,
    indexed_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS code_files_language_idx ON code_files(language);
CREATE INDEX IF NOT EXISTS code_files_content_hash_idx ON code_files(content_hash);

CREATE TABLE IF NOT EXISTS code_symbols (
    id INTEGER PRIMARY KEY,
    repository TEXT NOT NULL DEFAULT 'default',
    file_id INTEGER NOT NULL REFERENCES code_files(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    name TEXT NOT NULL,
    qualified_name TEXT,
    signature TEXT,
    start_line INTEGER NOT NULL,
    end_line INTEGER NOT NULL,
    start_col INTEGER,
    end_col INTEGER,
    doc_comment TEXT,
    parent_symbol_id INTEGER REFERENCES code_symbols(id) ON DELETE SET NULL,
    UNIQUE(file_id, kind, qualified_name, start_line)
);
CREATE INDEX IF NOT EXISTS code_symbols_kind_name_idx ON code_symbols(kind, name);
CREATE INDEX IF NOT EXISTS code_symbols_qualified_name_idx ON code_symbols(qualified_name);
CREATE INDEX IF NOT EXISTS code_symbols_file_id_idx ON code_symbols(file_id);

CREATE TABLE IF NOT EXISTS code_edges (
    id INTEGER PRIMARY KEY,
    repository TEXT NOT NULL DEFAULT 'default',
    src_symbol_id INTEGER NOT NULL REFERENCES code_symbols(id) ON DELETE CASCADE,
    dst_symbol_id INTEGER NOT NULL REFERENCES code_symbols(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    file_id INTEGER NOT NULL REFERENCES code_files(id) ON DELETE CASCADE,
    start_line INTEGER NOT NULL,
    end_line INTEGER NOT NULL,
    confidence REAL NOT NULL DEFAULT 1.0,
    epistemic_status TEXT NOT NULL DEFAULT 'EXTRACTED',
    UNIQUE(src_symbol_id, dst_symbol_id, kind)
);
CREATE INDEX IF NOT EXISTS code_graph_kind_idx ON code_edges(kind);
CREATE INDEX IF NOT EXISTS code_graph_src_idx ON code_edges(src_symbol_id);
CREATE INDEX IF NOT EXISTS code_graph_dst_idx ON code_edges(dst_symbol_id);

-- Arestas de baixa confiança (cross-file) ficam em tabela paralela para
-- revisão manual sem poluir o grafo principal (ADR-047 §Consequences — Negative).
CREATE TABLE IF NOT EXISTS code_edges_uncertain (
    id INTEGER PRIMARY KEY,
    repository TEXT NOT NULL DEFAULT 'default',
    src_symbol_id INTEGER NOT NULL REFERENCES code_symbols(id) ON DELETE CASCADE,
    dst_candidate_name TEXT NOT NULL,
    kind TEXT NOT NULL,
    confidence REAL NOT NULL,
    reason TEXT,
    file_id INTEGER NOT NULL REFERENCES code_files(id) ON DELETE CASCADE,
    start_line INTEGER NOT NULL,
    UNIQUE(src_symbol_id, dst_candidate_name, kind)
);
CREATE INDEX IF NOT EXISTS code_edges_uncertain_src_idx ON code_edges_uncertain(src_symbol_id);
CREATE INDEX IF NOT EXISTS code_edges_uncertain_conf_idx ON code_edges_uncertain(confidence);

-- Tags literais do documento (ADR-055): a tag existe mesmo quando nao casa
-- com nenhum documento, e a identidade da linha e (document_id, tag_key).
CREATE TABLE IF NOT EXISTS document_tags (
    document_id    TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    tag           TEXT NOT NULL,
    tag_key       TEXT NOT NULL,
    resolved_doc_id TEXT,
    created_at    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (document_id, tag_key)
);
CREATE INDEX IF NOT EXISTS idx_document_tags_key ON document_tags(tag_key);
CREATE INDEX IF NOT EXISTS idx_document_tags_document ON document_tags(document_id);

-- Propriedades estruturadas de frontmatter YAML (ADR-056)
CREATE TABLE IF NOT EXISTS document_properties (
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    value_type TEXT NOT NULL DEFAULT 'string',
    PRIMARY KEY (document_id, key)
);
CREATE INDEX IF NOT EXISTS idx_document_properties_key ON document_properties(key);

-- Propostas de alteração de Markdown pelo MCP (ADR-069, ADR-073)
CREATE TABLE IF NOT EXISTS note_proposals (
    id TEXT PRIMARY KEY,
    repository TEXT NOT NULL,
    target_files TEXT NOT NULL,
    operation TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    heading TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'pending_review',
    created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_note_proposals_repo_created ON note_proposals(repository, created_at);

-- Estado e configuração do assistente Cortex (ADR-073)
CREATE TABLE IF NOT EXISTS cortex_config (
    id TEXT PRIMARY KEY DEFAULT 'default',
    autonomy TEXT NOT NULL DEFAULT 'confirmation',
    playwright_enabled INTEGER NOT NULL DEFAULT 0,
    llm_provider TEXT NOT NULL DEFAULT '',
    llm_base_url TEXT NOT NULL DEFAULT '',
    llm_model TEXT NOT NULL DEFAULT '',
    llm_api_key TEXT NOT NULL DEFAULT '',
    allowed_domains TEXT NOT NULL DEFAULT '[]',
    blocked_domains TEXT NOT NULL DEFAULT '[]',
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS cortex_sessions (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    domain TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    archived INTEGER NOT NULL DEFAULT 0,
    messages_json TEXT NOT NULL DEFAULT '[]',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cortex_sessions_updated ON cortex_sessions(updated_at);

CREATE TABLE IF NOT EXISTS cortex_tasks (
    id TEXT PRIMARY KEY,
    session_id TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL,
    status TEXT NOT NULL,
    steps_json TEXT NOT NULL DEFAULT '[]',
    current_step INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cortex_tasks_session ON cortex_tasks(session_id, created_at);

CREATE TABLE IF NOT EXISTS cortex_memory (
    id TEXT PRIMARY KEY,
    layer TEXT NOT NULL,
    key TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    domain TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cortex_memory_layer ON cortex_memory(layer, created_at);
`

const FallbackSchema = `
-- Documentos principais
CREATE TABLE IF NOT EXISTS documents (
    id TEXT PRIMARY KEY,
    path TEXT NOT NULL UNIQUE,
    title TEXT,
    updated_at INTEGER NOT NULL,
    mtime INTEGER NOT NULL DEFAULT 0,
    size INTEGER NOT NULL DEFAULT 0,
    content_hash TEXT,
    embed_epoch TEXT,
    abstract TEXT,
    category TEXT DEFAULT 'resource'
);

-- Chunks textuais para busca fina
CREATE TABLE IF NOT EXISTS chunks (
    id TEXT PRIMARY KEY,
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    chunk_index INTEGER NOT NULL,
    content TEXT NOT NULL
);

-- Full-Text Search com FTS5 nativo
CREATE VIRTUAL TABLE IF NOT EXISTS chunks_fts USING fts5(
    chunk_id UNINDEXED,
    content,
    tokenize = 'porter unicode61'
);

-- Tabela padrão de vetores para plataformas sem extensão C vec0
CREATE TABLE IF NOT EXISTS chunks_vec (
    chunk_id TEXT PRIMARY KEY,
    embedding BLOB
);

-- Busca Vetorial Ultracompacta via TurboQuant (4-bit = 384 bytes por chunk)
CREATE TABLE IF NOT EXISTS chunks_turboquant (
    chunk_id TEXT PRIMARY KEY REFERENCES chunks(id) ON DELETE CASCADE,
    scale REAL NOT NULL,
    data BLOB NOT NULL
);

-- Grafo: Nós e Arestas
CREATE TABLE IF NOT EXISTS graph_nodes (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL,       -- 'note', 'tag', 'concept'
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS graph_edges (
    source_id TEXT NOT NULL REFERENCES graph_nodes(id) ON DELETE CASCADE,
    target_id TEXT NOT NULL REFERENCES graph_nodes(id) ON DELETE CASCADE,
    relation TEXT NOT NULL,   -- 'links_to', 'implements', 'tagged_as'
    epistemic_status TEXT NOT NULL DEFAULT 'EXTRACTED', -- 'EXTRACTED', 'INFERRED'
    weight REAL NOT NULL DEFAULT 1.0,
    PRIMARY KEY (source_id, target_id, relation)
);
CREATE INDEX IF NOT EXISTS idx_edges_target ON graph_edges(target_id);

-- Event Log (ADR-043): substrato durável do event_runtime
-- sequence monotônico + event_id único garantem ordem causal e idempotência de retry.
CREATE TABLE IF NOT EXISTS event_log (
    sequence INTEGER PRIMARY KEY AUTOINCREMENT,
    event_id TEXT UNIQUE NOT NULL,
    schema_version INTEGER NOT NULL DEFAULT 1,
    event_type TEXT NOT NULL,
    aggregate_id TEXT NOT NULL,
    revision INTEGER,
    payload BLOB NOT NULL,
    headers BLOB NOT NULL,
    created_at TEXT NOT NULL,
    acked_at TEXT
);
CREATE INDEX IF NOT EXISTS idx_event_log_aggregate ON event_log(aggregate_id);
CREATE INDEX IF NOT EXISTS idx_event_log_unacked ON event_log(sequence) WHERE acked_at IS NULL;

-- Cursor per-subscriber: ponto de retomada crash-safe de cada projeção/dispatcher.
CREATE TABLE IF NOT EXISTS projection_cursor (
    projection_name TEXT PRIMARY KEY,
    last_sequence INTEGER NOT NULL,
    updated_at TEXT NOT NULL
);

-- Code AST (ADR-047, FallbackSchema): mesmas tabelas code_* — DDL portável.
CREATE TABLE IF NOT EXISTS code_files (
    id INTEGER PRIMARY KEY,
    repository TEXT NOT NULL DEFAULT 'default',
    path TEXT NOT NULL UNIQUE,
    language TEXT NOT NULL,
    size_bytes INTEGER NOT NULL,
    content_hash TEXT NOT NULL,
    ast_hash TEXT,
    indexed_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS code_files_language_idx ON code_files(language);
CREATE INDEX IF NOT EXISTS code_files_content_hash_idx ON code_files(content_hash);

CREATE TABLE IF NOT EXISTS code_symbols (
    id INTEGER PRIMARY KEY,
    repository TEXT NOT NULL DEFAULT 'default',
    file_id INTEGER NOT NULL REFERENCES code_files(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    name TEXT NOT NULL,
    qualified_name TEXT,
    signature TEXT,
    start_line INTEGER NOT NULL,
    end_line INTEGER NOT NULL,
    start_col INTEGER,
    end_col INTEGER,
    doc_comment TEXT,
    parent_symbol_id INTEGER REFERENCES code_symbols(id) ON DELETE SET NULL,
    UNIQUE(file_id, kind, qualified_name, start_line)
);
CREATE INDEX IF NOT EXISTS code_symbols_kind_name_idx ON code_symbols(kind, name);
CREATE INDEX IF NOT EXISTS code_symbols_qualified_name_idx ON code_symbols(qualified_name);
CREATE INDEX IF NOT EXISTS code_symbols_file_id_idx ON code_symbols(file_id);

CREATE TABLE IF NOT EXISTS code_edges (
    id INTEGER PRIMARY KEY,
    repository TEXT NOT NULL DEFAULT 'default',
    src_symbol_id INTEGER NOT NULL REFERENCES code_symbols(id) ON DELETE CASCADE,
    dst_symbol_id INTEGER NOT NULL REFERENCES code_symbols(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    file_id INTEGER NOT NULL REFERENCES code_files(id) ON DELETE CASCADE,
    start_line INTEGER NOT NULL,
    end_line INTEGER NOT NULL,
    confidence REAL NOT NULL DEFAULT 1.0,
    epistemic_status TEXT NOT NULL DEFAULT 'EXTRACTED',
    UNIQUE(src_symbol_id, dst_symbol_id, kind)
);
CREATE INDEX IF NOT EXISTS code_graph_kind_idx ON code_edges(kind);
CREATE INDEX IF NOT EXISTS code_graph_src_idx ON code_edges(src_symbol_id);
CREATE INDEX IF NOT EXISTS code_graph_dst_idx ON code_edges(dst_symbol_id);

CREATE TABLE IF NOT EXISTS code_edges_uncertain (
    id INTEGER PRIMARY KEY,
    repository TEXT NOT NULL DEFAULT 'default',
    src_symbol_id INTEGER NOT NULL REFERENCES code_symbols(id) ON DELETE CASCADE,
    dst_candidate_name TEXT NOT NULL,
    kind TEXT NOT NULL,
    confidence REAL NOT NULL,
    reason TEXT,
    file_id INTEGER NOT NULL REFERENCES code_files(id) ON DELETE CASCADE,
    start_line INTEGER NOT NULL,
    UNIQUE(src_symbol_id, dst_candidate_name, kind)
);
CREATE INDEX IF NOT EXISTS code_edges_uncertain_src_idx ON code_edges_uncertain(src_symbol_id);
CREATE INDEX IF NOT EXISTS code_edges_uncertain_conf_idx ON code_edges_uncertain(confidence);

-- Tags literais do documento (ADR-055): a tag existe mesmo quando nao casa
-- com nenhum documento, e a identidade da linha e (document_id, tag_key).
CREATE TABLE IF NOT EXISTS document_tags (
    document_id    TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    tag           TEXT NOT NULL,
    tag_key       TEXT NOT NULL,
    resolved_doc_id TEXT,
    created_at    INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (document_id, tag_key)
);
CREATE INDEX IF NOT EXISTS idx_document_tags_key ON document_tags(tag_key);
CREATE INDEX IF NOT EXISTS idx_document_tags_document ON document_tags(document_id);

-- Propriedades estruturadas de frontmatter YAML (ADR-056)
CREATE TABLE IF NOT EXISTS document_properties (
    document_id TEXT NOT NULL REFERENCES documents(id) ON DELETE CASCADE,
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    value_type TEXT NOT NULL DEFAULT 'string',
    PRIMARY KEY (document_id, key)
);
CREATE INDEX IF NOT EXISTS idx_document_properties_key ON document_properties(key);

-- Propostas de alteração de Markdown pelo MCP (ADR-069, ADR-073)
CREATE TABLE IF NOT EXISTS note_proposals (
    id TEXT PRIMARY KEY,
    repository TEXT NOT NULL,
    target_files TEXT NOT NULL,
    operation TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    heading TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'pending_review',
    created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_note_proposals_repo_created ON note_proposals(repository, created_at);

-- Estado e configuração do assistente Cortex (ADR-073)
CREATE TABLE IF NOT EXISTS cortex_config (
    id TEXT PRIMARY KEY DEFAULT 'default',
    autonomy TEXT NOT NULL DEFAULT 'confirmation',
    playwright_enabled INTEGER NOT NULL DEFAULT 0,
    llm_provider TEXT NOT NULL DEFAULT '',
    llm_base_url TEXT NOT NULL DEFAULT '',
    llm_model TEXT NOT NULL DEFAULT '',
    llm_api_key TEXT NOT NULL DEFAULT '',
    allowed_domains TEXT NOT NULL DEFAULT '[]',
    blocked_domains TEXT NOT NULL DEFAULT '[]',
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS cortex_sessions (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    domain TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    archived INTEGER NOT NULL DEFAULT 0,
    messages_json TEXT NOT NULL DEFAULT '[]',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cortex_sessions_updated ON cortex_sessions(updated_at);

CREATE TABLE IF NOT EXISTS cortex_tasks (
    id TEXT PRIMARY KEY,
    session_id TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL,
    status TEXT NOT NULL,
    steps_json TEXT NOT NULL DEFAULT '[]',
    current_step INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cortex_tasks_session ON cortex_tasks(session_id, created_at);

CREATE TABLE IF NOT EXISTS cortex_memory (
    id TEXT PRIMARY KEY,
    layer TEXT NOT NULL,
    key TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    domain TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cortex_memory_layer ON cortex_memory(layer, created_at);
`
