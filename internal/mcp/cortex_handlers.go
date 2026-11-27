package mcp

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/FelipeMiiller/my-memory/internal/db"
	"github.com/FelipeMiiller/my-memory/internal/store"
)

// Constantes de status de tarefa multi-etapas do Cortex.
const (
	TaskStatusPlanning  = store.CortexTaskPlanning
	TaskStatusRunning   = store.CortexTaskRunning
	TaskStatusPaused    = store.CortexTaskPaused
	TaskStatusCompleted = store.CortexTaskCompleted
	TaskStatusCancelled = store.CortexTaskCancelled
)

// Constantes de camadas de memória do Cortex.
const (
	MemoryLayerUser        = store.CortexMemoryUser
	MemoryLayerTask        = store.CortexMemoryTask
	MemoryLayerContext     = store.CortexMemoryContext
	MemoryLayerOperational = store.CortexMemoryOperational
)

// Constantes de modo de autonomia do Cortex.
const (
	AutonomyAssisted     = store.CortexAutonomyAssisted
	AutonomyConfirmation = store.CortexAutonomyConfirmation
	AutonomyAutonomous   = store.CortexAutonomyAutonomous
)

// CortexMessage representa uma mensagem trocada em uma sessão do Cortex.
type CortexMessage = store.CortexMessageRecord

