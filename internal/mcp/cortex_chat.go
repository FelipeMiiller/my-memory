package mcp

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// WrapWebContentSandbox encapsula conteúdo externo vindo de páginas web em
// tags <web_content_sandbox> para mitigação de prompt injection (ADR-050).
// Tags de fechamento literais no payload são neutralizadas para impedir escape.
func WrapWebContentSandbox(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	safe := strings.ReplaceAll(trimmed, "</web_content_sandbox>", "&lt;/web_content_sandbox&gt;")
	return fmt.Sprintf("<web_content_sandbox>\n%s\n</web_content_sandbox>", safe)
}

// handleCortexChat processa POST /api/cortex/chat.
// Encapsula page_context em <web_content_sandbox> (ADR-050), registra o histórico
// na sessão ativa e retorna resposta estruturada do agente Cortex.
func (h *HTTPServer) handleCortexChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "Método não permitido (esperado POST)")
		return
	}

	var req struct {
		SessionID   string          `json:"session_id"`
		Message     string          `json:"message"`
		PageContext json.RawMessage `json:"page_context"`
		Autonomy    string          `json:"autonomy"`
	}
	if err := readJSONBody(w, r, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "JSON inválido")
		return
	}
	if strings.TrimSpace(req.Message) == "" {
		writeJSONError(w, http.StatusBadRequest, "O campo 'message' é obrigatório")
		return
	}

	var rawPageCtx string
	if len(req.PageContext) > 0 && string(req.PageContext) != "null" {
		var asStr string
		if err := json.Unmarshal(req.PageContext, &asStr); err == nil {
			rawPageCtx = asStr
		} else {
			rawPageCtx = string(req.PageContext)
		}
	}
	sanitizedCtx := WrapWebContentSandbox(rawPageCtx)

	now := time.Now().UTC().Format(time.RFC3339)
	sessionID := strings.TrimSpace(req.SessionID)

	h.cortex.mu.Lock()
	if sessionID == "" {
		sessionID = newCortexID("sess")
	}
	sess, exists := h.cortex.sessions[sessionID]
	if !exists {
		sess = &CortexSession{
			ID:        sessionID,
			Title:     truncateTitle(req.Message, 48),
			Messages:  []CortexMessage{},
			CreatedAt: now,
			UpdatedAt: now,
		}
		h.cortex.sessions[sessionID] = sess
	}

	userMsg := CortexMessage{
		ID:               newCortexID("msg"),
		Role:             "user",
		Content:          req.Message,
		SanitizedContext: sanitizedCtx,
		CreatedAt:        now,
	}

	autonomy := h.cortex.config.Autonomy
	if strings.TrimSpace(req.Autonomy) != "" && isValidAutonomy(req.Autonomy) {
		autonomy = req.Autonomy
	}

	replyText := fmt.Sprintf("Cortex [%s]: solicitação recebida (%d chars).", autonomy, len(req.Message))
	if sanitizedCtx != "" {
		replyText += " Contexto web isolado em sandbox."
	}

	assistantMsg := CortexMessage{
		ID:        newCortexID("msg"),
		Role:      "assistant",
		Content:   replyText,
		CreatedAt: now,
	}

	sess.Messages = append(sess.Messages, userMsg, assistantMsg)
	sess.UpdatedAt = now
	h.cortex.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"session_id":        sessionID,
		"message_id":        assistantMsg.ID,
		"reply":             replyText,
		"autonomy":          autonomy,
		"sanitized_context": sanitizedCtx,
		"tool_calls":        []any{},
	})
}

func truncateTitle(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
