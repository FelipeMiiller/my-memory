package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/FelipeMiiller/my-memory/internal/store"
)

// Constantes reexportadas de internal/store para manter fonte única de verdade.
const (
	CortexAutonomyAssisted     = store.CortexAutonomyAssisted
	CortexAutonomyConfirmation = store.CortexAutonomyConfirmation
	CortexAutonomyAutonomous   = store.CortexAutonomyAutonomous

	CortexTaskPlanning  = store.CortexTaskPlanning
	CortexTaskRunning   = store.CortexTaskRunning
	CortexTaskPaused    = store.CortexTaskPaused
	CortexTaskCompleted = store.CortexTaskCompleted
	CortexTaskCancelled = store.CortexTaskCancelled

	CortexMemoryUser        = store.CortexMemoryUser
	CortexMemoryTask        = store.CortexMemoryTask
	CortexMemoryContext     = store.CortexMemoryContext
	CortexMemoryOperational = store.CortexMemoryOperational
)

// Aliases dos tipos canônicos em internal/store (sem duplicação de structs).
type (
	CortexConfigRecord   = store.CortexConfigRecord
	CortexMessageRecord  = store.CortexMessageRecord
	CortexSessionRecord  = store.CortexSessionRecord
	CortexTaskStepRecord = store.CortexTaskStepRecord
	CortexTaskRecord     = store.CortexTaskRecord
	CortexMemoryRecord   = store.CortexMemoryRecord
)

const cortexTablesDDL = `
CREATE TABLE IF NOT EXISTS cortex_config (
    id TEXT PRIMARY KEY DEFAULT 'default',
    autonomy TEXT NOT NULL DEFAULT 'confirmation',
    playwright_enabled INTEGER NOT NULL DEFAULT 0,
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
    archived INTEGER NOT NULL DEFAULT 0,
    messages_json TEXT NOT NULL DEFAULT '[]',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cortex_sessions_updated ON cortex_sessions(updated_at);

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
CREATE INDEX IF NOT EXISTS idx_cortex_tasks_session ON cortex_tasks(session_id, created_at);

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
CREATE INDEX IF NOT EXISTS idx_cortex_memory_layer ON cortex_memory(layer, created_at);
`

// MaskSecret mascara uma chave de API delegando para store.MaskSecret.
func MaskSecret(raw string) string {
	return store.MaskSecret(raw)
}

// IsMaskedSecret identifica valores vazios ou sentinelas mascaradas delegando para store.IsMaskedSecret.
func IsMaskedSecret(candidate, existing string) bool {
	return store.IsMaskedSecret(candidate, existing)
}

// EnsureCortexTables garante a existência das 4 tabelas cortex_* e migrações retrocompatíveis no SQLite.
func EnsureCortexTables(ctx context.Context, database *sql.DB) error {
	if database == nil {
		return fmt.Errorf("banco SQLite nulo")
	}
	if _, err := database.ExecContext(ctx, cortexTablesDDL); err != nil {
		return fmt.Errorf("erro ao garantir tabelas cortex_*: %w", err)
	}

	migrations := []struct {
		table string
		col   string
		ddl   string
	}{
		{"cortex_config", "autonomy", "ALTER TABLE cortex_config ADD COLUMN autonomy TEXT NOT NULL DEFAULT 'confirmation'"},
		{"cortex_config", "playwright_enabled", "ALTER TABLE cortex_config ADD COLUMN playwright_enabled INTEGER NOT NULL DEFAULT 0"},
		{"cortex_config", "llm_provider", "ALTER TABLE cortex_config ADD COLUMN llm_provider TEXT NOT NULL DEFAULT ''"},
		{"cortex_config", "llm_base_url", "ALTER TABLE cortex_config ADD COLUMN llm_base_url TEXT NOT NULL DEFAULT ''"},
		{"cortex_config", "llm_model", "ALTER TABLE cortex_config ADD COLUMN llm_model TEXT NOT NULL DEFAULT ''"},
		{"cortex_config", "llm_api_key", "ALTER TABLE cortex_config ADD COLUMN llm_api_key TEXT NOT NULL DEFAULT ''"},
		{"cortex_config", "allowed_domains", "ALTER TABLE cortex_config ADD COLUMN allowed_domains TEXT NOT NULL DEFAULT '[]'"},
		{"cortex_config", "blocked_domains", "ALTER TABLE cortex_config ADD COLUMN blocked_domains TEXT NOT NULL DEFAULT '[]'"},
		{"cortex_config", "updated_at", "ALTER TABLE cortex_config ADD COLUMN updated_at TEXT NOT NULL DEFAULT ''"},
		{"cortex_sessions", "domain", "ALTER TABLE cortex_sessions ADD COLUMN domain TEXT NOT NULL DEFAULT ''"},
		{"cortex_sessions", "url", "ALTER TABLE cortex_sessions ADD COLUMN url TEXT NOT NULL DEFAULT ''"},
		{"cortex_sessions", "archived", "ALTER TABLE cortex_sessions ADD COLUMN archived INTEGER NOT NULL DEFAULT 0"},
		{"cortex_sessions", "messages_json", "ALTER TABLE cortex_sessions ADD COLUMN messages_json TEXT NOT NULL DEFAULT '[]'"},
	}

	for _, m := range migrations {
		var count int
		if err := database.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM pragma_table_info('%s') WHERE name = ?", m.table), m.col).Scan(&count); err == nil && count == 0 {
			if _, err := database.ExecContext(ctx, m.ddl); err != nil {
				return fmt.Errorf("erro ao migrar coluna %s.%s: %w", m.table, m.col, err)
			}
		}
	}
	return nil
}

