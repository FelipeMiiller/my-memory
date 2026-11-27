package db

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FelipeMiiller/my-memory/internal/store"
)

func TestCleanupAbsoluteDocumentPathsSQLite_RewritesSiblingsAndRemovesLegacyRows(t *testing.T) {
	ctx := context.Background()
	vault := t.TempDir()
	otherVault := filepath.Join(t.TempDir(), "other-vault")

	database, err := InitDB(filepath.Join(t.TempDir(), "cleanup.db"))
	if err != nil {
		if strings.Contains(err.Error(), "no such module: fts5") {
			t.Skip("Pulando teste: ambiente sem FTS5")
		}
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()

	now := int64(1700000000)
	relID := "docs/adr/001.md"
	absSibling := filepath.Join(vault, "docs", "adr", "001.md")
	absOrphan := `D:\vault-antigo\notes\orphan.md`
	unrelatedAbs := filepath.Join(otherVault, "notes", "keep.md")

	// Documento relativo canônico + nó + tag de origem
	if err := InsertDocumentWithMeta(ctx, database, relID, relID, "ADR 001", now, "h-rel", "", "resumo", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := InsertDocumentWithMeta(ctx, database, "notes/caller.md", "notes/caller.md", "Caller", now, "h-caller", "", "resumo", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}
	// Documento legado absoluto duplicado do mesmo arquivo + chunks + tags + propriedades + arestas
	if err := InsertDocumentWithMeta(ctx, database, absSibling, absSibling, "ADR 001", now, "h-abs", "", "resumo", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := InsertChunk(ctx, database, absSibling+"#0", absSibling, "conteudo legado", 0, nil); err != nil {
		t.Fatal(err)
	}
	if err := InsertDocumentTags(ctx, database, absSibling, []store.TagBinding{{Tag: "legacy", Key: "legacy"}}); err != nil {
		t.Fatal(err)
	}
	if err := InsertDocumentProperties(ctx, database, absSibling, store.PropertiesFromMap(absSibling, map[string]any{"status": "draft"})); err != nil {
		t.Fatal(err)
	}
	if err := InsertEdgeWithProps(ctx, database, "notes/caller.md", absSibling, "links_to", "EXTRACTED", 1.0); err != nil {
		t.Fatal(err)
	}
	// Tag apontando via resolved_doc_id para o ID legado
	if err := InsertDocumentTags(ctx, database, "notes/caller.md", []store.TagBinding{{Tag: "adr-001", Key: "adr-001", ResolvedDocID: absSibling}}); err != nil {
		t.Fatal(err)
	}

	// Linha absoluta sem sibling sob rootDir (deve ser removida quando dentro de rootDir, ou com cleanup global)
	absUnderVault := filepath.Join(vault, "notes", "deleted-legacy.md")
	if err := InsertDocumentWithMeta(ctx, database, absUnderVault, absUnderVault, "Deleted Legacy", now, "h-del", "", "resumo", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}
	// Linha absoluta de outro cofre não deve ser tocada quando rootDir é `vault` e não tem sibling
	if err := InsertDocumentWithMeta(ctx, database, unrelatedAbs, unrelatedAbs, "Unrelated", now, "h-unrel", "", "resumo", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}
	// Linha absoluta estilo Windows drive de máquina antiga sem sibling não cai sob `vault` se não estiver dentro de `vault`
	if err := InsertDocumentWithMeta(ctx, database, absOrphan, absOrphan, "Orphan Drive", now, "h-drive", "", "resumo", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}

	cleaned, err := CleanupAbsoluteDocumentPathsSQLite(ctx, database, vault)
	if err != nil {
		t.Fatalf("CleanupAbsoluteDocumentPathsSQLite: %v", err)
	}
	if cleaned != 2 {
		t.Fatalf("cleaned = %d; want 2 (absSibling + absUnderVault)", cleaned)
	}

	// Aresta reescrita para o irmão relativo canônico
	var edgeTarget string
	if err := database.QueryRowContext(ctx, `SELECT target_id FROM graph_edges WHERE source_id = 'notes/caller.md'`).Scan(&edgeTarget); err != nil {
		t.Fatalf("aresta reescrita não encontrada: %v", err)
	}
	if edgeTarget != relID {
		t.Errorf("target_id reescrito = %q; want %q", edgeTarget, relID)
	}

	// resolved_doc_id reescrito para o irmão relativo
	var resolved string
	if err := database.QueryRowContext(ctx, `SELECT resolved_doc_id FROM document_tags WHERE document_id = 'notes/caller.md' AND tag_key = 'adr-001'`).Scan(&resolved); err != nil {
		t.Fatalf("document_tags não encontrada: %v", err)
	}
	if resolved != relID {
		t.Errorf("resolved_doc_id reescrito = %q; want %q", resolved, relID)
	}

	// Chunks/tags/properties do absSibling removidos
	for _, q := range []string{
		`SELECT COUNT(*) FROM chunks WHERE document_id = ?`,
		`SELECT COUNT(*) FROM document_tags WHERE document_id = ?`,
		`SELECT COUNT(*) FROM document_properties WHERE document_id = ?`,
	} {
		var cnt int
		if err := database.QueryRowContext(ctx, q, absSibling).Scan(&cnt); err != nil {
			t.Fatal(err)
		}
		if cnt != 0 {
			t.Errorf("%s ainda tem %d registros legados", q, cnt)
		}
	}

	// Registro de outro vault permanece intacto quando vault é passado como rootDir
	var unrelCnt int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM documents WHERE id = ?`, unrelatedAbs).Scan(&unrelCnt); err != nil {
		t.Fatal(err)
	}
	if unrelCnt != 1 {
		t.Errorf("documento de outro vault foi removido indevidamente: count=%d", unrelCnt)
	}
}

func TestPruneDeletedDocuments_HandlesRelativeIDsWithoutAbsCWD(t *testing.T) {
	ctx := context.Background()
	vault := t.TempDir()

	database, err := InitDB(filepath.Join(t.TempDir(), "prune-rel.db"))
	if err != nil {
		if strings.Contains(err.Error(), "no such module: fts5") {
			t.Skip("Pulando teste: ambiente sem FTS5")
		}
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()

	now := int64(1700000000)
	if err := InsertDocumentWithMeta(ctx, database, "docs/keep.md", "docs/keep.md", "Keep", now, "h1", "", "res", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := InsertDocumentWithMeta(ctx, database, "docs/remove.md", "docs/remove.md", "Remove", now, "h2", "", "res", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}

	pruned, err := PruneDeletedDocuments(ctx, database, vault, []string{"docs/keep.md"})
	if err != nil {
		t.Fatalf("PruneDeletedDocuments: %v", err)
	}
	if len(pruned) != 1 || pruned[0] != "docs/remove.md" {
		t.Fatalf("pruned = %v; want [docs/remove.md]", pruned)
	}
}
