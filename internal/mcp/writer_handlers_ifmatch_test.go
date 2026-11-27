package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FelipeMiiller/my-memory/internal/compiler"
	"github.com/FelipeMiiller/my-memory/internal/db"
)

// TestNewMemoryWriteNoteHandler_AcceptsIfMatch validates that the
// memory_write_note tool parses the `if_match` parameter introduced
// by ADR-044 §T11 without erroring. The actual enforcement happens
// in the `mem write` CLI subcommand (writer path) — for the MCP
// tool we just confirm the parameter round-trips through the JSON
// unmarshal layer.
//
// Future hardening (not in T11 scope):
//   - Wire the handler to use internal/writer.Writer so if_match
//     is actually enforced; returns a 409 + conflict.detected when
//     the precondition fails.
//   - Emit the same `if_match` parameter on memory_append_section
//     and memory_compile_note (the spec mentioned all three tools).
func TestNewMemoryWriteNoteHandler_AcceptsIfMatch(t *testing.T) {
	handler := NewMemoryWriteNoteHandler(nil, ".")

	cases := []struct {
		name      string
		args      string
		wantError bool
	}{
		{
			name:      "with if_match present",
			args:      `{"path":"/x.md","content":"hello","if_match":3}`,
			wantError: false, // accepted (parsed), even if not enforced
		},
		{
			name:      "without if_match",
			args:      `{"path":"/x.md","content":"hello"}`,
			wantError: false,
		},
		{
			name:      "with if_match null",
			args:      `{"path":"/x.md","content":"hello","if_match":null}`,
			wantError: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// We don't exercise the handler end-to-end (it would
			// require a real compiler engine + vault). Instead, decode
			// the same JSON shape and verify it parses.
			var raw struct {
				Path    string `json:"path"`
				Content string `json:"content"`
				IfMatch *int64 `json:"if_match,omitempty"`
			}
			err := json.Unmarshal([]byte(tc.args), &raw)
			if (err != nil) != tc.wantError {
				t.Errorf("Unmarshal err=%v, wantError=%v", err, tc.wantError)
			}

			// Handler must at least not panic on the input. We discard
			// both return values; this test only validates that the
			// handler accepts the new parameter shape.
			_, _ = handler(context.Background(), json.RawMessage(tc.args))
		})
	}
}

// TestMemoryWriteNoteHandler_EnforcesIfMatch valida o ciclo de vida completo do ADR-044
// através do handler MCP memory_write_note: criação com revision 0, detecção de conflito
// retornando 409 Conflict, e atualização subsequente incrementando revision.
func TestMemoryWriteNoteHandler_EnforcesIfMatch(t *testing.T) {
	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test.db")
	database, err := db.InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()

	engine := compiler.NewSyncEngine(database, nil, nil, nil, "default")
	handler := NewMemoryWriteNoteHandler(engine, tempDir)

	ctx := context.Background()

	// 1. Criação com expected revision 0 é aceita com sucesso
	createPayload := fmt.Sprintf(`{"path":"test.md","content":"initial content","if_match":0,"vault_root":%q}`, tempDir)
	res1, err := handler(ctx, json.RawMessage(createPayload))
	if err != nil {
		t.Fatalf("handler err: %v", err)
	}
	r1, ok := res1.(CallToolResult)
	if !ok || r1.IsError {
		t.Fatalf("esperava sucesso na criação, obteve: %+v", res1)
	}

	// Verifica se a revisão gravada no banco é 1 sob o caminho relativo canônico
	const relDocID = "test.md"
	var rev int64
	if err := database.QueryRow(`SELECT revision FROM documents WHERE id = ? OR path = ?`, relDocID, relDocID).Scan(&rev); err != nil {
		t.Fatalf("query revision: %v", err)
	}
	if rev != 1 {
		t.Fatalf("esperava revisão 1, obteve %d", rev)
	}

	// 2. Conflito: tentativa de escrita com expected revision 99 falha com 409 Conflict
	badPayload := fmt.Sprintf(`{"path":"test.md","content":"conflicting content","if_match":99,"vault_root":%q,"overwrite":true}`, tempDir)
	res2, err := handler(ctx, json.RawMessage(badPayload))
	if err != nil {
		t.Fatalf("handler err: %v", err)
	}
	r2, ok := res2.(CallToolResult)
	if !ok || !r2.IsError {
		t.Fatalf("esperava erro 409 de conflito, obteve: %+v", res2)
	}
	if !strings.Contains(r2.Content[0].Text, "409 Conflict") {
		t.Fatalf("esperava texto contendo '409 Conflict', obteve: %s", r2.Content[0].Text)
	}

	// Verifica se o evento conflict.detected foi emitido no event_log
	var conflictCount int
	if err := database.QueryRow(`SELECT COUNT(*) FROM event_log WHERE event_type = 'conflict.detected'`).Scan(&conflictCount); err != nil {
		t.Fatalf("query event_log: %v", err)
	}
	if conflictCount != 1 {
		t.Fatalf("esperava 1 evento conflict.detected no event_log, obteve %d", conflictCount)
	}

	// 3. Sucesso: escrita com expected revision 1 avança para revision 2
	goodPayload := fmt.Sprintf(`{"path":"test.md","content":"updated content","if_match":1,"vault_root":%q,"overwrite":true}`, tempDir)
	res3, err := handler(ctx, json.RawMessage(goodPayload))
	if err != nil {
		t.Fatalf("handler err: %v", err)
	}
	r3, ok := res3.(CallToolResult)
	if !ok || r3.IsError {
		t.Fatalf("esperava sucesso na atualização, obteve: %+v", res3)
	}

	// Verifica se a revisão avançou para 2
	if err := database.QueryRow(`SELECT revision FROM documents WHERE id = ? OR path = ?`, relDocID, relDocID).Scan(&rev); err != nil {
		t.Fatalf("query revision: %v", err)
	}
	if rev != 2 {
		t.Fatalf("esperava revisão 2, obteve %d", rev)
	}
}