// CortexSession representa uma sessão de conversa do Cortex.
type CortexSession struct {
	ID        string          `json:"id"`
	Title     string          `json:"title"`
	Domain    string          `json:"domain"`
	URL       string          `json:"url"`
	Archived  bool            `json:"archived"`
	Messages  []CortexMessage `json:"messages,omitempty"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

// CortexTaskStep representa uma etapa individual de uma tarefa multi-etapas.
type CortexTaskStep = store.CortexTaskStepRecord

// CortexTask representa uma tarefa multi-etapas orquestrada pelo Cortex.
type CortexTask struct {
	ID          string           `json:"id"`
	SessionID   string           `json:"session_id,omitempty"`
	Title       string           `json:"title"`
	Status      string           `json:"status"`
	Steps       []CortexTaskStep `json:"steps"`
	CurrentStep int              `json:"current_step"`
	CreatedAt   string           `json:"created_at"`
	UpdatedAt   string           `json:"updated_at"`
}

// CortexMemoryEntry representa um item de memória persistido em uma das 4 camadas.
type CortexMemoryEntry struct {
	ID        string         `json:"id"`
	Layer     string         `json:"layer"`
	Key       string         `json:"key"`
	Content   string         `json:"content"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	Domain    string         `json:"domain,omitempty"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
}

// CortexSkill representa uma skill descoberta no catálogo (skills/).
type CortexSkill struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Domains     []string `json:"domains"`
	Description string   `json:"description"`
	Enabled     bool     `json:"enabled"`
	Path        string   `json:"path"`
}

// CortexConfig representa as configurações operacionais do agente Cortex expostas via HTTP.
// Segredos nunca são retornados em texto claro: apenas llm_api_key_masked e has_api_key.
type CortexConfig struct {
	Autonomy          string   `json:"autonomy"`
	AutonomyMode      string   `json:"autonomy_mode"`
	PlaywrightEnabled bool     `json:"playwright_enabled"`
	Model             string   `json:"model,omitempty"`
	LLMProvider       string   `json:"llm_provider"`
	LLMBaseURL        string   `json:"llm_base_url"`
	LLMModel          string   `json:"llm_model"`
	LLMAPIKeyMasked   string   `json:"llm_api_key_masked,omitempty"`
	HasAPIKey         bool     `json:"has_api_key"`
	AllowedDomains    []string `json:"allowed_domains"`
	BlockedDomains    []string `json:"blocked_domains"`
	UpdatedAt         string   `json:"updated_at"`
}

// CortexState armazena o estado em memória de fallback dos endpoints /api/cortex/*.
type CortexState struct {
	mu       sync.RWMutex
	sessions map[string]*CortexSession
	tasks    map[string]*CortexTask
	memory   map[string]*CortexMemoryEntry
	noteTags map[string][]string
	config   store.CortexConfigRecord
	sidecar  *PlaywrightSidecar
}

// NewCortexState inicializa um CortexState com configuração padrão segura (ADR-050).
func NewCortexState() *CortexState {
	return &CortexState{
		sessions: make(map[string]*CortexSession),
		tasks:    make(map[string]*CortexTask),
		memory:   make(map[string]*CortexMemoryEntry),
		noteTags: make(map[string][]string),
		config:   store.DefaultCortexConfig(),
		sidecar:  NewPlaywrightSidecar(PlaywrightConfig{Enabled: false, Headless: true}),
	}
}

func newCortexID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}

func isValidMemoryLayer(layer string) bool {
	return store.IsValidCortexMemoryLayer(layer)
}

func isValidAutonomy(mode string) bool {
	return store.IsValidCortexAutonomy(mode)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSONBody(w http.ResponseWriter, r *http.Request, dst any) error {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil
	}
	return json.Unmarshal(body, dst)
}

func sessionFromRecord(rec store.CortexSessionRecord) CortexSession {
	msgs := make([]CortexMessage, len(rec.Messages))
	copy(msgs, rec.Messages)
	return CortexSession{
		ID:        rec.ID,
		Title:     rec.Title,
		Domain:    rec.Domain,
		URL:       rec.URL,
		Archived:  rec.Archived,
		Messages:  msgs,
		CreatedAt: rec.CreatedAt,
		UpdatedAt: rec.UpdatedAt,
	}
}

func recordFromSession(s CortexSession) store.CortexSessionRecord {
	msgs := make([]store.CortexMessageRecord, len(s.Messages))
	copy(msgs, s.Messages)
	return store.CortexSessionRecord{
		ID:        s.ID,
		Title:     s.Title,
		Domain:    s.Domain,
		URL:       s.URL,
		Archived:  s.Archived,
		Messages:  msgs,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}

func taskFromRecord(rec store.CortexTaskRecord) CortexTask {
	steps := make([]CortexTaskStep, len(rec.Steps))
	copy(steps, rec.Steps)
	return CortexTask{
		ID:          rec.ID,
		SessionID:   rec.SessionID,
		Title:       rec.Title,
		Status:      rec.Status,
		Steps:       steps,
		CurrentStep: rec.CurrentStep,
		CreatedAt:   rec.CreatedAt,
		UpdatedAt:   rec.UpdatedAt,
	}
}

func recordFromTask(t CortexTask) store.CortexTaskRecord {
	steps := make([]store.CortexTaskStepRecord, len(t.Steps))
	copy(steps, t.Steps)
	return store.CortexTaskRecord{
		ID:          t.ID,
		SessionID:   t.SessionID,
		Title:       t.Title,
		Status:      t.Status,
		Steps:       steps,
		CurrentStep: t.CurrentStep,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

func memoryFromRecord(rec store.CortexMemoryRecord) CortexMemoryEntry {
	return CortexMemoryEntry{
		ID:        rec.ID,
		Layer:     rec.Layer,
		Key:       rec.Key,
		Content:   rec.Content,
		Metadata:  rec.Metadata,
		Domain:    rec.Domain,
		CreatedAt: rec.CreatedAt,
		UpdatedAt: rec.UpdatedAt,
	}
}

func recordFromMemory(m CortexMemoryEntry) store.CortexMemoryRecord {
	return store.CortexMemoryRecord{
		ID:        m.ID,
		Layer:     m.Layer,
		Key:       m.Key,
		Content:   m.Content,
		Metadata:  m.Metadata,
		Domain:    m.Domain,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func configViewFromRecord(rec store.CortexConfigRecord) CortexConfig {
	allowed := append([]string(nil), rec.AllowedDomains...)
	if allowed == nil {
		allowed = []string{}
	}
	blocked := append([]string(nil), rec.BlockedDomains...)
	if blocked == nil {
		blocked = []string{}
	}
	autonomy := rec.Autonomy
	if !isValidAutonomy(autonomy) {
		autonomy = AutonomyConfirmation
	}
	return CortexConfig{
		Autonomy:          autonomy,
		AutonomyMode:      autonomy,
		PlaywrightEnabled: rec.PlaywrightEnabled,
		Model:             rec.LLMModel,
		LLMProvider:       rec.LLMProvider,
		LLMBaseURL:        rec.LLMBaseURL,
		LLMModel:          rec.LLMModel,
		LLMAPIKeyMasked:   store.MaskSecret(rec.LLMAPIKey),
		HasAPIKey:         strings.TrimSpace(rec.LLMAPIKey) != "",
		AllowedDomains:    allowed,
		BlockedDomains:    blocked,
		UpdatedAt:         rec.UpdatedAt,
	}
}

func (h *HTTPServer) loadCortexConfigRecord(ctx context.Context) (store.CortexConfigRecord, error) {
	sq, pg := h.cortexBackends()
	if pg != nil {
		return pg.GetCortexConfig(ctx)
	}
	if sq != nil {
		return db.GetCortexConfig(ctx, sq)
	}
	h.cortex.mu.RLock()
	cfg := h.cortex.config
	h.cortex.mu.RUnlock()
	if cfg.AllowedDomains == nil {
		cfg.AllowedDomains = []string{}
	}
	if cfg.BlockedDomains == nil {
		cfg.BlockedDomains = []string{}
	}
	return cfg, nil
}

func (h *HTTPServer) saveCortexConfigRecord(ctx context.Context, rec store.CortexConfigRecord) (store.CortexConfigRecord, error) {
	sq, pg := h.cortexBackends()
	var saved store.CortexConfigRecord
	var err error
	switch {
	case pg != nil:
		saved, err = pg.SaveCortexConfig(ctx, rec)
	case sq != nil:
		saved, err = db.SaveCortexConfig(ctx, sq, rec)
	default:
		h.cortex.mu.Lock()
		prepared, _, _, prepErr := store.PrepareCortexConfig(rec, h.cortex.config)
		if prepErr != nil {
			h.cortex.mu.Unlock()
			return store.CortexConfigRecord{}, prepErr
		}
		h.cortex.config = prepared
		saved = prepared
		h.cortex.mu.Unlock()
	}
	if err != nil {
		return store.CortexConfigRecord{}, err
	}

	h.cortex.mu.Lock()
	h.cortex.sidecar = NewPlaywrightSidecar(PlaywrightConfig{
		Enabled:  saved.PlaywrightEnabled,
		Headless: true,
	})
	h.cortex.mu.Unlock()
	return saved, nil
}

func (h *HTTPServer) listCortexSessionsStore(ctx context.Context, includeArchived bool) ([]CortexSession, error) {
	sq, pg := h.cortexBackends()
	switch {
	case pg != nil:
		recs, err := pg.ListCortexSessions(ctx, includeArchived)
		if err != nil {
			return nil, err
		}
		out := make([]CortexSession, 0, len(recs))
		for _, r := range recs {
			out = append(out, sessionFromRecord(r))
		}
		return out, nil
	case sq != nil:
		recs, err := db.ListCortexSessions(ctx, sq, includeArchived)
		if err != nil {
			return nil, err
		}
		out := make([]CortexSession, 0, len(recs))
		for _, r := range recs {
			out = append(out, sessionFromRecord(r))
		}
		return out, nil
	default:
		h.cortex.mu.RLock()
		list := make([]CortexSession, 0, len(h.cortex.sessions))
		for _, s := range h.cortex.sessions {
			if !includeArchived && s.Archived {
				continue
			}
			cp := *s
			cp.Messages = append([]CortexMessage(nil), s.Messages...)
			list = append(list, cp)
		}
		h.cortex.mu.RUnlock()
		sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt < list[j].CreatedAt })
		return list, nil
	}
}

func (h *HTTPServer) saveCortexSessionStore(ctx context.Context, sess CortexSession) (CortexSession, error) {
	sq, pg := h.cortexBackends()
	rec := recordFromSession(sess)
	switch {
	case pg != nil:
		saved, err := pg.SaveCortexSession(ctx, rec)
		if err != nil {
			return CortexSession{}, err
		}
		return sessionFromRecord(saved), nil
	case sq != nil:
		saved, err := db.SaveCortexSession(ctx, sq, rec)
		if err != nil {
			return CortexSession{}, err
		}
		return sessionFromRecord(saved), nil
	default:
		prepared, _, err := store.PrepareCortexSession(rec, "")
		if err != nil {
			return CortexSession{}, err
		}
		out := sessionFromRecord(prepared)
		h.cortex.mu.Lock()
		if prev, exists := h.cortex.sessions[out.ID]; exists && prev.CreatedAt != "" && strings.TrimSpace(sess.CreatedAt) == "" {
			out.CreatedAt = prev.CreatedAt
		}
		cp := out
		cp.Messages = append([]CortexMessage(nil), out.Messages...)
		h.cortex.sessions[out.ID] = &cp
		h.cortex.mu.Unlock()
		return out, nil
	}
}

func (h *HTTPServer) renameCortexSessionStore(ctx context.Context, id, title string) (CortexSession, error) {
	sq, pg := h.cortexBackends()
	switch {
	case pg != nil:
		saved, err := pg.RenameCortexSession(ctx, id, title)
		if err != nil {
			return CortexSession{}, err
		}
		return sessionFromRecord(saved), nil
	case sq != nil:
		saved, err := db.RenameCortexSession(ctx, sq, id, title)
		if err != nil {
			return CortexSession{}, err
		}
		return sessionFromRecord(saved), nil
	default:
		cleanID := strings.TrimSpace(id)
		cleanTitle := strings.TrimSpace(title)
		if cleanID == "" || cleanTitle == "" {
			return CortexSession{}, errors.New("id e title são obrigatórios")
		}
		h.cortex.mu.Lock()
		defer h.cortex.mu.Unlock()
		sess, exists := h.cortex.sessions[cleanID]
		if !exists {
			return CortexSession{}, sql.ErrNoRows
		}
		sess.Title = cleanTitle
		sess.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		cp := *sess
		return cp, nil
	}
}

func (h *HTTPServer) archiveCortexSessionStore(ctx context.Context, id string, archived bool) (CortexSession, error) {
	sq, pg := h.cortexBackends()
	switch {
	case pg != nil:
		saved, err := pg.ArchiveCortexSession(ctx, id, archived)
		if err != nil {
			return CortexSession{}, err
		}
		return sessionFromRecord(saved), nil
	case sq != nil:
		saved, err := db.ArchiveCortexSession(ctx, sq, id, archived)
		if err != nil {
			return CortexSession{}, err
		}
		return sessionFromRecord(saved), nil
	default:
		cleanID := strings.TrimSpace(id)
		if cleanID == "" {
			return CortexSession{}, errors.New("id obrigatório")
		}
		h.cortex.mu.Lock()
		defer h.cortex.mu.Unlock()
		sess, exists := h.cortex.sessions[cleanID]
		if !exists {
			return CortexSession{}, sql.ErrNoRows
		}
		sess.Archived = archived
		sess.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		cp := *sess
		return cp, nil
	}
}

func (h *HTTPServer) appendCortexSessionMessagesStore(ctx context.Context, id, fallbackTitle, domain, url string, msgs ...CortexMessage) (CortexSession, error) {
	sq, pg := h.cortexBackends()
	switch {
	case pg != nil:
		saved, err := pg.AppendCortexSessionMessages(ctx, id, msgs...)
		if errors.Is(err, sql.ErrNoRows) {
			return h.saveCortexSessionStore(ctx, CortexSession{
				ID:       id,
				Title:    fallbackTitle,
				Domain:   domain,
				URL:      url,
				Messages: msgs,
			})
		}
		if err != nil {
			return CortexSession{}, err
		}
		return sessionFromRecord(saved), nil
	case sq != nil:
		saved, err := db.AppendCortexSessionMessages(ctx, sq, id, msgs...)
		if errors.Is(err, sql.ErrNoRows) {
			return h.saveCortexSessionStore(ctx, CortexSession{
				ID:       id,
				Title:    fallbackTitle,
				Domain:   domain,
				URL:      url,
				Messages: msgs,
			})
		}
		if err != nil {
			return CortexSession{}, err
		}
		return sessionFromRecord(saved), nil
	default:
		now := time.Now().UTC().Format(time.RFC3339)
		h.cortex.mu.Lock()
		defer h.cortex.mu.Unlock()
		sess, exists := h.cortex.sessions[id]
		if !exists {
			sess = &CortexSession{
				ID:        id,
				Title:     fallbackTitle,
				Domain:    domain,
				URL:       url,
				Messages:  []CortexMessage{},
				CreatedAt: now,
				UpdatedAt: now,
			}
			h.cortex.sessions[id] = sess
		}
		sess.Messages = append(sess.Messages, msgs...)
		sess.UpdatedAt = now
		cp := *sess
		return cp, nil
	}
}

func (h *HTTPServer) deleteCortexSessionStore(ctx context.Context, id string) error {
	sq, pg := h.cortexBackends()
	switch {
	case pg != nil:
		return pg.DeleteCortexSession(ctx, id)
	case sq != nil:
		return db.DeleteCortexSession(ctx, sq, id)
	default:
		h.cortex.mu.Lock()
		defer h.cortex.mu.Unlock()
		if _, exists := h.cortex.sessions[id]; !exists {
			return sql.ErrNoRows
		}
		delete(h.cortex.sessions, id)
		return nil
	}
}

// handleCortexSessions gerencia GET/POST/DELETE /api/cortex/sessions.
func (h *HTTPServer) handleCortexSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		includeArchived := true
		if incParam := strings.TrimSpace(r.URL.Query().Get("include_archived")); incParam == "false" || incParam == "0" {
			includeArchived = false
		}
		archParam := strings.TrimSpace(r.URL.Query().Get("archived"))
		if archParam == "false" || archParam == "0" {
			includeArchived = false
		}

		list, err := h.listCortexSessionsStore(r.Context(), includeArchived)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if archParam == "true" || archParam == "1" {
			filtered := make([]CortexSession, 0, len(list))
			for _, s := range list {
				if s.Archived {
					filtered = append(filtered, s)
				}
			}
			list = filtered
		}
		writeJSON(w, http.StatusOK, map[string]any{"sessions": list})

	case http.MethodPost:
		var req struct {
			Action   string `json:"action"`
			ID       string `json:"id"`
			Title    string `json:"title"`
			Domain   string `json:"domain"`
			URL      string `json:"url"`
			Archived *bool  `json:"archived"`
		}
		if err := readJSONBody(w, r, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "JSON inválido")
			return
		}

		action := strings.ToLower(strings.TrimSpace(req.Action))
		switch action {
		case "", "create":
			id := strings.TrimSpace(req.ID)
			if id == "" {
				id = newCortexID("sess")
			}
			title := strings.TrimSpace(req.Title)
			if title == "" {
				title = "Nova Sessão"
			}
			archived := false
			if req.Archived != nil {
				archived = *req.Archived
			}
			sess, err := h.saveCortexSessionStore(r.Context(), CortexSession{
				ID:       id,
				Title:    title,
				Domain:   strings.TrimSpace(req.Domain),
				URL:      strings.TrimSpace(req.URL),
				Archived: archived,
				Messages: []CortexMessage{},
			})
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusCreated, sess)

		case "rename":
			id := strings.TrimSpace(req.ID)
			title := strings.TrimSpace(req.Title)
			if id == "" || title == "" {
				writeJSONError(w, http.StatusBadRequest, "Campos 'id' e 'title' são obrigatórios para rename")
				return
			}
			updated, err := h.renameCortexSessionStore(r.Context(), id, title)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					writeJSONError(w, http.StatusNotFound, "Sessão não encontrada")
					return
				}
				writeJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, updated)

		case "archive":
			id := strings.TrimSpace(req.ID)
			if id == "" {
				writeJSONError(w, http.StatusBadRequest, "Campo 'id' obrigatório para archive")
				return
			}
			archived := true
			if req.Archived != nil {
				archived = *req.Archived
			}
			updated, err := h.archiveCortexSessionStore(r.Context(), id, archived)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					writeJSONError(w, http.StatusNotFound, "Sessão não encontrada")
					return
				}
				writeJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, updated)

		case "delete":
			id := strings.TrimSpace(req.ID)
			if id == "" {
				writeJSONError(w, http.StatusBadRequest, "Campo 'id' obrigatório para delete")
				return
			}
			if err := h.deleteCortexSessionStore(r.Context(), id); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					writeJSONError(w, http.StatusNotFound, "Sessão não encontrada")
					return
				}
				writeJSONError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})

		default:
			writeJSONError(w, http.StatusBadRequest, "Ação de sessão inválida (permitido: create, rename, archive, delete)")
		}

	case http.MethodDelete:
		id := strings.TrimSpace(r.URL.Query().Get("id"))
		if id == "" {
			var req struct {
				ID string `json:"id"`
			}
			_ = readJSONBody(w, r, &req)
			id = strings.TrimSpace(req.ID)
		}
		if id == "" {
			writeJSONError(w, http.StatusBadRequest, "Parâmetro 'id' obrigatório")
			return
		}
		if err := h.deleteCortexSessionStore(r.Context(), id); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "Sessão não encontrada")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido")
	}
}

func (h *HTTPServer) listCortexTasksStore(ctx context.Context, sessionFilter string) ([]CortexTask, error) {
	sq, pg := h.cortexBackends()
	switch {
	case pg != nil:
		recs, err := pg.ListCortexTasks(ctx, sessionFilter)
		if err != nil {
			return nil, err
		}
		out := make([]CortexTask, 0, len(recs))
		for _, r := range recs {
			out = append(out, taskFromRecord(r))
		}
		return out, nil
	case sq != nil:
		recs, err := db.ListCortexTasks(ctx, sq, sessionFilter)
		if err != nil {
			return nil, err
		}
		out := make([]CortexTask, 0, len(recs))
		for _, r := range recs {
			out = append(out, taskFromRecord(r))
		}
		return out, nil
	default:
		h.cortex.mu.RLock()
		list := make([]CortexTask, 0, len(h.cortex.tasks))
		for _, t := range h.cortex.tasks {
			if sessionFilter != "" && t.SessionID != sessionFilter {
				continue
			}
			cp := *t
			cp.Steps = append([]CortexTaskStep(nil), t.Steps...)
			list = append(list, cp)
		}
		h.cortex.mu.RUnlock()
		sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt < list[j].CreatedAt })
		return list, nil
	}
}

func (h *HTTPServer) saveCortexTaskStore(ctx context.Context, task CortexTask) (CortexTask, error) {
	sq, pg := h.cortexBackends()
	rec := recordFromTask(task)
	switch {
	case pg != nil:
		saved, err := pg.SaveCortexTask(ctx, rec)
		if err != nil {
			return CortexTask{}, err
		}
		return taskFromRecord(saved), nil
	case sq != nil:
		saved, err := db.SaveCortexTask(ctx, sq, rec)
		if err != nil {
			return CortexTask{}, err
		}
		return taskFromRecord(saved), nil
	default:
		prepared, _, err := store.PrepareCortexTask(rec, "")
		if err != nil {
			return CortexTask{}, err
		}
		out := taskFromRecord(prepared)
		h.cortex.mu.Lock()
		if prev, exists := h.cortex.tasks[out.ID]; exists && prev.CreatedAt != "" && strings.TrimSpace(task.CreatedAt) == "" {
			out.CreatedAt = prev.CreatedAt
		}
		cp := out
		cp.Steps = append([]CortexTaskStep(nil), out.Steps...)
		h.cortex.tasks[out.ID] = &cp
		h.cortex.mu.Unlock()
		return out, nil
	}
}

func (h *HTTPServer) getCortexTaskStore(ctx context.Context, id string) (CortexTask, error) {
	sq, pg := h.cortexBackends()
	switch {
	case pg != nil:
		rec, err := pg.GetCortexTask(ctx, id)
		if err != nil {
			return CortexTask{}, err
		}
		return taskFromRecord(rec), nil
	case sq != nil:
		rec, err := db.GetCortexTask(ctx, sq, id)
		if err != nil {
			return CortexTask{}, err
		}
		return taskFromRecord(rec), nil
	default:
		h.cortex.mu.RLock()
		defer h.cortex.mu.RUnlock()
		t, exists := h.cortex.tasks[id]
		if !exists {
			return CortexTask{}, sql.ErrNoRows
		}
		cp := *t
		cp.Steps = append([]CortexTaskStep(nil), t.Steps...)
		return cp, nil
	}
}

// handleCortexTasks gerencia GET/POST /api/cortex/tasks.
func (h *HTTPServer) handleCortexTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		sessionFilter := strings.TrimSpace(r.URL.Query().Get("session_id"))
		list, err := h.listCortexTasksStore(r.Context(), sessionFilter)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"tasks": list})

	case http.MethodPost:
		var req struct {
			ID        string           `json:"id"`
			SessionID string           `json:"session_id"`
			Title     string           `json:"title"`
			Goal      string           `json:"goal"`
			Status    string           `json:"status"`
			Steps     []CortexTaskStep `json:"steps"`
		}
		if err := readJSONBody(w, r, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		title := strings.TrimSpace(req.Title)
		if title == "" {
			title = strings.TrimSpace(req.Goal)
		}
		if title == "" {
			writeJSONError(w, http.StatusBadRequest, "O campo 'title' é obrigatório")
			return
		}
		status := strings.TrimSpace(req.Status)
		if status == "" {
			status = TaskStatusPlanning
		}
		if !store.IsValidCortexTaskStatus(status) {
			writeJSONError(w, http.StatusBadRequest, "Status de tarefa inválido")
			return
		}

		steps := make([]CortexTaskStep, len(req.Steps))
		for i, st := range req.Steps {
			if st.ID == "" {
				st.ID = newCortexID("step")
			}
			if st.Status == "" {
				st.Status = "pending"
			}
			steps[i] = st
		}

		id := strings.TrimSpace(req.ID)
		if id == "" {
			id = newCortexID("task")
		}
		task, err := h.saveCortexTaskStore(r.Context(), CortexTask{
			ID:          id,
			SessionID:   strings.TrimSpace(req.SessionID),
			Title:       title,
			Status:      status,
			Steps:       steps,
			CurrentStep: 0,
		})
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, task)

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido")
	}
}

// handleCortexTasksAction gerencia POST /api/cortex/tasks/action
// (pause, resume, cancel, approve_step, reject_step).
func (h *HTTPServer) handleCortexTasksAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido (esperado POST)")
		return
	}

	var req struct {
		TaskID string `json:"task_id"`
		Action string `json:"action"`
		StepID string `json:"step_id"`
	}
	if err := readJSONBody(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	taskID := strings.TrimSpace(req.TaskID)
	action := strings.TrimSpace(req.Action)
	if taskID == "" || action == "" {
		writeJSONError(w, http.StatusBadRequest, "Campos 'task_id' e 'action' são obrigatórios")
		return
	}

	task, err := h.getCortexTaskStore(r.Context(), taskID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSONError(w, http.StatusNotFound, "Tarefa não encontrada")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	switch action {
	case "pause":
		task.Status = TaskStatusPaused
	case "resume":
		task.Status = TaskStatusRunning
	case "cancel":
		task.Status = TaskStatusCancelled
	case "approve_step":
		idx := findTargetStepIndex(&task, req.StepID)
		if idx >= 0 && idx < len(task.Steps) {
			task.Steps[idx].Status = "completed"
			if idx+1 < len(task.Steps) {
				task.CurrentStep = idx + 1
				task.Status = TaskStatusRunning
			} else {
				task.CurrentStep = len(task.Steps)
				task.Status = TaskStatusCompleted
			}
		} else {
			task.Status = TaskStatusCompleted
		}
	case "reject_step":
		idx := findTargetStepIndex(&task, req.StepID)
		if idx >= 0 && idx < len(task.Steps) {
			task.Steps[idx].Status = "rejected"
		}
		task.Status = TaskStatusPaused
	default:
		writeJSONError(w, http.StatusBadRequest, "Ação inválida (permitido: pause, resume, cancel, approve_step, reject_step)")
		return
	}

	task.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	saved, err := h.saveCortexTaskStore(r.Context(), task)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func findTargetStepIndex(task *CortexTask, stepID string) int {
	if stepID != "" {
		for i, st := range task.Steps {
			if st.ID == stepID {
				return i
			}
		}
		return -1
	}
	if task.CurrentStep >= 0 && task.CurrentStep < len(task.Steps) {
		return task.CurrentStep
	}
	return -1
}

func (h *HTTPServer) listCortexMemoryStore(ctx context.Context, layer, domain string) ([]CortexMemoryEntry, error) {
	sq, pg := h.cortexBackends()
	switch {
	case pg != nil:
		recs, err := pg.ListCortexMemory(ctx, layer, domain)
		if err != nil {
			return nil, err
		}
		out := make([]CortexMemoryEntry, 0, len(recs))
		for _, r := range recs {
			out = append(out, memoryFromRecord(r))
		}
		return out, nil
	case sq != nil:
		recs, err := db.ListCortexMemory(ctx, sq, layer, domain)
		if err != nil {
			return nil, err
		}
		out := make([]CortexMemoryEntry, 0, len(recs))
		for _, r := range recs {
			out = append(out, memoryFromRecord(r))
		}
		return out, nil
	default:
		h.cortex.mu.RLock()
		entries := make([]CortexMemoryEntry, 0, len(h.cortex.memory))
		for _, e := range h.cortex.memory {
			if layer != "" && e.Layer != layer {
				continue
			}
			if domain != "" && e.Domain != domain {
				continue
			}
			entries = append(entries, *e)
		}
		h.cortex.mu.RUnlock()
		sort.Slice(entries, func(i, j int) bool { return entries[i].CreatedAt < entries[j].CreatedAt })
		return entries, nil
	}
}

func (h *HTTPServer) saveCortexMemoryStore(ctx context.Context, entry CortexMemoryEntry) (CortexMemoryEntry, error) {
	sq, pg := h.cortexBackends()
	rec := recordFromMemory(entry)
	switch {
	case pg != nil:
		saved, err := pg.SaveCortexMemory(ctx, rec)
		if err != nil {
			return CortexMemoryEntry{}, err
		}
		return memoryFromRecord(saved), nil
	case sq != nil:
		saved, err := db.SaveCortexMemory(ctx, sq, rec)
		if err != nil {
			return CortexMemoryEntry{}, err
		}
		return memoryFromRecord(saved), nil
	default:
		prepared, _, err := store.PrepareCortexMemory(rec, "")
		if err != nil {
			return CortexMemoryEntry{}, err
		}
		out := memoryFromRecord(prepared)
		h.cortex.mu.Lock()
		if prev, exists := h.cortex.memory[out.ID]; exists && prev.CreatedAt != "" && strings.TrimSpace(entry.CreatedAt) == "" {
			out.CreatedAt = prev.CreatedAt
		}
		cp := out
		h.cortex.memory[out.ID] = &cp
		h.cortex.mu.Unlock()
		return out, nil
	}
}

func (h *HTTPServer) deleteCortexMemoryStore(ctx context.Context, id string) error {
	sq, pg := h.cortexBackends()
	switch {
	case pg != nil:
		return pg.DeleteCortexMemory(ctx, id)
	case sq != nil:
		return db.DeleteCortexMemory(ctx, sq, id)
	default:
		h.cortex.mu.Lock()
		defer h.cortex.mu.Unlock()
		if _, exists := h.cortex.memory[id]; !exists {
			return sql.ErrNoRows
		}
		delete(h.cortex.memory, id)
		return nil
	}
}

// handleCortexMemory gerencia GET/POST/PUT/DELETE /api/cortex/memory para as 4 camadas.
func (h *HTTPServer) handleCortexMemory(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		layerFilter := strings.TrimSpace(r.URL.Query().Get("layer"))
		if layerFilter != "" && !isValidMemoryLayer(layerFilter) {
			writeJSONError(w, http.StatusBadRequest, "Camada de memória inválida")
			return
		}
		domainFilter := strings.TrimSpace(r.URL.Query().Get("domain"))
		entries, err := h.listCortexMemoryStore(r.Context(), layerFilter, domainFilter)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"entries": entries,
			"layers":  []string{MemoryLayerUser, MemoryLayerTask, MemoryLayerContext, MemoryLayerOperational},
		})

	case http.MethodPost, http.MethodPut:
		var req struct {
			ID       string         `json:"id"`
			Layer    string         `json:"layer"`
			Key      string         `json:"key"`
			Content  string         `json:"content"`
			Value    string         `json:"value"`
			Domain   string         `json:"domain"`
			Metadata map[string]any `json:"metadata"`
		}
		if err := readJSONBody(w, r, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		layer := strings.TrimSpace(req.Layer)
		if !isValidMemoryLayer(layer) {
			writeJSONError(w, http.StatusBadRequest, "Campo 'layer' inválido (esperado: user, task, context ou operational)")
			return
		}
		content := req.Content
		if strings.TrimSpace(content) == "" {
			content = req.Value
		}
		if strings.TrimSpace(content) == "" && strings.TrimSpace(req.Key) == "" {
			writeJSONError(w, http.StatusBadRequest, "Campos 'key' ou 'content' são obrigatórios")
			return
		}
		id := strings.TrimSpace(req.ID)
		if id == "" {
			id = newCortexID("mem")
		}
		saved, err := h.saveCortexMemoryStore(r.Context(), CortexMemoryEntry{
			ID:       id,
			Layer:    layer,
			Key:      strings.TrimSpace(req.Key),
			Content:  content,
			Metadata: req.Metadata,
			Domain:   strings.TrimSpace(req.Domain),
		})
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, saved)

	case http.MethodDelete:
		id := strings.TrimSpace(r.URL.Query().Get("id"))
		if id == "" {
			var req struct {
				ID string `json:"id"`
			}
			_ = readJSONBody(w, r, &req)
			id = strings.TrimSpace(req.ID)
		}
		if id == "" {
			writeJSONError(w, http.StatusBadRequest, "Parâmetro 'id' obrigatório")
			return
		}
		if err := h.deleteCortexMemoryStore(r.Context(), id); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				writeJSONError(w, http.StatusNotFound, "Entrada de memória não encontrada")
				return
			}
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido")
	}
}

// handleCortexSkills lista o catálogo de skills descobertas em skills/.
func (h *HTTPServer) handleCortexSkills(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido (esperado GET)")
		return
	}

	skills := discoverSkillsCatalog("skills")
	writeJSON(w, http.StatusOK, map[string]any{"skills": skills})
}

func discoverSkillsCatalog(root string) []CortexSkill {
	skills := make([]CortexSkill, 0)
	entries, err := os.ReadDir(root)
	if err != nil {
		return skills
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		skillFile := filepath.Join(root, entry.Name(), "SKILL.md")
		data, err := os.ReadFile(skillFile)
		if err != nil {
			continue
		}
		name, desc, domains, enabled := parseSkillFrontmatter(string(data), entry.Name())
		skills = append(skills, CortexSkill{
			ID:          entry.Name(),
			Name:        name,
			Domains:     domains,
			Description: desc,
			Enabled:     enabled,
			Path:        filepath.ToSlash(skillFile),
		})
	}
	sort.Slice(skills, func(i, j int) bool { return skills[i].Name < skills[j].Name })
	return skills
}

func parseSkillFrontmatter(content, fallbackName string) (string, string, []string, bool) {
	name := fallbackName
	var desc string
	domains := []string{}
	enabled := true
	inDomainsList := false

	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for _, line := range lines[1:] {
			trimmed := strings.TrimSpace(line)
			if trimmed == "---" {
				break
			}
			if inDomainsList {
				if strings.HasPrefix(trimmed, "- ") {
					dom := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "- ")), `"'`)
					if dom != "" {
						domains = append(domains, dom)
					}
					continue
				}
				inDomainsList = false
			}

			switch {
			case strings.HasPrefix(trimmed, "name:"):
				val := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "name:")), `"'`)
				if val != "" {
					name = val
				}
			case strings.HasPrefix(trimmed, "description:"):
				desc = strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "description:")), `"'`)
			case strings.HasPrefix(trimmed, "enabled:"):
				val := strings.ToLower(strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "enabled:")), `"'`))
				if val == "false" {
					enabled = false
				}
			case strings.HasPrefix(trimmed, "domains:"):
				val := strings.TrimSpace(strings.TrimPrefix(trimmed, "domains:"))
				if val == "" {
					inDomainsList = true
				} else if strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
					inner := strings.TrimSuffix(strings.TrimPrefix(val, "["), "]")
					for _, part := range strings.Split(inner, ",") {
						dom := strings.Trim(strings.TrimSpace(part), `"'`)
						if dom != "" {
							domains = append(domains, dom)
						}
					}
				} else {
					dom := strings.Trim(val, `"'`)
					if dom != "" {
						domains = append(domains, dom)
					}
				}
			}
		}
	}
	return name, desc, domains, enabled
}

