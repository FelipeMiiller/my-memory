package store

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/FelipeMiiller/my-memory/internal/pgtest"
)

func TestPostgresSchema_NoteProposals(t *testing.T) {
	if !strings.Contains(PostgresSchema, "CREATE TABLE IF NOT EXISTS note_proposals") {
		t.Fatal("PostgresSchema deve conter CREATE TABLE IF NOT EXISTS note_proposals")
	}
	if !strings.Contains(PostgresSchema, "ALTER TABLE note_proposals ADD COLUMN IF NOT EXISTS target_files") {
		t.Fatal("PostgresSchema deve conter migração retrocompatível para target_files")
	}
	if !strings.Contains(PostgresSchema, "idx_note_proposals_repo_created") {
		t.Fatal("PostgresSchema deve conter índice idx_note_proposals_repo_created")
	}
}

func newSQLiteBackedPostgresStore(t *testing.T) *PostgresStore {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open sqlite :memory: falhou: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`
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
	`)
	if err != nil {
		t.Fatalf("criar tabela note_proposals em memória falhou: %v", err)
	}
	return &PostgresStore{db: db}
}

func TestPostgresStore_Proposals_SQLiteBacked(t *testing.T) {
	ctx := context.Background()
	s := newSQLiteBackedPostgresStore(t)

	// 1. Insert com normalização POSIX relativa e deduplicação
	err := s.InsertProposal(ctx, NoteProposalRecord{
		ID:          "prop_pg_1",
		Repository:  "repo_one",
		TargetFiles: []string{`docs\adr\069.md`, "./docs/adr/069.md", "AGENTS.md"},
		Operation:   "write",
		Title:       "Proposta 1",
		Content:     "Conteúdo proposto.",
		CreatedAt:   "2026-11-26T10:00:00Z",
	})
	if err != nil {
		t.Fatalf("InsertProposal 1 falhou: %v", err)
	}

	err = s.InsertProposal(ctx, NoteProposalRecord{
		ID:          "prop_pg_2",
		Repository:  "repo_two",
		TargetFiles: []string{"cmd/mem/main.go"},
		Operation:   "append",
		Heading:     "## Observações",
		Content:     "Detalhes.",
		Status:      "approved",
		CreatedAt:   "2026-11-26T11:00:00Z",
	})
	if err != nil {
		t.Fatalf("InsertProposal 2 falhou: %v", err)
	}

	// 2. Listagem sem filtro
	all, err := s.ListProposals(ctx, "", "")
	if err != nil {
		t.Fatalf("ListProposals(all) falhou: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("esperava 2 propostas, obteve %d", len(all))
	}
	wantFiles := []string{"docs/adr/069.md", "AGENTS.md"}
	if !reflect.DeepEqual(all[0].TargetFiles, wantFiles) {
		t.Errorf("target_files = %v; esperava %v", all[0].TargetFiles, wantFiles)
	}
	if all[0].Status != "pending_review" {
		t.Errorf("status padrão = %q; esperava 'pending_review'", all[0].Status)
	}

	// 3. Filtros
	byRepo, err := s.ListProposals(ctx, "repo_one", "")
	if err != nil || len(byRepo) != 1 || byRepo[0].ID != "prop_pg_1" {
		t.Fatalf("ListProposals(repo_one) = %+v, err=%v", byRepo, err)
	}

	byStatus, err := s.ListProposals(ctx, "", "approved")
	if err != nil || len(byStatus) != 1 || byStatus[0].ID != "prop_pg_2" {
		t.Fatalf("ListProposals(approved) = %+v, err=%v", byStatus, err)
	}

	// 4. Upsert por ID
	err = s.InsertProposal(ctx, NoteProposalRecord{
		ID:          "prop_pg_1",
		Repository:  "repo_one",
		TargetFiles: []string{"README.md"},
		Operation:   "compile",
		Content:     "Atualizado",
		Status:      "pending_review",
		CreatedAt:   "2026-11-26T10:00:00Z",
	})
	if err != nil {
		t.Fatalf("Upsert InsertProposal falhou: %v", err)
	}
	updated, err := s.ListProposals(ctx, "repo_one", "")
	if err != nil || len(updated) != 1 || updated[0].Operation != "compile" || !reflect.DeepEqual(updated[0].TargetFiles, []string{"README.md"}) {
		t.Fatalf("upsert inesperado: %+v, err=%v", updated, err)
	}

	// 5. UpdateProposalStatus
	if err := s.UpdateProposalStatus(ctx, "prop_pg_1", "applied"); err != nil {
		t.Fatalf("UpdateProposalStatus falhou: %v", err)
	}
	applied, err := s.ListProposals(ctx, "repo_one", "applied")
	if err != nil || len(applied) != 1 || applied[0].Status != "applied" {
		t.Fatalf("esperava prop_pg_1 com status applied, obteve %+v (err=%v)", applied, err)
	}

	if err := s.UpdateProposalStatus(ctx, "prop_missing", "applied"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("esperava sql.ErrNoRows para ID ausente, obteve %v", err)
	}

	// 6. Rejeição de paths inválidos / absolutos / traversal
	badPaths := [][]string{
		nil,
		{""},
		{"../escape.md"},
		{`..\escape.md`},
		{"docs/../secret.md"},
		{"/etc/passwd"},
		{`C:\foo.md`},
		{"D:/bar.md"},
		{`\\server\share\x.md`},
	}
	for _, files := range badPaths {
		err := s.InsertProposal(ctx, NoteProposalRecord{
			ID:          "prop_bad",
			Repository:  "repo_one",
			TargetFiles: files,
			Operation:   "write",
			Content:     "x",
		})
		if err == nil {
			t.Fatalf("esperava erro para target_files=%v", files)
		}
	}
}

func TestPostgresStore_Proposals_Integration(t *testing.T) {
	h := pgtest.New(t)

	ctx := context.Background()
	s, err := NewPostgresStore(h.DSN)
	if err != nil {
		t.Fatalf("NewPostgresStore(%s): %v", h.DBName, err)
	}
	defer s.Close()

	// Reexecuta PostgresSchema para garantir migração idempotente em banco existente
	if _, err := s.DB().Exec(PostgresSchema); err != nil {
		t.Fatalf("reexecutar PostgresSchema falhou: %v", err)
	}

	rec := NoteProposalRecord{
		ID:          "prop_int_1",
		Repository:  "repo_central",
		TargetFiles: []string{"docs/adr/073.md"},
		Operation:   "write",
		Title:       "Revisar ADR-073",
		Content:     "Proposta de teste em Postgres.",
		CreatedAt:   "2026-11-26T12:00:00Z",
	}
	if err := s.InsertProposal(ctx, rec); err != nil {
		t.Fatalf("InsertProposal Postgres falhou: %v", err)
	}

	list, err := s.ListProposals(ctx, "repo_central", "pending_review")
	if err != nil {
		t.Fatalf("ListProposals Postgres falhou: %v", err)
	}
	if len(list) != 1 || list[0].ID != "prop_int_1" || !reflect.DeepEqual(list[0].TargetFiles, []string{"docs/adr/073.md"}) {
		t.Fatalf("resultado inesperado do Postgres: %+v", list)
	}

	if err := s.UpdateProposalStatus(ctx, "prop_int_1", "approved"); err != nil {
		t.Fatalf("UpdateProposalStatus Postgres falhou: %v", err)
	}
	approved, err := s.ListProposals(ctx, "repo_central", "approved")
	if err != nil || len(approved) != 1 {
		t.Fatalf("esperava 1 proposta approved, obteve %+v (err=%v)", approved, err)
	}
}
