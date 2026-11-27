package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMCPWriterTools_List(t *testing.T) {
	srv := NewServer("test-server", "1.0.0", nil, nil, nil)
	tools := srv.GetTools()

	expectedTools := []string{
		"memory_search",
		"memory_get_neighbors",
		"memory_export_canvas",
		"memory_get_hubs",
		"memory_get_insights",
		"memory_doctor",
		"memory_write_note",
		"memory_append_section",
		"memory_compile_note",
		"memory_reconcile",
	}

	toolMap := make(map[string]bool)
	for _, tool := range tools {
		toolMap[tool.Name] = true
	}

	for _, expected := range expectedTools {
		if !toolMap[expected] {
			t.Errorf("ferramenta esperada '%s' não encontrada na listagem de tools do MCP", expected)
		}
	}
}

func TestMCPWriterTools_Execute(t *testing.T) {
	ctx := context.Background()
	tempVault := t.TempDir()

	inBuf := &bytes.Buffer{}
	outBuf := &bytes.Buffer{}
	srv := NewServer("test-server", "1.0.0", inBuf, outBuf, nil)

	// Configura o motor com defaultVaultRoot apontando para tempVault
	srv.SetCompilerEngine(nil, func(ctx context.Context, params SearchParams) ([]SearchResult, error) {
		return []SearchResult{
			{
				DocumentID: "concepts/security.md",
				Content:    "Detalhamento de criptografia e hashing seguro.",
				Score:      0.92,
			},
		}, nil
	}, tempVault)

	// 1. Teste memory_write_note
	writeArgs, _ := json.Marshal(map[string]any{
		"path":      "concepts/api-design.md",
		"title":     "Design de APIs",
		"content":   "Diretrizes para endpoints REST e RPC com [[concepts/security.md]].",
		"tags":      []string{"api", "rest"},
		"note_type": "concept",
		"relations": []map[string]string{
			{"target": "SecurityGuideline", "relation": "depends_on"},
		},
	})

	res, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name":      "memory_write_note",
		"arguments": json.RawMessage(writeArgs),
	}))
	if err != nil {
		t.Fatalf("erro ao executar memory_write_note: %v", err)
	}

	callRes, ok := res.(CallToolResult)
	if !ok {
		t.Fatalf("tipo de resultado inesperado: %T", res)
	}
	if callRes.IsError {
		t.Fatalf("chamada retornou erro: %s", callRes.Content[0].Text)
	}
	if !strings.Contains(callRes.Content[0].Text, "Design de APIs") {
		t.Errorf("resposta deve conter o título: %s", callRes.Content[0].Text)
	}

	// Verifica se arquivo foi criado no disco
	createdFile := filepath.Join(tempVault, "concepts", "api-design.md")
	data, err := os.ReadFile(createdFile)
	if err != nil {
		t.Fatalf("arquivo não encontrado no disco: %v", err)
	}
	if !strings.Contains(string(data), "[[rel:depends_on:SecurityGuideline]]") {
		t.Errorf("arquivo deve conter relação tipada: %s", string(data))
	}

	// 2. Teste memory_append_section
	appendArgs, _ := json.Marshal(map[string]any{
		"path":    "concepts/api-design.md",
		"heading": "## Versionamento",
		"content": "Utilizar versionamento por URL (/v1/...) ou cabeçalhos.",
	})

	resAppend, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name":      "memory_append_section",
		"arguments": json.RawMessage(appendArgs),
	}))
	if err != nil {
		t.Fatalf("erro ao executar memory_append_section: %v", err)
	}
	callResAppend := resAppend.(CallToolResult)
	if callResAppend.IsError {
		t.Fatalf("append retornou erro: %s", callResAppend.Content[0].Text)
	}

	dataAfterAppend, _ := os.ReadFile(createdFile)
	if !strings.Contains(string(dataAfterAppend), "## Versionamento") {
		t.Errorf("arquivo não contém nova seção: %s", string(dataAfterAppend))
	}

	// 3. Teste memory_compile_note (Compile-not-Retrieve)
	compileArgs, _ := json.Marshal(map[string]any{
		"topic":       "segurança e criptografia",
		"target_path": "syntheses/security-summary.md",
		"title":       "Síntese de Segurança",
		"tags":        []string{"crypto"},
	})

	resCompile, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name":      "memory_compile_note",
		"arguments": json.RawMessage(compileArgs),
	}))
	if err != nil {
		t.Fatalf("erro ao executar memory_compile_note: %v", err)
	}
	callResCompile := resCompile.(CallToolResult)
	if callResCompile.IsError {
		t.Fatalf("compile retornou erro: %s", callResCompile.Content[0].Text)
	}

	compFile := filepath.Join(tempVault, "syntheses", "security-summary.md")
	dataComp, err := os.ReadFile(compFile)
	if err != nil {
		t.Fatalf("arquivo compilado não encontrado: %v", err)
	}
	if !strings.Contains(string(dataComp), "[[rel:derived_from:concepts/security.md]]") {
		t.Errorf("arquivo compilado deve conter backlinks para fontes: %s", string(dataComp))
	}

	// 4. Teste de path traversal
	evilArgs, _ := json.Marshal(map[string]any{
		"path":    "../../evil.md",
		"content": "Tentativa maliciosa",
	})
	resEvil, _ := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name":      "memory_write_note",
		"arguments": json.RawMessage(evilArgs),
	}))
	evilResult := resEvil.(CallToolResult)
	if !evilResult.IsError {
		t.Fatalf("deveria retornar erro para path traversal")
	}
}