// handleCortexConfig gerencia GET/PUT/POST /api/cortex/config (autonomia, provedor LLM e sidecar).
func (h *HTTPServer) handleCortexConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		cfg, err := h.loadCortexConfigRecord(r.Context())
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, configViewFromRecord(cfg))

	case http.MethodPut, http.MethodPost:
		var req struct {
			Autonomy          *string   `json:"autonomy"`
			AutonomyMode      *string   `json:"autonomy_mode"`
			PlaywrightEnabled *bool     `json:"playwright_enabled"`
			Model             *string   `json:"model"`
			LLMProvider       *string   `json:"llm_provider"`
			LLMBaseURL        *string   `json:"llm_base_url"`
			LLMModel          *string   `json:"llm_model"`
			LLMAPIKey         *string   `json:"llm_api_key"`
			ClearAPIKey       bool      `json:"clear_api_key"`
			AllowedDomains    *[]string `json:"allowed_domains"`
			BlockedDomains    *[]string `json:"blocked_domains"`
		}
		if err := readJSONBody(w, r, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "JSON inválido")
			return
		}

		current, err := h.loadCortexConfigRecord(r.Context())
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}

		var requestedAutonomy string
		if req.Autonomy != nil && strings.TrimSpace(*req.Autonomy) != "" {
			requestedAutonomy = strings.TrimSpace(*req.Autonomy)
		} else if req.AutonomyMode != nil && strings.TrimSpace(*req.AutonomyMode) != "" {
			requestedAutonomy = strings.TrimSpace(*req.AutonomyMode)
		}
		if requestedAutonomy != "" {
			if !isValidAutonomy(requestedAutonomy) {
				writeJSONError(w, http.StatusBadRequest, "Modo de autonomia inválido (esperado: assisted, confirmation ou autonomous)")
				return
			}
			current.Autonomy = requestedAutonomy
		}

		if req.PlaywrightEnabled != nil {
			current.PlaywrightEnabled = *req.PlaywrightEnabled
		}
		if req.LLMProvider != nil {
			current.LLMProvider = strings.TrimSpace(*req.LLMProvider)
		}
		if req.LLMBaseURL != nil {
			current.LLMBaseURL = strings.TrimSpace(*req.LLMBaseURL)
		}
		if req.LLMModel != nil {
			current.LLMModel = strings.TrimSpace(*req.LLMModel)
		} else if req.Model != nil {
			current.LLMModel = strings.TrimSpace(*req.Model)
		}
		if req.AllowedDomains != nil {
			current.AllowedDomains = append([]string(nil), (*req.AllowedDomains)...)
		}
		if req.BlockedDomains != nil {
			current.BlockedDomains = append([]string(nil), (*req.BlockedDomains)...)
		}
		if req.ClearAPIKey {
			current.ClearAPIKey = true
			current.LLMAPIKey = ""
		} else if req.LLMAPIKey != nil {
			current.LLMAPIKey = *req.LLMAPIKey
		}
		current.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

		saved, err := h.saveCortexConfigRecord(r.Context(), current)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, configViewFromRecord(saved))

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido")
	}
}
