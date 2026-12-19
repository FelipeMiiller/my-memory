package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FelipeMiiller/my-memory/internal/compiler"
	"github.com/FelipeMiiller/my-memory/internal/db"
)

// TestMemoryWriteNote_BatchGravaTodasEmUmaTransacao fixa o contrato do modo
// lote de memory_write_note (ADR-076 D-6): todas as notas do lote são
// gravadas pelo writer transacional e indexadas, e o lote volta inteiro.
func TestMemoryWriteNote_BatchGravaTodasEmUmaTransacao(t *testing.T) {
	ctx := context.Background()
	tempVault := t.TempDir()

	database, err := db.InitDB(filepath.Join(t.TempDir(), "batch.db"))
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()
	engine := compiler.NewSyncEngine(database, nil, nil, nil, "default")

	srv := NewServer("test-server", "1.0.0", nil, nil, nil)
	srv.SetCompilerEngine(engine, nil, tempVault)

	args := mustRawMessage(map[string]any{
		"name": "memory_write_note",
		"arguments": map[string]any{
			"notes": []map[string]any{
				{
					"path":    "notes/importada-1.md",
					"title":   "Importada 1",
					"content": "# Uma\n\nPrimeira nota importada.",
					"tags":    []string{"importada"},
				},
				{
					"path":    "notes/importada-2.md",
					"title":   "Importada 2",
					"content": "# Duas\n\nSegunda nota importada.",
				},
				{
					"path":    "notas/profundas/importada-3.md",
					"title":   "Importada 3",
					"content": "# Tres\n\nTerceira nota importada.",
				},
			},
		},
	})

	res, err := srv.handleToolsCall(ctx, args)
	if err != nil {
		t.Fatalf("memory_write_note em lote retornou erro: %v", err)
	}
	callRes, ok := res.(CallToolResult)
	if !ok {
		t.Fatalf("tipo de resultado inesperado: %T", res)
	}
	if callRes.IsError {
		t.Fatalf("lote retornou erro: %s", callRes.Content[0].Text)
	}

	for _, rel := range []string{
		"notes/importada-1.md",
		"notes/importada-2.md",
		"notas/profundas/importada-3.md",
	} {
		data, err := os.ReadFile(filepath.Join(tempVault, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("nota %s não foi gravada: %v", rel, err)
		}
		if !strings.Contains(string(data), "importada") {
			t.Errorf("nota %s sem o conteúdo importado: %q", rel, string(data))
		}
		if !strings.Contains(string(data), "title:") {
			t.Errorf("nota %s sem frontmatter: %q", rel, string(data))
		}
	}

	// O structuredContent reporta o lote inteiro.
	structured, ok := callRes.StructuredContent.(BatchWriteResponse)
	if !ok {
		t.Fatalf("structuredContent inesperado: %T", callRes.StructuredContent)
	}
	if structured.Written != 3 {
		t.Errorf("Written = %d, esperava 3", structured.Written)
	}
	if len(structured.Results) != 3 {
		t.Fatalf("Results = %d, esperava 3", len(structured.Results))
	}
	if structured.Results[0].Path != "notes/importada-1.md" {
		t.Errorf("primeiro resultado com path inesperado: %q", structured.Results[0].Path)
	}
	for _, item := range structured.Results {
		if item.Format != "md" {
			t.Errorf("resultado %q com formato inesperado: %q", item.Path, item.Format)
		}
		if !item.Indexed {
			t.Errorf("resultado %q não foi marcado como indexado", item.Path)
		}
	}

	// AC-01-06: a nota importada está indexada — presente em `documents` e
	// em `chunks`, como qualquer nota escrita por memory_write_note.
	for _, rel := range []string{
		"notes/importada-1.md",
		"notes/importada-2.md",
		"notas/profundas/importada-3.md",
	} {
		var docCount int
		if err := database.QueryRow(`SELECT COUNT(*) FROM documents WHERE id = ? OR path = ?`, rel, rel).Scan(&docCount); err != nil {
			t.Fatalf("consulta documents: %v", err)
		}
		if docCount == 0 {
			t.Errorf("nota %s não está na tabela documents", rel)
		}
		var chunkCount int
		if err := database.QueryRow(`SELECT COUNT(*) FROM chunks WHERE document_id = ?`, rel).Scan(&chunkCount); err != nil {
			t.Fatalf("consulta chunks: %v", err)
		}
		if chunkCount == 0 {
			t.Errorf("nota %s não tem chunks indexados", rel)
		}
	}
}

// TestMemoryWriteNote_BatchRejeitaConteudoVazioOuPathAusente fixa a
// validação do lote: uma entrada inválida aborta o lote inteiro, sem tocar
// o disco.
func TestMemoryWriteNote_BatchRejeitaConteudoVazioOuPathAusente(t *testing.T) {
	ctx := context.Background()
	tempVault := t.TempDir()

	srv := NewServer("test-server", "1.0.0", nil, nil, nil)
	srv.SetCompilerEngine(nil, nil, tempVault)

	_, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name": "memory_write_note",
		"arguments": map[string]any{
			"notes": []map[string]any{
				{"path": "notes/ok.md", "content": "# Ok"},
				{"path": "notes/vazia.md", "content": "   "},
			},
		},
	}))
	if err == nil {
		t.Fatal("esperava erro de parâmetro para nota com content vazio")
	}
	if _, statErr := os.Stat(filepath.Join(tempVault, "notes", "ok.md")); !os.IsNotExist(statErr) {
		t.Fatal("nota válida não pode ter sido gravada: o lote é abortado por inteiro")
	}
}

