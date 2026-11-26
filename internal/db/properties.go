package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/FelipeMiiller/my-memory/internal/store"
)

// InsertDocumentProperties substitui as propriedades de frontmatter YAML de um
// documento no SQLite (ADR-056).
func InsertDocumentProperties(ctx context.Context, database *sql.DB, documentID string, props []store.DocumentProperty) error {
	if documentID == "" {
		return fmt.Errorf("documento sem id para propriedades")
	}

	tx, err := database.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("erro ao iniciar transação de propriedades no sqlite: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM document_properties WHERE document_id = ?
	`, documentID); err != nil {
		return fmt.Errorf("erro ao limpar propriedades anteriores no sqlite: %w", err)
	}

	for _, prop := range props {
		key := strings.TrimSpace(prop.Key)
		if key == "" {
			continue
		}
		vType := prop.ValueType
		if vType == "" {
			vType = "string"
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO document_properties (document_id, key, value, value_type)
			VALUES (?, ?, ?, ?)
			ON CONFLICT(document_id, key) DO UPDATE
			SET value = excluded.value, value_type = excluded.value_type
		`, documentID, key, prop.Value, vType); err != nil {
			return fmt.Errorf("erro ao inserir propriedade no sqlite: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("erro ao commitar propriedades no sqlite: %w", err)
	}
	return nil
}

// GetDocumentProperties retorna todas as propriedades de um documento no SQLite.
func GetDocumentProperties(ctx context.Context, database *sql.DB, documentID string) ([]store.DocumentProperty, error) {
	rows, err := database.QueryContext(ctx, `
		SELECT document_id, key, value, value_type
		FROM document_properties
		WHERE document_id = ?
		ORDER BY key ASC
	`, documentID)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar propriedades no sqlite: %w", err)
	}
	defer rows.Close()

	var out []store.DocumentProperty
	for rows.Next() {
		var prop store.DocumentProperty
		if err := rows.Scan(&prop.DocumentID, &prop.Key, &prop.Value, &prop.ValueType); err != nil {
			return nil, fmt.Errorf("erro ao escanear propriedade no sqlite: %w", err)
		}
		out = append(out, prop)
	}
	return out, rows.Err()
}

// DeleteDocumentProperties remove todas as propriedades de um documento no SQLite.
func DeleteDocumentProperties(ctx context.Context, database *sql.DB, documentID string) error {
	_, err := database.ExecContext(ctx, `DELETE FROM document_properties WHERE document_id = ?`, documentID)
	if err != nil {
		return fmt.Errorf("erro ao apagar propriedades no sqlite: %w", err)
	}
	return nil
}

// QueryDocumentsByProperty busca IDs de documentos que possuem uma propriedade com chave (e valor opcional).
func QueryDocumentsByProperty(ctx context.Context, database *sql.DB, key, value string) ([]string, error) {
	var rows *sql.Rows
	var err error
	if strings.TrimSpace(value) != "" {
		rows, err = database.QueryContext(ctx, `
			SELECT document_id FROM document_properties WHERE key = ? AND value = ? ORDER BY document_id ASC
		`, key, value)
	} else {
		rows, err = database.QueryContext(ctx, `
			SELECT document_id FROM document_properties WHERE key = ? ORDER BY document_id ASC
		`, key)
	}
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar documentos por propriedade no sqlite: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("erro ao escanear document_id por propriedade: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
