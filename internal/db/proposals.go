package db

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

const proposalTableDDL = `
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
`

// EnsureProposalTables garante que a tabela note_proposals e seu índice existam no SQLite.
func EnsureProposalTables(ctx context.Context, database *sql.DB) error {
	if database == nil {
		return fmt.Errorf("banco SQLite nulo")
	}
	if _, err := database.ExecContext(ctx, proposalTableDDL); err != nil {
		return fmt.Errorf("erro ao garantir tabela note_proposals: %w", err)
	}
	return nil
}

// NormalizeRelativePath valida e normaliza um caminho de arquivo para POSIX relativo estrito.
// Rejeita caminhos vazios, traversal ('..'), letras de unidade (ex: 'C:\') e caminhos absolutos ('/...').
func NormalizeRelativePath(raw string) (string, error) {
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

// NormalizeTargetFiles valida, normaliza para POSIX relativo e deduplica a lista de arquivos alvo.
func NormalizeTargetFiles(files []string) ([]string, error) {
	if len(files) == 0 {
		return nil, fmt.Errorf("target_files não pode ser vazio")
	}

	seen := make(map[string]bool, len(files))
	normalized := make([]string, 0, len(files))
	for _, f := range files {
		rel, err := NormalizeRelativePath(f)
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

// InsertProposal persiste ou atualiza uma proposta de alteração em note_proposals no SQLite.
func InsertProposal(ctx context.Context, database *sql.DB, rec NoteProposalRecord) error {
	if database == nil {
		return fmt.Errorf("banco SQLite nulo")
	}

	repo := strings.TrimSpace(rec.Repository)
	if repo == "" {
		return fmt.Errorf("proposta sem repository")
	}
	op := strings.TrimSpace(rec.Operation)
	if op == "" {
		return fmt.Errorf("proposta sem operation")
	}

	targetFiles, err := NormalizeTargetFiles(rec.TargetFiles)
	if err != nil {
		return err
	}
	targetJSON, err := json.Marshal(targetFiles)
	if err != nil {
		return fmt.Errorf("erro ao serializar target_files: %w", err)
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

	_, err = database.ExecContext(ctx, `
		INSERT INTO note_proposals (id, repository, target_files, operation, title, heading, content, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			repository = excluded.repository,
			target_files = excluded.target_files,
			operation = excluded.operation,
			title = excluded.title,
			heading = excluded.heading,
			content = excluded.content,
			status = excluded.status,
			created_at = excluded.created_at
	`, id, repo, string(targetJSON), op, rec.Title, rec.Heading, rec.Content, status, createdAt)
	if err != nil {
		return fmt.Errorf("erro ao inserir proposta no sqlite: %w", err)
	}
	return nil
}

// ListProposals retorna propostas registradas no SQLite com filtros opcionais por repository e status.
func ListProposals(ctx context.Context, database *sql.DB, repository, status string) ([]NoteProposalRecord, error) {
	if database == nil {
		return nil, fmt.Errorf("banco SQLite nulo")
	}

	repo := strings.TrimSpace(repository)
	st := strings.TrimSpace(status)

	rows, err := database.QueryContext(ctx, `
		SELECT id, repository, target_files, operation, title, heading, content, status, created_at
		FROM note_proposals
		WHERE (? = '' OR repository = ?)
		  AND (? = '' OR status = ?)
		ORDER BY created_at ASC, rowid ASC
	`, repo, repo, st, st)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar propostas no sqlite: %w", err)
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
			return nil, fmt.Errorf("erro ao escanear proposta no sqlite: %w", err)
		}
		if err := json.Unmarshal([]byte(targetJSON), &rec.TargetFiles); err != nil {
			return nil, fmt.Errorf("erro ao decodificar target_files da proposta %q: %w", rec.ID, err)
		}
		if rec.TargetFiles == nil {
			rec.TargetFiles = []string{}
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar propostas no sqlite: %w", err)
	}
	return out, nil
}

// UpdateProposalStatus atualiza o status de uma proposta existente no SQLite.
func UpdateProposalStatus(ctx context.Context, database *sql.DB, id, status string) error {
	if database == nil {
		return fmt.Errorf("banco SQLite nulo")
	}
	cleanID := strings.TrimSpace(id)
	cleanStatus := strings.TrimSpace(status)
	if cleanID == "" || cleanStatus == "" {
		return fmt.Errorf("id e status são obrigatórios")
	}

	res, err := database.ExecContext(ctx, `
		UPDATE note_proposals SET status = ? WHERE id = ?
	`, cleanStatus, cleanID)
	if err != nil {
		return fmt.Errorf("erro ao atualizar status da proposta no sqlite: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return fmt.Errorf("proposta %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	return nil
}
