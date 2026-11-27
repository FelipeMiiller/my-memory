package store

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"

	"github.com/FelipeMiiller/my-memory/internal/graph"
	"github.com/FelipeMiiller/my-memory/internal/vaultfs"
)

// PostgresStore implementa a interface Store utilizando PostgreSQL e extensão pgvector
type PostgresStore struct {
	db *sql.DB
}

const PostgresSchema = `
CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS documents (
    id TEXT NOT NULL,
    repository TEXT NOT NULL,
    path TEXT NOT NULL,
    title TEXT,
    updated_at BIGINT NOT NULL,
    mtime BIGINT NOT NULL DEFAULT 0,
    size BIGINT NOT NULL DEFAULT 0,
    content_hash TEXT,
    embed_epoch TEXT,
    abstract TEXT,
    category TEXT DEFAULT 'resource',
    PRIMARY KEY (repository, id)
);
ALTER TABLE documents ADD COLUMN IF NOT EXISTS content_hash TEXT;
ALTER TABLE documents ADD COLUMN IF NOT EXISTS abstract TEXT;
ALTER TABLE documents ADD COLUMN IF NOT EXISTS category TEXT DEFAULT 'resource';
ALTER TABLE documents ADD COLUMN IF NOT EXISTS embed_epoch TEXT;
ALTER TABLE documents ADD COLUMN IF NOT EXISTS mtime BIGINT NOT NULL DEFAULT 0;
ALTER TABLE documents ADD COLUMN IF NOT EXISTS size BIGINT NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS chunks (
    id TEXT NOT NULL,
    repository TEXT NOT NULL,
    document_id TEXT NOT NULL,
    chunk_index INT NOT NULL,
    content TEXT NOT NULL,
    embedding vector(384),
    PRIMARY KEY (repository, id),
    FOREIGN KEY (repository, document_id) REFERENCES documents(repository, id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS graph_nodes (
    id TEXT NOT NULL,
    repository TEXT NOT NULL,
    type TEXT NOT NULL,
    name TEXT NOT NULL,
    PRIMARY KEY (repository, id)
);

CREATE TABLE IF NOT EXISTS graph_edges (
    source_id TEXT NOT NULL,
    target_id TEXT NOT NULL,
    repository TEXT NOT NULL,
    relation TEXT NOT NULL,
    epistemic_status TEXT NOT NULL DEFAULT 'EXTRACTED',
    weight REAL NOT NULL DEFAULT 1.0,
    PRIMARY KEY (repository, source_id, target_id, relation),
    FOREIGN KEY (repository, source_id) REFERENCES graph_nodes(repository, id) ON DELETE CASCADE
);
ALTER TABLE graph_edges ADD COLUMN IF NOT EXISTS epistemic_status TEXT NOT NULL DEFAULT 'EXTRACTED';
ALTER TABLE graph_edges ADD COLUMN IF NOT EXISTS weight REAL NOT NULL DEFAULT 1.0;

CREATE INDEX IF NOT EXISTS idx_graph_edges_target ON graph_edges(repository, target_id);
CREATE INDEX IF NOT EXISTS idx_graph_edges_relation ON graph_edges(repository, relation);
CREATE INDEX IF NOT EXISTS idx_chunks_fts ON chunks USING gin(to_tsvector('simple', content));

-- Tags literais do documento (ADR-055): a identidade do documento no postgres
-- e (repository, id), entao repository entra na primary key.
CREATE TABLE IF NOT EXISTS document_tags (
    repository    TEXT NOT NULL,
    document_id   TEXT NOT NULL,
    tag           TEXT NOT NULL,
    tag_key       TEXT NOT NULL,
    resolved_doc_id TEXT,
    created_at    BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (repository, document_id, tag_key)
);
CREATE INDEX IF NOT EXISTS idx_document_tags_key ON document_tags(repository, tag_key);
CREATE INDEX IF NOT EXISTS idx_document_tags_document ON document_tags(repository, document_id);

-- Propriedades estruturadas de frontmatter YAML (ADR-056)
CREATE TABLE IF NOT EXISTS document_properties (
    repository TEXT NOT NULL,
    document_id TEXT NOT NULL,
    key TEXT NOT NULL,
    value TEXT NOT NULL,
    value_type TEXT NOT NULL DEFAULT 'string',
    PRIMARY KEY (repository, document_id, key)
);
CREATE INDEX IF NOT EXISTS idx_document_properties_key ON document_properties(repository, key);

-- Code AST (ADR-047, ADR-061): o code graph mora no mesmo engine do resto.
-- Sem estas tabelas o code pipeline escrevia num SQLite local que nada
-- consultava (CG-05).
CREATE TABLE IF NOT EXISTS code_files (
    id BIGSERIAL PRIMARY KEY,
    repository TEXT NOT NULL DEFAULT 'default',
    path TEXT NOT NULL,
    language TEXT NOT NULL,
    size_bytes BIGINT NOT NULL,
    content_hash TEXT NOT NULL,
    ast_hash TEXT,
    indexed_at BIGINT NOT NULL
);
ALTER TABLE code_files ADD COLUMN IF NOT EXISTS repository TEXT NOT NULL DEFAULT 'default';
ALTER TABLE code_files DROP CONSTRAINT IF EXISTS code_files_path_key;
CREATE UNIQUE INDEX IF NOT EXISTS idx_code_files_repository_path ON code_files(repository, path);
CREATE INDEX IF NOT EXISTS idx_code_files_language ON code_files(language);
CREATE INDEX IF NOT EXISTS idx_code_files_content_hash ON code_files(content_hash);

CREATE TABLE IF NOT EXISTS code_symbols (
    id BIGSERIAL PRIMARY KEY,
    repository TEXT NOT NULL DEFAULT 'default',
    file_id BIGINT NOT NULL REFERENCES code_files(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    name TEXT NOT NULL,
    qualified_name TEXT,
    signature TEXT,
    start_line INTEGER NOT NULL,
    end_line INTEGER NOT NULL,
    start_col INTEGER,
    end_col INTEGER,
    doc_comment TEXT,
    parent_symbol_id BIGINT REFERENCES code_symbols(id) ON DELETE SET NULL,
    UNIQUE (file_id, kind, qualified_name, start_line)
);
ALTER TABLE code_symbols ADD COLUMN IF NOT EXISTS repository TEXT NOT NULL DEFAULT 'default';
CREATE INDEX IF NOT EXISTS idx_code_symbols_kind_name ON code_symbols(kind, name);
CREATE INDEX IF NOT EXISTS idx_code_symbols_qualified_name ON code_symbols(qualified_name);
CREATE INDEX IF NOT EXISTS idx_code_symbols_file_id ON code_symbols(file_id);

CREATE TABLE IF NOT EXISTS code_edges (
    id BIGSERIAL PRIMARY KEY,
    repository TEXT NOT NULL DEFAULT 'default',
    src_symbol_id BIGINT NOT NULL REFERENCES code_symbols(id) ON DELETE CASCADE,
    dst_symbol_id BIGINT NOT NULL REFERENCES code_symbols(id) ON DELETE CASCADE,
    kind TEXT NOT NULL,
    file_id BIGINT NOT NULL REFERENCES code_files(id) ON DELETE CASCADE,
    start_line INTEGER NOT NULL,
    end_line INTEGER NOT NULL,
    confidence REAL NOT NULL DEFAULT 1.0,
    UNIQUE (src_symbol_id, dst_symbol_id, kind)
);
ALTER TABLE code_edges ADD COLUMN IF NOT EXISTS repository TEXT NOT NULL DEFAULT 'default';
CREATE INDEX IF NOT EXISTS idx_code_edges_kind ON code_edges(kind);
CREATE INDEX IF NOT EXISTS idx_code_edges_src ON code_edges(src_symbol_id);
CREATE INDEX IF NOT EXISTS idx_code_edges_dst ON code_edges(dst_symbol_id);

CREATE TABLE IF NOT EXISTS code_edges_uncertain (
    id BIGSERIAL PRIMARY KEY,
    repository TEXT NOT NULL DEFAULT 'default',
    src_symbol_id BIGINT NOT NULL REFERENCES code_symbols(id) ON DELETE CASCADE,
    dst_candidate_name TEXT NOT NULL,
    kind TEXT NOT NULL,
    confidence REAL NOT NULL,
    reason TEXT,
    file_id BIGINT NOT NULL REFERENCES code_files(id) ON DELETE CASCADE,
    start_line INTEGER NOT NULL,
    UNIQUE (src_symbol_id, dst_candidate_name, kind)
);
ALTER TABLE code_edges_uncertain ADD COLUMN IF NOT EXISTS repository TEXT NOT NULL DEFAULT 'default';
CREATE INDEX IF NOT EXISTS idx_code_edges_uncertain_src ON code_edges_uncertain(src_symbol_id);
CREATE INDEX IF NOT EXISTS idx_code_edges_uncertain_conf ON code_edges_uncertain(confidence);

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
ALTER TABLE note_proposals ADD COLUMN IF NOT EXISTS target_files TEXT NOT NULL DEFAULT '[]';
ALTER TABLE note_proposals ADD COLUMN IF NOT EXISTS heading TEXT NOT NULL DEFAULT '';
ALTER TABLE note_proposals ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'pending_review';
CREATE INDEX IF NOT EXISTS idx_note_proposals_repo_created ON note_proposals(repository, created_at);

-- Estado e configuração do assistente Cortex (ADR-073)
CREATE TABLE IF NOT EXISTS cortex_config (
    id TEXT PRIMARY KEY DEFAULT 'default',
    autonomy TEXT NOT NULL DEFAULT 'confirmation',
    playwright_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    llm_provider TEXT NOT NULL DEFAULT '',
    llm_base_url TEXT NOT NULL DEFAULT '',
    llm_model TEXT NOT NULL DEFAULT '',
    llm_api_key TEXT NOT NULL DEFAULT '',
    allowed_domains TEXT NOT NULL DEFAULT '[]',
    blocked_domains TEXT NOT NULL DEFAULT '[]',
    updated_at TEXT NOT NULL
);
ALTER TABLE cortex_config ADD COLUMN IF NOT EXISTS autonomy TEXT NOT NULL DEFAULT 'confirmation';
ALTER TABLE cortex_config ADD COLUMN IF NOT EXISTS playwright_enabled BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE cortex_config ADD COLUMN IF NOT EXISTS llm_provider TEXT NOT NULL DEFAULT '';
ALTER TABLE cortex_config ADD COLUMN IF NOT EXISTS llm_base_url TEXT NOT NULL DEFAULT '';
ALTER TABLE cortex_config ADD COLUMN IF NOT EXISTS llm_model TEXT NOT NULL DEFAULT '';
ALTER TABLE cortex_config ADD COLUMN IF NOT EXISTS llm_api_key TEXT NOT NULL DEFAULT '';
ALTER TABLE cortex_config ADD COLUMN IF NOT EXISTS allowed_domains TEXT NOT NULL DEFAULT '[]';
ALTER TABLE cortex_config ADD COLUMN IF NOT EXISTS blocked_domains TEXT NOT NULL DEFAULT '[]';
ALTER TABLE cortex_config ADD COLUMN IF NOT EXISTS updated_at TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS cortex_sessions (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    domain TEXT NOT NULL DEFAULT '',
    url TEXT NOT NULL DEFAULT '',
    archived BOOLEAN NOT NULL DEFAULT FALSE,
    messages_json TEXT NOT NULL DEFAULT '[]',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
ALTER TABLE cortex_sessions ADD COLUMN IF NOT EXISTS domain TEXT NOT NULL DEFAULT '';
ALTER TABLE cortex_sessions ADD COLUMN IF NOT EXISTS url TEXT NOT NULL DEFAULT '';
ALTER TABLE cortex_sessions ADD COLUMN IF NOT EXISTS archived BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE cortex_sessions ADD COLUMN IF NOT EXISTS messages_json TEXT NOT NULL DEFAULT '[]';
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

var _ Store = (*PostgresStore)(nil)

// NewPostgresStore conecta e inicializa o schema do PostgreSQL
func NewPostgresStore(connStr string) (*PostgresStore, error) {
	masked := sanitizePostgresURL(connStr)
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir conexao postgres (url=%s): %w", masked, err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("erro ao conectar no postgres (url=%s): %w", masked, err)
	}

	if _, err := db.Exec(PostgresSchema); err != nil {
		return nil, fmt.Errorf("erro ao aplicar schema postgres (url=%s): %w", masked, err)
	}

	return &PostgresStore{db: db}, nil
}

// FormatVector converte slice de float32 no formato textual aceito pelo pgvector "[x,y,z]"
func FormatVector(vec []float32) string {
	var sb strings.Builder
	sb.WriteString("[")
	for i, v := range vec {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(strconv.FormatFloat(float64(v), 'f', -1, 32))
	}
	sb.WriteString("]")
	return sb.String()
}

func (s *PostgresStore) InsertDocumentWithMeta(ctx context.Context, repo, id, path, title string, updatedAt int64, contentHash, embedEpoch, abstract, category string, mtime, size int64) error {
	if repo == "" {
		repo = "default"
	}
	if category == "" {
		category = "resource"
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO documents (id, repository, path, title, updated_at, mtime, size, content_hash, embed_epoch, abstract, category)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (repository, id) DO UPDATE SET
			title = EXCLUDED.title,
			path = EXCLUDED.path,
			updated_at = EXCLUDED.updated_at,
			mtime = EXCLUDED.mtime,
			size = EXCLUDED.size,
			content_hash = EXCLUDED.content_hash,
			embed_epoch = EXCLUDED.embed_epoch,
			abstract = EXCLUDED.abstract,
			category = EXCLUDED.category
	`, id, repo, path, title, updatedAt, mtime, size, contentHash, embedEpoch, abstract, category)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO graph_nodes (id, repository, type, name)
		VALUES ($1, $2, 'note', $3)
		ON CONFLICT (repository, id) DO UPDATE SET
			name = EXCLUDED.name
	`, id, repo, title)
	return err
}

func (s *PostgresStore) InsertDocument(ctx context.Context, repo, id, path, title string, updatedAt int64, contentHash string) error {
	return s.InsertDocumentWithMeta(ctx, repo, id, path, title, updatedAt, contentHash, "", "", "resource", 0, 0)
}

// GetDocumentIndexState devolve o par que decide se o cache incremental vale:
// o hash do conteúdo e o epoch de embedding armazenados ("" quando ausentes).
//
// Só pular a reindexação quando **os dois** batem. Hash igual com epoch
// diferente significa que o arquivo não mudou mas o que produziu o vetor mudou
// — os vetores guardados não servem mais.
func (s *PostgresStore) GetDocumentIndexState(ctx context.Context, repo, id string) (contentHash, embedEpoch string, err error) {
	if repo == "" {
		repo = "default"
	}

	var h, e sql.NullString
	err = s.db.QueryRowContext(ctx, `
		SELECT content_hash, embed_epoch FROM documents
		WHERE repository = $1 AND id = $2
	`, repo, id).Scan(&h, &e)
	if err == sql.ErrNoRows {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	return h.String, e.String, nil
}

func (s *PostgresStore) GetDocumentHash(ctx context.Context, repo, id string) (string, error) {
	hash, _, err := s.GetDocumentIndexState(ctx, repo, id)
	return hash, err
}

func (s *PostgresStore) DeleteDocumentData(ctx context.Context, repo, id string) error {
	if repo == "" {
		repo = "default"
	}

	_, err := s.db.ExecContext(ctx, `
		DELETE FROM chunks WHERE repository = $1 AND document_id = $2
	`, repo, id)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, `
		DELETE FROM graph_edges WHERE repository = $1 AND source_id = $2
	`, repo, id)
	return err
}

func (s *PostgresStore) PruneDeletedDocuments(ctx context.Context, repo, rootDir string, activeDocIDs []string) ([]string, error) {
	if repo == "" {
		repo = "default"
	}

	active := buildActiveSetWithRoot(rootDir, activeDocIDs)

	candidates, err := s.selectPrunableDocuments(ctx, repo, rootDir, active)
	if err != nil {
		return nil, err
	}

	pruned := make([]string, 0, len(candidates))
	for _, ref := range candidates {
		if err := s.deleteDocumentRows(ctx, repo, ref.ID); err != nil {
			continue
		}
		pruned = append(pruned, ref.ID)
	}

	return pruned, nil
}

func (s *PostgresStore) InsertChunk(ctx context.Context, repo, chunkID, docID, content string, index int, vec []float32) error {
	if repo == "" {
		repo = "default"
	}

	// Sem vetor real, o embedding é NULL — nunca um vetor zero.
	//
	// O vetor zero é o defeito da ISSUE-040: numa coluna vector(384) ele é
	// indistinguível de um vetor de verdade para quem só olha se "existe
	// embedding", e o doctor procura justamente `embedding IS NULL` para
	// dizer que o chunk está dessincronizado.
	//
	// O cast `$6::vector` rejeita '[]' ("expected 384 dimensions, not 0"),
	// então a ausência precisa chegar como NULL — e não como string vazia.
	var vecValue any
	if len(vec) > 0 {
		vecValue = FormatVector(vec)
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO chunks (id, repository, document_id, chunk_index, content, embedding)
		VALUES ($1, $2, $3, $4, $5, $6::vector)
		ON CONFLICT (repository, id) DO UPDATE SET
			content = EXCLUDED.content,
			embedding = EXCLUDED.embedding
	`, chunkID, repo, docID, index, content, vecValue)
	return err
}

