package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Constantes de autonomia, tarefas e camadas de memória do Cortex (ADR-073).
const (
	CortexAutonomyAssisted     = "assisted"
	CortexAutonomyConfirmation = "confirmation"
	CortexAutonomyAutonomous   = "autonomous"

	CortexTaskPlanning  = "planning"
	CortexTaskRunning   = "running"
	CortexTaskPaused    = "paused"
	CortexTaskCompleted = "completed"
	CortexTaskCancelled = "cancelled"

	CortexMemoryUser        = "user"
	CortexMemoryTask        = "task"
	CortexMemoryContext     = "context"
	CortexMemoryOperational = "operational"
)

// CortexConfigRecord representa a configuração persistida do Cortex e provedor LLM (ADR-073).
// LLMAPIKey possui tag json:"-" para impedir serialização acidental do segredo em respostas HTTP.
type CortexConfigRecord struct {
	ID                string   `json:"id"`
	Autonomy          string   `json:"autonomy"`
	PlaywrightEnabled bool     `json:"playwright_enabled"`
	LLMProvider       string   `json:"llm_provider"`
	LLMBaseURL        string   `json:"llm_base_url"`
	LLMModel          string   `json:"llm_model"`
	LLMAPIKey         string   `json:"-"`
	ClearAPIKey       bool     `json:"-"`
	AllowedDomains    []string `json:"allowed_domains"`
	BlockedDomains    []string `json:"blocked_domains"`
	UpdatedAt         string   `json:"updated_at"`
}

// CortexMessageRecord representa uma mensagem persistida em uma sessão do Cortex.
type CortexMessageRecord struct {
	ID               string `json:"id"`
	Role             string `json:"role"`
	Content          string `json:"content"`
	SanitizedContext string `json:"sanitized_context,omitempty"`
	CreatedAt        string `json:"created_at"`
}

// CortexSessionRecord representa uma sessão de conversa persistida do Cortex.
type CortexSessionRecord struct {
	ID        string                `json:"id"`
	Title     string                `json:"title"`
	Domain    string                `json:"domain"`
	URL       string                `json:"url"`
	Archived  bool                  `json:"archived"`
	Messages  []CortexMessageRecord `json:"messages,omitempty"`
	CreatedAt string                `json:"created_at"`
	UpdatedAt string                `json:"updated_at"`
}

// CortexTaskStepRecord representa uma etapa de uma tarefa multi-etapas do Cortex.
type CortexTaskStepRecord struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	ToolName string `json:"tool_name,omitempty"`
	Result   string `json:"result,omitempty"`
}

// CortexTaskRecord representa uma tarefa multi-etapas persistida do Cortex.
type CortexTaskRecord struct {
	ID          string                 `json:"id"`
	SessionID   string                 `json:"session_id,omitempty"`
	Title       string                 `json:"title"`
	Status      string                 `json:"status"`
	Steps       []CortexTaskStepRecord `json:"steps"`
	CurrentStep int                    `json:"current_step"`
	CreatedAt   string                 `json:"created_at"`
	UpdatedAt   string                 `json:"updated_at"`
}

// CortexMemoryRecord representa uma entrada nas 4 camadas de memória persistida do Cortex.
type CortexMemoryRecord struct {
	ID        string         `json:"id"`
	Layer     string         `json:"layer"`
	Key       string         `json:"key"`
	Content   string         `json:"content"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	Domain    string         `json:"domain,omitempty"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
}

// MaskSecret mascara uma chave de API sem expor o segredo em texto claro.
func MaskSecret(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(trimmed, "sk-") && len(trimmed) >= 10 {
		return "sk-..." + trimmed[len(trimmed)-4:]
	}
	return "••••"
}

// IsMaskedSecret identifica valores vazios ou sentinelas mascaradas para preservar chaves existentes.
func IsMaskedSecret(candidate, existing string) bool {
	trimmed := strings.TrimSpace(candidate)
	if trimmed == "" {
		return true
	}
	if trimmed == "••••" || strings.Contains(trimmed, "••") {
		return true
	}
	if strings.HasPrefix(trimmed, "sk-...") {
		return true
	}
	if existing != "" && trimmed == MaskSecret(existing) {
		return true
	}
	allStars := true
	for _, r := range trimmed {
		if r != '*' {
			allStars = false
			break
		}
	}
	return allStars
}

