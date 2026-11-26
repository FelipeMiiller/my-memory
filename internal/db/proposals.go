package db

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/FelipeMiiller/my-memory/internal/store"
)

// NoteProposalRecord representa uma proposta persistida de alteração de Markdown (ADR-069, ADR-073).
type NoteProposalRecord = store.NoteProposalRecord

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
func NormalizeRelativePath(raw string) (string, error) {
	return store.NormalizeProposalPath(raw)
}

// NormalizeTargetFiles valida, normaliza para POSIX relativo e deduplica a lista de arquivos alvo.
func NormalizeTargetFiles(files []string) ([]string, error) {
	return store.NormalizeProposalTargetFiles(files)
}

// InsertProposal persiste ou atualiza uma proposta de alteração em note_proposals no SQLite.
func InsertProposal(ctx context.Context, database *sql.DB, rec NoteProposalRecord) error {
	if database == nil {
		return fmt.Errorf("banco SQLite nulo")
	}

	prepared, targetJSON, err := store.PrepareProposalRecord(rec)
	if err != nil {
		return err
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
	`, prepared.ID, prepared.Repository, targetJSON, prepared.Operation, prepared.Title, prepared.Heading, prepared.Content, prepared.Status, prepared.CreatedAt)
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
		files, err := store.DecodeProposalTargetFiles(targetJSON, rec.ID)
		if err != nil {
			return nil, err
		}
		rec.TargetFiles = files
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
