package mcp

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// Constantes de status de tarefa multi-etapas do Cortex.
const (
	TaskStatusPlanning  = "planning"
	TaskStatusRunning   = "running"
	TaskStatusPaused    = "paused"
	TaskStatusCompleted = "completed"
	TaskStatusCancelled = "cancelled"
)

// Constantes de camadas de memória do Cortex.
const (
	MemoryLayerUser        = "user"
	MemoryLayerTask        = "task"
	MemoryLayerContext     = "context"
	MemoryLayerOperational = "operational"
)

// Constantes de modo de autonomia do Cortex.
const (
	AutonomyAssisted     = "assisted"
	AutonomyConfirmation = "confirmation"
	AutonomyAutonomous   = "autonomous"
)

// CortexMessage representa uma mensagem trocada em uma sessão do Cortex.
type CortexMessage struct {
	ID               string `json:"id"`
	Role             string `json:"role"`
	Content          string `json:"content"`
	SanitizedContext string `json:"sanitized_context,omitempty"`
	CreatedAt        string `json:"created_at"`
}

// CortexSession representa uma sessão de conversa do Cortex.
type CortexSession struct {
	ID        string          `json:"id"`
	Title     string          `json:"title"`
	Messages  []CortexMessage `json:"messages,omitempty"`
	CreatedAt string          `json:"created_at"`
	UpdatedAt string          `json:"updated_at"`
}

// CortexTaskStep representa uma etapa individual de uma tarefa multi-etapas.
type CortexTaskStep struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	ToolName string `json:"tool_name,omitempty"`
	Result   string `json:"result,omitempty"`
}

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
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
}

// CortexSkill representa uma skill descoberta no catálogo (skills/).
type CortexSkill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path"`
}

// CortexConfig representa as configurações operacionais do agente Cortex.
type CortexConfig struct {
	Autonomy          string `json:"autonomy"`
	PlaywrightEnabled bool   `json:"playwright_enabled"`
	Model             string `json:"model,omitempty"`
	UpdatedAt         string `json:"updated_at"`
}

// CortexState armazena o estado em memória dos endpoints /api/cortex/*.
type CortexState struct {
	mu       sync.RWMutex
	sessions map[string]*CortexSession
	tasks    map[string]*CortexTask
	memory   map[string]*CortexMemoryEntry
	noteTags map[string][]string
	config   CortexConfig
	sidecar  *PlaywrightSidecar
}

// NewCortexState inicializa um CortexState com configuração padrão segura (ADR-050).
func NewCortexState() *CortexState {
	return &CortexState{
		sessions: make(map[string]*CortexSession),
		tasks:    make(map[string]*CortexTask),
		memory:   make(map[string]*CortexMemoryEntry),
		noteTags: make(map[string][]string),
		config: CortexConfig{
			Autonomy:          AutonomyConfirmation,
			PlaywrightEnabled: false,
			UpdatedAt:         time.Now().UTC().Format(time.RFC3339),
		},
		sidecar: NewPlaywrightSidecar(PlaywrightConfig{Enabled: false, Headless: true}),
	}
}

func newCortexID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}

func isValidMemoryLayer(layer string) bool {
	switch layer {
	case MemoryLayerUser, MemoryLayerTask, MemoryLayerContext, MemoryLayerOperational:
		return true
	}
	return false
}

func isValidAutonomy(mode string) bool {
	switch mode {
	case AutonomyAssisted, AutonomyConfirmation, AutonomyAutonomous:
		return true
	}
	return false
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

// handleCortexSessions gerencia GET/POST/DELETE /api/cortex/sessions.
func (h *HTTPServer) handleCortexSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.cortex.mu.RLock()
		list := make([]CortexSession, 0, len(h.cortex.sessions))
		for _, s := range h.cortex.sessions {
			cp := *s
			list = append(list, cp)
		}
		h.cortex.mu.RUnlock()
		sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt < list[j].CreatedAt })
		writeJSON(w, http.StatusOK, map[string]any{"sessions": list})

	case http.MethodPost:
		var req struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		}
		if err := readJSONBody(w, r, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		id := strings.TrimSpace(req.ID)
		if id == "" {
			id = newCortexID("sess")
		}
		title := strings.TrimSpace(req.Title)
		if title == "" {
			title = "Nova Sessão"
		}
		now := time.Now().UTC().Format(time.RFC3339)
		sess := &CortexSession{
			ID:        id,
			Title:     title,
			Messages:  []CortexMessage{},
			CreatedAt: now,
			UpdatedAt: now,
		}
		h.cortex.mu.Lock()
		h.cortex.sessions[id] = sess
		h.cortex.mu.Unlock()
		writeJSON(w, http.StatusCreated, sess)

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
		h.cortex.mu.Lock()
		_, exists := h.cortex.sessions[id]
		if exists {
			delete(h.cortex.sessions, id)
		}
		h.cortex.mu.Unlock()
		if !exists {
			writeJSONError(w, http.StatusNotFound, "Sessão não encontrada")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id})

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido")
	}
}