// TestMemoryWriteNote_BatchGuardaADR069 fixa a guarda ADR-069 no modo lote:
// escrever em repositório de código não toca o disco e registra proposta.
func TestMemoryWriteNote_BatchGuardaADR069(t *testing.T) {
	ctx := context.Background()
	tempVault := t.TempDir()

	srv := NewServer("test-server", "1.0.0", nil, nil, nil)
	srv.SetCompilerEngine(nil, nil, tempVault)
	srv.SetDefaultRepository("repo_codigo")

	res, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name": "memory_write_note",
		"arguments": map[string]any{
			"notes": []map[string]any{
				{"path": "docs/a.md", "content": "# A"},
				{"path": "docs/b.md", "content": "# B"},
			},
		},
	}))
	if err != nil {
		t.Fatalf("lote em repo de código retornou erro inesperado: %v", err)
	}
	callRes := res.(CallToolResult)
	if callRes.IsError {
		t.Fatalf("esperava proposta estruturada, obteve erro: %s", callRes.Content[0].Text)
	}
	if _, statErr := os.Stat(filepath.Join(tempVault, "docs", "a.md")); !os.IsNotExist(statErr) {
		t.Fatal("lote em repo de código não pode gravar em disco")
	}
	if len(srv.Proposals()) != 2 {
		t.Fatalf("esperava 2 propostas (uma por nota), obteve %d", len(srv.Proposals()))
	}
}

// TestMemoryWriteNote_BatchCanvasValidaEGravaVinculaGrafo fixa o contrato do
// `.canvas` (ADR-076 D-2, AC-06-01..03): o mapa é validado contra o schema
// JSON Canvas 1.0 antes de gravar, é materializado no vault e devolve o nó
// raiz e os arquivos vinculados.
func TestMemoryWriteNote_BatchCanvasValidaEGravaVinculaGrafo(t *testing.T) {
	ctx := context.Background()
	tempVault := t.TempDir()

	srv := NewServer("test-server", "1.0.0", nil, nil, nil)
	srv.SetCompilerEngine(nil, nil, tempVault)

	validCanvas := `{"nodes":[{"id":"raiz","type":"text","x":0,"y":0,"width":100,"height":50,"text":"Raiz"},{"id":"n1","type":"file","x":10,"y":10,"width":100,"height":50,"file":"notes/alvo.md"}],"edges":[{"id":"e1","fromNode":"raiz","toNode":"n1"}]}`

	res, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name": "memory_write_note",
		"arguments": map[string]any{
			"notes": []map[string]any{
				{
					"path":    "maps/mapa.canvas",
					"content": validCanvas,
					"format":  "canvas",
				},
			},
		},
	}))
	if err != nil {
		t.Fatalf("lote com canvas retornou erro: %v", err)
	}
	callRes := res.(CallToolResult)
	if callRes.IsError {
		t.Fatalf("lote com canvas retornou erro: %s", callRes.Content[0].Text)
	}

	data, err := os.ReadFile(filepath.Join(tempVault, "maps", "mapa.canvas"))
	if err != nil {
		t.Fatalf("canvas não foi materializado: %v", err)
	}
	if !strings.Contains(string(data), `"id":"raiz"`) {
		t.Errorf("canvas gravado sem o conteúdo original: %q", string(data))
	}

	structured := callRes.StructuredContent.(BatchWriteResponse)
	if len(structured.Results) != 1 {
		t.Fatalf("Results = %d, esperava 1", len(structured.Results))
	}
	item := structured.Results[0]
	if item.Format != "canvas" {
		t.Errorf("formato inesperado: %q", item.Format)
	}
	if item.CanvasRootNodeID != "raiz" {
		t.Errorf("nó raiz = %q, esperava 'raiz'", item.CanvasRootNodeID)
	}
	if len(item.CanvasFiles) != 1 || item.CanvasFiles[0] != "notes/alvo.md" {
		t.Errorf("arquivos vinculados = %v, esperava [notes/alvo.md]", item.CanvasFiles)
	}
}