func (s *PostgresStore) InsertEdgeWithProps(ctx context.Context, repo, sourceID, targetID, relation, epistemicStatus string, weight float64) error {
	if repo == "" {
		repo = "default"
	}
	if epistemicStatus == "" {
		epistemicStatus = "EXTRACTED"
	}
	if weight <= 0 {
		weight = 1.0
	}

	// Garante que nós de origem e destino existam para satisfazer integridade referencial.
	//
	// ADR-066: o nó de um documento carrega o título como rótulo (o id é a
	// chave); o nó de um alvo que não é documento carrega o próprio texto.
	upsertGraphNode(ctx, s.db, repo, sourceID)
	upsertGraphNode(ctx, s.db, repo, targetID)

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO graph_edges (source_id, target_id, repository, relation, epistemic_status, weight)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (repository, source_id, target_id, relation) DO UPDATE SET
			epistemic_status = EXCLUDED.epistemic_status,
			weight = EXCLUDED.weight
	`, sourceID, targetID, repo, relation, epistemicStatus, weight)
	return err
}

// upsertGraphNode garante que o nó exista e carregue o rótulo certo.
//
// ADR-066: a identidade do nó é o `documents.id` e o `documents.title` é o
// RÓTULO. O nó de um alvo que não é documento — o texto do wikilink que não
// resolve — é criado com o próprio texto como nome: o `mem doctor` continua
// enxergando o link rompido (ADR-063).
//
// O `ON CONFLICT` só renomeia o nó quando o id É de um documento do
// repositório: um nó de código (`code_symbol`) preserva o nome que tem.
func upsertGraphNode(ctx context.Context, db *sql.DB, repo, id string) {
	_, _ = db.ExecContext(ctx, `
		INSERT INTO graph_nodes (id, repository, type, name)
		VALUES ($1, $2, 'note', COALESCE((SELECT title FROM documents WHERE repository = $2 AND id = $1 AND title <> ''), $1))
		ON CONFLICT (repository, id) DO UPDATE SET name = EXCLUDED.name
		WHERE EXISTS (SELECT 1 FROM documents WHERE repository = $2 AND id = $1 AND title <> '')
	`, id, repo)
}

func (s *PostgresStore) InsertEdge(ctx context.Context, repo, sourceID, targetID, relation string) error {
	return s.InsertEdgeWithProps(ctx, repo, sourceID, targetID, relation, "EXTRACTED", 1.0)
}

func (s *PostgresStore) ListDocumentTitles(ctx context.Context, repo string) ([]string, error) {
	if repo == "" {
		repo = "default"
	}
	rows, err := s.db.QueryContext(ctx, "SELECT COALESCE(title, id) FROM documents WHERE ($1 = '' OR repository = $1)", repo)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar títulos de documentos: %w", err)
	}
	defer rows.Close()

	var titles []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, fmt.Errorf("erro ao escanear título: %w", err)
		}
		if t != "" {
			titles = append(titles, t)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar títulos: %w", err)
	}
	return titles, nil
}

func (s *PostgresStore) GetGodNodes(ctx context.Context, repo string, limit int) ([]GodNode, error) {
	if limit <= 0 {
		limit = 10
	}

	query := `
		WITH degrees AS (
			SELECT source_id AS node_id, 0 AS in_cnt, 1 AS out_cnt FROM graph_edges WHERE ($1 = '' OR repository = $1)
			UNION ALL
			SELECT target_id AS node_id, 1 AS in_cnt, 0 AS out_cnt FROM graph_edges WHERE ($1 = '' OR repository = $1)
		)
		SELECT d.node_id, COALESCE(n.name, d.node_id) AS name,
		       SUM(d.in_cnt) AS in_degree,
		       SUM(d.out_cnt) AS out_degree,
		       COUNT(*) AS total_degree
		FROM degrees d
		LEFT JOIN graph_nodes n ON n.id = d.node_id AND ($1 = '' OR n.repository = $1)
		GROUP BY d.node_id, n.name
		ORDER BY total_degree DESC, in_degree DESC
		LIMIT $2;
	`

	rows, err := s.db.QueryContext(ctx, query, repo, limit)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar god nodes postgres: %w", err)
	}
	defer rows.Close()

	var hubs []GodNode
	for rows.Next() {
		var h GodNode
		if err := rows.Scan(&h.ID, &h.Name, &h.InDegree, &h.OutDegree, &h.TotalDegree); err != nil {
			return nil, err
		}
		hubs = append(hubs, h)
	}
	return hubs, nil
}

// ComputePageRank calcula a autoridade dos nós no grafo PostgreSQL utilizando o algoritmo PageRank ponderado
func (s *PostgresStore) ComputePageRank(ctx context.Context, repo string, damping float64, maxIter int) ([]PageRankNode, error) {
	if damping <= 0 || damping >= 1.0 {
		damping = graph.DefaultDamping
	}
	if maxIter <= 0 {
		maxIter = graph.DefaultMaxIter
	}

	// 1. Carregar documentos e nós do grafo mapeando ID -> Nome
	nameMap := make(map[string]string)
	docRows, err := s.db.QueryContext(ctx, "SELECT id, title FROM documents WHERE ($1 = '' OR repository = $1)", repo)
	if err == nil {
		defer docRows.Close()
		for docRows.Next() {
			var id, title string
			if err := docRows.Scan(&id, &title); err == nil {
				nameMap[id] = title
			}
		}
	}

	nodeRows, err := s.db.QueryContext(ctx, "SELECT id, name FROM graph_nodes WHERE ($1 = '' OR repository = $1)", repo)
	if err == nil {
		defer nodeRows.Close()
		for nodeRows.Next() {
			var id, name string
			if err := nodeRows.Scan(&id, &name); err == nil {
				if _, exists := nameMap[id]; !exists || nameMap[id] == "" {
					nameMap[id] = name
				}
			}
		}
	}

	// 2. Carregar arestas e contabilizar graus
	inDegrees := make(map[string]int)
	outDegrees := make(map[string]int)
	nodesSet := make(map[string]bool)

	for id := range nameMap {
		nodesSet[id] = true
	}

	edgeQuery := `SELECT source_id, target_id, COALESCE(epistemic_status, 'EXTRACTED'), COALESCE(weight, 1.0) 
                  FROM graph_edges 
                  WHERE ($1 = '' OR repository = $1)`
	edgeRows, err := s.db.QueryContext(ctx, edgeQuery, repo)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar arestas para pagerank postgres: %w", err)
	}
	defer edgeRows.Close()

	var edges []graph.WeightedEdge
	for edgeRows.Next() {
		var src, tgt, edgeType string
		var weight float64
		if err := edgeRows.Scan(&src, &tgt, &edgeType, &weight); err != nil {
			return nil, err
		}
		nodesSet[src] = true
		nodesSet[tgt] = true
		outDegrees[src]++
		inDegrees[tgt]++
		edges = append(edges, graph.WeightedEdge{
			Source: src,
			Target: tgt,
			Type:   edgeType,
			Weight: weight,
		})
	}

	var allNodes []string
	for n := range nodesSet {
		allNodes = append(allNodes, n)
	}

	if len(allNodes) == 0 {
		return []PageRankNode{}, nil
	}

	// 3. Executar o algoritmo de PageRank
	scores := graph.ComputePageRank(allNodes, edges, graph.PageRankOptions{
		DampingFactor: damping,
		MaxIterations: maxIter,
		Tolerance:     1e-6,
	})

	// 4. Montar slice de PageRankNode e ordenar descendentemente
	results := make([]PageRankNode, 0, len(scores))
	for nodeID, score := range scores {
		name := nameMap[nodeID]
		if name == "" {
			name = nodeID
		}
		results = append(results, PageRankNode{
			ID:        nodeID,
			Name:      name,
			Score:     score,
			InDegree:  inDegrees[nodeID],
			OutDegree: outDegrees[nodeID],
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		return results[i].InDegree > results[j].InDegree
	})

	for i := range results {
		results[i].Rank = i + 1
	}

	return results, nil
}

func (s *PostgresStore) SearchKNN(ctx context.Context, repo string, queryVec []float32, limit int) ([]SearchResult, error) {
	return s.SearchKNNWithOptions(ctx, repo, queryVec, limit, SearchOptions{Level: "l1"})
}

func (s *PostgresStore) SearchKNNWithOptions(ctx context.Context, repo string, queryVec []float32, limit int, searchOpts SearchOptions) ([]SearchResult, error) {
	// O chunk sem vetor real não sai da busca. O vetor zero (o defeito da
	// ISSUE-040) preenche a coluna, então ele entraria no resultado como
	// qualquer outro — e a distância de cosseno de um vetor zero é
	// indefinida: o hit sai sem ordem confiável e com aparência de acerto.
	//
	// `embedding IS NOT NULL` tira o ausente; `(embedding <#> embedding) <> 0`
	// tira o vetor zero, porque o pgvector dá o produto interno negativo e
	// `v <#> v = -||v||²`, que vale zero só quando o vetor É o vetor zero.
	vecStr := FormatVector(queryVec)
	cat := strings.TrimSpace(searchOpts.Category)
	tag := strings.TrimSpace(searchOpts.Tag)
	// O padrão casa as descendentes da tag (`inbox` → `inbox/to-read`). O
	// escape é obrigatório: `_` e `%` são curingas do LIKE e a tag pode
	// conter `_` (o formato do Obsidian permite).
	tagPattern := ""
	if tag != "" {
		tagPattern = EscapeLikePattern(tag) + "/%"
	}

	query := `
		SELECT c.id, c.document_id, c.repository, c.content, (c.embedding <=> $1::vector) AS distance,
		       COALESCE(d.updated_at, 0), COALESCE(d.mtime, 0),
		       COALESCE(d.abstract, ''), COALESCE(d.category, 'resource')
		FROM chunks c
		LEFT JOIN documents d ON d.id = c.document_id AND d.repository = c.repository
		WHERE ($2 = '' OR c.repository = $2)
		  AND c.embedding IS NOT NULL
		  AND (c.embedding <#> c.embedding) <> 0
		  AND ($3 = '' OR LOWER(d.category) = LOWER($3))
		  AND ($4 = '' OR EXISTS (
		      SELECT 1 FROM document_tags dt
		      WHERE dt.document_id = d.id AND dt.repository = c.repository
		        AND (dt.tag_key = $5 OR dt.tag_key LIKE $6 ESCAPE '\')
		  ))
		ORDER BY c.embedding <=> $1::vector
		LIMIT $7
	`

	rows, err := s.db.QueryContext(ctx, query, vecStr, repo, cat, tag, tag, tagPattern, limit)
	if err != nil {
		return nil, fmt.Errorf("erro na busca vetorial postgres: %w", err)
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		if err := rows.Scan(&r.ChunkID, &r.DocumentID, &r.Repository, &r.Content, &r.Distance, &r.UpdatedAt, &r.MTime, &r.Abstract, &r.Category); err != nil {
			rows.Close()
			return nil, err
		}
		results = append(results, r)
	}
	rows.Close()

	s.populateSearchNeighbors(ctx, repo, results)
	return results, nil
}

// populateSearchNeighbors busca em lote (1 query única) os vizinhos de 1 salto dos documentos retornados.
func (s *PostgresStore) populateSearchNeighbors(ctx context.Context, repo string, results []SearchResult) {
	if len(results) == 0 {
		return
	}
	docSet := make(map[string]bool, len(results))
	docIDs := make([]string, 0, len(results))
	for _, r := range results {
		if r.DocumentID != "" && !docSet[r.DocumentID] {
			docSet[r.DocumentID] = true
			docIDs = append(docIDs, r.DocumentID)
		}
	}
	if len(docIDs) == 0 {
		return
	}

	args := make([]any, 0, len(docIDs)+1)
	args = append(args, repo)
	placeholders := make([]string, len(docIDs))
	for i, id := range docIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+2)
		args = append(args, id)
	}

	q := fmt.Sprintf(`
		SELECT DISTINCT source_id, target_id
		FROM graph_edges
		WHERE ($1 = '' OR repository = $1)
		  AND source_id IN (%s)
		  AND target_id NOT LIKE 'code:%%'
		ORDER BY source_id, target_id
	`, strings.Join(placeholders, ", "))

	nRows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return
	}
	defer nRows.Close()

	neighborsMap := make(map[string][]string, len(docIDs))
	for nRows.Next() {
		var src, dst string
		if scanErr := nRows.Scan(&src, &dst); scanErr == nil {
			neighborsMap[src] = append(neighborsMap[src], dst)
		}
	}
	for i := range results {
		if nb, ok := neighborsMap[results[i].DocumentID]; ok {
			results[i].Neighbors = nb
		}
	}
}

