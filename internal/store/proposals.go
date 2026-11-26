package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// NoteProposalRecord representa uma proposta persistida de alteração de Markdown (ADR-069, ADR-073).
type NoteProposalRecord struct {
	ID          string   `json:"id"`
	Repository  string   `json:"repository"`
	TargetFiles []string `json:"target_files"`
	Operation   string   `json:"operation"`
	Title       string   `json:"title,omitempty"`
	Heading     string   `json:"heading,omitempty"`
	Content     string   `json:"content"`
	Status      string   `json:"status"`
	CreatedAt   string   `json:"created_at"`
}

// NormalizeProposalPath valida e normaliza um caminho de arquivo para POSIX relativo estrito.
// Rejeita caminhos vazios, traversal ('..'), letras de unidade (ex: 'C:\') e caminhos absolutos ('/...').
func NormalizeProposalPath(raw string) (string, error) {
	if strings.ContainsRune(raw, '\x00') {
		return "", fmt.Errorf("caminho contém byte nulo")
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", fmt.Errorf("caminho alvo não pode ser vazio")
	}

	slash := strings.ReplaceAll(trimmed, "\\", "/")
	if strings.HasPrefix(slash, "/") || filepath.IsAbs(trimmed) {
		return "", fmt.Errorf("caminho absoluto não permitido (%q): use caminho relativo à raiz do repositório", raw)
	}
	if hasDrivePrefix(slash) {
		return "", fmt.Errorf("caminho com letra de unidade não permitido (%q): use caminho relativo à raiz do repositório", raw)
	}

	for _, seg := range strings.Split(slash, "/") {
		if seg == ".." {
			return "", fmt.Errorf("path traversal ('..') não permitido em %q", raw)
		}
	}

	cleaned := path.Clean(slash)
	if cleaned == "" || cleaned == "." || cleaned == ".." ||
		strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") || hasDrivePrefix(cleaned) {
		return "", fmt.Errorf("caminho relativo inválido (%q)", raw)
	}

	return cleaned, nil
}