// NewCortexRecordID gera um identificador único prefixado para registros Cortex.
func NewCortexRecordID(prefix string) string {
	return prefix + "_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
}

// IsValidCortexAutonomy valida se o modo de autonomia é um dos aceitos pelo Cortex.
func IsValidCortexAutonomy(mode string) bool {
	switch mode {
	case CortexAutonomyAssisted, CortexAutonomyConfirmation, CortexAutonomyAutonomous:
		return true
	}
	return false
}

// IsValidCortexTaskStatus valida se o status da tarefa multi-etapas é válido.
func IsValidCortexTaskStatus(status string) bool {
	switch status {
	case CortexTaskPlanning, CortexTaskRunning, CortexTaskPaused, CortexTaskCompleted, CortexTaskCancelled:
		return true
	}
	return false
}

// IsValidCortexMemoryLayer valida se a camada pertence às 4 camadas canônicas do Cortex.
func IsValidCortexMemoryLayer(layer string) bool {
	switch layer {
	case CortexMemoryUser, CortexMemoryTask, CortexMemoryContext, CortexMemoryOperational:
		return true
	}
	return false
}

// DefaultCortexConfig retorna a configuração padrão segura do Cortex.
func DefaultCortexConfig() CortexConfigRecord {
	return CortexConfigRecord{
		ID:             "default",
		Autonomy:       CortexAutonomyConfirmation,
		AllowedDomains: []string{},
		BlockedDomains: []string{},
		UpdatedAt:      time.Now().UTC().Format(time.RFC3339),
	}
}

func normalizeCortexStringList(items []string) []string {
	if len(items) == 0 {
		return []string{}
	}
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		clean := strings.TrimSpace(item)
		if clean == "" || seen[clean] {
			continue
		}
		seen[clean] = true
		out = append(out, clean)
	}
	return out
}

