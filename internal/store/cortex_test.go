package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/FelipeMiiller/my-memory/internal/pgtest"
)

func TestPostgresSchema_CortexTables(t *testing.T) {
	for _, tbl := range []string{"cortex_config", "cortex_sessions", "cortex_tasks", "cortex_memory"} {
		if !strings.Contains(PostgresSchema, "CREATE TABLE IF NOT EXISTS "+tbl) {
			t.Fatalf("PostgresSchema deve conter CREATE TABLE IF NOT EXISTS %s", tbl)
		}
	}
	for _, col := range []string{"llm_provider", "llm_base_url", "llm_model", "llm_api_key", "allowed_domains", "blocked_domains"} {
		alter := "ALTER TABLE cortex_config ADD COLUMN IF NOT EXISTS " + col
		if !strings.Contains(PostgresSchema, alter) {
			t.Fatalf("PostgresSchema deve conter migração retrocompatível %q", alter)
		}
	}
	for _, idx := range []string{"idx_cortex_sessions_updated", "idx_cortex_tasks_session", "idx_cortex_memory_layer"} {
		if !strings.Contains(PostgresSchema, idx) {
			t.Fatalf("PostgresSchema deve conter índice %s", idx)
		}
	}
}

func newSQLiteBackedCortexPostgresStore(t *testing.T) *PostgresStore {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("sql.Open sqlite :memory: falhou: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS cortex_config (
			id TEXT PRIMARY KEY DEFAULT 'default',
			autonomy TEXT NOT NULL DEFAULT 'confirmation',
			playwright_enabled BOOLEAN NOT NULL DEFAULT FALSE,
			llm_provider TEXT NOT NULL DEFAULT '',
			llm_base_url TEXT NOT NULL DEFAULT '',
			llm_model TEXT NOT NULL DEFAULT '',
			llm_api_key TEXT NOT NULL DEFAULT '',
			allowed_domains TEXT NOT NULL DEFAULT '[]',
			blocked_domains TEXT NOT NULL DEFAULT '[]',
			updated_at TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS cortex_sessions (
			id TEXT PRIMARY KEY,
			title TEXT NOT NULL,
			domain TEXT NOT NULL DEFAULT '',
			url TEXT NOT NULL DEFAULT '',
			archived BOOLEAN NOT NULL DEFAULT FALSE,
			messages_json TEXT NOT NULL DEFAULT '[]',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS cortex_tasks (
			id TEXT PRIMARY KEY,
			session_id TEXT NOT NULL DEFAULT '',
			title TEXT NOT NULL,
			status TEXT NOT NULL,
			steps_json TEXT NOT NULL DEFAULT '[]',
			current_step INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);
		CREATE TABLE IF NOT EXISTS cortex_memory (
			id TEXT PRIMARY KEY,
			layer TEXT NOT NULL,
			key TEXT NOT NULL DEFAULT '',
			content TEXT NOT NULL DEFAULT '',
			metadata_json TEXT NOT NULL DEFAULT '{}',
			domain TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);
	`)
	if err != nil {
		t.Fatalf("criar tabelas cortex_* em memória falhou: %v", err)
	}
	return &PostgresStore{db: db}
}

func TestPostgresStore_Cortex_SQLiteBacked(t *testing.T) {
	ctx := context.Background()
	s := newSQLiteBackedCortexPostgresStore(t)

	// 1. Config + mascaramento e preservação de chave
	defCfg, err := s.GetCortexConfig(ctx)
	if err != nil {
		t.Fatalf("GetCortexConfig padrão falhou: %v", err)
	}
	if defCfg.Autonomy != CortexAutonomyConfirmation {
		t.Errorf("autonomia padrão = %q, esperava confirmation", defCfg.Autonomy)
	}

	savedCfg, err := s.SaveCortexConfig(ctx, CortexConfigRecord{
		Autonomy:          CortexAutonomyAutonomous,
		PlaywrightEnabled: true,
		LLMProvider:       "openai",
		LLMBaseURL:        "https://api.openai.com",
		LLMModel:          "gpt-4o",
		LLMAPIKey:         "sk-pg-secret-4321",
		AllowedDomains:    []string{"github.com", "github.com"},
		BlockedDomains:    []string{"spam.invalid"},
	})
	if err != nil {
		t.Fatalf("SaveCortexConfig falhou: %v", err)
	}
	if savedCfg.LLMAPIKey != "sk-pg-secret-4321" || !reflect.DeepEqual(savedCfg.AllowedDomains, []string{"github.com"}) {
		t.Fatalf("config inesperada: %+v", savedCfg)
	}

	rawJSON, _ := json.Marshal(savedCfg)
	if strings.Contains(string(rawJSON), "sk-pg-secret-4321") {
		t.Fatalf("json.Marshal vazou segredo LLMAPIKey: %s", string(rawJSON))
	}

	// Preservação ao omitir ou enviar mascarado
	preserved, err := s.SaveCortexConfig(ctx, CortexConfigRecord{
		Autonomy:    CortexAutonomyAssisted,
		LLMProvider: "openai",
		LLMModel:    "gpt-4.1",
		LLMAPIKey:   MaskSecret("sk-pg-secret-4321"),
	})
	if err != nil || preserved.LLMAPIKey != "sk-pg-secret-4321" {
		t.Fatalf("chave deveria ser preservada: %+v (err=%v)", preserved, err)
	}

	cleared, err := s.SaveCortexConfig(ctx, CortexConfigRecord{
		Autonomy:    CortexAutonomyConfirmation,
		LLMProvider: "ollama",
		ClearAPIKey: true,
	})
	if err != nil || cleared.LLMAPIKey != "" {
		t.Fatalf("ClearAPIKey falhou: %+v (err=%v)", cleared, err)
	}

	// 2. Sessions CRUD + rename + archive + messages
	_, err = s.SaveCortexSession(ctx, CortexSessionRecord{
		ID:     "pg_sess_1",
		Title:  "Sessão PG",
		Domain: "example.com",
		URL:    "https://example.com/a",
	})
	if err != nil {
		t.Fatalf("SaveCortexSession falhou: %v", err)
	}
	withMsgs, err := s.AppendCortexSessionMessages(ctx, "pg_sess_1",
		CortexMessageRecord{ID: "m1", Role: "user", Content: "buscar adr", CreatedAt: "2026-11-27T09:00:00Z"},
	)
	if err != nil || len(withMsgs.Messages) != 1 {
		t.Fatalf("AppendCortexSessionMessages falhou: %+v (err=%v)", withMsgs, err)
	}
	renamed, err := s.RenameCortexSession(ctx, "pg_sess_1", "Sessão PG Renomeada")
	if err != nil || renamed.Title != "Sessão PG Renomeada" {
		t.Fatalf("RenameCortexSession falhou: %+v (err=%v)", renamed, err)
	}
	archived, err := s.ArchiveCortexSession(ctx, "pg_sess_1", true)
	if err != nil || !archived.Archived {
		t.Fatalf("ArchiveCortexSession falhou: %+v (err=%v)", archived, err)
	}
	active, err := s.ListCortexSessions(ctx, false)
	if err != nil || len(active) != 0 {
		t.Fatalf("esperava 0 sessões ativas, obteve %+v (err=%v)", active, err)
	}
	all, err := s.ListCortexSessions(ctx, true)
	if err != nil || len(all) != 1 {
		t.Fatalf("esperava 1 sessão total, obteve %+v (err=%v)", all, err)
	}
	if err := s.DeleteCortexSession(ctx, "pg_sess_1"); err != nil {
		t.Fatalf("DeleteCortexSession falhou: %v", err)
	}
	if err := s.DeleteCortexSession(ctx, "pg_sess_1"); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("esperava sql.ErrNoRows, obteve %v", err)
	}

	// 3. Tasks CRUD
	savedTask, err := s.SaveCortexTask(ctx, CortexTaskRecord{
		ID:        "pg_task_1",
		SessionID: "pg_sess_1",
		Title:     "Plano PG",
		Status:    CortexTaskRunning,
		Steps:     []CortexTaskStepRecord{{ID: "s1", Title: "Passo 1", Status: "running"}},
	})
	if err != nil || len(savedTask.Steps) != 1 {
		t.Fatalf("SaveCortexTask falhou: %+v (err=%v)", savedTask, err)
	}
	tasks, err := s.ListCortexTasks(ctx, "pg_sess_1")
	if err != nil || len(tasks) != 1 {
		t.Fatalf("ListCortexTasks falhou: %+v (err=%v)", tasks, err)
	}
	if err := s.DeleteCortexTask(ctx, "pg_task_1"); err != nil {
		t.Fatalf("DeleteCortexTask falhou: %v", err)
	}

	// 4. Memory CRUD
	_, err = s.SaveCortexMemory(ctx, CortexMemoryRecord{
		ID:       "pg_mem_1",
		Layer:    CortexMemoryOperational,
		Key:      "pref",
		Content:  "usar português",
		Domain:   "github.com",
		Metadata: map[string]any{"weight": 1.0},
	})
	if err != nil {
		t.Fatalf("SaveCortexMemory falhou: %v", err)
	}
	memList, err := s.ListCortexMemory(ctx, CortexMemoryOperational, "github.com")
	if err != nil || len(memList) != 1 || memList[0].Key != "pref" {
		t.Fatalf("ListCortexMemory falhou: %+v (err=%v)", memList, err)
	}
	if err := s.DeleteCortexMemory(ctx, "pg_mem_1"); err != nil {
		t.Fatalf("DeleteCortexMemory falhou: %v", err)
	}
}

func TestPostgresStore_Cortex_Integration(t *testing.T) {
	h := pgtest.New(t)

	ctx := context.Background()
	s, err := NewPostgresStore(h.DSN)
	if err != nil {
		t.Fatalf("NewPostgresStore(%s): %v", h.DBName, err)
	}
	defer s.Close()

	// Garante idempotência de PostgresSchema
	if _, err := s.DB().Exec(PostgresSchema); err != nil {
		t.Fatalf("reexecutar PostgresSchema falhou: %v", err)
	}

	cfg, err := s.SaveCortexConfig(ctx, CortexConfigRecord{
		Autonomy:          CortexAutonomyAutonomous,
		PlaywrightEnabled: true,
		LLMProvider:       "openai",
		LLMBaseURL:        "https://api.openai.com",
		LLMModel:          "gpt-4o-mini",
		LLMAPIKey:         "sk-int-secret-7777",
		AllowedDomains:    []string{"docs.go.dev"},
	})
	if err != nil {
		t.Fatalf("SaveCortexConfig Postgres falhou: %v", err)
	}
	if MaskSecret(cfg.LLMAPIKey) != "sk-...7777" {
		t.Errorf("MaskSecret inesperado: %q", MaskSecret(cfg.LLMAPIKey))
	}

	preserved, err := s.SaveCortexConfig(ctx, CortexConfigRecord{
		Autonomy:    CortexAutonomyConfirmation,
		LLMProvider: "openai",
		LLMModel:    "gpt-4o",
	})
	if err != nil || preserved.LLMAPIKey != "sk-int-secret-7777" {
		t.Fatalf("esperava preservação da chave no Postgres, obteve %+v (err=%v)", preserved, err)
	}

	sess, err := s.SaveCortexSession(ctx, CortexSessionRecord{
		ID:    "int_sess_1",
		Title: "Sessão Integração",
	})
	if err != nil || sess.ID != "int_sess_1" {
		t.Fatalf("SaveCortexSession Postgres falhou: %+v (err=%v)", sess, err)
	}
	if _, err := s.ArchiveCortexSession(ctx, "int_sess_1", true); err != nil {
		t.Fatalf("ArchiveCortexSession Postgres falhou: %v", err)
	}

	if _, err := s.SaveCortexTask(ctx, CortexTaskRecord{
		ID:        "int_task_1",
		SessionID: "int_sess_1",
		Title:     "Task PG",
		Status:    CortexTaskPlanning,
	}); err != nil {
		t.Fatalf("SaveCortexTask Postgres falhou: %v", err)
	}

	if _, err := s.SaveCortexMemory(ctx, CortexMemoryRecord{
		ID:      "int_mem_1",
		Layer:   CortexMemoryUser,
		Key:     "lang",
		Content: "pt-BR",
	}); err != nil {
		t.Fatalf("SaveCortexMemory Postgres falhou: %v", err)
	}
}
