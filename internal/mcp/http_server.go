package mcp

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/FelipeMiiller/my-memory/internal/auth"
	"github.com/FelipeMiiller/my-memory/internal/store"
)

// HTTPServer implementa o transporte de rede HTTP e Server-Sent Events (SSE) para o protocolo MCP
type HTTPServer struct {
	server      *Server
	addr        string
	corsEnabled bool
	httpServer  *http.Server
	logger      *log.Logger
	startedAt   time.Time
	defaultRepo string
	repoLister  func(ctx context.Context) []RepositorySummary
	static      *StaticHandler
	authGuard   *auth.Guard

	// boundAddr é o endereço efetivamente vinculado (host:port), publicado
	// para que as tools devolvam a URL real do artefato servido (ADR-059 D-5).
	boundAddr string

	mu            sync.RWMutex
	sessions      map[string]chan []byte
	cortex        *CortexState
	llmHTTPClient *http.Client
}

// HTTPServerOptions define as configurações para o servidor HTTP MCP
type HTTPServerOptions struct {
	Addr        string
	CORSEnabled bool
	DefaultRepo string
	// ServedRoot é a raiz publicada pelo transporte: <base>/.mymemory/www/,
	// com app/ (viewer compilada) e graph/ (artefatos de grafo). Vazio usa
	// ServedRoot(".").
	ServedRoot    string
	Logger        *log.Logger
	RepoLister    func(ctx context.Context) []RepositorySummary
	LLMHTTPClient *http.Client
}

// RepositorySummary descreve um repositório indexado no cofre
type RepositorySummary struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Scope      string `json:"scope"`
	DocsCount  int    `json:"docs_count"`
	NodesCount int    `json:"nodes_count"`
	IsDefault  bool   `json:"is_default"`
}

// HealthResponse estrutura os dados retornados pelo endpoint GET /health
type HealthResponse struct {
	Status          string              `json:"status"`
	Name            string              `json:"name"`
	Version         string              `json:"version"`
	ProtocolVersion string              `json:"protocol_version"`
	UptimeSeconds   float64             `json:"uptime_seconds"`
	DefaultRepo     string              `json:"default_repo,omitempty"`
	ToolsCount      int                 `json:"tools_count"`
	ActiveSessions  int                 `json:"active_sessions"`
	Repositories    []RepositorySummary `json:"repositories,omitempty"`
}

// NewHTTPServer cria e configura um servidor HTTP para o protocolo MCP
func NewHTTPServer(srv *Server, opts HTTPServerOptions) *HTTPServer {
	if opts.Addr == "" {
		opts.Addr = ":38400"
	}
	logger := opts.Logger
	if logger == nil {
		logger = log.New(io.Discard, "[mcp-http] ", log.LstdFlags)
	}

	llmClient := opts.LLMHTTPClient
	if llmClient == nil {
		llmClient = &http.Client{Timeout: 30 * time.Second}
	}

	h := &HTTPServer{
		server:        srv,
		addr:          opts.Addr,
		corsEnabled:   opts.CORSEnabled,
		logger:        logger,
		startedAt:     time.Now(),
		defaultRepo:   opts.DefaultRepo,
		repoLister:    opts.RepoLister,
		sessions:      make(map[string]chan []byte),
		static:        NewStaticHandler(opts.ServedRoot, logger),
		cortex:        NewCortexState(),
		llmHTTPClient: llmClient,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", h.handleHealth)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/readyz", h.handleHealth)
	if guard, err := auth.FromEnv(); err == nil && guard != nil {
		mux.HandleFunc("/api/auth/login", guard.LoginHandler)
		mux.HandleFunc("/api/auth/logout", guard.LogoutHandler)
		h.authGuard = guard
	} else if err != nil {
		logger.Printf("auth disabled: %v", err)
	}
	mux.HandleFunc("/sse", h.handleSSE)
	mux.HandleFunc("/message", h.handleMessage)
	mux.HandleFunc("/mcp", h.handleDirectRPC)
	mux.HandleFunc("/api/cortex/chat", h.handleCortexChat)
	mux.HandleFunc("/api/cortex/sessions", h.handleCortexSessions)
	mux.HandleFunc("/api/cortex/tasks", h.handleCortexTasks)
	mux.HandleFunc("/api/cortex/tasks/action", h.handleCortexTasksAction)
	mux.HandleFunc("/api/cortex/memory", h.handleCortexMemory)
	mux.HandleFunc("/api/cortex/skills", h.handleCortexSkills)
	mux.HandleFunc("/api/cortex/config", h.handleCortexConfig)
	mux.HandleFunc("/api/cortex/notes/summary", h.handleCortexNotesSummary)
	mux.HandleFunc("/api/cortex/notes/wikilinks", h.handleCortexNotesWikilinks)
	mux.HandleFunc("/api/cortex/notes/tags", h.handleCortexNotesTags)
	mux.HandleFunc("/api/cortex/proposals", h.handleCortexProposals)

	h.httpServer = &http.Server{
		Addr:         opts.Addr,
		Handler:      h.withAuth(h.withCORS(h.route(mux))),
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 0, // Essencial para manter conexões SSE abertas sem timeout prematuro
		IdleTimeout:  120 * time.Second,
	}

	return h
}