// DecodeCortexStringSlice decodifica uma coluna JSON de strings garantindo slice não nulo.
func DecodeCortexStringSlice(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

// PrepareCortexConfig normaliza campos e resolve preservação/limpeza segura de llm_api_key.
func PrepareCortexConfig(rec, existing CortexConfigRecord) (CortexConfigRecord, string, string, error) {
	id := strings.TrimSpace(rec.ID)
	if id == "" {
		id = "default"
	}
	autonomy := strings.TrimSpace(rec.Autonomy)
	if autonomy == "" {
		autonomy = existing.Autonomy
		if autonomy == "" {
			autonomy = CortexAutonomyConfirmation
		}
	}
	if !IsValidCortexAutonomy(autonomy) {
		return CortexConfigRecord{}, "", "", fmt.Errorf("modo de autonomia inválido: %q", autonomy)
	}

	apiKey := existing.LLMAPIKey
	if rec.ClearAPIKey {
		apiKey = ""
	} else if !IsMaskedSecret(rec.LLMAPIKey, existing.LLMAPIKey) {
		apiKey = strings.TrimSpace(rec.LLMAPIKey)
	}

	allowed := normalizeCortexStringList(rec.AllowedDomains)
	blocked := normalizeCortexStringList(rec.BlockedDomains)
	allowedJSON, _ := json.Marshal(allowed)
	blockedJSON, _ := json.Marshal(blocked)

	updatedAt := strings.TrimSpace(rec.UpdatedAt)
	if updatedAt == "" {
		updatedAt = time.Now().UTC().Format(time.RFC3339)
	}

	saved := CortexConfigRecord{
		ID:                id,
		Autonomy:          autonomy,
		PlaywrightEnabled: rec.PlaywrightEnabled,
		LLMProvider:       strings.TrimSpace(rec.LLMProvider),
		LLMBaseURL:        strings.TrimSpace(rec.LLMBaseURL),
		LLMModel:          strings.TrimSpace(rec.LLMModel),
		LLMAPIKey:         apiKey,
		AllowedDomains:    allowed,
		BlockedDomains:    blocked,
		UpdatedAt:         updatedAt,
	}
	return saved, string(allowedJSON), string(blockedJSON), nil
}

// PrepareCortexSession normaliza os campos de uma sessão Cortex e serializa messages_json.
func PrepareCortexSession(rec CortexSessionRecord, prevCreatedAt string) (CortexSessionRecord, string, error) {
	id := strings.TrimSpace(rec.ID)
	if id == "" {
		id = NewCortexRecordID("sess")
	}
	title := strings.TrimSpace(rec.Title)
	if title == "" {
		title = "Nova Sessão"
	}

	now := time.Now().UTC().Format(time.RFC3339)
	createdAt := strings.TrimSpace(rec.CreatedAt)
	if createdAt == "" {
		if prevCreatedAt != "" {
			createdAt = prevCreatedAt
		} else {
			createdAt = now
		}
	}
	updatedAt := strings.TrimSpace(rec.UpdatedAt)
	if updatedAt == "" {
		updatedAt = now
	}

	msgs := rec.Messages
	if msgs == nil {
		msgs = []CortexMessageRecord{}
	}
	msgsJSON, err := json.Marshal(msgs)
	if err != nil {
		return CortexSessionRecord{}, "", fmt.Errorf("erro ao serializar mensagens da sessão: %w", err)
	}

	saved := CortexSessionRecord{
		ID:        id,
		Title:     title,
		Domain:    strings.TrimSpace(rec.Domain),
		URL:       strings.TrimSpace(rec.URL),
		Archived:  rec.Archived,
		Messages:  msgs,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
	return saved, string(msgsJSON), nil
}

// DecodeCortexMessages decodifica messages_json garantindo slice não nulo.
func DecodeCortexMessages(raw string) []CortexMessageRecord {
	var msgs []CortexMessageRecord
	if err := json.Unmarshal([]byte(raw), &msgs); err != nil || msgs == nil {
		return []CortexMessageRecord{}
	}
	return msgs
}

// PrepareCortexTask valida, normaliza e serializa steps_json de uma tarefa Cortex.
func PrepareCortexTask(rec CortexTaskRecord, prevCreatedAt string) (CortexTaskRecord, string, error) {
	title := strings.TrimSpace(rec.Title)
	if title == "" {
		return CortexTaskRecord{}, "", fmt.Errorf("title da tarefa obrigatório")
	}
	status := strings.TrimSpace(rec.Status)
	if status == "" {
		status = CortexTaskPlanning
	}
	if !IsValidCortexTaskStatus(status) {
		return CortexTaskRecord{}, "", fmt.Errorf("status de tarefa inválido: %q", status)
	}

	id := strings.TrimSpace(rec.ID)
	if id == "" {
		id = NewCortexRecordID("task")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	createdAt := strings.TrimSpace(rec.CreatedAt)
	if createdAt == "" {
		if prevCreatedAt != "" {
			createdAt = prevCreatedAt
		} else {
			createdAt = now
		}
	}
	updatedAt := strings.TrimSpace(rec.UpdatedAt)
	if updatedAt == "" {
		updatedAt = now
	}

	steps := make([]CortexTaskStepRecord, len(rec.Steps))
	for i, st := range rec.Steps {
		if strings.TrimSpace(st.ID) == "" {
			st.ID = NewCortexRecordID("step")
		}
		if strings.TrimSpace(st.Status) == "" {
			st.Status = "pending"
		}
		steps[i] = st
	}
	stepsJSON, err := json.Marshal(steps)
	if err != nil {
		return CortexTaskRecord{}, "", fmt.Errorf("erro ao serializar etapas da tarefa: %w", err)
	}

	saved := CortexTaskRecord{
		ID:          id,
		SessionID:   strings.TrimSpace(rec.SessionID),
		Title:       title,
		Status:      status,
		Steps:       steps,
		CurrentStep: rec.CurrentStep,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
	}
	return saved, string(stepsJSON), nil
}

// DecodeCortexTaskSteps decodifica steps_json garantindo slice não nulo.
func DecodeCortexTaskSteps(raw string) []CortexTaskStepRecord {
	var steps []CortexTaskStepRecord
	if err := json.Unmarshal([]byte(raw), &steps); err != nil || steps == nil {
		return []CortexTaskStepRecord{}
	}
	return steps
}

// PrepareCortexMemory valida e normaliza uma entrada de memória do Cortex.
func PrepareCortexMemory(rec CortexMemoryRecord, prevCreatedAt string) (CortexMemoryRecord, string, error) {
	layer := strings.TrimSpace(rec.Layer)
	if !IsValidCortexMemoryLayer(layer) {
		return CortexMemoryRecord{}, "", fmt.Errorf("camada de memória inválida: %q", layer)
	}
	key := strings.TrimSpace(rec.Key)
	if strings.TrimSpace(rec.Content) == "" && key == "" {
		return CortexMemoryRecord{}, "", fmt.Errorf("campos 'key' ou 'content' são obrigatórios")
	}

	id := strings.TrimSpace(rec.ID)
	if id == "" {
		id = NewCortexRecordID("mem")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	createdAt := strings.TrimSpace(rec.CreatedAt)
	if createdAt == "" {
		if prevCreatedAt != "" {
			createdAt = prevCreatedAt
		} else {
			createdAt = now
		}
	}
	updatedAt := strings.TrimSpace(rec.UpdatedAt)
	if updatedAt == "" {
		updatedAt = now
	}

	meta := rec.Metadata
	if meta == nil {
		meta = map[string]any{}
	}
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return CortexMemoryRecord{}, "", fmt.Errorf("erro ao serializar metadata de memória: %w", err)
	}

	saved := CortexMemoryRecord{
		ID:        id,
		Layer:     layer,
		Key:       key,
		Content:   rec.Content,
		Metadata:  rec.Metadata,
		Domain:    strings.TrimSpace(rec.Domain),
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
	return saved, string(metaJSON), nil
}

// DecodeCortexMemoryMeta decodifica metadata_json retornando nil quando vazio.
func DecodeCortexMemoryMeta(raw string) map[string]any {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "{}" {
		return nil
	}
	var meta map[string]any
	if err := json.Unmarshal([]byte(trimmed), &meta); err != nil || len(meta) == 0 {
		return nil
	}
	return meta
}

// GetCortexConfig carrega a configuração persistida do Cortex no PostgreSQL (ou retorna padrão seguro).
func (s *PostgresStore) GetCortexConfig(ctx context.Context) (CortexConfigRecord, error) {
	if s == nil || s.db == nil {
		return CortexConfigRecord{}, fmt.Errorf("PostgresStore não inicializado")
	}

	var rec CortexConfigRecord
	var allowedJSON, blockedJSON string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, autonomy, playwright_enabled, llm_provider, llm_base_url, llm_model, llm_api_key, allowed_domains, blocked_domains, updated_at
		FROM cortex_config
		WHERE id = 'default'
	`).Scan(
		&rec.ID,
		&rec.Autonomy,
		&rec.PlaywrightEnabled,
		&rec.LLMProvider,
		&rec.LLMBaseURL,
		&rec.LLMModel,
		&rec.LLMAPIKey,
		&allowedJSON,
		&blockedJSON,
		&rec.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultCortexConfig(), nil
	}
	if err != nil {
		return CortexConfigRecord{}, fmt.Errorf("erro ao carregar cortex_config no postgres: %w", err)
	}

	if !IsValidCortexAutonomy(rec.Autonomy) {
		rec.Autonomy = CortexAutonomyConfirmation
	}
	rec.AllowedDomains = DecodeCortexStringSlice(allowedJSON)
	rec.BlockedDomains = DecodeCortexStringSlice(blockedJSON)
	return rec, nil
}

// SaveCortexConfig persiste a configuração do Cortex no PostgreSQL preservando llm_api_key quando omitida ou mascarada.
func (s *PostgresStore) SaveCortexConfig(ctx context.Context, rec CortexConfigRecord) (CortexConfigRecord, error) {
	if s == nil || s.db == nil {
		return CortexConfigRecord{}, fmt.Errorf("PostgresStore não inicializado")
	}

	existing, err := s.GetCortexConfig(ctx)
	if err != nil {
		return CortexConfigRecord{}, err
	}

	saved, allowedJSON, blockedJSON, err := PrepareCortexConfig(rec, existing)
	if err != nil {
		return CortexConfigRecord{}, err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO cortex_config (id, autonomy, playwright_enabled, llm_provider, llm_base_url, llm_model, llm_api_key, allowed_domains, blocked_domains, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (id) DO UPDATE SET
			autonomy = EXCLUDED.autonomy,
			playwright_enabled = EXCLUDED.playwright_enabled,
			llm_provider = EXCLUDED.llm_provider,
			llm_base_url = EXCLUDED.llm_base_url,
			llm_model = EXCLUDED.llm_model,
			llm_api_key = EXCLUDED.llm_api_key,
			allowed_domains = EXCLUDED.allowed_domains,
			blocked_domains = EXCLUDED.blocked_domains,
			updated_at = EXCLUDED.updated_at
	`, saved.ID, saved.Autonomy, saved.PlaywrightEnabled, saved.LLMProvider, saved.LLMBaseURL, saved.LLMModel, saved.LLMAPIKey, allowedJSON, blockedJSON, saved.UpdatedAt)
	if err != nil {
		return CortexConfigRecord{}, fmt.Errorf("erro ao salvar cortex_config no postgres: %w", err)
	}
	return saved, nil
}

// SaveCortexSession cria ou atualiza uma sessão de conversa do Cortex no PostgreSQL.
func (s *PostgresStore) SaveCortexSession(ctx context.Context, rec CortexSessionRecord) (CortexSessionRecord, error) {
	if s == nil || s.db == nil {
		return CortexSessionRecord{}, fmt.Errorf("PostgresStore não inicializado")
	}

	var prevCreated string
	if cleanID := strings.TrimSpace(rec.ID); cleanID != "" && strings.TrimSpace(rec.CreatedAt) == "" {
		_ = s.db.QueryRowContext(ctx, `SELECT created_at FROM cortex_sessions WHERE id = $1`, cleanID).Scan(&prevCreated)
	}

	saved, msgsJSON, err := PrepareCortexSession(rec, prevCreated)
	if err != nil {
		return CortexSessionRecord{}, err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO cortex_sessions (id, title, domain, url, archived, messages_json, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			domain = EXCLUDED.domain,
			url = EXCLUDED.url,
			archived = EXCLUDED.archived,
			messages_json = EXCLUDED.messages_json,
			updated_at = EXCLUDED.updated_at
	`, saved.ID, saved.Title, saved.Domain, saved.URL, saved.Archived, msgsJSON, saved.CreatedAt, saved.UpdatedAt)
	if err != nil {
		return CortexSessionRecord{}, fmt.Errorf("erro ao salvar cortex_sessions no postgres: %w", err)
	}
	return saved, nil
}

// GetCortexSession recupera uma sessão específica por ID no PostgreSQL.
func (s *PostgresStore) GetCortexSession(ctx context.Context, id string) (CortexSessionRecord, error) {
	if s == nil || s.db == nil {
		return CortexSessionRecord{}, fmt.Errorf("PostgresStore não inicializado")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return CortexSessionRecord{}, fmt.Errorf("id da sessão obrigatório")
	}

	var rec CortexSessionRecord
	var msgsJSON string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, title, domain, url, archived, messages_json, created_at, updated_at
		FROM cortex_sessions
		WHERE id = $1
	`, cleanID).Scan(&rec.ID, &rec.Title, &rec.Domain, &rec.URL, &rec.Archived, &msgsJSON, &rec.CreatedAt, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return CortexSessionRecord{}, fmt.Errorf("sessão %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	if err != nil {
		return CortexSessionRecord{}, fmt.Errorf("erro ao ler sessão no postgres: %w", err)
	}

	rec.Messages = DecodeCortexMessages(msgsJSON)
	return rec, nil
}

// ListCortexSessions lista as sessões persistidas no PostgreSQL.
func (s *PostgresStore) ListCortexSessions(ctx context.Context, includeArchived bool) ([]CortexSessionRecord, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("PostgresStore não inicializado")
	}

	query := `
		SELECT id, title, domain, url, archived, messages_json, created_at, updated_at
		FROM cortex_sessions
		ORDER BY created_at ASC, id ASC
	`
	if !includeArchived {
		query = `
			SELECT id, title, domain, url, archived, messages_json, created_at, updated_at
			FROM cortex_sessions
			WHERE archived = false
			ORDER BY created_at ASC, id ASC
		`
	}

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar sessões no postgres: %w", err)
	}
	defer rows.Close()

	out := make([]CortexSessionRecord, 0)
	for rows.Next() {
		var rec CortexSessionRecord
		var msgsJSON string
		if err := rows.Scan(&rec.ID, &rec.Title, &rec.Domain, &rec.URL, &rec.Archived, &msgsJSON, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
			return nil, fmt.Errorf("erro ao escanear sessão no postgres: %w", err)
		}
		rec.Messages = DecodeCortexMessages(msgsJSON)
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar sessões no postgres: %w", err)
	}
	return out, nil
}

// RenameCortexSession altera o título de uma sessão existente no PostgreSQL.
func (s *PostgresStore) RenameCortexSession(ctx context.Context, id, title string) (CortexSessionRecord, error) {
	if s == nil || s.db == nil {
		return CortexSessionRecord{}, fmt.Errorf("PostgresStore não inicializado")
	}
	cleanID := strings.TrimSpace(id)
	cleanTitle := strings.TrimSpace(title)
	if cleanID == "" || cleanTitle == "" {
		return CortexSessionRecord{}, fmt.Errorf("id e title são obrigatórios")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx, `
		UPDATE cortex_sessions SET title = $1, updated_at = $2 WHERE id = $3
	`, cleanTitle, now, cleanID)
	if err != nil {
		return CortexSessionRecord{}, fmt.Errorf("erro ao renomear sessão no postgres: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return CortexSessionRecord{}, fmt.Errorf("sessão %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	return s.GetCortexSession(ctx, cleanID)
}

// ArchiveCortexSession marca ou desmarca uma sessão como arquivada no PostgreSQL.
func (s *PostgresStore) ArchiveCortexSession(ctx context.Context, id string, archived bool) (CortexSessionRecord, error) {
	if s == nil || s.db == nil {
		return CortexSessionRecord{}, fmt.Errorf("PostgresStore não inicializado")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return CortexSessionRecord{}, fmt.Errorf("id da sessão obrigatório")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx, `
		UPDATE cortex_sessions SET archived = $1, updated_at = $2 WHERE id = $3
	`, archived, now, cleanID)
	if err != nil {
		return CortexSessionRecord{}, fmt.Errorf("erro ao arquivar sessão no postgres: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return CortexSessionRecord{}, fmt.Errorf("sessão %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	return s.GetCortexSession(ctx, cleanID)
}

// AppendCortexSessionMessages anexa novas mensagens a uma sessão existente no PostgreSQL.
func (s *PostgresStore) AppendCortexSessionMessages(ctx context.Context, id string, msgs ...CortexMessageRecord) (CortexSessionRecord, error) {
	sess, err := s.GetCortexSession(ctx, id)
	if err != nil {
		return CortexSessionRecord{}, err
	}
	sess.Messages = append(sess.Messages, msgs...)
	sess.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	return s.SaveCortexSession(ctx, sess)
}

// DeleteCortexSession remove uma sessão persistida pelo ID no PostgreSQL.
func (s *PostgresStore) DeleteCortexSession(ctx context.Context, id string) error {
	if s == nil || s.db == nil {
		return fmt.Errorf("PostgresStore não inicializado")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return fmt.Errorf("id da sessão obrigatório")
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM cortex_sessions WHERE id = $1`, cleanID)
	if err != nil {
		return fmt.Errorf("erro ao remover sessão no postgres: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return fmt.Errorf("sessão %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	return nil
}

// SaveCortexTask cria ou atualiza uma tarefa multi-etapas do Cortex no PostgreSQL.
func (s *PostgresStore) SaveCortexTask(ctx context.Context, rec CortexTaskRecord) (CortexTaskRecord, error) {
	if s == nil || s.db == nil {
		return CortexTaskRecord{}, fmt.Errorf("PostgresStore não inicializado")
	}

	var prevCreated string
	if cleanID := strings.TrimSpace(rec.ID); cleanID != "" && strings.TrimSpace(rec.CreatedAt) == "" {
		_ = s.db.QueryRowContext(ctx, `SELECT created_at FROM cortex_tasks WHERE id = $1`, cleanID).Scan(&prevCreated)
	}

	saved, stepsJSON, err := PrepareCortexTask(rec, prevCreated)
	if err != nil {
		return CortexTaskRecord{}, err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO cortex_tasks (id, session_id, title, status, steps_json, current_step, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE SET
			session_id = EXCLUDED.session_id,
			title = EXCLUDED.title,
			status = EXCLUDED.status,
			steps_json = EXCLUDED.steps_json,
			current_step = EXCLUDED.current_step,
			updated_at = EXCLUDED.updated_at
	`, saved.ID, saved.SessionID, saved.Title, saved.Status, stepsJSON, saved.CurrentStep, saved.CreatedAt, saved.UpdatedAt)
	if err != nil {
		return CortexTaskRecord{}, fmt.Errorf("erro ao salvar cortex_tasks no postgres: %w", err)
	}
	return saved, nil
}

// GetCortexTask recupera uma tarefa do Cortex pelo ID no PostgreSQL.
func (s *PostgresStore) GetCortexTask(ctx context.Context, id string) (CortexTaskRecord, error) {
	if s == nil || s.db == nil {
		return CortexTaskRecord{}, fmt.Errorf("PostgresStore não inicializado")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return CortexTaskRecord{}, fmt.Errorf("id da tarefa obrigatório")
	}

	var rec CortexTaskRecord
	var stepsJSON string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, session_id, title, status, steps_json, current_step, created_at, updated_at
		FROM cortex_tasks
		WHERE id = $1
	`, cleanID).Scan(&rec.ID, &rec.SessionID, &rec.Title, &rec.Status, &stepsJSON, &rec.CurrentStep, &rec.CreatedAt, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return CortexTaskRecord{}, fmt.Errorf("tarefa %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	if err != nil {
		return CortexTaskRecord{}, fmt.Errorf("erro ao ler tarefa no postgres: %w", err)
	}

	rec.Steps = DecodeCortexTaskSteps(stepsJSON)
	return rec, nil
}

// ListCortexTasks lista tarefas do Cortex filtradas opcionalmente por session_id no PostgreSQL.
func (s *PostgresStore) ListCortexTasks(ctx context.Context, sessionID string) ([]CortexTaskRecord, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("PostgresStore não inicializado")
	}
	cleanSession := strings.TrimSpace(sessionID)

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, session_id, title, status, steps_json, current_step, created_at, updated_at
		FROM cortex_tasks
		WHERE ($1 = '' OR session_id = $1)
		ORDER BY created_at ASC, id ASC
	`, cleanSession)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar tarefas no postgres: %w", err)
	}
	defer rows.Close()

	out := make([]CortexTaskRecord, 0)
	for rows.Next() {
		var rec CortexTaskRecord
		var stepsJSON string
		if err := rows.Scan(&rec.ID, &rec.SessionID, &rec.Title, &rec.Status, &stepsJSON, &rec.CurrentStep, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
			return nil, fmt.Errorf("erro ao escanear tarefa no postgres: %w", err)
		}
		rec.Steps = DecodeCortexTaskSteps(stepsJSON)
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar tarefas no postgres: %w", err)
	}
	return out, nil
}

// DeleteCortexTask remove uma tarefa do Cortex pelo ID no PostgreSQL.
func (s *PostgresStore) DeleteCortexTask(ctx context.Context, id string) error {
	if s == nil || s.db == nil {
		return fmt.Errorf("PostgresStore não inicializado")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return fmt.Errorf("id da tarefa obrigatório")
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM cortex_tasks WHERE id = $1`, cleanID)
	if err != nil {
		return fmt.Errorf("erro ao remover tarefa no postgres: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return fmt.Errorf("tarefa %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	return nil
}

// SaveCortexMemory persiste ou atualiza uma entrada nas 4 camadas de memória do Cortex no PostgreSQL.
func (s *PostgresStore) SaveCortexMemory(ctx context.Context, rec CortexMemoryRecord) (CortexMemoryRecord, error) {
	if s == nil || s.db == nil {
		return CortexMemoryRecord{}, fmt.Errorf("PostgresStore não inicializado")
	}

	var prevCreated string
	if cleanID := strings.TrimSpace(rec.ID); cleanID != "" && strings.TrimSpace(rec.CreatedAt) == "" {
		_ = s.db.QueryRowContext(ctx, `SELECT created_at FROM cortex_memory WHERE id = $1`, cleanID).Scan(&prevCreated)
	}

	saved, metaJSON, err := PrepareCortexMemory(rec, prevCreated)
	if err != nil {
		return CortexMemoryRecord{}, err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO cortex_memory (id, layer, key, content, metadata_json, domain, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE SET
			layer = EXCLUDED.layer,
			key = EXCLUDED.key,
			content = EXCLUDED.content,
			metadata_json = EXCLUDED.metadata_json,
			domain = EXCLUDED.domain,
			updated_at = EXCLUDED.updated_at
	`, saved.ID, saved.Layer, saved.Key, saved.Content, metaJSON, saved.Domain, saved.CreatedAt, saved.UpdatedAt)
	if err != nil {
		return CortexMemoryRecord{}, fmt.Errorf("erro ao salvar cortex_memory no postgres: %w", err)
	}
	return saved, nil
}

// GetCortexMemory recupera uma entrada de memória do Cortex pelo ID no PostgreSQL.
func (s *PostgresStore) GetCortexMemory(ctx context.Context, id string) (CortexMemoryRecord, error) {
	if s == nil || s.db == nil {
		return CortexMemoryRecord{}, fmt.Errorf("PostgresStore não inicializado")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return CortexMemoryRecord{}, fmt.Errorf("id de memória obrigatório")
	}

	var rec CortexMemoryRecord
	var metaJSON string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, layer, key, content, metadata_json, domain, created_at, updated_at
		FROM cortex_memory
		WHERE id = $1
	`, cleanID).Scan(&rec.ID, &rec.Layer, &rec.Key, &rec.Content, &metaJSON, &rec.Domain, &rec.CreatedAt, &rec.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return CortexMemoryRecord{}, fmt.Errorf("entrada de memória %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	if err != nil {
		return CortexMemoryRecord{}, fmt.Errorf("erro ao ler cortex_memory no postgres: %w", err)
	}

	rec.Metadata = DecodeCortexMemoryMeta(metaJSON)
	return rec, nil
}

// ListCortexMemory lista entradas de memória filtrando opcionalmente por camada e domínio no PostgreSQL.
func (s *PostgresStore) ListCortexMemory(ctx context.Context, layer, domain string) ([]CortexMemoryRecord, error) {
	if s == nil || s.db == nil {
		return nil, fmt.Errorf("PostgresStore não inicializado")
	}
	cleanLayer := strings.TrimSpace(layer)
	if cleanLayer != "" && !IsValidCortexMemoryLayer(cleanLayer) {
		return nil, fmt.Errorf("camada de memória inválida: %q", cleanLayer)
	}
	cleanDomain := strings.TrimSpace(domain)

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, layer, key, content, metadata_json, domain, created_at, updated_at
		FROM cortex_memory
		WHERE ($1 = '' OR layer = $1)
		  AND ($2 = '' OR domain = $2)
		ORDER BY created_at ASC, id ASC
	`, cleanLayer, cleanDomain)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar cortex_memory no postgres: %w", err)
	}
	defer rows.Close()

	out := make([]CortexMemoryRecord, 0)
	for rows.Next() {
		var rec CortexMemoryRecord
		var metaJSON string
		if err := rows.Scan(&rec.ID, &rec.Layer, &rec.Key, &rec.Content, &metaJSON, &rec.Domain, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
			return nil, fmt.Errorf("erro ao escanear cortex_memory no postgres: %w", err)
		}
		rec.Metadata = DecodeCortexMemoryMeta(metaJSON)
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("erro ao iterar cortex_memory no postgres: %w", err)
	}
	return out, nil
}

// DeleteCortexMemory remove uma entrada de memória do Cortex pelo ID no PostgreSQL.
func (s *PostgresStore) DeleteCortexMemory(ctx context.Context, id string) error {
	if s == nil || s.db == nil {
		return fmt.Errorf("PostgresStore não inicializado")
	}
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return fmt.Errorf("id de memória obrigatório")
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM cortex_memory WHERE id = $1`, cleanID)
	if err != nil {
		return fmt.Errorf("erro ao remover cortex_memory no postgres: %w", err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return fmt.Errorf("entrada de memória %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}
	return nil
}
