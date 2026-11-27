package db

import (
	"context"
	"database/sql"
	"encoding/binary"
	"fmt"
	"math"
	"path/filepath"
	"sort"
	"strings"

	"github.com/FelipeMiiller/my-memory/internal/embedder"
	"github.com/FelipeMiiller/my-memory/internal/graph"
	"github.com/FelipeMiiller/my-memory/internal/store"
	"github.com/FelipeMiiller/my-memory/internal/turboquant"
)

// InitDB inicializa a conexão com o SQLite registrando a extensão sqlite-vec globalmente
func InitDB(dbPath string) (*sql.DB, error) {
	initSqliteVec()

	db, err := openDB(dbPath)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir banco: %w", err)
	}

	schemaToRun := Schema
	if !HasSqliteVec {
		schemaToRun = FallbackSchema
	}

	if _, err := db.Exec(schemaToRun); err != nil {
		return nil, fmt.Errorf("erro ao executar schema: %w", err)
	}

	// Migração retrocompatível: adiciona coluna content_hash se não existir
	var colCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('documents') WHERE name = 'content_hash'").Scan(&colCount)
	if colCount == 0 {
		_, _ = db.Exec("ALTER TABLE documents ADD COLUMN content_hash TEXT")
	}

	// Migração retrocompatível: adiciona colunas abstract e category em documents se não existirem
	var absColCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('documents') WHERE name = 'abstract'").Scan(&absColCount)
	if absColCount == 0 {
		_, _ = db.Exec("ALTER TABLE documents ADD COLUMN abstract TEXT")
	}

	var catColCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('documents') WHERE name = 'category'").Scan(&catColCount)
	if catColCount == 0 {
		_, _ = db.Exec("ALTER TABLE documents ADD COLUMN category TEXT DEFAULT 'resource'")
	}

	// Migração retrocompatível: embed_epoch identifica qual modelo/receita gerou
	// os vetores gravados. Documentos antigos têm NULL e por isso não batem com
	// o Epoch corrente — o cache força a reindexação uma única vez, o que é
	// justamente o objetivo (healizar vetores de embedders antigos).
	var epochColCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('documents') WHERE name = 'embed_epoch'").Scan(&epochColCount)
	if epochColCount == 0 {
		_, _ = db.Exec("ALTER TABLE documents ADD COLUMN embed_epoch TEXT")
	}

	// Migração retrocompatível: adiciona colunas epistemic_status e weight em graph_edges se não existirem
	var edgeColCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('graph_edges') WHERE name = 'epistemic_status'").Scan(&edgeColCount)
	if edgeColCount == 0 {
		_, _ = db.Exec("ALTER TABLE graph_edges ADD COLUMN epistemic_status TEXT NOT NULL DEFAULT 'EXTRACTED'")
		_, _ = db.Exec("ALTER TABLE graph_edges ADD COLUMN weight REAL NOT NULL DEFAULT 1.0")
	}

	// Migração retrocompatível: adiciona colunas revision e last_event_id em documents (ADR-043 event_runtime)
	var revisionColCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('documents') WHERE name = 'revision'").Scan(&revisionColCount)
	if revisionColCount == 0 {
		_, _ = db.Exec("ALTER TABLE documents ADD COLUMN revision INTEGER NOT NULL DEFAULT 0")
	}
	var lastEventIDColCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('documents') WHERE name = 'last_event_id'").Scan(&lastEventIDColCount)
	if lastEventIDColCount == 0 {
		_, _ = db.Exec("ALTER TABLE documents ADD COLUMN last_event_id TEXT")
	}

	// Migração retrocompatível (ADR-057): mtime e size carregam os metadados reais
	// do arquivo no momento da indexação. Vaults já indexados ficam com 0 — sinal
	// explícito de "indexado antes de mtime existir", nunca um mtime inventado.
	var mtimeColCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('documents') WHERE name = 'mtime'").Scan(&mtimeColCount)
	if mtimeColCount == 0 {
		_, _ = db.Exec("ALTER TABLE documents ADD COLUMN mtime INTEGER NOT NULL DEFAULT 0")
	}
	var sizeColCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('documents') WHERE name = 'size'").Scan(&sizeColCount)
	if sizeColCount == 0 {
		_, _ = db.Exec("ALTER TABLE documents ADD COLUMN size INTEGER NOT NULL DEFAULT 0")
	}

	return db, nil
}