// GetCortexConfig carrega a configuração persistida do Cortex no SQLite (ou retorna padrão seguro).
func GetCortexConfig(ctx context.Context, database *sql.DB) (CortexConfigRecord, error) {
	if database == nil {
		return CortexConfigRecord{}, fmt.Errorf("banco SQLite nulo")
	}

	var rec CortexConfigRecord
	var pwEnabled int
	var allowedJSON, blockedJSON string
	err := database.QueryRowContext(ctx, `
		SELECT id, autonomy, playwright_enabled, llm_provider, llm_base_url, llm_model, llm_api_key, allowed_domains, blocked_domains, updated_at
		FROM cortex_config
		WHERE id = 'default'
	`).Scan(
		&rec.ID,
		&rec.Autonomy,
		&pwEnabled,
		&rec.LLMProvider,
		&rec.LLMBaseURL,
		&rec.LLMModel,
		&rec.LLMAPIKey,
		&allowedJSON,
		&blockedJSON,
		&rec.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return store.DefaultCortexConfig(), nil
	}
	if err != nil {
		return CortexConfigRecord{}, fmt.Errorf("erro ao carregar cortex_config no sqlite: %w", err)
	}

	rec.PlaywrightEnabled = pwEnabled != 0
	if !store.IsValidCortexAutonomy(rec.Autonomy) {
		rec.Autonomy = CortexAutonomyConfirmation
	}
	rec.AllowedDomains = store.DecodeCortexStringSlice(allowedJSON)
	rec.BlockedDomains = store.DecodeCortexStringSlice(blockedJSON)
	return rec, nil
}

// SaveCortexConfig persiste a configuração do Cortex no SQLite, preservando llm_api_key quando omitida ou mascarada.
func SaveCortexConfig(ctx context.Context, database *sql.DB, rec CortexConfigRecord) (CortexConfigRecord, error) {
	if database == nil {
		return CortexConfigRecord{}, fmt.Errorf("banco SQLite nulo")
	}

	existing, err := GetCortexConfig(ctx, database)
	if err != nil {
		return CortexConfigRecord{}, err
	}

	saved, allowedJSON, blockedJSON, err := store.PrepareCortexConfig(rec, existing)
	if err != nil {
		return CortexConfigRecord{}, err
	}

	_, err = database.ExecContext(ctx, `
		INSERT INTO cortex_config (id, autonomy, playwright_enabled, llm_provider, llm_base_url, llm_model, llm_api_key, allowed_domains, blocked_domains, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			autonomy = excluded.autonomy,
			playwright_enabled = excluded.playwright_enabled,
			llm_provider = excluded.llm_provider,
			llm_base_url = excluded.llm_base_url,
			llm_model = excluded.llm_model,
			llm_api_key = excluded.llm_api_key,
			allowed_domains = excluded.allowed_domains,
			blocked_domains = excluded.blocked_domains,
			updated_at = excluded.updated_at
	`, saved.ID, saved.Autonomy, boolToInt(saved.PlaywrightEnabled), saved.LLMProvider, saved.LLMBaseURL, saved.LLMModel, saved.LLMAPIKey, allowedJSON, blockedJSON, saved.UpdatedAt)
	if err != nil {
		return CortexConfigRecord{}, fmt.Errorf("erro ao salvar cortex_config no sqlite: %w", err)
	}
	return saved, nil
}

