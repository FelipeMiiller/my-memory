package db

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/FelipeMiiller/my-memory/internal/store"
)

func TestDocumentProperties_CRUDAndQuery(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	database, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB falhou: %v", err)
	}
	defer database.Close()

	// Garante existência da tabela document_properties (ADR-056)
	var tblCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='document_properties'`).Scan(&tblCount); err != nil || tblCount != 1 {
		t.Fatalf("tabela document_properties não encontrada (count=%d, err=%v)", tblCount, err)
	}

	if err := InsertDocumentWithMeta(ctx, database, "docs/a.md", "docs/a.md", "Nota A", time.Now().Unix(), "h1", "e1", "", "resource", 100, 50); err != nil {
		t.Fatalf("InsertDocumentWithMeta falhou: %v", err)
	}

	props := store.PropertiesFromMap("docs/a.md", map[string]any{
		"status":   "approved",
		"priority": 1,
		"pinned":   true,
	})
	if err := InsertDocumentProperties(ctx, database, "docs/a.md", props); err != nil {
		t.Fatalf("InsertDocumentProperties falhou: %v", err)
	}

	got, err := GetDocumentProperties(ctx, database, "docs/a.md")
	if err != nil {
		t.Fatalf("GetDocumentProperties falhou: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("esperava 3 propriedades, obteve %d: %+v", len(got), got)
	}

	ids, err := QueryDocumentsByProperty(ctx, database, "status", "approved")
	if err != nil {
		t.Fatalf("QueryDocumentsByProperty falhou: %v", err)
	}
	if len(ids) != 1 || ids[0] != "docs/a.md" {
		t.Fatalf("esperava [docs/a.md], obteve %v", ids)
	}

	if err := DeleteDocumentProperties(ctx, database, "docs/a.md"); err != nil {
		t.Fatalf("DeleteDocumentProperties falhou: %v", err)
	}
	after, err := GetDocumentProperties(ctx, database, "docs/a.md")
	if err != nil || len(after) != 0 {
		t.Fatalf("esperava 0 propriedades após delete, obteve %d (err=%v)", len(after), err)
	}

	// Verifica também presença no PostgresSchema
	if !strings.Contains(store.PostgresSchema, "CREATE TABLE IF NOT EXISTS document_properties") {
		t.Errorf("PostgresSchema deve conter CREATE TABLE IF NOT EXISTS document_properties")
	}
}