// Document representa a entidade canônica de um documento na tabela documents
type Document struct {
	ID          string `json:"id"`
	Path        string `json:"path"`
	Title       string `json:"title"`
	UpdatedAt   int64  `json:"updated_at"`
	ContentHash string `json:"content_hash,omitempty"`
	Abstract    string `json:"abstract,omitempty"`
	Category    string `json:"category,omitempty"`
}

// InsertDocumentWithMeta salva documento com content_hash, embed_epoch, abstract (L0), category e seus nós no grafo.
// mtime e size carregam os metadados reais do arquivo no momento da indexação (ADR-057);
// updated_at continua sendo o instante da indexação.
func InsertDocumentWithMeta(ctx context.Context, db *sql.DB, id, path, title string, updatedAt int64, contentHash, embedEpoch, abstract, category string, mtime, size int64) error {
	if category == "" {
		category = "resource"
	}
	_, err := db.ExecContext(ctx, `
		INSERT INTO documents (id, path, title, updated_at, mtime, size, content_hash, embed_epoch, abstract, category)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			updated_at = excluded.updated_at,
			mtime = excluded.mtime,
			size = excluded.size,
			content_hash = excluded.content_hash,
			embed_epoch = excluded.embed_epoch,
			abstract = excluded.abstract,
			category = excluded.category
	`, id, path, title, updatedAt, mtime, size, contentHash, embedEpoch, abstract, category)
	if err != nil {
		return err
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO graph_nodes (id, type, name)
		VALUES (?, 'note', COALESCE(NULLIF(?, ''), ?))
		ON CONFLICT(id) DO UPDATE SET name = excluded.name
	`, id, title, id)
	return err
}

// upsertGraphNode garante que o nó exista e carregue o rótulo certo.
//
// ADR-066: a identidade do nó é o `documents.id` e o `documents.title` é o
// RÓTULO. O nó de um alvo que não é documento — o texto do wikilink que não
// resolve — é criado com o próprio texto como nome: a FK continua satisfeita
// e o `mem doctor` continua enxergando o link rompido (ADR-063).
//
// O `ON CONFLICT` só renomeia o nó quando o id É de um documento: um nó de
// conceito (`JWT`, por exemplo) preserva o nome que tem.
func upsertGraphNode(ctx context.Context, db *sql.DB, id string) {
	_, _ = db.ExecContext(ctx, `
		INSERT INTO graph_nodes (id, type, name)
		VALUES (?, 'note', COALESCE((SELECT title FROM documents WHERE id = ? AND title <> ''), ?))
		ON CONFLICT(id) DO UPDATE SET name = excluded.name
		WHERE EXISTS (SELECT 1 FROM documents WHERE id = ? AND title <> '')
	`, id, id, id, id)
}

// InsertDocument salva documento com content_hash e seus nós no grafo (compatibilidade com chamadores legados)
func InsertDocument(ctx context.Context, db *sql.DB, id, path, title string, updatedAt int64, contentHash string) error {
	return InsertDocumentWithMeta(ctx, db, id, path, title, updatedAt, contentHash, "", "", "resource", 0, 0)
}

// GetDocumentIndexState devolve o par que decide se o cache incremental vale:
// o hash do conteúdo e o epoch de embedding armazenados ("" quando ausentes).
//
// Só pular a reindexação quando **os dois** batem. Hash igual com epoch
// diferente significa que o arquivo não mudou mas o que produziu o vetor mudou
// — os vetores guardados não servem mais.
func GetDocumentIndexState(ctx context.Context, db *sql.DB, id string) (contentHash, embedEpoch string, err error) {
	var h, e sql.NullString
	err = db.QueryRowContext(ctx, `
		SELECT content_hash, embed_epoch FROM documents
		WHERE id = ?
	`, id).Scan(&h, &e)
	if err == sql.ErrNoRows {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	return h.String, e.String, nil
}

// GetDocumentHash retorna o hash SHA-256 de conteúdo armazenado de um documento (ou "" se não existir)
func GetDocumentHash(ctx context.Context, db *sql.DB, id string) (string, error) {
	hash, _, err := GetDocumentIndexState(ctx, db, id)
	return hash, err
}

// DeleteDocumentData remove chunks (relacional, FTS, vec, turboquant) e arestas originadas do documento
func DeleteDocumentData(ctx context.Context, db *sql.DB, id string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Chunks FTS5, vec0 e turboquant via subquery dos chunks do documento
	_, _ = tx.ExecContext(ctx, `
		DELETE FROM chunks_fts WHERE chunk_id IN (SELECT id FROM chunks WHERE document_id = ?)
	`, id)

	_, _ = tx.ExecContext(ctx, `
		DELETE FROM chunks_vec WHERE chunk_id IN (SELECT id FROM chunks WHERE document_id = ?)
	`, id)

	_, _ = tx.ExecContext(ctx, `
		DELETE FROM chunks_turboquant WHERE chunk_id IN (SELECT id FROM chunks WHERE document_id = ?)
	`, id)

	// 2. Chunks relacionais
	_, err = tx.ExecContext(ctx, `
		DELETE FROM chunks WHERE document_id = ?
	`, id)
	if err != nil {
		return err
	}

	// 3. Arestas do grafo onde este documento é origem (source_id)
	_, err = tx.ExecContext(ctx, `
		DELETE FROM graph_edges WHERE source_id = ?
	`, id)
	if err != nil {
		return err
	}

	return tx.Commit()
}

// DeleteDocumentComplete remove completamente o documento, seus chunks (FTS5, vec0, turboquant)
// e arestas associadas (origem e destino) do banco SQLite
func DeleteDocumentComplete(ctx context.Context, db *sql.DB, id string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Chunks FTS5, vec0 e turboquant via subquery dos chunks do documento
	_, _ = tx.ExecContext(ctx, `
		DELETE FROM chunks_fts WHERE chunk_id IN (SELECT id FROM chunks WHERE document_id = ?)
	`, id)

	_, _ = tx.ExecContext(ctx, `
		DELETE FROM chunks_vec WHERE chunk_id IN (SELECT id FROM chunks WHERE document_id = ?)
	`, id)

	_, _ = tx.ExecContext(ctx, `
		DELETE FROM chunks_turboquant WHERE chunk_id IN (SELECT id FROM chunks WHERE document_id = ?)
	`, id)

	// 2. Chunks relacionais
	_, err = tx.ExecContext(ctx, `DELETE FROM chunks WHERE document_id = ?`, id)
	if err != nil {
		return err
	}

	// 3. Arestas do grafo onde este documento é origem ou destino
	_, err = tx.ExecContext(ctx, `DELETE FROM graph_edges WHERE source_id = ? OR target_id = ?`, id, id)
	if err != nil {
		return err
	}

	// 4. Remove o registro do documento
	_, err = tx.ExecContext(ctx, `DELETE FROM documents WHERE id = ?`, id)
	if err != nil {
		return err
	}

	// 5. Remove nó do grafo se existir
	_, _ = tx.ExecContext(ctx, `DELETE FROM graph_nodes WHERE id = ?`, id)

	return tx.Commit()
}

// PruneDeletedDocuments identifica e remove documentos sob rootDir que não constam em activeDocIDs.
// Caminhos relativos não são convertidos via filepath.Abs (portabilidade entre ambientes);
// registros legados com caminho absoluto do SO ainda respeitam o recorte por rootDir.
func PruneDeletedDocuments(ctx context.Context, db *sql.DB, rootDir string, activeDocIDs []string) ([]string, error) {
	activeAbs := make(map[string]bool, len(activeDocIDs))
	activeRel := make(map[string]bool, len(activeDocIDs))

	absRoot := ""
	cleanRoot := ""
	if strings.TrimSpace(rootDir) != "" {
		if abs, err := filepath.Abs(rootDir); err == nil {
			absRoot = filepath.Clean(abs)
		} else {
			absRoot = filepath.Clean(rootDir)
		}
		cleanRoot = store.NormalizePathKey(absRoot)
	}

	for _, id := range activeDocIDs {
		trimmed := strings.TrimSpace(id)
		if trimmed == "" {
			continue
		}
		if store.IsOSAbsPath(trimmed) {
			if absKey := store.NormalizePathKey(trimmed); absKey != "" {
				activeAbs[absKey] = true
			}
			if absRoot != "" {
				cleanID := filepath.Clean(filepath.FromSlash(strings.ReplaceAll(trimmed, `\`, "/")))
				if absID, err := filepath.Abs(cleanID); err == nil {
					cleanID = absID
				}
				if rel, err := filepath.Rel(absRoot, cleanID); err == nil {
					rk := store.NormalizeRelPathKey(rel)
					if rk != "" && rk != ".." && !strings.HasPrefix(rk, "../") && !store.IsOSAbsPath(rk) {
						activeRel[rk] = true
					}
				}
			}
			continue
		}

		rk := store.NormalizeRelPathKey(trimmed)
		if rk != "" {
			activeRel[rk] = true
			if absRoot != "" {
				if joinedKey := store.NormalizePathKey(filepath.Join(absRoot, filepath.FromSlash(rk))); joinedKey != "" {
					activeAbs[joinedKey] = true
				}
			}
		}
	}

	rows, err := db.QueryContext(ctx, `SELECT id, path FROM documents`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var toPrune []string
	for rows.Next() {
		var id, docPath string
		if err := rows.Scan(&id, &docPath); err != nil {
			continue
		}

		idAbs := store.IsOSAbsPath(id)
		pathAbs := store.IsOSAbsPath(docPath)

		if idAbs || pathAbs {
			candidate := docPath
			if !pathAbs {
				candidate = id
			}
			candKey := store.NormalizePathKey(candidate)
			if cleanRoot != "" && candKey != cleanRoot && !strings.HasPrefix(candKey, cleanRoot+"/") {
				continue
			}

			isActive := activeAbs[store.NormalizePathKey(id)] || activeAbs[store.NormalizePathKey(docPath)]
			if !isActive && absRoot != "" {
				cleanCand := filepath.Clean(filepath.FromSlash(strings.ReplaceAll(candidate, `\`, "/")))
				if absC, err := filepath.Abs(cleanCand); err == nil {
					cleanCand = absC
				}
				if rel, err := filepath.Rel(absRoot, cleanCand); err == nil {
					if rk := store.NormalizeRelPathKey(rel); rk != "" && activeRel[rk] {
						isActive = true
					}
				}
			}
			if !isActive {
				toPrune = append(toPrune, id)
			}
			continue
		}

		// Registro já relativo ao vault SQLite: verifica contra activeRel sem usar filepath.Abs.
		relID := store.NormalizeRelPathKey(id)
		relPath := store.NormalizeRelPathKey(docPath)
		if !activeRel[relID] && !activeRel[relPath] {
			toPrune = append(toPrune, id)
		}
	}

	var pruned []string
	for _, id := range toPrune {
		if err := DeleteDocumentComplete(ctx, db, id); err == nil {
			pruned = append(pruned, id)
		}
	}

	return pruned, nil
}

// InsertChunk insere um pedaço de texto no relacional, FTS5 e no sqlite-vec
func InsertChunk(ctx context.Context, db *sql.DB, chunkID, docID, content string, index int, vec []float32) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 1. Tabela relacional
	_, err = tx.ExecContext(ctx, `
		INSERT INTO chunks (id, document_id, chunk_index, content)
		VALUES (?, ?, ?, ?)
	`, chunkID, docID, index, content)
	if err != nil {
		return err
	}

	// 2. FTS5 (busca textual léxica)
	_, err = tx.ExecContext(ctx, `
		INSERT INTO chunks_fts (chunk_id, content)
		VALUES (?, ?)
	`, chunkID, content)
	if err != nil {
		return err
	}

	// 3. sqlite-vec (busca vetorial padrão float32)
	if len(vec) > 0 {
		vecBlob, err := serializeFloat32(vec)
		if err != nil {
			return fmt.Errorf("erro serializando vetor: %w", err)
		}

		_, err = tx.ExecContext(ctx, `
			INSERT INTO chunks_vec (chunk_id, embedding)
			VALUES (?, ?)
		`, chunkID, vecBlob)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// InsertTurboQuantChunk armazena o vetor quantizado em 4-bits com fator de escala
func InsertTurboQuantChunk(ctx context.Context, db *sql.DB, chunkID string, scale float32, data []byte) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO chunks_turboquant (chunk_id, scale, data)
		VALUES (?, ?, ?)
		ON CONFLICT(chunk_id) DO UPDATE SET
			scale = excluded.scale,
			data = excluded.data
	`, chunkID, scale, data)
	return err
}