// route separa as quatro rotas do protocolo MCP das rotas estáticas.
//
// A separação é deliberada: o http.ServeMux canonicaliza o path e redireciona
// (301) qualquer path que contenha "..", o que esconderia a tentativa de
// escape da raiz servida. As rotas estáticas recebem o path cru, para que a
// barreira de path traversal responda 404 — nunca o index.html (ADR-059 D-4,
// ADR-060).
func (h *HTTPServer) route(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isProtocolPath(r.URL.Path) {
			mux.ServeHTTP(w, r)
			return
		}
		h.static.ServeHTTP(w, r)
	})
}

// isProtocolPath informa se o path pertence a uma das quatro rotas do
// protocolo MCP. O path com barra final continua pertencendo ao protocolo,
// para preservar o comportamento anterior do mux.
func isProtocolPath(urlPath string) bool {
	switch strings.TrimSuffix(urlPath, "/") {
	case "/health", "/healthz", "/readyz", "/sse", "/message", "/mcp",
		"/api/auth/login", "/api/auth/logout",
		"/api/cortex/chat",
		"/api/cortex/sessions",
		"/api/cortex/tasks",
		"/api/cortex/tasks/action",
		"/api/cortex/memory",
		"/api/cortex/skills",
		"/api/cortex/config",
		"/api/cortex/notes/summary",
		"/api/cortex/notes/wikilinks",
		"/api/cortex/notes/tags",
		"/api/cortex/proposals":
		return true
	}
	return false
}

func (h *HTTPServer) createSession() (string, chan []byte) {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	sessionID := hex.EncodeToString(b)

	ch := make(chan []byte, 64)

	h.mu.Lock()
	defer h.mu.Unlock()
	h.sessions[sessionID] = ch
	return sessionID, ch
}

func (h *HTTPServer) getSession(sessionID string) (chan []byte, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	ch, exists := h.sessions[sessionID]
	return ch, exists
}

func (h *HTTPServer) removeSession(sessionID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ch, exists := h.sessions[sessionID]; exists {
		delete(h.sessions, sessionID)
		close(ch)
	}
}

func (h *HTTPServer) activeSessionsCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.sessions)
}

// handleSSE gerencia o ciclo de vida do stream de eventos Server-Sent Events (SSE)
func (h *HTTPServer) handleSSE(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método não permitido (esperado GET)", http.StatusMethodNotAllowed)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming de Server-Sent Events não suportado pelo cliente ou servidor", http.StatusInternalServerError)
		return
	}

	sessionID, ch := h.createSession()
	defer h.removeSession(sessionID)

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	// Emite o evento inicial "endpoint" conforme exigido pela especificação oficial do MCP
	endpointURI := fmt.Sprintf("/message?sessionId=%s", sessionID)
	fmt.Fprintf(w, "event: endpoint\r\ndata: %s\r\n\r\n", endpointURI)
	flusher.Flush()

	h.logger.Printf("Nova sessão SSE estabelecida: %s", sessionID)

	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			h.logger.Printf("Sessão SSE encerrada pelo cliente: %s", sessionID)
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			fmt.Fprintf(w, "event: message\r\ndata: %s\r\n\r\n", string(msg))
			flusher.Flush()
		}
	}
}

// handleMessage processa requisições JSON-RPC de clientes associados a uma sessão SSE ativa
func (h *HTTPServer) handleMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido (esperado POST)", http.StatusMethodNotAllowed)
		return
	}

	sessionID := r.URL.Query().Get("sessionId")
	if sessionID == "" {
		http.Error(w, "Parâmetro 'sessionId' obrigatório na query string", http.StatusBadRequest)
		return
	}

	ch, exists := h.getSession(sessionID)
	if !exists {
		http.Error(w, fmt.Sprintf("Sessão '%s' não encontrada ou já encerrada", sessionID), http.StatusNotFound)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 10<<20)) // 10 MB limite
	if err != nil {
		http.Error(w, fmt.Sprintf("Erro ao ler corpo da requisição: %v", err), http.StatusBadRequest)
		return
	}

	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		errResp := NewErrorResponse(nil, CodeParseError, "JSON malformado", err.Error())
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(errResp)
		return
	}

	resp := h.server.HandleRequest(r.Context(), &req)

	if resp != nil {
		respBytes, err := json.Marshal(resp)
		if err == nil {
			select {
			case ch <- respBytes:
			default:
				h.logger.Printf("Buffer de canal SSE cheio para sessão %s", sessionID)
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted) // 202 Accepted conforme especificação oficial MCP
			_, _ = w.Write(respBytes)
			return
		}
	}

	w.WriteHeader(http.StatusAccepted)
}

