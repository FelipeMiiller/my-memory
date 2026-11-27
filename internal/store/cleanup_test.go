package store_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/FelipeMiiller/my-memory/internal/pgtest"
	"github.com/FelipeMiiller/my-memory/internal/store"
)

func TestCleanupAbsoluteDocumentPathsPostgres(t *testing.T) {
	h := pgtest.New(t)
	ctx := context.Background()

	pgStore, err := store.NewPostgresStore(h.DSN)
	if err != nil {
		t.Fatalf("NewPostgresStore: %v", err)
	}
	defer pgStore.Close()

	const repo = "repo-cleanup"
	const outroRepo = "repo-other"
	vault := t.TempDir()
	now := int64(1700000000)

	relID := "docs/adr/001.md"
	absSibling := filepath.Join(vault, "docs", "adr", "001.md")
	absUnderVault := filepath.Join(vault, "notes", "legacy-only.md")
	absOtherRepo := filepath.Join(vault, "docs", "adr", "001.md")

	if err := pgStore.InsertDocumentWithMeta(ctx, repo, relID, relID, "ADR 001", now, "h1", "", "res", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := pgStore.InsertDocumentWithMeta(ctx, repo, "notes/caller.md", "notes/caller.md", "Caller", now, "hc", "", "res", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := pgStore.InsertDocumentWithMeta(ctx, repo, absSibling, absSibling, "ADR 001", now, "h2", "", "res", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := pgStore.InsertDocumentWithMeta(ctx, repo, absUnderVault, absUnderVault, "Legacy Only", now, "h3", "", "res", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := pgStore.InsertDocumentWithMeta(ctx, outroRepo, absOtherRepo, absOtherRepo, "Other Repo", now, "h4", "", "res", "resource", 0, 0); err != nil {
		t.Fatal(err)
	}

	if err := pgStore.InsertChunk(ctx, repo, absSibling+"#0", absSibling, "legacy content", 0, nil); err != nil {
		t.Fatal(err)
	}
	if err := pgStore.InsertDocumentTags(ctx, repo, "notes/caller.md", []store.TagBinding{{Tag: "adr-001", Key: "adr-001", ResolvedDocID: absSibling}}); err != nil {
		t.Fatal(err)
	}
	if err := pgStore.InsertEdgeWithProps(ctx, repo, "notes/caller.md", absSibling, "links_to", "EXTRACTED", 1.0); err != nil {
		t.Fatal(err)
	}

	cleaned, err := pgStore.CleanupAbsoluteDocumentPathsPostgres(ctx, repo, vault)
	if err != nil {
		t.Fatalf("CleanupAbsoluteDocumentPathsPostgres: %v", err)
	}
	if cleaned != 2 {
		t.Fatalf("cleaned = %d; want 2", cleaned)
	}

	var edgeTarget string
	if err := pgStore.DB().QueryRowContext(ctx,
		`SELECT target_id FROM graph_edges WHERE repository = $1 AND source_id = 'notes/caller.md'`, repo,
	).Scan(&edgeTarget); err != nil {
		t.Fatalf("aresta reescrita não encontrada: %v", err)
	}
	if edgeTarget != relID {
		t.Errorf("target_id reescrito = %q; want %q", edgeTarget, relID)
	}

	var resolved string
	if err := pgStore.DB().QueryRowContext(ctx,
		`SELECT resolved_doc_id FROM document_tags WHERE repository = $1 AND document_id = 'notes/caller.md' AND tag_key = 'adr-001'`, repo,
	).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if resolved != relID {
		t.Errorf("resolved_doc_id = %q; want %q", resolved, relID)
	}

	var otherCnt int
	if err := pgStore.DB().QueryRowContext(ctx,
		`SELECT COUNT(*) FROM documents WHERE repository = $1 AND id = $2`, outroRepo, absOtherRepo,
	).Scan(&otherCnt); err != nil {
		t.Fatal(err)
	}
	if otherCnt != 1 {
		t.Errorf("outro repositório não pode ser tocado; count=%d", otherCnt)
	}
}
