package store

import (
	"context"
	"path/filepath"
	"strings"
)

type pgAbsDocCandidate struct {
	id           string
	path         string
	siblingID    string
	siblingTitle string
}

// CleanupAbsoluteDocumentPathsPostgres remove registros legados cujos `id` ou `path`
// sejam caminhos absolutos do sistema operacional (`^[A-Za-z]:[/\\]`, `/` inicial ou `\`),
// quando sob rootDir (ou em qualquer escopo do repo se rootDir == "") ou quando houver um
// registro relativo irmão equivalente. Limpa chunks, tags, propriedades e reescreve
// ou remove arestas e nós órfãos legados.
func (s *PostgresStore) CleanupAbsoluteDocumentPathsPostgres(ctx context.Context, repo, rootDir string) (int, error) {
	if s == nil || s.db == nil {
		return 0, nil
	}
	if repo == "" {
		repo = "default"
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT id, path, COALESCE(title, '') FROM documents WHERE repository = $1`,
		repo,
	)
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
		cleanRoot = NormalizePathKey(absRoot)
	}

	relByKey := make(map[string]relDoc, len(relatives)*2)
	for _, r := range relatives {
		if rk := NormalizeRelPathKey(r.id); rk != "" {
			relByKey[rk] = r
		}
		if pk := NormalizeRelPathKey(r.path); pk != "" {
			relByKey[pk] = r
		}
	}

	var targets []pgAbsDocCandidate
	for _, row := range absRows {
		candPath := row.path
		if !isLegacyAbsoluteDocPath(candPath) {
			candPath = row.id
		}

		var sibling relDoc
		foundSibling := false

		if absRoot != "" {
			cleanCand := filepath.Clean(filepath.FromSlash(strings.ReplaceAll(candPath, `\`, "/")))
			if rel, err := filepath.Rel(absRoot, cleanCand); err == nil {
				rk := NormalizeRelPathKey(rel)
				if r, ok := relByKey[rk]; ok {
					sibling = r
					foundSibling = true
				}
			}
		}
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
			candKey := NormalizePathKey(candPath)
			withinRoot = candKey == cleanRoot || strings.HasPrefix(candKey, cleanRoot+"/")
		}

		if cleanRoot == "" || withinRoot || foundSibling {
			targets = append(targets, pgAbsDocCandidate{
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

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	cleaned := 0
	for _, target := range targets {
		if target.siblingID != "" && target.siblingID != target.id {
			sibName := target.siblingTitle
			if strings.TrimSpace(sibName) == "" {
				sibName = target.siblingID
			}
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO graph_nodes (id, repository, type, name) VALUES ($1, $2, 'note', $3) ON CONFLICT (repository, id) DO NOTHING`,
				target.siblingID, repo, sibName,
			); err != nil {
				return 0, err
			}

			if _, err := tx.ExecContext(ctx,
				`UPDATE document_tags SET resolved_doc_id = $1 WHERE repository = $2 AND resolved_doc_id = $3`,
				target.siblingID, repo, target.id,
			); err != nil {
				return 0, err
			}

			if _, err := tx.ExecContext(ctx, `
				DELETE FROM graph_edges g
				WHERE g.repository = $1
				  AND g.source_id = $2
				  AND (g.target_id = $3 OR EXISTS (
				      SELECT 1 FROM graph_edges g2
				      WHERE g2.repository = $1 AND g2.source_id = $3 AND g2.target_id = g.target_id AND g2.relation = g.relation
				  ))
			`, repo, target.id, target.siblingID); err != nil {
				return 0, err
			}
			if _, err := tx.ExecContext(ctx,
				`UPDATE graph_edges SET source_id = $1 WHERE repository = $2 AND source_id = $3`,
				target.siblingID, repo, target.id,
			); err != nil {
				return 0, err
			}

			if _, err := tx.ExecContext(ctx, `
				DELETE FROM graph_edges g
				WHERE g.repository = $1
				  AND g.target_id = $2
				  AND (g.source_id = $3 OR EXISTS (
				      SELECT 1 FROM graph_edges g2
				      WHERE g2.repository = $1 AND g2.target_id = $3 AND g2.source_id = g.source_id AND g2.relation = g.relation
				  ))
			`, repo, target.id, target.siblingID); err != nil {
				return 0, err
			}
			if _, err := tx.ExecContext(ctx,
				`UPDATE graph_edges SET target_id = $1 WHERE repository = $2 AND target_id = $3`,
				target.siblingID, repo, target.id,
			); err != nil {
				return 0, err
			}
		} else {
			if _, err := tx.ExecContext(ctx,
				`UPDATE document_tags SET resolved_doc_id = NULL WHERE repository = $1 AND resolved_doc_id = $2`,
				repo, target.id,
			); err != nil {
				return 0, err
			}
		}

		if _, err := tx.ExecContext(ctx,
			`DELETE FROM graph_edges WHERE repository = $1 AND (source_id = $2 OR target_id = $2)`,
			repo, target.id,
		); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM chunks WHERE repository = $1 AND document_id = $2`,
			repo, target.id,
		); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM document_tags WHERE repository = $1 AND document_id = $2`,
			repo, target.id,
		); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM document_properties WHERE repository = $1 AND document_id = $2`,
			repo, target.id,
		); err != nil {
			return 0, err
		}
		res, err := tx.ExecContext(ctx,
			`DELETE FROM documents WHERE repository = $1 AND id = $2`,
			repo, target.id,
		)
		if err != nil {
			return 0, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			cleaned += int(n)
		}
		if _, err := tx.ExecContext(ctx,
			`DELETE FROM graph_nodes WHERE repository = $1 AND id = $2 AND type <> 'code_symbol'`,
			repo, target.id,
		); err != nil {
			return 0, err
		}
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
	return IsOSAbsPath(trimmed) || strings.HasPrefix(trimmed, `\`)
}
