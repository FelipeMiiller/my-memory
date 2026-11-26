package db

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestNoteProposals_SchemaExistsInBothSchemas(t *testing.T) {
	if !strings.Contains(Schema, "CREATE TABLE IF NOT EXISTS note_proposals") {
		t.Fatal("Schema deve conter CREATE TABLE IF NOT EXISTS note_proposals")
	}
	if !strings.Contains(FallbackSchema, "CREATE TABLE IF NOT EXISTS note_proposals") {
		t.Fatal("FallbackSchema deve conter CREATE TABLE IF NOT EXISTS note_proposals")
	}
	if !strings.Contains(Schema, "idx_note_proposals_repo_created") {
		t.Fatal("Schema deve conter índice idx_note_proposals_repo_created")
	}
	if !strings.Contains(FallbackSchema, "idx_note_proposals_repo_created") {
		t.Fatal("FallbackSchema deve conter índice idx_note_proposals_repo_created")
	}

	dbPath := filepath.Join(t.TempDir(), "proposals.db")
	database, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB falhou: %v", err)
	}
	defer database.Close()

	var tblCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='note_proposals'`).Scan(&tblCount); err != nil || tblCount != 1 {
		t.Fatalf("tabela note_proposals não encontrada após InitDB (count=%d, err=%v)", tblCount, err)
	}

	var idxCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name='idx_note_proposals_repo_created'`).Scan(&idxCount); err != nil || idxCount != 1 {
		t.Fatalf("índice idx_note_proposals_repo_created não encontrado após InitDB (count=%d, err=%v)", idxCount, err)
	}
}

func TestNoteProposals_CRUDAndFiltering(t *testing.T) {
	ctx := context.Background()
	database, err := InitDB(filepath.Join(t.TempDir(), "crud.db"))
	if err != nil {
		t.Fatalf("InitDB falhou: %v", err)
	}
	defer database.Close()

	// Insert com normalização Windows backslash, "./" e deduplicação
	rec1 := NoteProposalRecord{
		ID:          "prop_001",
		Repository:  "repo_alpha",
		TargetFiles: []string{`docs\adr\001-sqlite.md`, "./docs/adr/001-sqlite.md", "README.md"},
		Operation:   "write",
		Title:       "Atualizar ADR-001",
		Content:     "Conteúdo proposto para ADR-001.",
		CreatedAt:   "2026-11-26T10:00:00Z",
	}
	if err := InsertProposal(ctx, database, rec1); err != nil {
		t.Fatalf("InsertProposal rec1 falhou: %v", err)
	}

	rec2 := NoteProposalRecord{
		ID:          "prop_002",
		Repository:  "repo_beta",
		TargetFiles: []string{"specs/auth.md"},
		Operation:   "append",
		Heading:     "## Segurança",
		Content:     "Adicionar validação de token.",
		Status:      "approved",
		CreatedAt:   "2026-11-26T11:00:00Z",
	}
	if err := InsertProposal(ctx, database, rec2); err != nil {
		t.Fatalf("InsertProposal rec2 falhou: %v", err)
	}

	// Listar tudo
	all, err := ListProposals(ctx, database, "", "")
	if err != nil {
		t.Fatalf("ListProposals(all) falhou: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("esperava 2 propostas, obteve %d", len(all))
	}

	wantFiles := []string{"docs/adr/001-sqlite.md", "README.md"}
	if !reflect.DeepEqual(all[0].TargetFiles, wantFiles) {
		t.Errorf("roundtrip target_files = %v; esperava %v", all[0].TargetFiles, wantFiles)
	}
	if all[0].Status != "pending_review" {
		t.Errorf("status padrão = %q; esperava 'pending_review'", all[0].Status)
	}

	// Filtrar por repository
	alphaOnly, err := ListProposals(ctx, database, "repo_alpha", "")
	if err != nil {
		t.Fatalf("ListProposals(repo_alpha) falhou: %v", err)
	}
	if len(alphaOnly) != 1 || alphaOnly[0].ID != "prop_001" {
		t.Fatalf("filtro por repository retornou %+v", alphaOnly)
	}

	// Filtrar por status
	approvedOnly, err := ListProposals(ctx, database, "", "approved")
	if err != nil {
		t.Fatalf("ListProposals(approved) falhou: %v", err)
	}
	if len(approvedOnly) != 1 || approvedOnly[0].ID != "prop_002" {
		t.Fatalf("filtro por status retornou %+v", approvedOnly)
	}

	// UpdateProposalStatus
	if err := UpdateProposalStatus(ctx, database, "prop_001", "rejected"); err != nil {
		t.Fatalf("UpdateProposalStatus falhou: %v", err)
	}
	rejectedOnly, err := ListProposals(ctx, database, "repo_alpha", "rejected")
	if err != nil {
		t.Fatalf("ListProposals(rejected) falhou: %v", err)
	}
	if len(rejectedOnly) != 1 || rejectedOnly[0].Status != "rejected" {
		t.Fatalf("esperava prop_001 com status rejected, obteve %+v", rejectedOnly)
	}

	// Update em ID inexistente retorna ErrNoRows
	if err := UpdateProposalStatus(ctx, database, "prop_inexistente", "approved"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("esperava sql.ErrNoRows para ID inexistente, obteve %v", err)
	}
}

func TestNoteProposals_RejectsInvalidAndAbsolutePaths(t *testing.T) {
	ctx := context.Background()
	database, err := InitDB(filepath.Join(t.TempDir(), "validate.db"))
	if err != nil {
		t.Fatalf("InitDB falhou: %v", err)
	}
	defer database.Close()

	invalidCases := []struct {
		name  string
		files []string
	}{
		{"empty slice", nil},
		{"empty string", []string{""}},
		{"whitespace", []string{"   "}},
		{"dot", []string{"."}},
		{"parent dir", []string{".."}},
		{"traversal prefix", []string{"../secret.md"}},
		{"traversal backslash", []string{`..\secret.md`}},
		{"traversal nested", []string{"docs/../../etc/passwd"}},
		{"traversal inline", []string{"docs/../secret.md"}},
		{"unix absolute", []string{"/etc/passwd"}},
		{"unix root file", []string{"/README.md"}},
		{"windows drive backslash", []string{`C:\foo.md`}},
		{"windows drive slash", []string{"D:/vault/note.md"}},
		{"windows drive relative", []string{"C:foo.md"}},
		{"unc network path", []string{`\\server\share\file.md`}},
		{"null byte", []string{"docs/a\x00.md"}},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			err := InsertProposal(ctx, database, NoteProposalRecord{
				ID:          "prop_bad_" + tc.name,
				Repository:  "repo_test",
				TargetFiles: tc.files,
				Operation:   "write",
				Content:     "x",
			})
			if err == nil {
				t.Fatalf("esperava erro para target_files=%v (%s), mas inseriu sem erro", tc.files, tc.name)
			}
		})
	}

	stored, err := ListProposals(ctx, database, "", "")
	if err != nil {
		t.Fatalf("ListProposals falhou: %v", err)
	}
	if len(stored) != 0 {
		t.Fatalf("nenhuma proposta inválida deveria ter sido gravada, obteve %d", len(stored))
	}
}