func TestIsCodeRepositoryTarget_FailClosed(t *testing.T) {
	cases := []struct {
		repo string
		want bool
	}{
		{"", true},
		{"   ", true},
		{"repo_abc123", true},
		{"my-memory", true},
		{"default", true},
		{"repo_central", false},
		{"central", false},
		{" REPO_CENTRAL ", false},
		{"Central", false},
	}
	for _, tc := range cases {
		if got := isCodeRepositoryTarget(tc.repo); got != tc.want {
			t.Errorf("isCodeRepositoryTarget(%q) = %v; want %v", tc.repo, got, tc.want)
		}
	}
}

func TestMCPWriterTools_ADR069_GuardsAndPathRejection(t *testing.T) {
	ctx := context.Background()
	tempVault := t.TempDir()
	existingFile := filepath.Join(tempVault, "docs", "existing.md")
	if err := os.MkdirAll(filepath.Dir(existingFile), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	const originalBody = "# Original\n\nConteúdo protegido."
	if err := os.WriteFile(existingFile, []byte(originalBody), 0644); err != nil {
		t.Fatalf("write existingFile: %v", err)
	}

	srv := newTestServer()
	srv.SetCompilerEngine(nil, nil, tempVault)
	srv.SetDefaultRepository("repo_guard")

	// 1. repository="" herda SetDefaultRepository("repo_guard") e bloqueia overwrite:true
	writeArgs, _ := json.Marshal(map[string]any{
		"path":      "docs/existing.md",
		"title":     "Sobrescrita Indevida",
		"content":   "Substituído!",
		"overwrite": true,
	})
	resWrite, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name":      "memory_write_note",
		"arguments": json.RawMessage(writeArgs),
	}))
	if err != nil {
		t.Fatalf("memory_write_note retornou erro inesperado: %v", err)
	}
	if resWrite.(CallToolResult).IsError {
		t.Fatalf("esperava proposta estruturada, obteve erro: %s", resWrite.(CallToolResult).Content[0].Text)
	}
	afterWrite, _ := os.ReadFile(existingFile)
	if string(afterWrite) != originalBody {
		t.Fatalf("arquivo existente foi sobrescrito apesar da guarda ADR-069: %q", string(afterWrite))
	}

	// 2. memory_append_section bloqueado mesmo sem repository explícito
	appendArgs, _ := json.Marshal(map[string]any{
		"path":    "docs/existing.md",
		"heading": "## Apêndice",
		"content": "Linha anexada.",
	})
	if _, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name":      "memory_append_section",
		"arguments": json.RawMessage(appendArgs),
	})); err != nil {
		t.Fatalf("memory_append_section retornou erro: %v", err)
	}
	afterAppend, _ := os.ReadFile(existingFile)
	if string(afterAppend) != originalBody {
		t.Fatalf("arquivo existente foi mutado por append apesar da guarda ADR-069: %q", string(afterAppend))
	}

	// 3. memory_compile_note bloqueado mesmo sem repository explícito
	compileArgs, _ := json.Marshal(map[string]any{
		"topic":       "arquitetura",
		"target_path": "syntheses/arch.md",
	})
	if _, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name":      "memory_compile_note",
		"arguments": json.RawMessage(compileArgs),
	})); err != nil {
		t.Fatalf("memory_compile_note retornou erro: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(tempVault, "syntheses", "arch.md")); !os.IsNotExist(statErr) {
		t.Fatalf("memory_compile_note não deveria gravar em disco")
	}

	proposals := srv.Proposals()
	if len(proposals) != 3 {
		t.Fatalf("esperava 3 propostas registradas, obteve %d", len(proposals))
	}
	if proposals[0].Operation != "write" || proposals[1].Operation != "append" || proposals[2].Operation != "compile" {
		t.Fatalf("operações inesperadas nas propostas: %+v", proposals)
	}

	// 4. Rejeição de caminhos absolutos OS (C:\foo.md e /etc/passwd) antes de gravar proposta
	for _, badPath := range []string{`C:\foo.md`, "/etc/passwd", "../../evil.md"} {
		badArgs, _ := json.Marshal(map[string]any{
			"path":       badPath,
			"content":    "Tentativa absoluta",
			"repository": "repo_guard",
		})
		_, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
			"name":      "memory_write_note",
			"arguments": json.RawMessage(badArgs),
		}))
		var mcpErr *Error
		if !errors.As(err, &mcpErr) || mcpErr.Code != CodeInvalidParams {
			t.Fatalf("caminho %q deveria ser rejeitado com CodeInvalidParams, obteve err=%v", badPath, err)
		}
	}
	if len(srv.Proposals()) != 3 {
		t.Fatalf("caminhos inválidos não deveriam gerar propostas: %d", len(srv.Proposals()))
	}

	// 5. defaultVaultRoot="." e repository="" sem SetDefaultRepository -> bloqueia escrita em "." (fail-closed)
	cwdSandbox := t.TempDir()
	t.Chdir(cwdSandbox)
	srvDot := newTestServer() // defaultVaultRoot="." e defaultRepository=""
	dotArgs, _ := json.Marshal(map[string]any{
		"path":    "notes/dot-blocked.md",
		"content": "Não deve gravar no diretório corrente.",
	})
	dotRes, err := srvDot.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name":      "memory_write_note",
		"arguments": json.RawMessage(dotArgs),
	}))
	if err != nil {
		t.Fatalf("memory_write_note em defaultVaultRoot='.' retornou erro: %v", err)
	}
	if dotRes.(CallToolResult).IsError {
		t.Fatalf("esperava proposta estruturada para '.', obteve erro: %s", dotRes.(CallToolResult).Content[0].Text)
	}
	if _, statErr := os.Stat(filepath.Join(cwdSandbox, "notes", "dot-blocked.md")); !os.IsNotExist(statErr) {
		t.Fatalf("não deveria gravar em disco quando defaultVaultRoot='.' e repository=''")
	}
	dotProps := srvDot.Proposals()
	if len(dotProps) != 1 || dotProps[0].Repository != "repo_local" {
		t.Fatalf("esperava proposta repo_local para defaultVaultRoot='.', obteve %+v", dotProps)
	}
}