// handleCortexTasks gerencia GET/POST /api/cortex/tasks.
func (h *HTTPServer) handleCortexTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		sessionFilter := strings.TrimSpace(r.URL.Query().Get("session_id"))
		h.cortex.mu.RLock()
		list := make([]CortexTask, 0, len(h.cortex.tasks))
		for _, t := range h.cortex.tasks {
			if sessionFilter != "" && t.SessionID != sessionFilter {
				continue
			}
			list = append(list, *t)
		}
		h.cortex.mu.RUnlock()
		sort.Slice(list, func(i, j int) bool { return list[i].CreatedAt < list[j].CreatedAt })
		writeJSON(w, http.StatusOK, map[string]any{"tasks": list})

	case http.MethodPost:
		var req struct {
			ID        string           `json:"id"`
			SessionID string           `json:"session_id"`
			Title     string           `json:"title"`
			Status    string           `json:"status"`
			Steps     []CortexTaskStep `json:"steps"`
		}
		if err := readJSONBody(w, r, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		if strings.TrimSpace(req.Title) == "" {
			writeJSONError(w, http.StatusBadRequest, "O campo 'title' é obrigatório")
			return
		}
		status := strings.TrimSpace(req.Status)
		if status == "" {
			status = TaskStatusPlanning
		}
		switch status {
		case TaskStatusPlanning, TaskStatusRunning, TaskStatusPaused, TaskStatusCompleted, TaskStatusCancelled:
		default:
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
		now := time.Now().UTC().Format(time.RFC3339)
		task := &CortexTask{
			ID:          id,
			SessionID:   strings.TrimSpace(req.SessionID),
			Title:       strings.TrimSpace(req.Title),
			Status:      status,
			Steps:       steps,
			CurrentStep: 0,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		h.cortex.mu.Lock()
		h.cortex.tasks[id] = task
		h.cortex.mu.Unlock()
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

	h.cortex.mu.Lock()
	defer h.cortex.mu.Unlock()

	task, exists := h.cortex.tasks[taskID]
	if !exists {
		writeJSONError(w, http.StatusNotFound, "Tarefa não encontrada")
		return
	}

	now := time.Now().UTC().Format(time.RFC3339)
	switch action {
	case "pause":
		task.Status = TaskStatusPaused
	case "resume":
		task.Status = TaskStatusRunning
	case "cancel":
		task.Status = TaskStatusCancelled
	case "approve_step":
		idx := findTargetStepIndex(task, req.StepID)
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
		idx := findTargetStepIndex(task, req.StepID)
		if idx >= 0 && idx < len(task.Steps) {
			task.Steps[idx].Status = "rejected"
		}
		task.Status = TaskStatusPaused
	default:
		writeJSONError(w, http.StatusBadRequest, "Ação inválida (permitido: pause, resume, cancel, approve_step, reject_step)")
		return
	}

	task.UpdatedAt = now
	writeJSON(w, http.StatusOK, task)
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

// handleCortexMemory gerencia GET/POST/PUT/DELETE /api/cortex/memory para as 4 camadas.
func (h *HTTPServer) handleCortexMemory(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		layerFilter := strings.TrimSpace(r.URL.Query().Get("layer"))
		if layerFilter != "" && !isValidMemoryLayer(layerFilter) {
			writeJSONError(w, http.StatusBadRequest, "Camada de memória inválida")
			return
		}
		h.cortex.mu.RLock()
		entries := make([]CortexMemoryEntry, 0, len(h.cortex.memory))
		for _, e := range h.cortex.memory {
			if layerFilter != "" && e.Layer != layerFilter {
				continue
			}
			entries = append(entries, *e)
		}
		h.cortex.mu.RUnlock()
		sort.Slice(entries, func(i, j int) bool { return entries[i].CreatedAt < entries[j].CreatedAt })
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
		if strings.TrimSpace(req.Content) == "" && strings.TrimSpace(req.Key) == "" {
			writeJSONError(w, http.StatusBadRequest, "Campos 'key' ou 'content' são obrigatórios")
			return
		}
		id := strings.TrimSpace(req.ID)
		if id == "" {
			id = newCortexID("mem")
		}
		now := time.Now().UTC().Format(time.RFC3339)

		h.cortex.mu.Lock()
		createdAt := now
		if prev, exists := h.cortex.memory[id]; exists && prev.CreatedAt != "" {
			createdAt = prev.CreatedAt
		}
		entry := &CortexMemoryEntry{
			ID:        id,
			Layer:     layer,
			Key:       strings.TrimSpace(req.Key),
			Content:   req.Content,
			Metadata:  req.Metadata,
			CreatedAt: createdAt,
			UpdatedAt: now,
		}
		h.cortex.memory[id] = entry
		h.cortex.mu.Unlock()
		writeJSON(w, http.StatusCreated, entry)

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
		h.cortex.mu.Lock()
		_, exists := h.cortex.memory[id]
		if exists {
			delete(h.cortex.memory, id)
		}
		h.cortex.mu.Unlock()
		if !exists {
			writeJSONError(w, http.StatusNotFound, "Entrada de memória não encontrada")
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
		name, desc := parseSkillFrontmatter(string(data), entry.Name())
		skills = append(skills, CortexSkill{
			Name:        name,
			Description: desc,
			Path:        filepath.ToSlash(skillFile),
		})
	}
	sort.Slice(skills, func(i, j int) bool { return skills[i].Name < skills[j].Name })
	return skills
}

func parseSkillFrontmatter(content, fallbackName string) (string, string) {
	name := fallbackName
	var desc string
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for _, line := range lines[1:] {
			trimmed := strings.TrimSpace(line)
			if trimmed == "---" {
				break
			}
			if strings.HasPrefix(trimmed, "name:") {
				val := strings.TrimSpace(strings.TrimPrefix(trimmed, "name:"))
				val = strings.Trim(val, `"'`)
				if val != "" {
					name = val
				}
			} else if strings.HasPrefix(trimmed, "description:") {
				val := strings.TrimSpace(strings.TrimPrefix(trimmed, "description:"))
				val = strings.Trim(val, `"'`)
				desc = val
			}
		}
	}
	return name, desc
}

// handleCortexConfig gerencia GET/PUT/POST /api/cortex/config (autonomia e sidecar).
func (h *HTTPServer) handleCortexConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.cortex.mu.RLock()
		cfg := h.cortex.config
		h.cortex.mu.RUnlock()
		writeJSON(w, http.StatusOK, cfg)

	case http.MethodPut, http.MethodPost:
		var req struct {
			Autonomy          string `json:"autonomy"`
			PlaywrightEnabled *bool  `json:"playwright_enabled"`
			Model             string `json:"model"`
		}
		if err := readJSONBody(w, r, &req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "JSON inválido")
			return
		}
		h.cortex.mu.Lock()
		if strings.TrimSpace(req.Autonomy) != "" {
			mode := strings.TrimSpace(req.Autonomy)
			if !isValidAutonomy(mode) {
				h.cortex.mu.Unlock()
				writeJSONError(w, http.StatusBadRequest, "Modo de autonomia inválido (esperado: assisted, confirmation ou autonomous)")
				return
			}
			h.cortex.config.Autonomy = mode
		}
		if req.PlaywrightEnabled != nil {
			h.cortex.config.PlaywrightEnabled = *req.PlaywrightEnabled
			h.cortex.sidecar = NewPlaywrightSidecar(PlaywrightConfig{
				Enabled:  *req.PlaywrightEnabled,
				Headless: true,
			})
		}
		if req.Model != "" {
			h.cortex.config.Model = strings.TrimSpace(req.Model)
		}
		h.cortex.config.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		cfg := h.cortex.config
		h.cortex.mu.Unlock()
		writeJSON(w, http.StatusOK, cfg)

	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido")
	}
}
