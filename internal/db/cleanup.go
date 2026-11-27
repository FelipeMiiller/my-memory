package db

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"

	"github.com/FelipeMiiller/my-memory/internal/store"
)

type absDocCandidate struct {
	id           string
	path         string
	siblingID    string
	siblingTitle string
}

// CleanupAbsoluteDocumentPathsSQLite remove registros legados cujos `id` ou `path`
// sejam caminhos absolutos do sistema operacional (`^[A-Za-z]:[/\\]`, `/` inicial ou `\`),
// quando sob rootDir (ou em qualquer escopo se rootDir == "") ou quando houver um
// registro relativo irmão equivalente. Limpa chunks, tags, propriedades e reescreve
// ou remove arestas e nós órfãos legados.
func CleanupAbsoluteDocumentPathsSQLite(ctx context.Context, database *sql.DB, rootDir string) (int, error) {
	if database == nil {
		return 0, nil
	}

	rows, err := database.QueryContext(ctx, `SELECT id, path, COALESCE(title, '') FROM documents`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	type relDoc struct {
		id    string
		path  string
		title string
	}
	var relatives []relDoc
	var absRows []struct {
		id   string
		path string
	}

	for rows.Next() {
		var id, docPath, title string
		if err := rows.Scan(&id, &docPath, &title); err != nil {
			continue
		}
		if isLegacyAbsoluteDocPath(id) || isLegacyAbsoluteDocPath(docPath) {
			absRows = append(absRows, struct {
				id   string
				path string
			}{id: id, path: docPath})
		} else {
			relatives = append(relatives, relDoc{id: id, path: docPath, title: title})
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	cleanRoot := ""
	absRoot := ""
	if strings.TrimSpace(rootDir) != "" {
		if a, err := filepath.Abs(rootDir); err == nil {
			absRoot = filepath.Clean(a)
		} else {
			absRoot = filepath.Clean(rootDir)
		}
		cleanRoot = store.NormalizePathKey(absRoot)
	}

	// Constrói índice de irmãos relativos (id/path -> relDoc)
	relByKey := make(map[string]relDoc, len(relatives)*2)
	for _, r := range relatives {
		if rk := store.NormalizeRelPathKey(r.id); rk != "" {
			relByKey[rk] = r
		}
		if pk := store.NormalizeRelPathKey(r.path); pk != "" {
			relByKey[pk] = r
		}
	}

	var targets []absDocCandidate
	for _, row := range absRows {
		candPath := row.path
		if !isLegacyAbsoluteDocPath(candPath) {
			candPath = row.id
		}

		var sibling relDoc
		foundSibling := false

		// 1. Tenta resolver via rootDir se possível
		if absRoot != "" {
			cleanCand := filepath.Clean(filepath.FromSlash(strings.ReplaceAll(candPath, `\`, "/")))
			if rel, err := filepath.Rel(absRoot, cleanCand); err == nil {
				rk := store.NormalizeRelPathKey(rel)
				if r, ok := relByKey[rk]; ok {
					sibling = r
					foundSibling = true
				}
			}
		}
		// 2. Fallback por sufixo com fronteira de segmento contra irmãos relativos existentes
		if !foundSibling {
			normAbs := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(candPath), `\`, "/"))
			bestLen := 0
			for rk, r := range relByKey {
				if len(rk) > bestLen && (normAbs == rk || strings.HasSuffix(normAbs, "/"+rk)) {
					sibling = r
					foundSibling = true
					bestLen = len(rk)
				}
			}
		}

		withinRoot := true
		if cleanRoot != "" {
			candKey := store.NormalizePathKey(candPath)
			withinRoot = candKey == cleanRoot || strings.HasPrefix(candKey, cleanRoot+"/")
		}

		if cleanRoot == "" || withinRoot || foundSibling {
			targets = append(targets, absDocCandidate{
				id:           row.id,
				path:         row.path,
				siblingID:    sibling.id,
				siblingTitle: sibling.title,
			})
		}
	}

	if len(targets) == 0 {
		return 0, nil
	}

	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	cleaned := 0
	for _, target := range targets {
		if target.siblingID != "" && target.siblingID != target.id {
			sibName := target.siblingTitle
			if strings.TrimSpace(sibName) == "" {
				sibName = target.siblingID
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT OR IGNORE INTO graph_nodes (id, type, name) VALUES (?, 'note', ?)`,
				target.siblingID, sibName,
			); err != nil {
				return 0, err
			}

			// Reescreve referências em tags apontando para o documento legado
			_, _ = tx.ExecContext(ctx,
				`UPDATE document_tags SET resolved_doc_id = ? WHERE resolved_doc_id = ?`,
				target.siblingID, target.id,
			)

			// Remove arestas de origem que conflitariam após reescrita ou virariam self-loop
			_, _ = tx.ExecContext(ctx, `
				DELETE FROM graph_edges
				WHERE source_id = ?
				  AND (target_id = ? OR EXISTS (
				      SELECT 1 FROM graph_edges g2
				      WHERE g2.source_id = ? AND g2.target_id = graph_edges.target_id AND g2.relation = graph_edges.relation
				  ))
			`, target.id, target.siblingID, target.siblingID)
			_, _ = tx.ExecContext(ctx,
				`UPDATE graph_edges SET source_id = ? WHERE source_id = ?`,
				target.siblingID, target.id,
			)

			// Remove arestas de destino que conflitariam após reescrita ou virariam self-loop
			_, _ = tx.ExecContext(ctx, `
				DELETE FROM graph_edges
				WHERE target_id = ?
				  AND (source_id = ? OR EXISTS (
				      SELECT 1 FROM graph_edges g2
				      WHERE g2.target_id = ? AND g2.source_id = graph_edges.source_id AND g2.relation = graph_edges.relation
				  ))
			`, target.id, target.siblingID, target.siblingID)
			_, _ = tx.ExecContext(ctx,
				`UPDATE graph_edges SET target_id = ? WHERE target_id = ?`,
				target.siblingID, target.id,
			)
		} else {
			_, _ = tx.ExecContext(ctx, `UPDATE document_tags SET resolved_doc_id = NULL WHERE resolved_doc_id = ?`, target.id)
		}

		// Remove qualquer aresta remanescente ligada ao id absoluto legado
		if _, err := tx.ExecContext(ctx, `DELETE FROM graph_edges WHERE source_id = ? OR target_id = ?`, target.id, target.id); err != nil {
			return 0, err
		}

		// Limpa chunks (FTS5, vec0, turboquant e tabela relacional)
		_, _ = tx.ExecContext(ctx, `DELETE FROM chunks_fts WHERE chunk_id IN (SELECT id FROM chunks WHERE document_id = ?)`, target.id)
		_, _ = tx.ExecContext(ctx, `DELETE FROM chunks_vec WHERE chunk_id IN (SELECT id FROM chunks WHERE document_id = ?)`, target.id)
		_, _ = tx.ExecContext(ctx, `DELETE FROM chunks_turboquant WHERE chunk_id IN (SELECT id FROM chunks WHERE document_id = ?)`, target.id)
		if _, err := tx.ExecContext(ctx, `DELETE FROM chunks WHERE document_id = ?`, target.id); err != nil {
			return 0, err
		}

		_, _ = tx.ExecContext(ctx, `DELETE FROM document_tags WHERE document_id = ?`, target.id)
		_, _ = tx.ExecContext(ctx, `DELETE FROM document_properties WHERE document_id = ?`, target.id)

		res, err := tx.ExecContext(ctx, `DELETE FROM documents WHERE id = ?`, target.id)
		if err != nil {
			return 0, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			cleaned += int(n)
		}

		_, _ = tx.ExecContext(ctx, `DELETE FROM graph_nodes WHERE id = ? AND type <> 'code_symbol'`, target.id)
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return cleaned, nil
}

func isLegacyAbsoluteDocPath(p string) bool {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return false
	}
	return store.IsOSAbsPath(trimmed) || strings.HasPrefix(trimmed, `\`)
}
