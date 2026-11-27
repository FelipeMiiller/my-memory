package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FelipeMiiller/my-memory/internal/config"
	"github.com/FelipeMiiller/my-memory/internal/db"
	"github.com/FelipeMiiller/my-memory/internal/store"
)

func assertPOSIXRelativeDocPath(t *testing.T, val, field string) {
	t.Helper()
	if val == "" {
		t.Errorf("%s não pode ser vazio", field)
		return
	}
	if strings.Contains(val, `\`) {
		t.Errorf("%s = %q contém contra-barra OS", field, val)
	}
	if strings.HasPrefix(val, "/") {
		t.Errorf("%s = %q começa com '/' absoluto", field, val)
	}
	if store.IsOSAbsPath(val) {
		t.Errorf("%s = %q é um caminho absoluto do sistema operacional", field, val)
	}
}

func TestRunIndexSQLite_StrictlyRelativePOSIXPathsAndLegacyCleanup(t *testing.T) {
	ctx := context.Background()
	vault := t.TempDir()

	// Criar estrutura aninhada de notas no repositório
	if err := os.MkdirAll(filepath.Join(vault, "docs", "adr"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(vault, "notes", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}

	adrPath := filepath.Join(vault, "docs", "adr", "001.md")
	leafPath := filepath.Join(vault, "notes", "sub", "leaf.md")
	readmePath := filepath.Join(vault, "README.md")

	if err := os.WriteFile(adrPath, []byte("---\ntitle: ADR 001\ntags: [arch]\n---\n\nDecisão 001.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(leafPath, []byte("---\ntitle: Leaf Note\n---\n\nReferencia [[ADR 001]].\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(readmePath, []byte("# Root Readme\n\nVisão geral.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	dbFile := filepath.Join(t.TempDir(), "vault.db")
	database, err := db.InitDB(dbFile)
	if err != nil {
		if strings.Contains(err.Error(), "no such module: fts5") {
			t.Skip("Pulando teste: ambiente sem FTS5")
		}
		t.Fatalf("InitDB falhou: %v", err)
	}
	defer database.Close()

	// Semear linha legada com caminho absoluto OS (sob vault e com drive Windows)
	staleAbsID := filepath.Join(vault, "docs", "adr", "obsoleta.md")
	if err := db.InsertDocumentWithMeta(ctx, database, staleAbsID, staleAbsID, "Obsoleta", 1700000000, "oldh", "", "resumo", "resource", 0, 0); err != nil {
		t.Fatalf("seeding stale abs doc: %v", err)
	}
	if err := db.InsertChunk(ctx, database, staleAbsID+"#0", staleAbsID, "chunk legado", 0, nil); err != nil {
		t.Fatalf("seeding stale chunk: %v", err)
	}
	if err := db.InsertEdgeWithProps(ctx, database, staleAbsID, "Alvo", "links_to", "EXTRACTED", 1.0); err != nil {
		t.Fatalf("seeding stale edge: %v", err)
	}

	cfg := config.DefaultConfig()
	runIndexSQLite(ctx, database, nil, nil, &cfg, vault, true, false)

	// 1. Validar que 100% de documents(id, path) são estritamente POSIX relativos
	rows, err := database.QueryContext(ctx, `SELECT id, path FROM documents ORDER BY id`)
	if err != nil {
		t.Fatalf("consultando documents: %v", err)
	}
	var gotDocs []string
	for rows.Next() {
		var id, p string
		if err := rows.Scan(&id, &p); err != nil {
			t.Fatal(err)
		}
		assertPOSIXRelativeDocPath(t, id, "documents.id")
		assertPOSIXRelativeDocPath(t, p, "documents.path")
		if id != p {
			t.Errorf("documents.id (%q) != documents.path (%q)", id, p)
		}
		gotDocs = append(gotDocs, id)
	}
	rows.Close()

	wantDocs := []string{"README.md", "docs/adr/001.md", "notes/sub/leaf.md"}
	if len(gotDocs) != len(wantDocs) {
		t.Fatalf("documents count = %d (%v); want %d (%v)", len(gotDocs), gotDocs, len(wantDocs), wantDocs)
	}
	for i := range wantDocs {
		if gotDocs[i] != wantDocs[i] {
			t.Errorf("gotDocs[%d] = %q; want %q", i, gotDocs[i], wantDocs[i])
		}
	}

	// 2. Validar que 100% de graph_edges(source_id) e arestas resolvidas são estritamente POSIX relativas
	edgeRows, err := database.QueryContext(ctx, `SELECT source_id, target_id, relation FROM graph_edges`)
	if err != nil {
		t.Fatalf("consultando graph_edges: %v", err)
	}
	foundLink := false
	for edgeRows.Next() {
		var src, tgt, rel string
		if err := edgeRows.Scan(&src, &tgt, &rel); err != nil {
			t.Fatal(err)
		}
		assertPOSIXRelativeDocPath(t, src, "graph_edges.source_id")
		if strings.Contains(tgt, `\`) || store.IsOSAbsPath(tgt) {
			t.Errorf("graph_edges.target_id = %q contém caminho absoluto OS ou barra invertida", tgt)
		}
		if src == "notes/sub/leaf.md" && tgt == "docs/adr/001.md" && rel == "links_to" {
			foundLink = true
		}
	}
	edgeRows.Close()
	if !foundLink {
		t.Errorf("aresta esperada notes/sub/leaf.md -> docs/adr/001.md não encontrada")
	}

	// 3. Remover arquivo aninhado do disco e rodar runIndexSQLite com prune=true
	if err := os.Remove(leafPath); err != nil {
		t.Fatal(err)
	}
	runIndexSQLite(ctx, database, nil, nil, &cfg, vault, false, true)

	var remainingLeaf int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM documents WHERE id = ?`, "notes/sub/leaf.md").Scan(&remainingLeaf); err != nil {
		t.Fatal(err)
	}
	if remainingLeaf != 0 {
		t.Errorf("documento removido deveria ter sido podado; ainda restam %d linhas", remainingLeaf)
	}
	var remainingADR int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM documents WHERE id = ?`, "docs/adr/001.md").Scan(&remainingADR); err != nil {
		t.Fatal(err)
	}
	if remainingADR != 1 {
		t.Errorf("documento vivo docs/adr/001.md não pode ser podado; count=%d", remainingADR)
	}
}
