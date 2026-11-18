package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/FelipeMiiller/my-memory/internal/config"
)

func TestRunGraphCLI_Export(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "mem_graph_cli_test_*")
	if err != nil {
		t.Fatalf("falha ao criar pasta temporária: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	outPath := filepath.Join(tmpDir, "test_global.json")
	ctx := context.Background()

	// Testa 'mem graph export --out <arquivo> --open=false'
	args := []string{"export", "--out", outPath, "--open=false", "--db", filepath.Join(tmpDir, "dummy.db")}
	err = runGraphCLI(ctx, "test-repo", args)
	if err != nil {
		t.Fatalf("runGraphCLI falhou: %v", err)
	}

	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("arquivo exportado não encontrado: %v", err)
	}

	jsonStr := string(content)
	if !strings.Contains(jsonStr, `"title"`) {
		t.Errorf("saída exportada não é um JSON válido: %s", jsonStr)
	}
	if !strings.Contains(jsonStr, `"total_nodes"`) {
		t.Errorf("saída exportada não contém total_nodes: %s", jsonStr)
	}
}

func TestRunGraphCLI_RootSubgraph(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "mem_graph_root_test_*")
	if err != nil {
		t.Fatalf("falha ao criar pasta temporária: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	outPath := filepath.Join(tmpDir, "test_subgraph.json")
	ctx := context.Background()

	args := []string{"export", "--root", "concepts/auth.md", "--depth", "1", "--out", outPath, "--open=false", "--db", filepath.Join(tmpDir, "dummy.db")}
	err = runGraphCLI(ctx, "test-repo", args)
	if err != nil {
		t.Fatalf("runGraphCLI com subgrafo falhou: %v", err)
	}

	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("arquivo de subgrafo não encontrado: %v", err)
	}

	if !strings.Contains(string(content), "concepts/auth.md") {
		t.Errorf("JSON não contém a nota raiz concepts/auth.md")
	}
}

func TestRunGraphCLI_DefaultRootFilename(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	if err == nil {
		_ = os.Chdir(tmpDir)
		defer os.Chdir(origDir)
	}

	ctx := context.Background()
	args := []string{"export", "--root", "guides/deploy-prod.md", "--open=false", "--db", "dummy.db"}
	err = runGraphCLI(ctx, "test-repo", args)
	if err != nil {
		t.Fatalf("runGraphCLI falhou: %v", err)
	}

	expectedFile := filepath.Join(tmpDir, "graph_guides_deploy-prod.json")
	if _, err := os.Stat(expectedFile); err != nil {
		t.Fatalf("arquivo padrão %s não foi criado", expectedFile)
	}
}

func TestRunGraphCLI_ViewSubcommand(t *testing.T) {
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "view_test.json")
	ctx := context.Background()

	args := []string{"view", "--out", outPath, "--open=false", "--db", filepath.Join(tmpDir, "dummy.db")}
	err := runGraphCLI(ctx, "test-repo", args)
	if err != nil {
		t.Fatalf("runGraphCLI com subcomando view falhou: %v", err)
	}

	if _, err := os.Stat(outPath); err != nil {
		t.Fatalf("arquivo exportado via view não encontrado: %v", err)
	}
}

func TestRunGraphCLI_ExportError(t *testing.T) {
	ctx := context.Background()
	invalidOut := filepath.Join(os.TempDir(), "non_existent_folder_abc123", "sub", "graph.json")
	args := []string{"export", "--out", invalidOut, "--open=false", "--db", filepath.Join(t.TempDir(), "dummy.db")}
	err := runGraphCLI(ctx, "test-repo", args)
	if err == nil {
		t.Fatal("esperava erro ao exportar para diretório inexistente")
	}
}

func TestRunGraphCLI_PostgresConnectionError(t *testing.T) {
	ctx := context.Background()
	args := []string{"export", "--postgres", "postgres://invalid:pass@127.0.0.1:54329/nonexistent?sslmode=disable", "--open=false"}
	err := runGraphCLI(ctx, "test-repo", args)
	if err == nil {
		t.Fatal("esperava erro de conexão com postgres inválido, obteve nil")
	}
}