func hasDrivePrefix(p string) bool {
	if len(p) < 2 {
		return false
	}
	c := p[0]
	return ((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) && p[1] == ':'
}

// NormalizeProposalTargetFiles valida, normaliza para POSIX relativo e deduplica a lista de arquivos alvo.
func NormalizeProposalTargetFiles(files []string) ([]string, error) {
	if len(files) == 0 {
		return nil, fmt.Errorf("target_files não pode ser vazio")
	}

	seen := make(map[string]bool, len(files))
	normalized := make([]string, 0, len(files))
	for _, f := range files {
		rel, err := NormalizeProposalPath(f)
		if err != nil {
			return nil, err
		}
		if !seen[rel] {
			seen[rel] = true
			normalized = append(normalized, rel)
		}
	}
	return normalized, nil
}

// PrepareProposalRecord normaliza campos padrão e serializa target_files para JSON.
func PrepareProposalRecord(rec NoteProposalRecord) (NoteProposalRecord, string, error) {
	repo := strings.TrimSpace(rec.Repository)
	if repo == "" {
		return NoteProposalRecord{}, "", fmt.Errorf("proposta sem repository")
	}
	op := strings.TrimSpace(rec.Operation)
	if op == "" {
		return NoteProposalRecord{}, "", fmt.Errorf("proposta sem operation")
	}

	targetFiles, err := NormalizeProposalTargetFiles(rec.TargetFiles)
	if err != nil {
		return NoteProposalRecord{}, "", err
	}
	targetJSON, err := json.Marshal(targetFiles)
	if err != nil {
		return NoteProposalRecord{}, "", fmt.Errorf("erro ao serializar target_files: %w", err)
	}

	id := strings.TrimSpace(rec.ID)
	if id == "" {
		id = "prop_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	}
	status := strings.TrimSpace(rec.Status)
	if status == "" {
		status = "pending_review"
	}
	createdAt := strings.TrimSpace(rec.CreatedAt)
	if createdAt == "" {
		createdAt = time.Now().UTC().Format(time.RFC3339)
	}

	prepared := NoteProposalRecord{
		ID:          id,
		Repository:  repo,
		TargetFiles: targetFiles,
		Operation:   op,
		Title:       rec.Title,
		Heading:     rec.Heading,
		Content:     rec.Content,
		Status:      status,
		CreatedAt:   createdAt,
	}
	return prepared, string(targetJSON), nil
}

// DecodeProposalTargetFiles desserializa a coluna JSON target_files garantindo slice não nulo.
func DecodeProposalTargetFiles(targetJSON, proposalID string) ([]string, error) {
	var files []string
	if err := json.Unmarshal([]byte(targetJSON), &files); err != nil {
		return nil, fmt.Errorf("erro ao decodificar target_files da proposta %q: %w", proposalID, err)
	}
	if files == nil {
		files = []string{}
	}
	return files, nil
}

// InsertProposal persiste ou atualiza uma proposta de alteração em note_proposals no PostgreSQL.
func (s *PostgresStore) InsertProposal(ctx context.Context, rec NoteProposalRecord) error {
	if s == nil || s.db == nil {
		return fmt.Errorf("PostgresStore não inicializado")
	}

	prepared, targetJSON, err := PrepareProposalRecord(rec)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO note_proposals (id, repository, target_files, operation, title, heading, content, status, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (id) DO UPDATE SET
			repository = EXCLUDED.repository,
			target_files = EXCLUDED.target_files,
			operation = EXCLUDED.operation,
			title = EXCLUDED.title,
			heading = EXCLUDED.heading,
			content = EXCLUDED.content,
			status = EXCLUDED.status,
			created_at = EXCLUDED.created_at
	`, prepared.ID, prepared.Repository, targetJSON, prepared.Operation, prepared.Title, prepared.Heading, prepared.Content, prepared.Status, prepared.CreatedAt)
	if err != nil {
		return fmt.Errorf("erro ao inserir proposta no postgres: %w", err)
	}
	return nil
}

// ListProposals retorna propostas registradas no PostgreSQL com filtros opcionais por repository e status.
func (s *PostgresStore) ListProposals(ctx context.Context, repository, status string) ([]NoteProposalRecord, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("PostgresStore não inicializado")
	}

	repo := strings.TrimSpace(repository)
	st := strings.TrimSpace(status)

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, repository, target_files, operation, title, heading, content, status, created_at
		FROM note_proposals
		WHERE ($1 = '' OR repository = $1)
		  AND ($2 = '' OR status = $2)
		ORDER BY created_at ASC, id ASC
	`, repo, st)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar propostas no postgres: %w", err)
	}
	defer rows.Close()

	out := make([]NoteProposalRecord, 0)
	for rows.Next() {
		var rec NoteProposalRecord
		var targetJSON string
		if err := rows.Scan(
			&rec.ID,
			&rec.Repository,
			&targetJSON,
			&rec.Operation,
			&rec.Title,
			&rec.Heading,
			&rec.Content,
			&rec.Status,
			&rec.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("erro ao escanear proposta no postgres: %w", err)
		}
		files, err := DecodeProposalTargetFiles(targetJSON, rec.ID)
		if err != nil {
			return nil, err
		}
		rec.TargetFiles = files
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar propostas no postgres: %w", err)
	}
	return out, nil
}

// UpdateProposalStatus atualiza o status de uma proposta existente no PostgreSQL.
func (s *PostgresStore) UpdateProposalStatus(ctx context.Context, id, status string) error {
	if s == nil || s.db == nil {
		return fmt.Errorf("PostgresStore não inicializado")
	}

	cleanID := strings.TrimSpace(id)
	cleanStatus := strings.TrimSpace(status)
	if cleanID == "" || cleanStatus == "" {
		return fmt.Errorf("id e status são obrigatórios")
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE note_proposals SET status = $1 WHERE id = $2
	`, cleanStatus, cleanID)
	if err != nil {
		return fmt.Errorf("erro ao atualizar status da proposta no postgres: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return fmt.Errorf("proposta %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	return nil
}