// handleHealth expõe métricas de prontidão, uptime e metadados operacionais
func (h *HTTPServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var repos []RepositorySummary
	if h.repoLister != nil {
		repos = h.repoLister(r.Context())
	}

	res := HealthResponse{
		Status:          "healthy",
		Name:            h.server.Name(),
		Version:         h.server.Version(),
		ProtocolVersion: ProtocolVersion,
		UptimeSeconds:   time.Since(h.startedAt).Seconds(),
		DefaultRepo:     h.defaultRepo,
		ToolsCount:      len(h.server.GetTools()),
		ActiveSessions:  h.activeSessionsCount(),
		Repositories:    repos,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(res)
}

// handleDirectRPC provê um endpoint RPC direto e sem estado para clientes HTTP simples
func (h *HTTPServer) handleDirectRPC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido (esperado POST)", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 10<<20))
	if err != nil {
		http.Error(w, "Erro ao ler corpo", http.StatusBadRequest)
		return
	}

	var req Request
	if err := json.Unmarshal(body, &req); err != nil {
		errResp := NewErrorResponse(nil, CodeParseError, "JSON malformado", err.Error())
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(errResp)
		return
	}

	resp := h.server.HandleRequest(r.Context(), &req)
	w.Header().Set("Content-Type", "application/json")
	if resp == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	_ = json.NewEncoder(w).Encode(resp)
}

// withCORS adiciona cabeçalhos CORS e responde preflight OPTIONS
func (h *HTTPServer) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if h.corsEnabled {
			// A baseline de seguranca vale para o preflight tambem: ele responde
			// antes do handler estatico, que e quem a aplica nas demais rotas.
			applySecurityHeaders(w)
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, X-Cortex-Client")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// Serve inicia o servidor aceitando conexões a partir de um net.Listener já vinculado
func (h *HTTPServer) Serve(l net.Listener) error {
	h.publishBoundAddr(l.Addr().String())
	h.logger.Printf("Servidor MCP escutando em %s", l.Addr().String())
	return h.httpServer.Serve(l)
}

// ListenAndServe inicia a escuta no endereço configurado.
//
// O listener é criado aqui e o serviço segue pelo mesmo caminho de Serve, de
// modo que os dois caminhos publiquem o mesmo endereço efetivamente vinculado
// (ADR-059 D-5).
func (h *HTTPServer) ListenAndServe() error {
	ln, err := net.Listen("tcp", h.addr)
	if err != nil {
		h.logger.Printf("Falha ao escutar em %s: %v", h.addr, err)
		return err
	}
	return h.Serve(ln)
}

// publishBoundAddr publica o endereço efetivamente vinculado. O caminho
// Serve(l) conhece a porta concreta mesmo quando o pedido foi ":0" ou
// ":38400", porque vem do net.Listener real.
func (h *HTTPServer) publishBoundAddr(addr string) {
	h.mu.Lock()
	h.boundAddr = addr
	h.mu.Unlock()

	base := baseURLFromAddr(addr)
	h.logger.Printf("Endereço base publicado: %s", base)
	if h.server != nil {
		h.server.SetBaseURL(base)
	}
}

// BaseURL devolve a URL base do transporte HTTP ("http://host:port"), ou string
// vazia enquanto o servidor não vinculou a porta.
func (h *HTTPServer) BaseURL() string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return baseURLFromAddr(h.boundAddr)
}

// baseURLFromAddr converte o endereço vinculado ("host:port") na URL base
// publicada ao cliente. Host vazio ou curinga vira loopback, porque a URL
// precisa ser clicável.
func baseURLFromAddr(addr string) string {
	if addr == "" {
		return ""
	}

	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}

	switch host {
	case "", "0.0.0.0", "::", "[::]":
		host = "127.0.0.1"
	}

	return "http://" + net.JoinHostPort(host, port)
}

// SetLLMHTTPClient injeta um *http.Client customizado para chamadas ao provedor LLM (útil em testes).
func (h *HTTPServer) SetLLMHTTPClient(c *http.Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c == nil {
		h.llmHTTPClient = &http.Client{Timeout: 30 * time.Second}
		return
	}
	h.llmHTTPClient = c
}

func (h *HTTPServer) getLLMHTTPClient() *http.Client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.llmHTTPClient != nil {
		return h.llmHTTPClient
	}
	return &http.Client{Timeout: 30 * time.Second}
}

func (h *HTTPServer) cortexBackends() (*sql.DB, *store.PostgresStore) {
	if h == nil || h.server == nil {
		return nil, nil
	}
	return h.server.StorageBackends()
}

// Shutdown encerra graciosamente o servidor HTTP e fecha as sessões ativas
func (h *HTTPServer) Shutdown(ctx context.Context) error {
	h.mu.Lock()
	for id, ch := range h.sessions {
		delete(h.sessions, id)
		close(ch)
	}
	h.mu.Unlock()

	return h.httpServer.Shutdown(ctx)
}

func (h *HTTPServer) withAuth(next http.Handler) http.Handler {
	if h.authGuard == nil {
		return next
	}
	return h.authGuard.Middleware(next)
}