func TestResolveStorageAndRepo_DerivesRepoFromDBPath(t *testing.T) {
	cfg := &config.Config{
		RepoID:     "repo_e4c8f3b1a2d5",
		Repository: "FelipeMiiller/my-memory",
	}

	var absDBPath, wantAbsDB string
	if runtime.GOOS == "windows" {
		absDBPath = `G:\My Drive\central-memory\memory.db`
		wantAbsDB = `G:\My Drive\central-memory\memory.db`
	} else {
		absDBPath = "/tmp/central-memory/memory.db"
		wantAbsDB = "/tmp/central-memory/memory.db"
	}

	tests := []struct {
		name        string
		targetRepo  string
		dbPath      string
		defaultRepo string
		wantRepo    string
		wantDB      string
	}{
		{
			name:        "db absoluto, sem --repo: deriva slug do path do DB",
			targetRepo:  "",
			dbPath:      absDBPath,
			defaultRepo: "fallback-repo",
			wantRepo:    "central-memory",
			wantDB:      wantAbsDB,
		},
		{
			name:        "db relativo, sem --repo: usa config.RepoID (caminho do config)",
			targetRepo:  "",
			dbPath:      ".memory/memory.db",
			defaultRepo: "fallback-repo",
			wantRepo:    "repo_e4c8f3b1a2d5",
			wantDB:      ".memory/memory.db",
		},
		{
			name:        "db absoluto + --repo explícito: --repo vence",
			targetRepo:  "central-memory",
			dbPath:      absDBPath,
			defaultRepo: "fallback-repo",
			wantRepo:    "central-memory",
			wantDB:      wantAbsDB,
		},
		{
			name:        "sem --db, sem --repo: usa config.RepoID; db cai para default 'memory.db'",
			targetRepo:  "",
			dbPath:      "",
			defaultRepo: "fallback-repo",
			wantRepo:    "repo_e4c8f3b1a2d5",
			wantDB:      "memory.db",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo, db, _ := resolveStorageAndRepo(cfg, tc.targetRepo, tc.dbPath, "", tc.defaultRepo)
			if repo != tc.wantRepo {
				t.Errorf("repo: got %q, want %q", repo, tc.wantRepo)
			}
			if db != tc.wantDB {
				t.Errorf("db: got %q, want %q", db, tc.wantDB)
			}
		})
	}
}

func TestRunGraphCLI_EngineFlag(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "dummy.db")
	ctx := context.Background()

	// 1. Inválido: sai com erro nomeando os aceitos
	err := runGraphCLI(ctx, "test-repo", []string{"view", "--engine", "foobar", "--db", dbPath, "--open=false"})
	if err == nil {
		t.Fatal("esperava erro ao usar --engine foobar")
	}
	if !strings.Contains(err.Error(), "use \"react\", \"default\" ou \"vis\"") {
		t.Errorf("mensagem de erro inesperada: %v", err)
	}

	// 2. Aceito: exporta em JSON sem erro
	outDefault := filepath.Join(tmpDir, "out_default.json")
	err = runGraphCLI(ctx, "test-repo", []string{"export", "--engine", "default", "--out", outDefault, "--open=false", "--db", dbPath})
	if err != nil {
		t.Fatalf("export default falhou: %v", err)
	}
	contentDefault, err := os.ReadFile(outDefault)
	if err != nil {
		t.Fatalf("ler outDefault: %v", err)
	}
	if !strings.Contains(string(contentDefault), `"total_nodes"`) {
		t.Error("JSON exportado deve conter total_nodes")
	}
}

func TestPrintHelp_MentionsGraphCommand(t *testing.T) {
	helpOut := capturePrintHelp(t)

	if !strings.Contains(helpOut, "mem graph") {
		t.Errorf("printHelp() não menciona mem graph:\n%s", helpOut)
	}
}