func (s *PostgresStore) GetNodeNeighbors(ctx context.Context, repo string, nodeID string, maxDepth int) ([]string, error) {
	cteQuery := `
		WITH RECURSIVE traversal AS (
			SELECT target_id, 1 AS depth
			FROM graph_edges
			WHERE source_id = $1 AND ($2 = '' OR repository = $2)
			
			UNION
			
			SELECT e.target_id, t.depth + 1
			FROM graph_edges e
			JOIN traversal t ON e.source_id = t.target_id
			WHERE t.depth < $3 AND ($2 = '' OR e.repository = $2)
		)
		SELECT DISTINCT target_id FROM traversal;
	`

	rows, err := s.db.QueryContext(ctx, cteQuery, nodeID, repo, maxDepth)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var neighbors []string
	for rows.Next() {
		var target string
		if err := rows.Scan(&target); err == nil {
			neighbors = append(neighbors, target)
		}
	}
	return neighbors, nil
}

func (s *PostgresStore) SearchFTS(ctx context.Context, repo string, query string, limit int) ([]SearchResult, error) {
	return s.SearchFTSWithOptions(ctx, repo, query, limit, SearchOptions{Level: "l1"})
}

func (s *PostgresStore) SearchFTSWithOptions(ctx context.Context, repo string, query string, limit int, searchOpts SearchOptions) ([]SearchResult, error) {
	if strings.TrimSpace(query) == "" {
		return nil, nil
	}

	cat := strings.TrimSpace(searchOpts.Category)
	tag := strings.TrimSpace(searchOpts.Tag)
	// O padrão casa as descendentes da tag (`inbox` → `inbox/to-read`). O
	// escape é obrigatório: `_` e `%` são curingas do LIKE e a tag pode
	// conter `_` (o formato do Obsidian permite).
	tagPattern := ""
	if tag != "" {
		tagPattern = EscapeLikePattern(tag) + "/%"
	}
	q := `
		SELECT c.id, c.document_id, c.repository, c.content,
		       ts_rank(to_tsvector('simple', c.content), plainto_tsquery('simple', $1)) AS rank,
		       COALESCE(d.updated_at, 0), COALESCE(d.mtime, 0),
		       COALESCE(d.abstract, ''), COALESCE(d.category, 'resource')
		FROM chunks c
		LEFT JOIN documents d ON d.id = c.document_id AND d.repository = c.repository
		WHERE ($2 = '' OR c.repository = $2)
		  AND ($3 = '' OR LOWER(d.category) = LOWER($3))
		  AND ($4 = '' OR EXISTS (
		      SELECT 1 FROM document_tags dt
		      WHERE dt.document_id = d.id AND dt.repository = c.repository
		        AND (dt.tag_key = $5 OR dt.tag_key LIKE $6 ESCAPE '\')
		  ))
		  AND to_tsvector('simple', c.content) @@ plainto_tsquery('simple', $1)
		ORDER BY rank DESC
		LIMIT $7
	`

	rows, err := s.db.QueryContext(ctx, q, query, repo, cat, tag, tag, tagPattern, limit)
	if err != nil {
		return nil, fmt.Errorf("erro na busca textual postgres: %w", err)
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		var rank float64
		if err := rows.Scan(&r.ChunkID, &r.DocumentID, &r.Repository, &r.Content, &rank, &r.UpdatedAt, &r.MTime, &r.Abstract, &r.Category); err != nil {
			rows.Close()
			return nil, err
		}
		r.Distance = rank
		results = append(results, r)
	}
	rows.Close()

	s.populateSearchNeighbors(ctx, repo, results)
	return results, nil
}

