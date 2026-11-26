package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// DocumentProperty representa uma propriedade chave-valor extraída do frontmatter
// YAML de um documento Markdown (ADR-056).
type DocumentProperty struct {
	DocumentID string `json:"document_id"`
	Key        string `json:"key"`
	Value      string `json:"value"`
	ValueType  string `json:"value_type"`
}

// PropertiesFromMap converte um mapa genérico de frontmatter YAML em uma lista
// normalizada de DocumentProperty.
func PropertiesFromMap(documentID string, props map[string]any) []DocumentProperty {
	if len(props) == 0 {
		return nil
	}
	out := make([]DocumentProperty, 0, len(props))
	for k, v := range props {
		key := strings.TrimSpace(k)
		if key == "" {
			continue
		}
		valStr, valType := encodePropertyValue(v)
		out = append(out, DocumentProperty{
			DocumentID: documentID,
			Key:        key,
			Value:      valStr,
			ValueType:  valType,
		})
	}
	return out
}

func encodePropertyValue(v any) (string, string) {
	switch tv := v.(type) {
	case string:
		return tv, "string"
	case bool:
		if tv {
			return "true", "boolean"
		}
		return "false", "boolean"
	case int, int64, float64:
		return fmt.Sprintf("%v", tv), "number"
	default:
		b, err := json.Marshal(tv)
		if err != nil {
			return fmt.Sprintf("%v", tv), "string"
		}
		return string(b), "json"
	}
}

// InsertDocumentProperties substitui as propriedades de frontmatter de um documento no Postgres (ADR-056).
func (p *PostgresStore) InsertDocumentProperties(ctx context.Context, repo, documentID string, props []DocumentProperty) error {
	if documentID == "" {
		return fmt.Errorf("documento sem id para propriedades")
	}

	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("erro ao iniciar transação de propriedades no postgres: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM document_properties WHERE repository = $1 AND document_id = $2
	`, repo, documentID); err != nil {
		return fmt.Errorf("erro ao limpar propriedades anteriores no postgres: %w", err)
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
			INSERT INTO document_properties (repository, document_id, key, value, value_type)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (repository, document_id, key) DO UPDATE
			SET value = EXCLUDED.value, value_type = EXCLUDED.value_type
		`, repo, documentID, key, prop.Value, vType); err != nil {
			return fmt.Errorf("erro ao inserir propriedade no postgres: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("erro ao commitar propriedades no postgres: %w", err)
	}
	return nil
}

// GetDocumentProperties lista todas as propriedades de um documento no Postgres.
func (p *PostgresStore) GetDocumentProperties(ctx context.Context, repo, documentID string) ([]DocumentProperty, error) {
	rows, err := p.db.QueryContext(ctx, `
		SELECT document_id, key, value, value_type
		FROM document_properties
		WHERE repository = $1 AND document_id = $2
		ORDER BY key ASC
	`, repo, documentID)
	if err != nil {
		return nil, fmt.Errorf("erro ao consultar propriedades no postgres: %w", err)
	}
	defer rows.Close()

	var out []DocumentProperty
	for rows.Next() {
		var prop DocumentProperty
		if err := rows.Scan(&prop.DocumentID, &prop.Key, &prop.Value, &prop.ValueType); err != nil {
			return nil, fmt.Errorf("erro ao escanear propriedade no postgres: %w", err)
		}
		out = append(out, prop)
	}
	return out, rows.Err()
}
