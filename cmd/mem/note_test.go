package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunNoteCLI_CreateAndAppend(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	// 1. mem note create
	createArgs := []string{
		"create",
		"--vault", tmpDir,
		"--title", "Arquitetura Limpa",
		"--tags", "design,go",
		"--aliases", "CleanArch",
		"--type", "concept",
		"--content", "Princípios de desacoplamento e isolamento de domínio.",
		"--db", dbPath,
		"concepts/clean-arch.md",
	}

	if err := runNoteCLI(ctx, nil, nil, "test/repo", createArgs); err != nil {
		t.Fatalf("erro em runNoteCLI create: %v", err)
	}

	createdPath := filepath.Join(tmpDir, "concepts", "clean-arch.md")
	data, err := os.ReadFile(createdPath)
	if err != nil {
		t.Fatalf("arquivo de nota não foi criado no disco: %v", err)
	}

	s := string(data)
	if !strings.Contains(s, "title: \"Arquitetura Limpa\"") {
		t.Errorf("nota deve conter título no frontmatter: %s", s)
	}
	if !strings.Contains(s, "design") || !strings.Contains(s, "go") {
		t.Errorf("nota deve conter tags: %s", s)
	}

	// 2. mem note append
	appendArgs := []string{
		"append",
		"--vault", tmpDir,
		"--heading", "## Casos de Uso",
		"--content", "Camada de orquestração intermediária.",
		"--db", dbPath,
		"concepts/clean-arch.md",
	}

	if err := runNoteCLI(ctx, nil, nil, "test/repo", appendArgs); err != nil {
		t.Fatalf("erro em runNoteCLI append: %v", err)
	}

	dataAfterAppend, err := os.ReadFile(createdPath)
	if err != nil {
		t.Fatalf("falha ao ler após append: %v", err)
	}
	sAfter := string(dataAfterAppend)
	if !strings.Contains(sAfter, "## Casos de Uso") || !strings.Contains(sAfter, "Camada de orquestração intermediária.") {
		t.Errorf("arquivo deve conter seção anexada: %s", sAfter)
	}
}

func TestRunCompileCLI(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	compileArgs := []string{
		"--vault", tmpDir,
		"--topic", "microsserviços e mensageria",
		"--out", "syntheses/microservices.md",
		"--title", "Síntese de Microsserviços",
		"--tags", "distributed,kafka",
		"--mode", "fts",
		"--db", dbPath,
	}

	if err := runCompileCLI(ctx, nil, nil, "test/repo", compileArgs); err != nil {
		t.Fatalf("erro em runCompileCLI: %v", err)
	}

	compPath := filepath.Join(tmpDir, "syntheses", "microservices.md")
	data, err := os.ReadFile(compPath)
	if err != nil {
		t.Fatalf("arquivo compilado não encontrado no disco: %v", err)
	}

	s := string(data)
	if !strings.Contains(s, "title: \"Síntese de Microsserviços\"") {
		t.Errorf("arquivo deve conter título no frontmatter: %s", s)
	}
	if !strings.Contains(s, "type: summary") {
		t.Errorf("tipo da nota compilada deve ser summary: %s", s)
	}
	if !strings.Contains(s, "Compilação de Conhecimento (Compile-not-Retrieve)") {
		t.Errorf("documento compilado deve conter banner de síntese: %s", s)
	}
}

func TestRunNoteCLI_IfMatch_Success(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	// 1. Criação com --if-match 0
	createArgs := []string{
		"create",
		"--vault", tmpDir,
		"--title", "Nota Com Versao",
		"--type", "concept",
		"--content", "Conteúdo inicial com revisão 0 esperada.",
		"--db", dbPath,
		"--if-match", "0",
		"versioned.md",
	}

	if err := runNoteCLI(ctx, nil, nil, "test/repo", createArgs); err != nil {
		t.Fatalf("erro em runNoteCLI create --if-match 0: %v", err)
	}

	// Verifica se a revisão gravada no banco é 1
	dbHandle, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("abrir sqlite: %v", err)
	}
	defer dbHandle.Close()

	var rev int64
	absPath := filepath.Join(tmpDir, "versioned.md")
	if err := dbHandle.QueryRow(`SELECT revision FROM documents WHERE id = ? OR path = ?`, absPath, absPath).Scan(&rev); err != nil {
		t.Fatalf("query revision: %v", err)
	}
	if rev != 1 {
		t.Fatalf("esperava revisão 1, obteve %d", rev)
	}

	// 2. Anexação com --if-match 1
	appendArgs := []string{
		"append",
		"--vault", tmpDir,
		"--heading", "## Atualização",
		"--content", "Entrada incrementada.",
		"--db", dbPath,
		"--if-match", "1",
		"versioned.md",
	}

	if err := runNoteCLI(ctx, nil, nil, "test/repo", appendArgs); err != nil {
		t.Fatalf("erro em runNoteCLI append --if-match 1: %v", err)
	}

	if err := dbHandle.QueryRow(`SELECT revision FROM documents WHERE id = ? OR path = ?`, absPath, absPath).Scan(&rev); err != nil {
		t.Fatalf("query revision após append: %v", err)
	}
	if rev != 2 {
		t.Fatalf("esperava revisão 2, obteve %d", rev)
	}
}

func TestRunNoteCLI_IfMatch_ConflictSubprocess(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	// Prepara vault inicial com mem init
	stdout, stderr, exit := runMem(t, tmpDir, "init")
	if exit != 0 {
		t.Fatalf("mem init falhou: exit %d, stderr: %s, stdout: %s", exit, stderr, stdout)
	}

	// Cria nota inicial
	_, _, exit = runMem(t, tmpDir, "note", "create", "--db", dbPath, "--if-match", "0", "doc.md")
	if exit != 0 {
		t.Fatalf("mem note create falhou com exit %d", exit)
	}

	// Tenta criar novamente com --if-match 99 (conflito deliberado)
	_, errOut, exit := runMem(t, tmpDir, "note", "create", "--db", dbPath, "--overwrite", "--if-match", "99", "doc.md")
	if exit != 2 {
		t.Fatalf("esperava exit code 2 (conflito de versão), obteve %d (stderr: %s)", exit, errOut)
	}
	if !strings.Contains(errOut, "409 Conflict") {
		t.Fatalf("esperava mensagem mencionando 409 Conflict, obteve: %s", errOut)
	}
}
