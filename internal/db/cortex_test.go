package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestCortex_SchemaExistsInBothSchemas(t *testing.T) {
	tables := []string{"cortex_config", "cortex_sessions", "cortex_tasks", "cortex_memory"}
	for _, tbl := range tables {
		if !strings.Contains(Schema, "CREATE TABLE IF NOT EXISTS "+tbl) {
			t.Fatalf("Schema deve conter CREATE TABLE IF NOT EXISTS %s", tbl)
		}
		if !strings.Contains(FallbackSchema, "CREATE TABLE IF NOT EXISTS "+tbl) {
			t.Fatalf("FallbackSchema deve conter CREATE TABLE IF NOT EXISTS %s", tbl)
		}
	}
	for _, col := range []string{"llm_provider", "llm_base_url", "llm_model", "llm_api_key", "allowed_domains", "blocked_domains"} {
		if !strings.Contains(Schema, col) {
			t.Fatalf("Schema cortex_config deve conter coluna %s", col)
		}
		if !strings.Contains(FallbackSchema, col) {
			t.Fatalf("FallbackSchema cortex_config deve conter coluna %s", col)
		}
	}

	dbPath := filepath.Join(t.TempDir(), "cortex.db")
	database, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB falhou: %v", err)
	}
	defer database.Close()

	for _, tbl := range tables {
		var count int
		if err := database.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, tbl).Scan(&count); err != nil || count != 1 {
			t.Fatalf("tabela %s ausente após InitDB (count=%d, err=%v)", tbl, count, err)
		}
	}

	// Execução direta de FallbackSchema em banco isolado
	fbDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open :memory: falhou: %v", err)
	}
	defer fbDB.Close()
	if _, err := fbDB.Exec(FallbackSchema); err != nil {
		t.Fatalf("Exec(FallbackSchema) falhou: %v", err)
	}
	for _, tbl := range tables {
		var count int
		if err := fbDB.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, tbl).Scan(&count); err != nil || count != 1 {
			t.Fatalf("tabela %s ausente após FallbackSchema (count=%d, err=%v)", tbl, count, err)
		}
	}
}

func TestCortex_EnsureCortexTables_Migration(t *testing.T) {
	ctx := context.Background()
	rawDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open falhou: %v", err)
	}
	defer rawDB.Close()

	// Simula tabela antiga sem colunas LLM
	if _, err := rawDB.Exec(`CREATE TABLE cortex_config (id TEXT PRIMARY KEY DEFAULT 'default', autonomy TEXT NOT NULL DEFAULT 'confirmation');`); err != nil {
		t.Fatalf("seed legado falhou: %v", err)
	}
	if err := EnsureCortexTables(ctx, rawDB); err != nil {
		t.Fatalf("EnsureCortexTables falhou: %v", err)
	}
	if _, err := SaveCortexConfig(ctx, rawDB, CortexConfigRecord{
		Autonomy:    CortexAutonomyAutonomous,
		LLMProvider: "ollama",
		LLMBaseURL:  "http://127.0.0.1:11434",
		LLMModel:    "llama3.1",
	}); err != nil {
		t.Fatalf("SaveCortexConfig após migração falhou: %v", err)
	}
}