func (s *PostgresStore) SearchHybridRRF(ctx context.Context, repo string, query string, queryVec []float32, limit int, k int) ([]SearchResult, error) {
	return s.SearchHybridWithOptions(ctx, repo, query, queryVec, limit, k, DefaultDecayOptions(), SearchOptions{Level: "l1"})
}

func (s *PostgresStore) SearchHybridRRFWithDecay(ctx context.Context, repo string, query string, queryVec []float32, limit int, k int, opts DecayOptions) ([]SearchResult, error) {
	return s.SearchHybridWithOptions(ctx, repo, query, queryVec, limit, k, opts, SearchOptions{Level: "l1"})
}

func (s *PostgresStore) SearchHybridWithOptions(ctx context.Context, repo string, query string, queryVec []float32, limit int, k int, opts DecayOptions, searchOpts SearchOptions) ([]SearchResult, error) {
	candidateLimit := limit * 2
	if candidateLimit < 10 {
		candidateLimit = 10
	}

	// 1. Busca textual via FTS
	var ftsResults []SearchResult
	if strings.TrimSpace(query) != "" {
		ftsResults, _ = s.SearchFTSWithOptions(ctx, repo, query, candidateLimit, searchOpts)
	}

	// 2. Busca vetorial via pgvector
	var vecResults []SearchResult
	if len(queryVec) > 0 {
		vecResults, _ = s.SearchKNNWithOptions(ctx, repo, queryVec, candidateLimit, searchOpts)
	}

	// 3. Expansão de vizinhos estruturais no grafo a partir das sementes mais relevantes
	seedDocs := make([]string, 0, 6)
	seedSeen := make(map[string]bool, 6)
	for _, r := range ftsResults {
		if len(seedDocs) >= 3 {
			break
		}
		if !seedSeen[r.DocumentID] {
			seedSeen[r.DocumentID] = true
			seedDocs = append(seedDocs, r.DocumentID)
		}
	}
	for _, r := range vecResults {
		if len(seedDocs) >= 6 {
			break
		}
		if !seedSeen[r.DocumentID] {
			seedSeen[r.DocumentID] = true
			seedDocs = append(seedDocs, r.DocumentID)
		}
	}

	neighborBySeed := make(map[string][]string, len(seedDocs))
	for _, r := range ftsResults {
		if len(r.Neighbors) > 0 {
			neighborBySeed[r.DocumentID] = r.Neighbors
		}
	}
	for _, r := range vecResults {
		if len(r.Neighbors) > 0 {
			neighborBySeed[r.DocumentID] = r.Neighbors
		}
	}

	neighborSet := make(map[string]bool)
	neighborDocs := make([]string, 0, 32)
	const maxGraphNeighborDocs = 60
	for _, seed := range seedDocs {
		neighbors, cached := neighborBySeed[seed]
		if !cached {
			var nErr error
			neighbors, nErr = s.GetNodeNeighbors(ctx, repo, seed, 1)
			if nErr != nil {
				continue
			}
		}
		for _, n := range neighbors {
			// Nós de código (`code:...`) moram em `code_symbols`, nunca em `chunks`.
			if n == "" || strings.HasPrefix(n, "code:") || neighborSet[n] {
				continue
			}
			neighborSet[n] = true
			neighborDocs = append(neighborDocs, n)
			if len(neighborDocs) >= maxGraphNeighborDocs {
				break
			}
		}
		if len(neighborDocs) >= maxGraphNeighborDocs {
			break
		}
	}

	var graphResults []SearchResult
	cat := strings.TrimSpace(searchOpts.Category)
	tag := strings.TrimSpace(searchOpts.Tag)
	// O padrão casa as descendentes da tag (`inbox` → `inbox/to-read`). O
	// escape é obrigatório: `_` e `%` são curingas do LIKE e a tag pode
	// conter `_` (o formato do Obsidian permite).
	tagPattern := ""
	if tag != "" {
		tagPattern = EscapeLikePattern(tag) + "/%"
	}
	if len(neighborDocs) > 0 {
		// Query única em lote (evita N+1 sobre TLS com nós de grafo / ponte AST).
		args := make([]any, 0, len(neighborDocs)+5)
		args = append(args, repo, cat, tag, tag, tagPattern)
		placeholders := make([]string, len(neighborDocs))
		for i, nID := range neighborDocs {
			placeholders[i] = fmt.Sprintf("$%d", 6+i)
			args = append(args, nID)
		}
		q := fmt.Sprintf(`
			SELECT c.id, c.document_id, c.repository, c.content, COALESCE(d.updated_at, 0), COALESCE(d.mtime, 0),
			       COALESCE(d.abstract, ''), COALESCE(d.category, 'resource')
			FROM (
				SELECT id, document_id, repository, content, chunk_index,
				       ROW_NUMBER() OVER (PARTITION BY repository, document_id ORDER BY chunk_index) AS rn
				FROM chunks
				WHERE ($1 = '' OR repository = $1)
				  AND document_id IN (%s)
			) c
			LEFT JOIN documents d ON d.id = c.document_id AND d.repository = c.repository
			WHERE c.rn <= 2
			  AND ($2 = '' OR LOWER(d.category) = LOWER($2))
			  AND ($3 = '' OR EXISTS (
			      SELECT 1 FROM document_tags dt
			      WHERE dt.document_id = d.id AND dt.repository = c.repository
			        AND (dt.tag_key = $4 OR dt.tag_key LIKE $5 ESCAPE '\')
			  ))
			ORDER BY c.document_id, c.chunk_index
		`, strings.Join(placeholders, ", "))

		rows, err := s.db.QueryContext(ctx, q, args...)
		if err == nil {
			defer rows.Close()
			seenChunks := make(map[string]bool)
			for rows.Next() {
				var gr SearchResult
				if scanErr := rows.Scan(&gr.ChunkID, &gr.DocumentID, &gr.Repository, &gr.Content, &gr.UpdatedAt, &gr.MTime, &gr.Abstract, &gr.Category); scanErr == nil {
					if !seenChunks[gr.ChunkID] {
						seenChunks[gr.ChunkID] = true
						graphResults = append(graphResults, gr)
					}
				}
			}
		}
	}

	// 4. Fusão RRF através de FuseSearchResultsWithOptions
	sources := []RankedResultSource{
		{Name: "fts", Results: ftsResults},
		{Name: "vector", Results: vecResults},
		{Name: "graph", Results: graphResults},
	}

	// CG-19/T14: fan-in real de code_symbols. A fonte "code" é lexical
	// (embeddings por símbolo estão fora de escopo) e só entra quando o
	// include_code=true — sem ela, a lista fundida é exatamente a de antes.
	if IncludeCodeRequested(ctx, searchOpts) {
		if codeResults := s.searchCodeSymbols(ctx, repo, query, candidateLimit); len(codeResults) > 0 {
			sources = append(sources, RankedResultSource{Name: CodeSourceName, Results: codeResults})
		}
	}

	return FuseSearchResultsWithOptions(sources, k, limit, opts, searchOpts), nil
}