// SaveCortexSession cria ou atualiza uma sessão de conversa do Cortex no SQLite.
func SaveCortexSession(ctx context.Context, database *sql.DB, rec CortexSessionRecord) (CortexSessionRecord, error) {
	if database == nil {
		return CortexSessionRecord{}, fmt.Errorf("banco SQLite nulo")
	}

	var prevCreated string
	if cleanID := strings.TrimSpace(rec.ID); cleanID != "" && strings.TrimSpace(rec.CreatedAt) == "" {
		_ = database.QueryRowContext(ctx, `SELECT created_at FROM cortex_sessions WHERE id = ?`, cleanID).Scan(&prevCreated)
	}

	saved, msgsJSON, err := store.PrepareCortexSession(rec, prevCreated)
	if err != nil {
		return CortexSessionRecord{}, err
	}

	_, err = database.ExecContext(ctx, `
		INSERT INTO cortex_sessions (id, title, domain, url, archived, messages_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			domain = excluded.domain,
			url = excluded.url,
			archived = excluded.archived,
			messages_json = excluded.messages_json,
			updated_at = excluded.updated_at
	`, saved.ID, saved.Title, saved.Domain, saved.URL, boolToInt(saved.Archived), msgsJSON, saved.CreatedAt, saved.UpdatedAt)
	if err != nil {
		return CortexSessionRecord{}, fmt.Errorf("erro ao salvar cortex_sessions no sqlite: %w", err)
	}
	return saved, nil
}