func TestCortex_Config_And_SecretMasking(t *testing.T) {
	ctx := context.Background()
	database, err := InitDB(filepath.Join(t.TempDir(), "cfg.db"))
	if err != nil {
		t.Fatalf("InitDB falhou: %v", err)
	}
	defer database.Close()

	if got := MaskSecret(""); got != "" {
		t.Errorf("MaskSecret('') = %q, esperava ''", got)
	}
	if got := MaskSecret("short"); got != "••••" {
		t.Errorf("MaskSecret('short') = %q, esperava '••••'", got)
	}
	if got := MaskSecret("sk-proj-1234567890abcd"); got != "sk-...abcd" {
		t.Errorf("MaskSecret('sk-...') = %q, esperava 'sk-...abcd'", got)
	}

	// Default antes de salvar
	defCfg, err := GetCortexConfig(ctx, database)
	if err != nil {
		t.Fatalf("GetCortexConfig padrão falhou: %v", err)
	}
	if defCfg.Autonomy != CortexAutonomyConfirmation {
		t.Errorf("autonomia padrão = %q, esperava confirmation", defCfg.Autonomy)
	}

	// Salvar provedor LLM com chave real
	saved, err := SaveCortexConfig(ctx, database, CortexConfigRecord{
		Autonomy:          CortexAutonomyAutonomous,
		PlaywrightEnabled: true,
		LLMProvider:       "openai",
		LLMBaseURL:        "https://api.openai.com",
		LLMModel:          "gpt-4o-mini",
		LLMAPIKey:         "sk-live-secret-9876",
		AllowedDomains:    []string{"github.com", "github.com", "docs.go.dev"},
		BlockedDomains:    []string{"evil.example"},
	})
	if err != nil {
		t.Fatalf("SaveCortexConfig falhou: %v", err)
	}
	if saved.LLMAPIKey != "sk-live-secret-9876" {
		t.Fatalf("esperava chave gravada, obteve %q", saved.LLMAPIKey)
	}
	if !reflect.DeepEqual(saved.AllowedDomains, []string{"github.com", "docs.go.dev"}) {
		t.Errorf("allowed_domains inesperado: %v", saved.AllowedDomains)
	}

	// Serialização JSON nunca deve vazar LLMAPIKey
	rawJSON, err := json.Marshal(saved)
	if err != nil {
		t.Fatalf("json.Marshal falhou: %v", err)
	}
	if strings.Contains(string(rawJSON), "sk-live-secret-9876") {
		t.Fatalf("json.Marshal vazou segredo LLMAPIKey: %s", string(rawJSON))
	}

	// Atualização omitindo LLMAPIKey deve preservar chave existente
	preserved1, err := SaveCortexConfig(ctx, database, CortexConfigRecord{
		Autonomy:    CortexAutonomyAssisted,
		LLMProvider: "openai",
		LLMBaseURL:  "https://api.openai.com",
		LLMModel:    "gpt-4o",
	})
	if err != nil {
		t.Fatalf("SaveCortexConfig omitindo chave falhou: %v", err)
	}
	if preserved1.LLMAPIKey != "sk-live-secret-9876" {
		t.Fatalf("chave deveria ter sido preservada ao omitir, obteve %q", preserved1.LLMAPIKey)
	}

	// Atualização passando sentinela mascarada também deve preservar
	preserved2, err := SaveCortexConfig(ctx, database, CortexConfigRecord{
		Autonomy:    CortexAutonomyAssisted,
		LLMProvider: "openai",
		LLMModel:    "gpt-4o",
		LLMAPIKey:   MaskSecret("sk-live-secret-9876"),
	})
	if err != nil {
		t.Fatalf("SaveCortexConfig com sentinela mascarada falhou: %v", err)
	}
	if preserved2.LLMAPIKey != "sk-live-secret-9876" {
		t.Fatalf("chave deveria ter sido preservada com sentinela, obteve %q", preserved2.LLMAPIKey)
	}

	// ClearAPIKey: true remove explicitamente a chave
	cleared, err := SaveCortexConfig(ctx, database, CortexConfigRecord{
		Autonomy:    CortexAutonomyConfirmation,
		LLMProvider: "ollama",
		ClearAPIKey: true,
	})
	if err != nil {
		t.Fatalf("SaveCortexConfig ClearAPIKey falhou: %v", err)
	}
	if cleared.LLMAPIKey != "" {
		t.Fatalf("ClearAPIKey deveria limpar chave, obteve %q", cleared.LLMAPIKey)
	}
}