// searchCodeSymbols monta a fonte lexical de código para o fan-in RRF.
//
// Mesma query do memory_code_search (name/qualified_name/signature com LIKE
// por token), com o boost CA-05 aplicado. O marcador é o do PostgreSQL
// ("$n") — o caminho SQLite é o do internal/db/hybrid.go.
func (s *PostgresStore) searchCodeSymbols(ctx context.Context, repo, query string, limit int) []SearchResult {
	sqlText, args := BuildCodeSymbolQuery(query, "", "", repo, limit, PostgresPlaceholder)
	if sqlText == "" {
		return nil
	}
	hits, err := QueryCodeSymbols(ctx, s.db, sqlText, args)
	if err != nil {
		return nil
	}
	ApplyCodeSymbolBoost(hits, query)
	SortCodeSymbolHits(hits)
	return CodeSymbolResults(hits)
}

// FindSurprisingConnections descobre conexões latentes entre documentos conceitualmente similares sem arestas no grafo
func (s *PostgresStore) FindSurprisingConnections(ctx context.Context, repo string, limit int, minSimilarity float64) ([]SurprisingConnection, error) {
	if limit <= 0 {
		limit = 10
	}
	if minSimilarity <= 0 {
		minSimilarity = 0.70
	}

	// 1. Verifica se existem embeddings calculados no repositório
	var vectorCount int
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM chunks
		WHERE ($1 = '' OR repository = $1) AND embedding IS NOT NULL
	`, repo).Scan(&vectorCount)
	if err != nil {
		return nil, fmt.Errorf("erro ao verificar vetores postgres: %w", err)
	}

	// Se houver vetores, executa busca via pgvector cosine distance (<=>)
	if vectorCount > 0 {
		query := `
			SELECT 
				c1.document_id AS source_id,
				COALESCE(d1.title, c1.document_id) AS source_name,
				c2.document_id AS target_id,
				COALESCE(d2.title, c2.document_id) AS target_name,
				MAX(1.0 - (c1.embedding <=> c2.embedding)) AS similarity
			FROM chunks c1
			JOIN chunks c2 ON c1.document_id < c2.document_id AND c1.repository = c2.repository
			JOIN documents d1 ON d1.repository = c1.repository AND d1.id = c1.document_id
			JOIN documents d2 ON d2.repository = c2.repository AND d2.id = c2.document_id
			WHERE ($1 = '' OR c1.repository = $1)
			  AND c1.embedding IS NOT NULL
			  AND c2.embedding IS NOT NULL
			  AND NOT EXISTS (
				  SELECT 1 FROM graph_edges e
				  WHERE e.repository = c1.repository
					AND ((e.source_id = c1.document_id AND e.target_id = c2.document_id)
					  OR (e.source_id = c2.document_id AND e.target_id = c1.document_id))
			  )
			GROUP BY c1.document_id, d1.title, c2.document_id, d2.title
			HAVING MAX(1.0 - (c1.embedding <=> c2.embedding)) >= $2
			ORDER BY similarity DESC
			LIMIT $3;
		`
		rows, err := s.db.QueryContext(ctx, query, repo, minSimilarity, limit)
		if err != nil {
			return nil, fmt.Errorf("erro ao buscar conexoes inesperadas vetoriais postgres: %w", err)
		}
		defer rows.Close()

		var results []SurprisingConnection
		for rows.Next() {
			var conn SurprisingConnection
			if err := rows.Scan(&conn.SourceID, &conn.SourceName, &conn.TargetID, &conn.TargetName, &conn.Similarity); err != nil {
				return nil, err
			}
			conn.Reason = fmt.Sprintf("Alta proximidade semântica (%.0f%%) sem conexão direta no grafo", conn.Similarity*100)
			results = append(results, conn)
		}
		if results == nil {
			results = []SurprisingConnection{}
		}
		return results, nil
	}

	// 2. Fallback Léxico (Jaccard) caso embeddings não estejam disponíveis
	return s.findSurprisingConnectionsLexical(ctx, repo, limit, minSimilarity)
}

func (s *PostgresStore) findSurprisingConnectionsLexical(ctx context.Context, repo string, limit int, minSimilarity float64) ([]SurprisingConnection, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT d.id, COALESCE(d.title, d.id), COALESCE(string_agg(c.content, ' '), '')
		FROM documents d
		LEFT JOIN chunks c ON c.repository = d.repository AND c.document_id = d.id
		WHERE ($1 = '' OR d.repository = $1)
		GROUP BY d.id, d.title
		ORDER BY d.id
	`, repo)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar documentos para analise lexica: %w", err)
	}
	defer rows.Close()

	type docEntry struct {
		id      string
		title   string
		content string
	}
	var docs []docEntry
	for rows.Next() {
		var de docEntry
		if err := rows.Scan(&de.id, &de.title, &de.content); err == nil {
			docs = append(docs, de)
		}
	}

	edgeRows, err := s.db.QueryContext(ctx, `
		SELECT source_id, target_id FROM graph_edges
		WHERE ($1 = '' OR repository = $1)
	`, repo)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar arestas: %w", err)
	}
	defer edgeRows.Close()

	linked := make(map[string]bool)
	for edgeRows.Next() {
		var src, tgt string
		if err := edgeRows.Scan(&src, &tgt); err == nil {
			linked[src+"->"+tgt] = true
			linked[tgt+"->"+src] = true
		}
	}

	var results []SurprisingConnection
	for i := 0; i < len(docs); i++ {
		for j := i + 1; j < len(docs); j++ {
			d1 := docs[i]
			d2 := docs[j]

			if linked[d1.id+"->"+d2.id] {
				continue
			}

			sim := CalculateJaccardSimilarity(d1.content, d2.content)
			if sim >= minSimilarity {
				results = append(results, SurprisingConnection{
					SourceID:   d1.id,
					SourceName: d1.title,
					TargetID:   d2.id,
					TargetName: d2.title,
					Similarity: sim,
					Reason:     fmt.Sprintf("Alta sobreposição léxica (%.0f%%) sem conexão direta no grafo", sim*100),
				})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})

	if len(results) > limit {
		results = results[:limit]
	}
	if results == nil {
		results = []SurprisingConnection{}
	}
	return results, nil
}

func (s *PostgresStore) DB() *sql.DB {
	return s.db
}

func (s *PostgresStore) Close() error {
	return s.db.Close()
}

type nodeCandidate struct {
	id       string
	relPath  string
	title    string
	isDoc    bool
	segments int
}

func countPathSegments(p string) int {
	clean := strings.Trim(strings.ReplaceAll(p, "\\", "/"), "/")
	if clean == "" {
		return 0
	}
	return strings.Count(clean, "/") + 1
}

func isBetterNodeCandidate(a, b nodeCandidate) bool {
	// 1. Documento do mesmo repositório vence (ADR-066 / GPR-03)
	if a.isDoc != b.isDoc {
		return a.isDoc
	}
	// 2. Menos segmentos de caminho vence (GPR-04)
	if a.segments != b.segments {
		return a.segments < b.segments
	}
	// 3. Menor ID lexicográfico desempata (GPR-04)
	return a.id < b.id
}

func selectCanonicalCandidate(cands []nodeCandidate) nodeCandidate {
	best := cands[0]
	for _, c := range cands[1:] {
		if isBetterNodeCandidate(c, best) {
			best = c
		}
	}
	return best
}

func toGraphCandidates(cands []nodeCandidate) []graph.Candidate {
	res := make([]graph.Candidate, len(cands))
	for i, c := range cands {
		res[i] = graph.Candidate{
			ID:      c.id,
			RelPath: c.relPath,
			Title:   c.title,
		}
	}
	return res
}

// ResolveNodeCanonicalID resolve um identificador informal para o ID canônico correspondente no PostgreSQL.
// Retorna também o relatório de ambiguidade quando houver mais de um candidato correspondente (GPR-02).
//
// ADR-066: o id canônico do nó é o `documents.id`. O path, o `title:` e o
// `alias:` do MESMO documento são aliases do mesmo nó — e a consulta pelo
// título devolve o `documents.id`, nunca o id de um nó de estilo título.
//
// A raiz do vault — necessária para o `alias:`, que só existe no disco — vem
// da precedência padrão do `internal/vaultfs`: catálogo do repositório
// auditado → cofre central → diretório de trabalho atual.
func (s *PostgresStore) ResolveNodeCanonicalID(ctx context.Context, repo string, query string) (string, *graph.AmbiguityReport, error) {
	return s.ResolveNodeCanonicalIDWithRoot(ctx, repo, query, vaultfs.ResolveRoot("", repo).Path)
}