// InsertEdgeWithProps cria uma conexão tipada com status epistêmico e peso no grafo
func InsertEdgeWithProps(ctx context.Context, db *sql.DB, sourceID, targetID, relation, epistemicStatus string, weight float64) error {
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
	upsertGraphNode(ctx, db, sourceID)
	upsertGraphNode(ctx, db, targetID)

	_, err := db.ExecContext(ctx, `
		INSERT INTO graph_edges (source_id, target_id, relation, epistemic_status, weight)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(source_id, target_id, relation) DO UPDATE SET
			epistemic_status = excluded.epistemic_status,
			weight = excluded.weight
	`, sourceID, targetID, relation, epistemicStatus, weight)
	return err
}

// InsertEdge cria uma conexão padrão no grafo
func InsertEdge(ctx context.Context, db *sql.DB, sourceID, targetID, relation string) error {
	return InsertEdgeWithProps(ctx, db, sourceID, targetID, relation, "EXTRACTED", 1.0)
}

// GetGodNodes calcula e retorna os nós com maior centralidade de grau no grafo SQLite
func GetGodNodes(ctx context.Context, db *sql.DB, limit int) ([]store.GodNode, error) {
	if limit <= 0 {
		limit = 10
	}

	query := `
		WITH degrees AS (
			SELECT source_id AS node_id, 0 AS in_cnt, 1 AS out_cnt FROM graph_edges
			UNION ALL
			SELECT target_id AS node_id, 1 AS in_cnt, 0 AS out_cnt FROM graph_edges
		)
		SELECT d.node_id, COALESCE(n.name, d.node_id) AS name,
		       SUM(d.in_cnt) AS in_degree,
		       SUM(d.out_cnt) AS out_degree,
		       COUNT(*) AS total_degree
		FROM degrees d
		LEFT JOIN graph_nodes n ON n.id = d.node_id
		GROUP BY d.node_id
		ORDER BY total_degree DESC, in_degree DESC
		LIMIT ?;
	`

	rows, err := db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar god nodes sqlite: %w", err)
	}
	defer rows.Close()

	var hubs []store.GodNode
	for rows.Next() {
		var h store.GodNode
		if err := rows.Scan(&h.ID, &h.Name, &h.InDegree, &h.OutDegree, &h.TotalDegree); err != nil {
			return nil, err
		}
		hubs = append(hubs, h)
	}
	return hubs, nil
}