func TestCortex_Sessions_CRUD(t *testing.T) {
	ctx := context.Background()
	database, err := InitDB(filepath.Join(t.TempDir(), "sessions.db"))
	if err != nil {
		t.Fatalf("InitDB falhou: %v", err)
	}
	defer database.Close()

	s1, err := SaveCortexSession(ctx, database, CortexSessionRecord{
		ID:     "sess_1",
		Title:  "Pesquisa Inicial",
		Domain: "github.com",
		URL:    "https://github.com/org/repo",
	})
	if err != nil {
		t.Fatalf("SaveCortexSession falhou: %v", err)
	}
	if s1.Title != "Pesquisa Inicial" || s1.Archived {
		t.Fatalf("sessão inesperada: %+v", s1)
	}

	// Append messages
	withMsgs, err := AppendCortexSessionMessages(ctx, database, "sess_1",
		CortexMessageRecord{ID: "m1", Role: "user", Content: "Olá", CreatedAt: "2026-11-27T09:00:00Z"},
		CortexMessageRecord{ID: "m2", Role: "assistant", Content: "Oi!", CreatedAt: "2026-11-27T09:00:01Z"},
	)
	if err != nil {
		t.Fatalf("AppendCortexSessionMessages falhou: %v", err)
	}
	if len(withMsgs.Messages) != 2 {
		t.Fatalf("esperava 2 mensagens, obteve %d", len(withMsgs.Messages))
	}

	// Rename
	renamed, err := RenameCortexSession(ctx, database, "sess_1", "Pesquisa Renomeada")
	if err != nil {
		t.Fatalf("RenameCortexSession falhou: %v", err)
	}
	if renamed.Title != "Pesquisa Renomeada" || len(renamed.Messages) != 2 {
		t.Fatalf("rename inesperado: %+v", renamed)
	}

	// Archive e filtro
	archived, err := ArchiveCortexSession(ctx, database, "sess_1", true)
	if err != nil {
		t.Fatalf("ArchiveCortexSession falhou: %v", err)
	}
	if !archived.Archived {
		t.Fatalf("esperava archived=true")
	}

	activeOnly, err := ListCortexSessions(ctx, database, false)
	if err != nil || len(activeOnly) != 0 {
		t.Fatalf("ListCortexSessions(false) esperava 0, obteve %+v (err=%v)", activeOnly, err)
	}
	allSessions, err := ListCortexSessions(ctx, database, true)
	if err != nil || len(allSessions) != 1 || !allSessions[0].Archived {
		t.Fatalf("ListCortexSessions(true) inesperado: %+v (err=%v)", allSessions, err)
	}

	// Delete
	if err := DeleteCortexSession(ctx, database, "sess_1"); err != nil {
		t.Fatalf("DeleteCortexSession falhou: %v", err)
	}
	if err := DeleteCortexSession(ctx, database, "sess_1"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("esperava sql.ErrNoRows ao deletar sessão inexistente, obteve %v", err)
	}
}

func TestCortex_Tasks_And_Memory_CRUD(t *testing.T) {
	ctx := context.Background()
	database, err := InitDB(filepath.Join(t.TempDir(), "tasks_mem.db"))
	if err != nil {
		t.Fatalf("InitDB falhou: %v", err)
	}
	defer database.Close()

	// Tasks
	t1, err := SaveCortexTask(ctx, database, CortexTaskRecord{
		ID:        "task_1",
		SessionID: "sess_1",
		Title:     "Auditar Vault",
		Status:    CortexTaskRunning,
		Steps: []CortexTaskStepRecord{
			{ID: "st_1", Title: "Rodar doctor", Status: "completed", ToolName: "memory_doctor"},
			{ID: "st_2", Title: "Gerar síntese", Status: "pending"},
		},
		CurrentStep: 1,
	})
	if err != nil {
		t.Fatalf("SaveCortexTask falhou: %v", err)
	}
	if len(t1.Steps) != 2 || t1.CurrentStep != 1 {
		t.Fatalf("task inesperada: %+v", t1)
	}

	tasks, err := ListCortexTasks(ctx, database, "sess_1")
	if err != nil || len(tasks) != 1 || tasks[0].Title != "Auditar Vault" {
		t.Fatalf("ListCortexTasks falhou: %+v (err=%v)", tasks, err)
	}

	if err := DeleteCortexTask(ctx, database, "task_1"); err != nil {
		t.Fatalf("DeleteCortexTask falhou: %v", err)
	}

	// Memory 4 layers
	for _, layer := range []string{CortexMemoryUser, CortexMemoryTask, CortexMemoryContext, CortexMemoryOperational} {
		_, err := SaveCortexMemory(ctx, database, CortexMemoryRecord{
			ID:       "mem_" + layer,
			Layer:    layer,
			Key:      "key_" + layer,
			Content:  "conteudo_" + layer,
			Domain:   "docs.go.dev",
			Metadata: map[string]any{"source": "test"},
		})
		if err != nil {
			t.Fatalf("SaveCortexMemory(%s) falhou: %v", layer, err)
		}
	}

	if _, err := SaveCortexMemory(ctx, database, CortexMemoryRecord{Layer: "invalid", Key: "k"}); err == nil {
		t.Fatal("esperava erro para camada inválida")
	}

	opEntries, err := ListCortexMemory(ctx, database, CortexMemoryOperational, "docs.go.dev")
	if err != nil || len(opEntries) != 1 || opEntries[0].Metadata["source"] != "test" {
		t.Fatalf("ListCortexMemory(operational) inesperado: %+v (err=%v)", opEntries, err)
	}

	if err := DeleteCortexMemory(ctx, database, "mem_operational"); err != nil {
		t.Fatalf("DeleteCortexMemory falhou: %v", err)
	}
	if err := DeleteCortexMemory(ctx, database, "mem_operational"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("esperava sql.ErrNoRows ao remover memória inexistente, obteve %v", err)
	}
}