func TestMCP_CerebroPathResolutionForCentralRepo(t *testing.T) {
	ctx := context.Background()
	cwdSandbox := t.TempDir()
	t.Chdir(cwdSandbox)

	cerebroDir := t.TempDir()
	srv := newTestServer()
	srv.SetCompilerEngine(nil, nil, ".")
	srv.SetCerebroPath(cerebroDir)
	srv.SetDefaultRepository("my-code-repo")

	// 1. repository explicitamente "repo_central" sem vault_root resolve via srv.CerebroPath()
	centralArgs, _ := json.Marshal(map[string]any{
		"path":       "concepts/cerebro-note.md",
		"title":      "Nota do Cérebro",
		"content":    "Conteúdo central.",
		"repository": "repo_central",
	})
	res, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name":      "memory_write_note",
		"arguments": json.RawMessage(centralArgs),
	}))
	if err != nil {
		t.Fatalf("memory_write_note repo_central falhou: %v", err)
	}
	if res.(CallToolResult).IsError {
		t.Fatalf("erro inesperado: %s", res.(CallToolResult).Content[0].Text)
	}
	targetFile := filepath.Join(cerebroDir, "concepts", "cerebro-note.md")
	if _, statErr := os.Stat(targetFile); statErr != nil {
		t.Fatalf("arquivo deveria ter sido gravado em cerebroPath (%s): %v", targetFile, statErr)
	}
	if _, cwdErr := os.Stat(filepath.Join(cwdSandbox, "concepts", "cerebro-note.md")); !os.IsNotExist(cwdErr) {
		t.Fatalf("não deveria gravar no CWD quando cerebroPath está configurado para repo_central")
	}

	// 2. append com repository="central" sem vault_root também resolve via srv.CerebroPath()
	appendArgs, _ := json.Marshal(map[string]any{
		"path":       "concepts/cerebro-note.md",
		"heading":    "## Expansão",
		"content":    "Linha via central.",
		"repository": "central",
	})
	if _, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name":      "memory_append_section",
		"arguments": json.RawMessage(appendArgs),
	})); err != nil {
		t.Fatalf("memory_append_section central falhou: %v", err)
	}
	updatedBytes, _ := os.ReadFile(targetFile)
	if !strings.Contains(string(updatedBytes), "Linha via central.") {
		t.Fatalf("append não atingiu o arquivo no cerebroPath: %q", string(updatedBytes))
	}

	// 3. compile com repository="repo_central" sem vault_root também resolve via srv.CerebroPath()
	compileArgs, _ := json.Marshal(map[string]any{
		"topic":       "Cérebro Central",
		"target_path": "concepts/compiled-cerebro.md",
		"title":       "Compilado no Cérebro",
		"repository":  "repo_central",
	})
	compRes, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name":      "memory_compile_note",
		"arguments": json.RawMessage(compileArgs),
	}))
	if err != nil {
		t.Fatalf("memory_compile_note repo_central falhou: %v", err)
	}
	if compRes.(CallToolResult).IsError {
		t.Fatalf("memory_compile_note repo_central retornou erro: %s", compRes.(CallToolResult).Content[0].Text)
	}
	compiledFile := filepath.Join(cerebroDir, "concepts", "compiled-cerebro.md")
	if _, statErr := os.Stat(compiledFile); statErr != nil {
		t.Fatalf("arquivo compilado deveria ter sido criado em cerebroPath (%s): %v", compiledFile, statErr)
	}
	if _, cwdErr := os.Stat(filepath.Join(cwdSandbox, "concepts", "compiled-cerebro.md")); !os.IsNotExist(cwdErr) {
		t.Fatalf("não deveria criar arquivo compilado no CWD quando cerebroPath está configurado para repo_central")
	}

	// 4. Mesmo com SetCerebroPath ativo, repositório de código (default="my-code-repo") continua bloqueado (ADR-069)
	codeArgs, _ := json.Marshal(map[string]any{
		"path":    "docs/blocked.md",
		"title":   "Proposta em código",
		"content": "Deve gerar proposta.",
	})
	if _, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name":      "memory_write_note",
		"arguments": json.RawMessage(codeArgs),
	})); err != nil {
		t.Fatalf("memory_write_note repo código falhou: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(cerebroDir, "docs", "blocked.md")); !os.IsNotExist(statErr) {
		t.Fatalf("repositório de código não pode gravar dentro de cerebroPath")
	}
	if len(srv.Proposals()) != 1 || srv.Proposals()[0].Repository != "my-code-repo" {
		t.Fatalf("esperava 1 proposta em my-code-repo, obteve %+v", srv.Proposals())
	}
}

func mustRawMessage(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