// FindSurprisingConnections descobre conexões latentes entre notas com alta similaridade sem arestas no grafo SQLite
func FindSurprisingConnections(ctx context.Context, db *sql.DB, limit int, minSimilarity float64) ([]store.SurprisingConnection, error) {
	if limit <= 0 {
		limit = 10
	}
	if minSimilarity <= 0 {
		minSimilarity = 0.70
	}

	// 1. Carrega todas as arestas existentes para anti-join rápido em memória
	edgeRows, err := db.QueryContext(ctx, `SELECT source_id, target_id FROM graph_edges`)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar arestas sqlite: %w", err)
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

	// 2. Carrega todos os documentos
	docRows, err := db.QueryContext(ctx, `SELECT id, COALESCE(title, id) FROM documents ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar documentos sqlite: %w", err)
	}
	defer docRows.Close()

	type docInfo struct {
		id    string
		title string
	}
	var docs []docInfo
	for docRows.Next() {
		var di docInfo
		if err := docRows.Scan(&di.id, &di.title); err == nil {
			docs = append(docs, di)
		}
	}

	if len(docs) < 2 {
		return []store.SurprisingConnection{}, nil
	}

	// 3. Tenta carregar vetores float32 de chunks_vec
	docVectors := make(map[string][][]float32)
	vecRows, err := db.QueryContext(ctx, `
		SELECT c.document_id, v.embedding
		FROM chunks_vec v
		JOIN chunks c ON c.id = v.chunk_id
	`)
	if err == nil {
		defer vecRows.Close()
		for vecRows.Next() {
			var docID string
			var blob []byte
			if err := vecRows.Scan(&docID, &blob); err == nil && len(blob) > 0 {
				vec := deserializeFloat32(blob)
				if len(vec) > 0 {
					docVectors[docID] = append(docVectors[docID], vec)
				}
			}
		}
	}

	// Se chunks_vec estiver vazio, tenta carregar de chunks_turboquant descompactando
	if len(docVectors) == 0 {
		tqRows, err := db.QueryContext(ctx, `
			SELECT c.document_id, tq.scale, tq.data
			FROM chunks_turboquant tq
			JOIN chunks c ON c.id = tq.chunk_id
		`)
		if err == nil {
			defer tqRows.Close()
			// A dimensão tem que ser a do schema. O literal 768 sobreviveu à
			// migração 768 → 384 e fazia a descompressão usar o dim errado.
			tq := turboquant.NewQuantizer(embedder.EmbeddingDim)
			for tqRows.Next() {
				var docID string
				var scale float32
				var data []byte
				if err := tqRows.Scan(&docID, &scale, &data); err == nil && len(data) > 0 {
					cv := &turboquant.CompressedVector{
						Dim:   embedder.EmbeddingDim,
						Scale: scale,
						Data:  data,
					}
					vec := tq.Dequantize(cv)
					if len(vec) > 0 {
						docVectors[docID] = append(docVectors[docID], vec)
					}
				}
			}
		}
	}

	var results []store.SurprisingConnection

	if len(docVectors) > 0 {
		for i := 0; i < len(docs); i++ {
			for j := i + 1; j < len(docs); j++ {
				d1 := docs[i]
				d2 := docs[j]

				if linked[d1.id+"->"+d2.id] {
					continue
				}

				vecs1 := docVectors[d1.id]
				vecs2 := docVectors[d2.id]
				if len(vecs1) == 0 || len(vecs2) == 0 {
					continue
				}

				var maxSim float64
				for _, v1 := range vecs1 {
					for _, v2 := range vecs2 {
						sim := store.CosineSimilarity(v1, v2)
						if sim > maxSim {
							maxSim = sim
						}
					}
				}

				if maxSim >= minSimilarity {
					results = append(results, store.SurprisingConnection{
						SourceID:   d1.id,
						SourceName: d1.title,
						TargetID:   d2.id,
						TargetName: d2.title,
						Similarity: maxSim,
						Reason:     fmt.Sprintf("Alta proximidade semântica (%.0f%%) sem conexão direta no grafo", maxSim*100),
					})
				}
			}
		}
	} else {
		// Fallback léxico: Jaccard sobre o conteúdo dos chunks
		contentRows, err := db.QueryContext(ctx, `
			SELECT document_id, content FROM chunks ORDER BY document_id, chunk_index
		`)
		if err == nil {
			defer contentRows.Close()
			docContent := make(map[string]string)
			for contentRows.Next() {
				var docID, content string
				if err := contentRows.Scan(&docID, &content); err == nil {
					if existing, ok := docContent[docID]; ok {
						docContent[docID] = existing + " " + content
					} else {
						docContent[docID] = content
					}
				}
			}

			for i := 0; i < len(docs); i++ {
				for j := i + 1; j < len(docs); j++ {
					d1 := docs[i]
					d2 := docs[j]

					if linked[d1.id+"->"+d2.id] {
						continue
					}

					c1 := docContent[d1.id]
					c2 := docContent[d2.id]
					if c1 == "" || c2 == "" {
						continue
					}

					sim := store.CalculateJaccardSimilarity(c1, c2)
					if sim >= minSimilarity {
						results = append(results, store.SurprisingConnection{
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
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})

	if len(results) > limit {
		results = results[:limit]
	}
	if results == nil {
		results = []store.SurprisingConnection{}
	}
	return results, nil
}

func deserializeFloat32(b []byte) []float32 {
	n := len(b) / 4
	if n == 0 {
		return nil
	}
	res := make([]float32, n)
	for i := 0; i < n; i++ {
		bits := binary.LittleEndian.Uint32(b[i*4 : (i+1)*4])
		res[i] = math.Float32frombits(bits)
	}
	return res
}

// ComputePageRank calcula a autoridade dos nós no grafo SQLite utilizando o algoritmo PageRank ponderado
func ComputePageRank(ctx context.Context, db *sql.DB, damping float64, maxIter int) ([]store.PageRankNode, error) {
	if damping <= 0 || damping >= 1.0 {
		damping = graph.DefaultDamping
	}
	if maxIter <= 0 {
		maxIter = graph.DefaultMaxIter
	}

	// 1. Carregar nós conhecidos e mapear ID -> Nome
	nameMap := make(map[string]string)
	docRows, err := db.QueryContext(ctx, "SELECT id, title FROM documents")
	if err == nil {
		defer docRows.Close()
		for docRows.Next() {
			var id, title string
			if err := docRows.Scan(&id, &title); err == nil {
				nameMap[id] = title
			}
		}
	}

	nodeRows, err := db.QueryContext(ctx, "SELECT id, name FROM graph_nodes")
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

	// 2. Carregar arestas do grafo e calcular in/out-degrees
	inDegrees := make(map[string]int)
	outDegrees := make(map[string]int)
	nodesSet := make(map[string]bool)

	for id := range nameMap {
		nodesSet[id] = true
	}

	edgeRows, err := db.QueryContext(ctx, "SELECT source_id, target_id, COALESCE(epistemic_status, 'EXTRACTED'), COALESCE(weight, 1.0) FROM graph_edges")
	if err != nil {
		return nil, fmt.Errorf("erro ao carregar arestas para pagerank: %w", err)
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
		return []store.PageRankNode{}, nil
	}

	// 3. Executar o algoritmo de PageRank
	scores := graph.ComputePageRank(allNodes, edges, graph.PageRankOptions{
		DampingFactor: damping,
		MaxIterations: maxIter,
		Tolerance:     1e-6,
	})

	// 4. Montar slice de PageRankNode e ordenar descendentemente
	results := make([]store.PageRankNode, 0, len(scores))
	for nodeID, score := range scores {
		name := nameMap[nodeID]
		if name == "" {
			name = nodeID
		}
		results = append(results, store.PageRankNode{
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

// GetDocumentsMetadata recupera o mapa de caminhos para metadados de todos os documentos no SQLite
func GetDocumentsMetadata(ctx context.Context, db *sql.DB) (map[string]store.DocumentMeta, error) {
	rows, err := db.QueryContext(ctx, "SELECT id, path, updated_at, COALESCE(mtime, 0), COALESCE(content_hash, '') FROM documents")
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar metadados de documentos: %w", err)
	}
	defer rows.Close()

	metaMap := make(map[string]store.DocumentMeta)
	for rows.Next() {
		var meta store.DocumentMeta
		if err := rows.Scan(&meta.ID, &meta.Path, &meta.UpdatedAt, &meta.MTime, &meta.ContentHash); err != nil {
			return nil, fmt.Errorf("erro ao ler metadados do documento: %w", err)
		}
		cleanPath := filepath.Clean(meta.Path)
		metaMap[cleanPath] = meta
	}

	return metaMap, nil
}

// ListDocumentTitles retorna os títulos (fallback para IDs) de todos os documentos
// indexados num repositório. Usado pelo fuzzy resolve de tags no indexer para apontar
// edges `tagged_as` para notas existentes quando o título da tag bate com basename/slug.
func ListDocumentTitles(ctx context.Context, db *sql.DB, repo string) ([]string, error) {
	rows, err := db.QueryContext(ctx, "SELECT COALESCE(title, id) FROM documents")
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