// TestMemoryWriteNote_BatchCanvasInvalidoRejeitado fixa AC-06-01: um canvas
// inválido é rejeitado com mensagem explícita e nada é gravado.
func TestMemoryWriteNote_BatchCanvasInvalidoRejeitado(t *testing.T) {
	ctx := context.Background()
	tempVault := t.TempDir()

	srv := NewServer("test-server", "1.0.0", nil, nil, nil)
	srv.SetCompilerEngine(nil, nil, tempVault)

	_, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name": "memory_write_note",
		"arguments": map[string]any{
			"notes": []map[string]any{
				{
					"path":    "maps/quebrado.canvas",
					"content": `{"nodes":[{"id":"a","type":"text"}]}`,
					"format":  "canvas",
				},
			},
		},
	}))
	if err == nil {
		t.Fatal("esperava erro para canvas inválido")
	}
	if !strings.Contains(err.Error(), "Canvas inválido") {
		t.Errorf("mensagem de erro sem menção explícita ao canvas inválido: %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(tempVault, "maps", "quebrado.canvas")); !os.IsNotExist(statErr) {
		t.Fatal("canvas inválido não pode ter sido gravado")
	}
}

// TestMemoryWriteNote_BatchFormatoDesconhecidoRejeitado fixa a validação do
// campo `format`: só "md" e "canvas" são aceitos.
func TestMemoryWriteNote_BatchFormatoDesconhecidoRejeitado(t *testing.T) {
	ctx := context.Background()
	tempVault := t.TempDir()

	srv := NewServer("test-server", "1.0.0", nil, nil, nil)
	srv.SetCompilerEngine(nil, nil, tempVault)

	_, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name": "memory_write_note",
		"arguments": map[string]any{
			"notes": []map[string]any{
				{"path": "x.bin", "content": "bin", "format": "bin"},
			},
		},
	}))
	if err == nil {
		t.Fatal("esperava erro para formato desconhecido")
	}
	if !strings.Contains(err.Error(), "Formato inválido") {
		t.Errorf("mensagem de erro sem menção ao formato inválido: %v", err)
	}
}

// TestMemoryWriteNote_BatchPreservaFrontmatterDeOrigem fixa AC-07-02: o
// frontmatter de origem (chaves desconhecidas inclusas) sobrevive à gravação
// do lote.
func TestMemoryWriteNote_BatchPreservaFrontmatterDeOrigem(t *testing.T) {
	ctx := context.Background()
	tempVault := t.TempDir()

	srv := NewServer("test-server", "1.0.0", nil, nil, nil)
	srv.SetCompilerEngine(nil, nil, tempVault)

	content := "---\ntitle: \"Obsidian\"\ncustom_key: 42\n---\n\nCorpo importado."
	res, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name": "memory_write_note",
		"arguments": map[string]any{
			"notes": []map[string]any{
				{"path": "notes/obsidian.md", "content": content},
			},
		},
	}))
	if err != nil {
		t.Fatalf("lote retornou erro: %v", err)
	}
	if res.(CallToolResult).IsError {
		t.Fatalf("lote retornou erro: %s", res.(CallToolResult).Content[0].Text)
	}

	data, err := os.ReadFile(filepath.Join(tempVault, "notes", "obsidian.md"))
	if err != nil {
		t.Fatalf("nota não foi gravada: %v", err)
	}
	if !strings.Contains(string(data), "custom_key") {
		t.Errorf("chave desconhecida do frontmatter foi perdida: %q", string(data))
	}
	if !strings.Contains(string(data), "Corpo importado.") {
		t.Errorf("corpo da nota importada foi perdido: %q", string(data))
	}
}

// TestMemoryWriteNote_BatchStructuredContentSerializaJSON garante que o
// structuredContent do lote é JSON serializável (o contrato MCP).
func TestMemoryWriteNote_BatchStructuredContentSerializaJSON(t *testing.T) {
	ctx := context.Background()
	tempVault := t.TempDir()

	srv := NewServer("test-server", "1.0.0", nil, nil, nil)
	srv.SetCompilerEngine(nil, nil, tempVault)

	res, err := srv.handleToolsCall(ctx, mustRawMessage(map[string]any{
		"name": "memory_write_note",
		"arguments": map[string]any{
			"notes": []map[string]any{
				{"path": "notes/json.md", "content": "# JSON"},
			},
		},
	}))
	if err != nil {
		t.Fatalf("lote retornou erro: %v", err)
	}
	payload, err := json.Marshal(res.(CallToolResult).StructuredContent)
	if err != nil {
		t.Fatalf("structuredContent não serializa em JSON: %v", err)
	}
	if !strings.Contains(string(payload), `"written":1`) {
		t.Errorf("structuredContent sem o campo written: %s", string(payload))
	}
}