// ResolveNodeCanonicalIDWithRoot resolve o nó canônico com a raiz do vault
// explícita, respeitando o filtro de repositório e ordenando o desempate determinístico (GPR-01 a GPR-08).
func (s *PostgresStore) ResolveNodeCanonicalIDWithRoot(ctx context.Context, repo string, query string, vaultRoot string) (string, *graph.AmbiguityReport, error) {
	clean := strings.TrimSpace(query)
	clean = strings.TrimPrefix(clean, "[[")
	clean = strings.TrimSuffix(clean, "]]")
	clean = strings.TrimSpace(clean)
	if clean == "" {
		return "", nil, fmt.Errorf("identificador de busca não pode ser vazio")
	}

	// 0a. `alias:` nomeia um alias de frontmatter: ele vive no disco, não no
	// índice, então a resolução é contra o vault.
	if alias, isAlias := strings.CutPrefix(clean, "alias:"); isAlias {
		alias = strings.TrimSpace(alias)
		if canonicalID, ok := s.resolveAliasToDocumentID(ctx, repo, alias, vaultRoot); ok {
			return canonicalID, nil, nil
		}
		return "", nil, fmt.Errorf("nó '%s' não encontrado no grafo", query)
	}

	// 0b. `title:` nomeia explicitamente o rótulo do documento (ADR-066).
	explicitTitle := false
	if rawTitle, isTitle := strings.CutPrefix(clean, "title:"); isTitle {
		explicitTitle = true
		clean = strings.TrimSpace(rawTitle)
		if clean == "" {
			return "", nil, fmt.Errorf("identificador de busca não pode ser vazio")
		}
	}

	if explicitTitle {
		titleRows, err := s.db.QueryContext(ctx, `
			SELECT id, path, COALESCE(title, '') FROM documents
			WHERE ($1 = '' OR repository = $1) AND LOWER(title) = LOWER($2)
			ORDER BY path ASC, id ASC
		`, repo, clean)
		if err == nil {
			defer titleRows.Close()
			var cands []nodeCandidate
			for titleRows.Next() {
				var id, path, title string
				if err := titleRows.Scan(&id, &path, &title); err == nil {
					cands = append(cands, nodeCandidate{
						id:       id,
						relPath:  path,
						title:    title,
						isDoc:    true,
						segments: countPathSegments(path),
					})
				}
			}
			if len(cands) > 0 {
				best := selectCanonicalCandidate(cands)
				var amb *graph.AmbiguityReport
				if len(cands) > 1 {
					amb = graph.NewAmbiguityReport(query, toGraphCandidates(cands))
				}
				return best.id, amb, nil
			}
		}
		return "", nil, fmt.Errorf("nó '%s' não encontrado no grafo", query)
	}

	cleanSlash := strings.ReplaceAll(clean, "\\", "/")
	cleanBack := strings.ReplaceAll(clean, "/", "\\")

	// 1. Checagem exata em documents por id (GPR-05)
	var docID string
	err := s.db.QueryRowContext(ctx, `
		SELECT id FROM documents
		WHERE ($1 = '' OR repository = $1) AND id = $2
	`, repo, clean).Scan(&docID)
	if err == nil && docID != "" {
		return docID, nil, nil
	}

	// 2. Checagem por caminho relativo em documents (GPR-05, GPR-06)
	hasSlash := strings.ContainsAny(clean, "/\\")
	hasMDExt := strings.EqualFold(filepath.Ext(clean), ".md")

	if hasSlash || hasMDExt {
		p1 := clean
		p2 := cleanSlash
		p3 := cleanBack
		p4 := strings.TrimSuffix(cleanSlash, ".md") + ".md"
		p5 := strings.TrimSuffix(cleanBack, ".md") + ".md"
		p6 := strings.TrimSuffix(cleanSlash, ".md")
		p7 := strings.TrimSuffix(cleanBack, ".md")

		pathRows, err := s.db.QueryContext(ctx, `
			SELECT DISTINCT id, path, COALESCE(title, '') FROM documents
			WHERE ($1 = '' OR repository = $1) AND path IN ($2, $3, $4, $5, $6, $7, $8)
			ORDER BY path ASC, id ASC
		`, repo, p1, p2, p3, p4, p5, p6, p7)
		if err == nil {
			defer pathRows.Close()
			var cands []nodeCandidate
			for pathRows.Next() {
				var id, path, title string
				if err := pathRows.Scan(&id, &path, &title); err == nil {
					cands = append(cands, nodeCandidate{
						id:       id,
						relPath:  path,
						title:    title,
						isDoc:    true,
						segments: countPathSegments(path),
					})
				}
			}
			if len(cands) > 0 {
				best := selectCanonicalCandidate(cands)
				var amb *graph.AmbiguityReport
				if len(cands) > 1 {
					amb = graph.NewAmbiguityReport(query, toGraphCandidates(cands))
				}
				return best.id, amb, nil
			}
		}
	}

	// 3. Checagem em graph_nodes por name ou id (GPR-03, GPR-04, GPR-05)
	gnRows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT gn.id, COALESCE(d.path, gn.id), COALESCE(d.title, gn.name), CASE WHEN d.id IS NOT NULL THEN 1 ELSE 0 END AS is_doc
		FROM graph_nodes gn
		LEFT JOIN documents d ON d.id = gn.id AND ($1 = '' OR d.repository = $1)
		WHERE ($1 = '' OR gn.repository = $1) AND (gn.name = $2 OR gn.name = $3 OR gn.name = $4 OR gn.id = $2 OR gn.id = $3 OR gn.id = $4)
		ORDER BY gn.id ASC
	`, repo, clean, cleanSlash, cleanBack)
	if err == nil {
		defer gnRows.Close()
		var cands []nodeCandidate
		for gnRows.Next() {
			var id, path, title string
			var isDocInt int
			if err := gnRows.Scan(&id, &path, &title, &isDocInt); err == nil {
				cands = append(cands, nodeCandidate{
					id:       id,
					relPath:  path,
					title:    title,
					isDoc:    isDocInt == 1,
					segments: countPathSegments(path),
				})
			}
		}
		if len(cands) > 0 {
			best := selectCanonicalCandidate(cands)
			var amb *graph.AmbiguityReport
			if len(cands) > 1 {
				amb = graph.NewAmbiguityReport(query, toGraphCandidates(cands))
			}
			return best.id, amb, nil
		}
	}

	// 4. Checagem exata por título em documents (GPR-05)
	titleRows, err := s.db.QueryContext(ctx, `
		SELECT id, path, COALESCE(title, '') FROM documents
		WHERE ($1 = '' OR repository = $1) AND LOWER(title) = LOWER($2)
		ORDER BY path ASC, id ASC
	`, repo, clean)
	if err == nil {
		defer titleRows.Close()
		var cands []nodeCandidate
		for titleRows.Next() {
			var id, path, title string
			if err := titleRows.Scan(&id, &path, &title); err == nil {
				cands = append(cands, nodeCandidate{
					id:       id,
					relPath:  path,
					title:    title,
					isDoc:    true,
					segments: countPathSegments(path),
				})
			}
		}
		if len(cands) > 0 {
			best := selectCanonicalCandidate(cands)
			var amb *graph.AmbiguityReport
			if len(cands) > 1 {
				amb = graph.NewAmbiguityReport(query, toGraphCandidates(cands))
			}
			return best.id, amb, nil
		}
	}

	// 5. Checagem difusa (LIKE) em id, path ou title (GPR-05)
	likeSlash := "%" + cleanSlash + "%"
	likeBack := "%" + cleanBack + "%"
	likeClean := "%" + clean + "%"
	fuzzyRows, err := s.db.QueryContext(ctx, `
		SELECT id, path, COALESCE(title, '') FROM documents
		WHERE ($1 = '' OR repository = $1) AND (id LIKE $2 OR path LIKE $2 OR path LIKE $3 OR title LIKE $4)
		ORDER BY
			CASE
				WHEN id LIKE $5 THEN 1
				WHEN path LIKE $5 OR path LIKE $6 OR path LIKE $7 THEN 2
				ELSE 3
			END,
			id ASC
	`, repo, likeSlash, likeBack, likeClean, clean+"%", cleanSlash+"%", cleanBack+"%")
	if err == nil {
		defer fuzzyRows.Close()
		var cands []nodeCandidate
		for fuzzyRows.Next() {
			var id, path, title string
			if err := fuzzyRows.Scan(&id, &path, &title); err == nil {
				cands = append(cands, nodeCandidate{
					id:       id,
					relPath:  path,
					title:    title,
					isDoc:    true,
					segments: countPathSegments(path),
				})
			}
		}
		if len(cands) > 0 {
			best := selectCanonicalCandidate(cands)
			var amb *graph.AmbiguityReport
			if len(cands) > 1 {
				amb = graph.NewAmbiguityReport(query, toGraphCandidates(cands))
			}
			return best.id, amb, nil
		}
	}

	// 6. Se existe nas arestas do grafo como source ou target direto
	edgeRows, err := s.db.QueryContext(ctx, `
		SELECT target_id FROM graph_edges WHERE ($1 = '' OR repository = $1) AND (target_id = $2 OR target_id = $3 OR target_id = $4)
		UNION
		SELECT source_id FROM graph_edges WHERE ($1 = '' OR repository = $1) AND (source_id = $2 OR source_id = $3 OR source_id = $4)
		ORDER BY 1 ASC
	`, repo, clean, cleanSlash, cleanBack)
	if err == nil {
		defer edgeRows.Close()
		var edgeIDs []string
		for edgeRows.Next() {
			var edgeID string
			if err := edgeRows.Scan(&edgeID); err == nil {
				edgeIDs = append(edgeIDs, edgeID)
			}
		}
		if len(edgeIDs) > 0 {
			return edgeIDs[0], nil, nil
		}
	}

	return "", nil, fmt.Errorf("nó '%s' não encontrado no grafo", query)
}

// resolveAliasToDocumentID resolve um alias de frontmatter contra o disco do
// vault e devolve o `documents.id` do documento encontrado, no repositório
// auditado.
func (s *PostgresStore) resolveAliasToDocumentID(ctx context.Context, repo string, alias, vaultRoot string) (string, bool) {
	if strings.TrimSpace(alias) == "" || strings.TrimSpace(vaultRoot) == "" {
		return "", false
	}
	resolver, err := vaultfs.NewResolver(vaultRoot)
	if err != nil {
		return "", false
	}
	resolution := resolver.Resolve(alias)
	if !resolution.Found {
		return "", false
	}
	// O caminho do resolver é relativo à raiz; o id do documento é o path.
	abs := filepath.Join(vaultRoot, filepath.FromSlash(resolution.Path))
	slash := filepath.ToSlash(abs)
	back := strings.ReplaceAll(slash, "/", "\\")
	var canonicalID string
	err = s.db.QueryRowContext(ctx, `
		SELECT id FROM documents
		WHERE ($1 = '' OR repository = $1) AND (id = $2 OR path = $2 OR path = $3 OR path = $4)
		LIMIT 1
	`, repo, abs, slash, back).Scan(&canonicalID)
	if err != nil || canonicalID == "" {
		return "", false
	}
	return canonicalID, true
}

// CalculateImpact calcula a análise de impacto (blast radius) de um nó alvo no PostgreSQL
func (s *PostgresStore) CalculateImpact(ctx context.Context, repo string, targetQuery string, maxDepth int) (*graph.ImpactResult, error) {
	canonicalID, _, err := s.ResolveNodeCanonicalID(ctx, repo, targetQuery)
	if err != nil {
		return nil, err
	}

	nodeTypes := make(map[string]string)
	nodesSet := make(map[string]bool)

	docRows, err := s.db.QueryContext(ctx, "SELECT id FROM documents WHERE ($1 = '' OR repository = $1)", repo)
	if err == nil {
		defer docRows.Close()
		for docRows.Next() {
			var id string
			if err := docRows.Scan(&id); err == nil {
				nodesSet[id] = true
				nodeTypes[id] = "note"
			}
		}
	}

	nodeRows, err := s.db.QueryContext(ctx, "SELECT id, type FROM graph_nodes WHERE ($1 = '' OR repository = $1)", repo)
	if err == nil {
		defer nodeRows.Close()
		for nodeRows.Next() {
			var id, nType string
			if err := nodeRows.Scan(&id, &nType); err == nil {
				nodesSet[id] = true
				nodeTypes[id] = nType
			}
		}
	}

	edgeQuery := `SELECT source_id, target_id, COALESCE(relation, 'links_to'), COALESCE(weight, 1.0) 
                  FROM graph_edges 
                  WHERE ($1 = '' OR repository = $1)`
	edgeRows, err := s.db.QueryContext(ctx, edgeQuery, repo)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar arestas para análise de impacto: %w", err)
	}
	defer edgeRows.Close()

	var edges []graph.WeightedEdge
	for edgeRows.Next() {
		var src, tgt, rel string
		var weight float64
		if err := edgeRows.Scan(&src, &tgt, &rel, &weight); err != nil {
			return nil, err
		}
		nodesSet[src] = true
		nodesSet[tgt] = true
		edges = append(edges, graph.WeightedEdge{
			Source: src,
			Target: tgt,
			Type:   rel,
			Weight: weight,
		})
	}

	allNodes := make([]string, 0, len(nodesSet))
	for n := range nodesSet {
		allNodes = append(allNodes, n)
	}

	prScores := graph.ComputePageRank(allNodes, edges, graph.DefaultPageRankOptions())

	commRes := graph.DetectCommunities(allNodes, edges, graph.DefaultCommunityOptions())
	commMap := make(map[string]int)
	for _, c := range commRes.Communities {
		for _, m := range c.Members {
			commMap[m] = c.ID
		}
	}

	opts := graph.ImpactOptions{
		MaxDepth:    maxDepth,
		NodeTypes:   nodeTypes,
		Communities: commMap,
		PageRanks:   prScores,
	}

	return graph.CalculateImpact(allNodes, edges, canonicalID, opts)
}

// InspectNode constrói a visualização cirúrgica em 3 colunas (Triptych) de um nó no PostgreSQL
func (s *PostgresStore) InspectNode(ctx context.Context, repo string, targetQuery string, maxContentLen int) (*graph.TriptychView, error) {
	canonicalID, _, err := s.ResolveNodeCanonicalID(ctx, repo, targetQuery)
	if err != nil {
		return nil, err
	}

	// 1. Metadados do documento alvo
	var targetTitle, targetPath string
	var targetUpdatedAt int64
	_ = s.db.QueryRowContext(ctx, "SELECT COALESCE(title, ''), COALESCE(path, ''), COALESCE(updated_at, 0) FROM documents WHERE id = $1 AND ($2 = '' OR repository = $2)", canonicalID, repo).Scan(&targetTitle, &targetPath, &targetUpdatedAt)

	var targetType string
	_ = s.db.QueryRowContext(ctx, "SELECT COALESCE(type, 'note') FROM graph_nodes WHERE id = $1 AND ($2 = '' OR repository = $2)", canonicalID, repo).Scan(&targetType)
	if targetType == "" {
		targetType = "note"
	}
	if targetTitle == "" {
		targetTitle = canonicalID
	}

	// 2. Chunks de conteúdo
	var contentBuilder strings.Builder
	chunkRows, err := s.db.QueryContext(ctx, "SELECT content FROM chunks WHERE document_id = $1 ORDER BY chunk_index ASC", canonicalID)
	if err == nil {
		defer chunkRows.Close()
		for chunkRows.Next() {
			var chunkContent string
			if err := chunkRows.Scan(&chunkContent); err == nil {
				if contentBuilder.Len() > 0 {
					contentBuilder.WriteString("\n\n")
				}
				contentBuilder.WriteString(chunkContent)
				if maxContentLen > 0 && contentBuilder.Len() > maxContentLen*3 {
					break
				}
			}
		}
	}

	// 3. Tags associadas ao nó
	var tags []string
	tagRows, err := s.db.QueryContext(ctx, "SELECT target_id FROM graph_edges WHERE source_id = $1 AND (relation = 'tagged_as' OR target_id LIKE '#%') AND ($2 = '' OR repository = $2)", canonicalID, repo)
	if err == nil {
		defer tagRows.Close()
		for tagRows.Next() {
			var t string
			if err := tagRows.Scan(&t); err == nil {
				tags = append(tags, t)
			}
		}
	}

	// 4. Carregar nós, tipos, títulos e status de existência
	nodeTypes := make(map[string]string)
	titles := make(map[string]string)
	existingNodes := make(map[string]bool)
	nodesSet := make(map[string]bool)

	docRows, err := s.db.QueryContext(ctx, "SELECT id, COALESCE(title, id) FROM documents WHERE ($1 = '' OR repository = $1)", repo)
	if err == nil {
		defer docRows.Close()
		for docRows.Next() {
			var id, t string
			if err := docRows.Scan(&id, &t); err == nil {
				nodesSet[id] = true
				existingNodes[id] = true
				if t != "" {
					existingNodes[t] = true
				}
				titles[id] = t
				nodeTypes[id] = "note"
			}
		}
	}

	gnRows, err := s.db.QueryContext(ctx, "SELECT id, COALESCE(name, id), COALESCE(type, 'other') FROM graph_nodes WHERE ($1 = '' OR repository = $1)", repo)
	if err == nil {
		defer gnRows.Close()
		for gnRows.Next() {
			var id, n, t string
			if err := gnRows.Scan(&id, &n, &t); err == nil {
				nodesSet[id] = true
				if titles[id] == "" || titles[id] == id {
					titles[id] = n
				}
				if nodeTypes[id] == "" {
					nodeTypes[id] = t
				}
				if strings.HasPrefix(id, "#") || (t != "note" && t != "other") {
					existingNodes[id] = true
				}
			}
		}
	}

	// 5. Arestas
	edgeQuery := `SELECT source_id, target_id, COALESCE(relation, 'links_to'), COALESCE(weight, 1.0) 
                  FROM graph_edges 
                  WHERE ($1 = '' OR repository = $1)`
	edgeRows, err := s.db.QueryContext(ctx, edgeQuery, repo)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar arestas para inspeção: %w", err)
	}
	defer edgeRows.Close()

	var edges []graph.WeightedEdge
	for edgeRows.Next() {
		var src, tgt, rel string
		var weight float64
		if err := edgeRows.Scan(&src, &tgt, &rel, &weight); err != nil {
			return nil, err
		}
		nodesSet[src] = true
		nodesSet[tgt] = true
		edges = append(edges, graph.WeightedEdge{
			Source: src,
			Target: tgt,
			Type:   rel,
			Weight: weight,
		})
	}

	allNodes := make([]string, 0, len(nodesSet))
	for n := range nodesSet {
		allNodes = append(allNodes, n)
	}

	// 6. PageRank e Comunidades
	prScores := graph.ComputePageRank(allNodes, edges, graph.DefaultPageRankOptions())
	commRes := graph.DetectCommunities(allNodes, edges, graph.DefaultCommunityOptions())
	commMap := make(map[string]int)
	commLabels := make(map[int]string)
	for _, c := range commRes.Communities {
		commLabels[c.ID] = c.DominantType
		for _, m := range c.Members {
			commMap[m] = c.ID
		}
	}

	// 7. Impacto / Risco
	impactRes, _ := graph.CalculateImpact(allNodes, edges, canonicalID, graph.ImpactOptions{
		MaxDepth:    2,
		NodeTypes:   nodeTypes,
		Communities: commMap,
		PageRanks:   prScores,
	})

	var updatedTime time.Time
	if targetUpdatedAt > 0 {
		updatedTime = time.Unix(targetUpdatedAt, 0)
	}

	targetSummary := graph.NodeSummary{
		ID:             canonicalID,
		Title:          targetTitle,
		Path:           targetPath,
		Type:           targetType,
		Tags:           tags,
		PageRank:       prScores[canonicalID],
		CommunityID:    commMap[canonicalID],
		CommunityLabel: commLabels[commMap[canonicalID]],
		ContentPreview: contentBuilder.String(),
		UpdatedAt:      updatedTime,
	}

	opts := graph.InspectorOptions{
		MaxContentLength: maxContentLen,
		PageRanks:        prScores,
		Communities:      commMap,
		CommunityLabels:  commLabels,
		NodeTypes:        nodeTypes,
		Titles:           titles,
		ExistingNodes:    existingNodes,
		RiskResult:       impactRes,
	}

	return graph.BuildTriptychView(targetSummary, edges, opts)
}

// FindPath resolve os nós de origem e destino e calcula o menor caminho no PostgreSQL
func (s *PostgresStore) FindPath(ctx context.Context, repo string, sourceQuery string, targetQuery string, opts graph.PathOptions) (*graph.PathResult, error) {
	canonicalSource, ambSource, err := s.ResolveNodeCanonicalID(ctx, repo, sourceQuery)
	if err != nil {
		return nil, fmt.Errorf("falha ao resolver nó de origem: %w", err)
	}

	canonicalTarget, ambTarget, err := s.ResolveNodeCanonicalID(ctx, repo, targetQuery)
	if err != nil {
		return nil, fmt.Errorf("falha ao resolver nó de destino: %w", err)
	}

	nodesSet := make(map[string]bool)

	docRows, err := s.db.QueryContext(ctx, "SELECT id FROM documents WHERE ($1 = '' OR repository = $1)", repo)
	if err == nil {
		defer docRows.Close()
		for docRows.Next() {
			var id string
			if err := docRows.Scan(&id); err == nil {
				nodesSet[id] = true
			}
		}
	}

	nodeRows, err := s.db.QueryContext(ctx, "SELECT id FROM graph_nodes WHERE ($1 = '' OR repository = $1)", repo)
	if err == nil {
		defer nodeRows.Close()
		for nodeRows.Next() {
			var id string
			if err := nodeRows.Scan(&id); err == nil {
				nodesSet[id] = true
			}
		}
	}

	edgeQuery := `SELECT source_id, target_id, COALESCE(relation, 'links_to'), COALESCE(weight, 1.0), COALESCE(epistemic_status, 'EXTRACTED') 
                  FROM graph_edges 
                  WHERE ($1 = '' OR repository = $1)`
	edgeRows, err := s.db.QueryContext(ctx, edgeQuery, repo)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar arestas para busca de caminho: %w", err)
	}
	defer edgeRows.Close()

	var edges []graph.WeightedEdge
	for edgeRows.Next() {
		var src, tgt, rel, epStatus string
		var weight float64
		if err := edgeRows.Scan(&src, &tgt, &rel, &weight, &epStatus); err != nil {
			return nil, err
		}
		nodesSet[src] = true
		nodesSet[tgt] = true
		edges = append(edges, graph.WeightedEdge{
			Source:          src,
			Target:          tgt,
			Type:            rel,
			Weight:          weight,
			EpistemicStatus: epStatus,
		})
	}

	allNodes := make([]string, 0, len(nodesSet))
	for n := range nodesSet {
		allNodes = append(allNodes, n)
	}

	pathRes, err := graph.FindPath(allNodes, edges, canonicalSource, canonicalTarget, opts)
	if err != nil {
		return nil, err
	}
	if pathRes != nil {
		if ambSource != nil && ambTarget != nil {
			allCands := append(ambSource.Candidates, ambTarget.Candidates...)
			pathRes.Ambiguity = graph.NewAmbiguityReport(ambSource.Query+", "+ambTarget.Query, allCands)
		} else if ambSource != nil {
			pathRes.Ambiguity = ambSource
		} else if ambTarget != nil {
			pathRes.Ambiguity = ambTarget
		}
	}
	return pathRes, nil
}

// GetDocumentsMetadata recupera o mapa de caminhos para metadados de documentos para detecção de staleness
func (s *PostgresStore) GetDocumentsMetadata(ctx context.Context, repo string) (map[string]DocumentMeta, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, path, updated_at, COALESCE(mtime, 0), COALESCE(content_hash, '') FROM documents WHERE ($1 = '' OR repository = $1)", repo)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar metadados de documentos no postgres: %w", err)
	}
	defer rows.Close()

	metaMap := make(map[string]DocumentMeta)
	for rows.Next() {
		var meta DocumentMeta
		if err := rows.Scan(&meta.ID, &meta.Path, &meta.UpdatedAt, &meta.MTime, &meta.ContentHash); err != nil {
			return nil, fmt.Errorf("erro ao ler metadados do documento: %w", err)
		}
		cleanPath := filepath.Clean(meta.Path)
		metaMap[cleanPath] = meta
	}

	return metaMap, nil
}

// PackContext resolve o nó raiz e constrói o pacote consolidado de subgrafo no PostgreSQL
func (s *PostgresStore) PackContext(ctx context.Context, repo string, rootQuery string, opts graph.PackOptions) (*graph.PackResult, error) {
	canonicalRoot, _, err := s.ResolveNodeCanonicalID(ctx, repo, rootQuery)
	if err != nil {
		return nil, fmt.Errorf("falha ao resolver nó raiz no postgres: %w", err)
	}

	// 1. Carregar arestas
	edgeQuery := `SELECT source_id, target_id, COALESCE(relation, 'links_to'), COALESCE(weight, 1.0), COALESCE(epistemic_status, 'EXTRACTED') 
                  FROM graph_edges 
                  WHERE ($1 = '' OR repository = $1)`
	edgeRows, err := s.db.QueryContext(ctx, edgeQuery, repo)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar arestas para empacotamento no postgres: %w", err)
	}
	defer edgeRows.Close()

	nodesSet := make(map[string]bool)
	var edges []graph.WeightedEdge
	for edgeRows.Next() {
		var src, tgt, rel, epStatus string
		var weight float64
		if err := edgeRows.Scan(&src, &tgt, &rel, &weight, &epStatus); err != nil {
			return nil, err
		}
		nodesSet[src] = true
		nodesSet[tgt] = true
		edges = append(edges, graph.WeightedEdge{
			Source:          src,
			Target:          tgt,
			Type:            rel,
			Weight:          weight,
			EpistemicStatus: epStatus,
		})
	}

	// 2. Carregar metadados dos documentos
	docMap := make(map[string]graph.PackGraphNode)
	docQuery := `SELECT id, path, COALESCE(title, id), updated_at, COALESCE(abstract, ''), COALESCE(category, 'resource')
                 FROM documents 
                 WHERE ($1 = '' OR repository = $1)`
	docRows, err := s.db.QueryContext(ctx, docQuery, repo)
	if err == nil {
		defer docRows.Close()
		for docRows.Next() {
			var id, path, title, abstract, category string
			var updatedAt int64
			if err := docRows.Scan(&id, &path, &title, &updatedAt, &abstract, &category); err == nil {
				nodesSet[id] = true
				docMap[id] = graph.PackGraphNode{
					ID:        id,
					Title:     title,
					Path:      path,
					Abstract:  abstract,
					Category:  category,
					UpdatedAt: updatedAt,
				}
			}
		}
	}

	// 3. Nós em graph_nodes
	gnQuery := `SELECT id, COALESCE(name, id) FROM graph_nodes WHERE ($1 = '' OR repository = $1)`
	gnRows, err := s.db.QueryContext(ctx, gnQuery, repo)
	if err == nil {
		defer gnRows.Close()
		for gnRows.Next() {
			var id, name string
			if err := gnRows.Scan(&id, &name); err == nil {
				nodesSet[id] = true
				if _, exists := docMap[id]; !exists {
					docMap[id] = graph.PackGraphNode{
						ID:    id,
						Title: name,
					}
				}
			}
		}
	}

	// 4. Carregar chunks e agregar conteúdo por documento
	chunkQuery := `SELECT document_id, content FROM chunks WHERE ($1 = '' OR repository = $1) ORDER BY document_id, chunk_index ASC`
	chunkRows, err := s.db.QueryContext(ctx, chunkQuery, repo)
	if err == nil {
		defer chunkRows.Close()
		contentBuilders := make(map[string]*strings.Builder)
		for chunkRows.Next() {
			var docID, chunkContent string
			if err := chunkRows.Scan(&docID, &chunkContent); err == nil {
				b, ok := contentBuilders[docID]
				if !ok {
					b = &strings.Builder{}
					contentBuilders[docID] = b
				} else {
					b.WriteString("\n\n")
				}
				b.WriteString(chunkContent)
			}
		}
		for docID, b := range contentBuilders {
			if node, ok := docMap[docID]; ok {
				node.Content = b.String()
				docMap[docID] = node
			}
		}
	}

	// 5. Calcular PageRank para priorização
	allNodes := make([]string, 0, len(nodesSet))
	for n := range nodesSet {
		allNodes = append(allNodes, n)
	}
	prScores := graph.ComputePageRank(allNodes, edges, graph.DefaultPageRankOptions())
	opts.PageRanks = prScores

	// 6. Preparar lista de PackGraphNodes
	packNodes := make([]graph.PackGraphNode, 0, len(docMap))
	for _, node := range docMap {
		packNodes = append(packNodes, node)
	}

	return graph.PackContext(packNodes, edges, canonicalRoot, opts)
}

// RepoSummary descreve a contagem de documentos e nós de um repositório indexado no Postgres
type RepoSummary struct {
	Repo       string
	DocsCount  int
	NodesCount int
}

// ListRepositories retorna todos os repositórios distintos registrados no Postgres
func (s *PostgresStore) ListRepositories(ctx context.Context) ([]RepoSummary, error) {
	query := `
		SELECT r.repo, COALESCE(d.doc_count, 0), COALESCE(g.node_count, 0)
		FROM (
			SELECT DISTINCT repository AS repo FROM documents
			UNION
			SELECT DISTINCT repository AS repo FROM graph_nodes
		) r
		LEFT JOIN (SELECT repository, count(*) as doc_count FROM documents GROUP BY repository) d ON d.repository = r.repo
		LEFT JOIN (SELECT repository, count(*) as node_count FROM graph_nodes GROUP BY repository) g ON g.repository = r.repo
		ORDER BY d.doc_count DESC, r.repo ASC
	`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []RepoSummary
	for rows.Next() {
		var item RepoSummary
		if err := rows.Scan(&item.Repo, &item.DocsCount, &item.NodesCount); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, nil
}