// GetCortexSession recupera uma sessão específica por ID no SQLite.
func GetCortexSession(ctx context.Context, database *sql.DB, id string) (CortexSessionRecord, error) {
	if database == nil {
		return CortexSessionRecord{}, fmt.Errorf("banco SQLite nulo")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return CortexSessionRecord{}, fmt.Errorf("id da sessão obrigatório")
	}

	var rec CortexSessionRecord
	var archivedInt int
	var msgsJSON string
	err := database.QueryRowContext(ctx, `
		SELECT id, title, domain, url, archived, messages_json, created_at, updated_at
		FROM cortex_sessions
		WHERE id = ?
	`, cleanID).Scan(&rec.ID, &rec.Title, &rec.Domain, &rec.URL, &archivedInt, &msgsJSON, &rec.CreatedAt, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return CortexSessionRecord{}, fmt.Errorf("sessão %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	if err != nil {
		return CortexSessionRecord{}, fmt.Errorf("erro ao ler sessão no sqlite: %w", err)
	}

	rec.Archived = archivedInt != 0
	rec.Messages = store.DecodeCortexMessages(msgsJSON)
	return rec, nil
}

// ListCortexSessions lista as sessões persistidas no SQLite.
func ListCortexSessions(ctx context.Context, database *sql.DB, includeArchived bool) ([]CortexSessionRecord, error) {
	if database == nil {
		return nil, fmt.Errorf("banco SQLite nulo")
	}

	rows, err := database.QueryContext(ctx, `
		SELECT id, title, domain, url, archived, messages_json, created_at, updated_at
		FROM cortex_sessions
		WHERE (? = 1 OR archived = 0)
		ORDER BY created_at ASC, rowid ASC
	`, boolToInt(includeArchived))
	if err != nil {
		return nil, fmt.Errorf("erro ao listar sessões no sqlite: %w", err)
	}
	defer rows.Close()

	out := make([]CortexSessionRecord, 0)
	for rows.Next() {
		var rec CortexSessionRecord
		var archivedInt int
		var msgsJSON string
		if err := rows.Scan(&rec.ID, &rec.Title, &rec.Domain, &rec.URL, &archivedInt, &msgsJSON, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
			return nil, fmt.Errorf("erro ao escanear sessão no sqlite: %w", err)
		}
		rec.Archived = archivedInt != 0
		rec.Messages = store.DecodeCortexMessages(msgsJSON)
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar sessões no sqlite: %w", err)
	}
	return out, nil
}

// RenameCortexSession altera o título de uma sessão existente no SQLite.
func RenameCortexSession(ctx context.Context, database *sql.DB, id, title string) (CortexSessionRecord, error) {
	if database == nil {
		return CortexSessionRecord{}, fmt.Errorf("banco SQLite nulo")
	}
	cleanID := strings.TrimSpace(id)
	cleanTitle := strings.TrimSpace(title)
	if cleanID == "" || cleanTitle == "" {
		return CortexSessionRecord{}, fmt.Errorf("id e title são obrigatórios")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := database.ExecContext(ctx, `
		UPDATE cortex_sessions SET title = ?, updated_at = ? WHERE id = ?
	`, cleanTitle, now, cleanID)
	if err != nil {
		return CortexSessionRecord{}, fmt.Errorf("erro ao renomear sessão no sqlite: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return CortexSessionRecord{}, fmt.Errorf("sessão %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	return GetCortexSession(ctx, database, cleanID)
}

// ArchiveCortexSession marca ou desmarca uma sessão como arquivada no SQLite.
func ArchiveCortexSession(ctx context.Context, database *sql.DB, id string, archived bool) (CortexSessionRecord, error) {
	if database == nil {
		return CortexSessionRecord{}, fmt.Errorf("banco SQLite nulo")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return CortexSessionRecord{}, fmt.Errorf("id da sessão obrigatório")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := database.ExecContext(ctx, `
		UPDATE cortex_sessions SET archived = ?, updated_at = ? WHERE id = ?
	`, boolToInt(archived), now, cleanID)
	if err != nil {
		return CortexSessionRecord{}, fmt.Errorf("erro ao arquivar sessão no sqlite: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return CortexSessionRecord{}, fmt.Errorf("sessão %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	return GetCortexSession(ctx, database, cleanID)
}

// AppendCortexSessionMessages anexa novas mensagens a uma sessão existente no SQLite.
func AppendCortexSessionMessages(ctx context.Context, database *sql.DB, id string, msgs ...CortexMessageRecord) (CortexSessionRecord, error) {
	sess, err := GetCortexSession(ctx, database, id)
	if err != nil {
		return CortexSessionRecord{}, err
	}
	sess.Messages = append(sess.Messages, msgs...)
	sess.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	return SaveCortexSession(ctx, database, sess)
}

// DeleteCortexSession remove uma sessão persistida pelo ID no SQLite.
func DeleteCortexSession(ctx context.Context, database *sql.DB, id string) error {
	if database == nil {
		return fmt.Errorf("banco SQLite nulo")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return fmt.Errorf("id da sessão obrigatório")
	}
	res, err := database.ExecContext(ctx, `DELETE FROM cortex_sessions WHERE id = ?`, cleanID)
	if err != nil {
		return fmt.Errorf("erro ao remover sessão no sqlite: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return fmt.Errorf("sessão %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	return nil
}

// SaveCortexTask cria ou atualiza uma tarefa multi-etapas do Cortex no SQLite.
func SaveCortexTask(ctx context.Context, database *sql.DB, rec CortexTaskRecord) (CortexTaskRecord, error) {
	if database == nil {
		return CortexTaskRecord{}, fmt.Errorf("banco SQLite nulo")
	}

	var prevCreated string
	if cleanID := strings.TrimSpace(rec.ID); cleanID != "" && strings.TrimSpace(rec.CreatedAt) == "" {
		_ = database.QueryRowContext(ctx, `SELECT created_at FROM cortex_tasks WHERE id = ?`, cleanID).Scan(&prevCreated)
	}

	saved, stepsJSON, err := store.PrepareCortexTask(rec, prevCreated)
	if err != nil {
		return CortexTaskRecord{}, err
	}

	_, err = database.ExecContext(ctx, `
		INSERT INTO cortex_tasks (id, session_id, title, status, steps_json, current_step, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			session_id = excluded.session_id,
			title = excluded.title,
			status = excluded.status,
			steps_json = excluded.steps_json,
			current_step = excluded.current_step,
			updated_at = excluded.updated_at
	`, saved.ID, saved.SessionID, saved.Title, saved.Status, stepsJSON, saved.CurrentStep, saved.CreatedAt, saved.UpdatedAt)
	if err != nil {
		return CortexTaskRecord{}, fmt.Errorf("erro ao salvar cortex_tasks no sqlite: %w", err)
	}
	return saved, nil
}

// GetCortexTask recupera uma tarefa do Cortex pelo ID no SQLite.
func GetCortexTask(ctx context.Context, database *sql.DB, id string) (CortexTaskRecord, error) {
	if database == nil {
		return CortexTaskRecord{}, fmt.Errorf("banco SQLite nulo")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return CortexTaskRecord{}, fmt.Errorf("id da tarefa obrigatório")
	}

	var rec CortexTaskRecord
	var stepsJSON string
	err := database.QueryRowContext(ctx, `
		SELECT id, session_id, title, status, steps_json, current_step, created_at, updated_at
		FROM cortex_tasks
		WHERE id = ?
	`, cleanID).Scan(&rec.ID, &rec.SessionID, &rec.Title, &rec.Status, &stepsJSON, &rec.CurrentStep, &rec.CreatedAt, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return CortexTaskRecord{}, fmt.Errorf("tarefa %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	if err != nil {
		return CortexTaskRecord{}, fmt.Errorf("erro ao ler tarefa no sqlite: %w", err)
	}

	rec.Steps = store.DecodeCortexTaskSteps(stepsJSON)
	return rec, nil
}

// ListCortexTasks lista tarefas do Cortex filtradas opcionalmente por session_id no SQLite.
func ListCortexTasks(ctx context.Context, database *sql.DB, sessionID string) ([]CortexTaskRecord, error) {
	if database == nil {
		return nil, fmt.Errorf("banco SQLite nulo")
	}
	cleanSession := strings.TrimSpace(sessionID)

	rows, err := database.QueryContext(ctx, `
		SELECT id, session_id, title, status, steps_json, current_step, created_at, updated_at
		FROM cortex_tasks
		WHERE (? = '' OR session_id = ?)
		ORDER BY created_at ASC, rowid ASC
	`, cleanSession, cleanSession)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar tarefas no sqlite: %w", err)
	}
	defer rows.Close()

	out := make([]CortexTaskRecord, 0)
	for rows.Next() {
		var rec CortexTaskRecord
		var stepsJSON string
		if err := rows.Scan(&rec.ID, &rec.SessionID, &rec.Title, &rec.Status, &stepsJSON, &rec.CurrentStep, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
			return nil, fmt.Errorf("erro ao escanear tarefa no sqlite: %w", err)
		}
		rec.Steps = store.DecodeCortexTaskSteps(stepsJSON)
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar tarefas no sqlite: %w", err)
	}
	return out, nil
}

// DeleteCortexTask remove uma tarefa do Cortex pelo ID no SQLite.
func DeleteCortexTask(ctx context.Context, database *sql.DB, id string) error {
	if database == nil {
		return fmt.Errorf("banco SQLite nulo")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return fmt.Errorf("id da tarefa obrigatório")
	}
	res, err := database.ExecContext(ctx, `DELETE FROM cortex_tasks WHERE id = ?`, cleanID)
	if err != nil {
		return fmt.Errorf("erro ao remover tarefa no sqlite: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return fmt.Errorf("tarefa %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	return nil
}

// SaveCortexMemory persiste ou atualiza uma entrada em uma das 4 camadas de memória do Cortex no SQLite.
func SaveCortexMemory(ctx context.Context, database *sql.DB, rec CortexMemoryRecord) (CortexMemoryRecord, error) {
	if database == nil {
		return CortexMemoryRecord{}, fmt.Errorf("banco SQLite nulo")
	}

	var prevCreated string
	if cleanID := strings.TrimSpace(rec.ID); cleanID != "" && strings.TrimSpace(rec.CreatedAt) == "" {
		_ = database.QueryRowContext(ctx, `SELECT created_at FROM cortex_memory WHERE id = ?`, cleanID).Scan(&prevCreated)
	}

	saved, metaJSON, err := store.PrepareCortexMemory(rec, prevCreated)
	if err != nil {
		return CortexMemoryRecord{}, err
	}

	_, err = database.ExecContext(ctx, `
		INSERT INTO cortex_memory (id, layer, key, content, metadata_json, domain, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			layer = excluded.layer,
			key = excluded.key,
			content = excluded.content,
			metadata_json = excluded.metadata_json,
			domain = excluded.domain,
			updated_at = excluded.updated_at
	`, saved.ID, saved.Layer, saved.Key, saved.Content, metaJSON, saved.Domain, saved.CreatedAt, saved.UpdatedAt)
	if err != nil {
		return CortexMemoryRecord{}, fmt.Errorf("erro ao salvar cortex_memory no sqlite: %w", err)
	}
	return saved, nil
}

// GetCortexMemory recupera uma entrada de memória do Cortex pelo ID no SQLite.
func GetCortexMemory(ctx context.Context, database *sql.DB, id string) (CortexMemoryRecord, error) {
	if database == nil {
		return CortexMemoryRecord{}, fmt.Errorf("banco SQLite nulo")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return CortexMemoryRecord{}, fmt.Errorf("id de memória obrigatório")
	}

	var rec CortexMemoryRecord
	var metaJSON string
	err := database.QueryRowContext(ctx, `
		SELECT id, layer, key, content, metadata_json, domain, created_at, updated_at
		FROM cortex_memory
		WHERE id = ?
	`, cleanID).Scan(&rec.ID, &rec.Layer, &rec.Key, &rec.Content, &metaJSON, &rec.Domain, &rec.CreatedAt, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return CortexMemoryRecord{}, fmt.Errorf("entrada de memória %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	if err != nil {
		return CortexMemoryRecord{}, fmt.Errorf("erro ao ler cortex_memory no sqlite: %w", err)
	}

	rec.Metadata = store.DecodeCortexMemoryMeta(metaJSON)
	return rec, nil
}

// ListCortexMemory lista entradas de memória filtrando opcionalmente por camada e domínio no SQLite.
func ListCortexMemory(ctx context.Context, database *sql.DB, layer, domain string) ([]CortexMemoryRecord, error) {
	if database == nil {
		return nil, fmt.Errorf("banco SQLite nulo")
	}
	cleanLayer := strings.TrimSpace(layer)
	if cleanLayer != "" && !store.IsValidCortexMemoryLayer(cleanLayer) {
		return nil, fmt.Errorf("camada de memória inválida: %q", cleanLayer)
	}
	cleanDomain := strings.TrimSpace(domain)

	rows, err := database.QueryContext(ctx, `
		SELECT id, layer, key, content, metadata_json, domain, created_at, updated_at
		FROM cortex_memory
		WHERE (? = '' OR layer = ?)
		  AND (? = '' OR domain = ?)
		ORDER BY created_at ASC, rowid ASC
	`, cleanLayer, cleanLayer, cleanDomain, cleanDomain)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar cortex_memory no sqlite: %w", err)
	}
	defer rows.Close()

	out := make([]CortexMemoryRecord, 0)
	for rows.Next() {
		var rec CortexMemoryRecord
		var metaJSON string
		if err := rows.Scan(&rec.ID, &rec.Layer, &rec.Key, &rec.Content, &metaJSON, &rec.Domain, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
			return nil, fmt.Errorf("erro ao escanear cortex_memory no sqlite: %w", err)
		}
		rec.Metadata = store.DecodeCortexMemoryMeta(metaJSON)
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar cortex_memory no sqlite: %w", err)
	}
	return out, nil
}

// DeleteCortexMemory remove uma entrada de memória do Cortex pelo ID no SQLite.
func DeleteCortexMemory(ctx context.Context, database *sql.DB, id string) error {
	if database == nil {
		return fmt.Errorf("banco SQLite nulo")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return fmt.Errorf("id de memória obrigatório")
	}
	res, err := database.ExecContext(ctx, `DELETE FROM cortex_memory WHERE id = ?`, cleanID)
	if err != nil {
		return fmt.Errorf("erro ao remover cortex_memory no sqlite: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return fmt.Errorf("entrada de memória %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	return nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
