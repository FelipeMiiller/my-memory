package store

import (
	"context"
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

// TestDiagnoseHealth_AnotacaoNaoEOrfa fixa o contrato do ADR-075 D-3: uma
// anotação em `notes/capturas/` **sem nenhuma aresta** é *by-design* — ela
// existe para leitura isolada, como uma anotação de captura, e não como um
// conceito que deveria estar interligado.
//
// Sem essa exclusão, capturar degrada o Health Score do Cérebro em até 30
// pontos (fórmula `orphanRatio × 40`, teto 30), porque a anotação contaria
// como órfã.
func TestDiagnoseHealth_AnotacaoNaoEOrfa(t *testing.T) {
	ctx := context.Background()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open sqlite :memory: falhou: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`
		CREATE TABLE documents (
			id TEXT, title TEXT, path TEXT, repository TEXT, mtime INTEGER
		);
		CREATE TABLE graph_edges (
			source_id TEXT, target_id TEXT, repository TEXT, relation TEXT
		);
	`)
	if err != nil {
		t.Fatalf("criar tabelas em memória falhou: %v", err)
	}

	const repo = "repo-anotacoes"
	inserts := []struct {
		id    string
		title string
		path  string
	}{
		// Anotação avulsa: by-design, NÃO pode ser órfã.
		{"cap-1", "Captura do artigo", "notes/capturas/2026-12-04-artigo.md"},
		// Conceito isolado: órfã de verdade, DEVE continuar na lista.
		{"con-1", "Conceito isolado", "concepts/conceito-isolado.md"},
		// Anotação **vinculada**: tem aresta de saída, então nunca entraria na
		// lista de órfãs — nem antes nem depois da mudança. Ela existe aqui
		// para provar que a exclusão é por caminho e **não** remove a
		// anotação da listagem normal de notas do vault.
		{"cap-2", "Captura vinculada", "notes/capturas/2026-12-04-vinculada.md"},
		// Conceito de destino da anotação vinculada.
		{"con-2", "Conceito de destino", "concepts/conceito-de-destino.md"},
	}
	for _, doc := range inserts {
		if _, err := db.Exec(
			`INSERT INTO documents (id, title, path, repository, mtime) VALUES (?, ?, ?, ?, 1)`,
			doc.id, doc.title, doc.path, repo,
		); err != nil {
			t.Fatalf("inserindo o documento %s: %v", doc.path, err)
		}
	}
	// A anotação vinculada tem aresta para o conceito de destino — o
	// conceito isolado (`con-1`) continua sem nenhuma conexão.
	if _, err := db.Exec(
		`INSERT INTO graph_edges (source_id, target_id, repository, relation) VALUES ('cap-2', 'con-2', ?, 'links_to')`,
		repo,
	); err != nil {
		t.Fatalf("inserindo a aresta: %v", err)
	}

	s := &PostgresStore{db: db}
	report, err := s.DiagnoseHealth(ctx, repo, "")
	if err != nil {
		t.Fatalf("DiagnoseHealth: %v", err)
	}

	orphanIDs := make(map[string]bool, len(report.OrphanNotes))
	for _, orphan := range report.OrphanNotes {
		orphanIDs[orphan.ID] = true
	}

	if orphanIDs["cap-1"] {
		t.Error("a anotação em notes/capturas/ foi contada como órfã: capturar não pode degradar o Health Score (ADR-075 D-3)")
	}
	if orphanIDs["cap-2"] {
		t.Error("a anotação vinculada não pode aparecer como órfã")
	}
	if !orphanIDs["con-1"] {
		t.Error("o conceito isolado deveria ter sido contado como órfã")
	}
	if report.TotalDocuments != 4 {
		t.Errorf("a listagem normal de documentos deve continuar com 4 entradas, obteve %d", report.TotalDocuments)
	}
}
