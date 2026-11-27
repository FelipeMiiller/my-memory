package mcp

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/FelipeMiiller/my-memory/internal/db"
	"github.com/FelipeMiiller/my-memory/internal/staleness"
	"github.com/FelipeMiiller/my-memory/internal/store"
)

// ProtocolVersion versÃ£o do protocolo MCP suportada
const ProtocolVersion = "2024-11-05"

// HandlerFunc processa uma requisiÃ§Ã£o JSON-RPC genÃ©rica
type HandlerFunc func(ctx context.Context, params json.RawMessage) (any, error)

// Tool representa uma ferramenta MCP declarada ao cliente
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	InputSchema map[string]any `json:"inputSchema"`
}

// ToolHandlerFunc executa uma ferramenta especÃ­fica
type ToolHandlerFunc func(ctx context.Context, args json.RawMessage) (any, error)

// Implementation descreve o nome e versÃ£o do servidor ou cliente
type Implementation struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// ServerCapabilities declara o que o servidor suporta
type ServerCapabilities struct {
	Tools *ToolsCapability `json:"tools,omitempty"`
}

type ToolsCapability struct {
	ListChanged bool `json:"listChanged,omitempty"`
}

// InitializeParams parÃ¢metros recebidos no handshake
type InitializeParams struct {
	ProtocolVersion string         `json:"protocolVersion"`
	Capabilities    map[string]any `json:"capabilities"`
	ClientInfo      Implementation `json:"clientInfo"`
}

// InitializeResult resultado enviado de volta no handshake
type InitializeResult struct {
	ProtocolVersion string             `json:"protocolVersion"`
	Capabilities    ServerCapabilities `json:"capabilities"`
	ServerInfo      Implementation     `json:"serverInfo"`
}

// Server gerencia o loop de mensagens e ciclo de vida do servidor MCP
type Server struct {
	name              string
	version           string
	reader            *MessageReader
	writer            *MessageWriter
	logger            *log.Logger
	handlers          map[string]HandlerFunc
	tools             []Tool
	toolHandlers      map[string]ToolHandlerFunc
	stalenessDetector *staleness.Detector
	vaultAccess       *VaultAccess
	proposals         []NoteProposal
	proposalPG        *store.PostgresStore
	proposalSQLite    *sql.DB
	defaultRepository string
	cerebroPath       string
	baseURL           string
	mu                sync.RWMutex
	initialized       bool
}

// NewServer cria um servidor MCP configurado
func NewServer(name, version string, in io.Reader, out io.Writer, errLog io.Writer) *Server {
	if errLog == nil {
		errLog = io.Discard
	}

	s := &Server{
		name:         name,
		version:      version,
		reader:       NewMessageReader(in),
		writer:       NewMessageWriter(out),
		logger:       log.New(errLog, "[mcp] ", log.LstdFlags),
		handlers:     make(map[string]HandlerFunc),
		tools:        make([]Tool, 0),
		toolHandlers: make(map[string]ToolHandlerFunc),
	}

	s.RegisterHandler("initialize", s.handleInitialize)
	s.RegisterHandler("notifications/initialized", s.handleInitialized)
	s.RegisterHandler("ping", s.handlePing)
	s.RegisterHandler("tools/list", s.handleToolsList)
	s.RegisterHandler("tools/call", s.handleToolsCall)

	s.RegisterTool(ToolMemorySearch, NewMemorySearchHandler(nil))
	s.RegisterTool(ToolMemoryGetNeighbors, NewMemoryNeighborsHandler(nil))
	s.RegisterTool(ToolMemoryExportCanvas, NewMemoryExportCanvasHandler(nil))
	s.RegisterTool(ToolMemoryGetHubs, NewMemoryGetHubsHandler(nil))
	s.RegisterTool(ToolMemoryGetInsights, NewMemoryGetInsightsHandler(nil))
	s.RegisterTool(ToolMemoryDoctor, NewMemoryDoctorHandler(nil, nil))
	s.RegisterTool(ToolMemoryWriteNote, newMemoryWriteNoteHandler(nil, ".", s.AddProposal, s.DefaultRepository, s.CerebroPath))
	s.RegisterTool(ToolMemoryAppendSection, newMemoryAppendSectionHandler(nil, ".", s.AddProposal, s.DefaultRepository, s.CerebroPath))
	s.RegisterTool(ToolMemoryCompileNote, newMemoryCompileNoteHandler(nil, nil, ".", s.AddProposal, s.DefaultRepository, s.CerebroPath))
	s.RegisterTool(ToolMemoryVisualizeGraph, NewMemoryVisualizeGraphHandler(nil, ".", s.BaseURL))
	s.RegisterTool(ToolMemoryGetClusters, NewMemoryGetClustersHandler(nil))
	s.RegisterTool(ToolMemoryGetImpact, NewMemoryGetImpactHandler(nil))
	s.RegisterTool(ToolMemoryInspectNode, NewMemoryInspectNodeHandler(nil))
	s.RegisterTool(ToolMemoryFindPath, NewMemoryFindPathHandler(nil))
	s.RegisterTool(ToolMemoryPackContext, NewMemoryPackContextHandler(nil))
	s.RegisterTool(ToolMemoryOpenNode, NewMemoryOpenNodeHandler(nil, "", "", nil))
	s.RegisterTool(ToolMemoryGetDrift, NewMemoryGetDriftHandler(nil))
	s.RegisterTool(ToolMemoryReconcile, NewMemoryReconcileHandler(nil))
	s.RegisterTool(ToolMemoryCodeSearch, NewMemoryCodeSearchHandler(nil))
	s.RegisterTool(ToolMemoryCodeNeighbors, NewMemoryCodeNeighborsHandler(nil))
	// ADR-057: superfície de leitura do vault, paridade com `mem files`,
	// `mem read`, `mem outline` e `mem file`. Os executores entram depois, em
	// SetVaultAccess, quando o engine do servidor está resolvido.
	s.RegisterTool(ToolMemoryListFiles, NewMemoryListFilesHandler(nil))
	s.RegisterTool(ToolMemoryReadNote, NewMemoryReadNoteHandler(nil, nil))
	s.RegisterTool(ToolMemoryNoteOutline, NewMemoryNoteOutlineHandler(nil, nil, nil))
	s.RegisterTool(ToolMemoryFileMetadata, NewMemoryFileMetadataHandler(nil))
	// Paridade com `mem tags` e `mem tag`: o inventário de tags do vault e a
	// consulta de uma tag com as suas descendentes.
	s.RegisterTool(ToolMemoryGetTags, NewMemoryGetTagsHandler(nil, nil))
	s.RegisterTool(ToolMemoryGetTag, NewMemoryGetTagHandler(nil, nil))

	return s
}

// SetStalenessDetector configura o detector de integridade e staleness do vault
func (s *Server) SetStalenessDetector(d *staleness.Detector) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stalenessDetector = d
}

// CodeAccess carrega os executores do code graph (ADR-061).
//
// NewServer publica os schemas das tools de código; os executores entram
// depois, em SetCodeAccess, quando o engine do servidor está resolvido —
// sem eles as tools respondem "indisponível".
type CodeAccess struct {
	// Search executa memory_code_search.
	Search CodeSearchFunc
	// Neighbors executa memory_code_neighbors.
	Neighbors CodeNeighborsFunc
}

// SetCodeAccess registra os executores do code graph no servidor MCP.
func (s *Server) SetCodeAccess(access CodeAccess) {
	s.RegisterTool(ToolMemoryCodeSearch, NewMemoryCodeSearchHandler(access.Search))
	s.RegisterTool(ToolMemoryCodeNeighbors, NewMemoryCodeNeighborsHandler(access.Neighbors))
}

// SetBaseURL publica o endereço base do transporte HTTP (ex:
// "http://127.0.0.1:38400"). O transporte HTTP chama este método quando
// vincula a porta, e as tools usam o valor para devolver a URL servida do
// artefato (ADR-059 D-5).
//
// Sem transporte HTTP ativo, o valor é vazio e a tool devolve apenas o
// caminho do arquivo, sem erro.
func (s *Server) SetBaseURL(baseURL string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.baseURL = baseURL
}

// BaseURL retorna o endereço base publicado pelo transporte HTTP, ou string
// vazia quando o transporte não está ativo.
func (s *Server) BaseURL() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.baseURL
}

// VaultAccess retorna os acessos de leitura configurados para o vault, ou nil.
func (s *Server) VaultAccess() *VaultAccess {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.vaultAccess
}

// SetDefaultRepository configura o repositório padrão usado pelos handlers de escrita (ADR-069).
func (s *Server) SetDefaultRepository(repo string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.defaultRepository = strings.TrimSpace(repo)
}

// DefaultRepository retorna o repositório padrão configurado no servidor MCP.
func (s *Server) DefaultRepository() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.defaultRepository
}

// SetCerebroPath configura o caminho local do Cérebro Central (Global Brain) resolvido para escrita MCP.
func (s *Server) SetCerebroPath(p string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cerebroPath = strings.TrimSpace(p)
}

// CerebroPath retorna o caminho local do Cérebro Central configurado no servidor MCP.
func (s *Server) CerebroPath() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cerebroPath
}

// SetProposalBackend configura os bancos de persistência para propostas ADR-069 e tabelas Cortex (ADR-073).
func (s *Server) SetProposalBackend(pgStore *store.PostgresStore, sqliteDB *sql.DB) {
	if sqliteDB != nil {
		_ = db.EnsureProposalTables(context.Background(), sqliteDB)
		_ = db.EnsureCortexTables(context.Background(), sqliteDB)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.proposalPG = pgStore
	s.proposalSQLite = sqliteDB
}

// StorageBackends retorna os backends ativos configurados no servidor MCP (SQLite e PostgreSQL).
func (s *Server) StorageBackends() (*sql.DB, *store.PostgresStore) {
	if s == nil {
		return nil, nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.proposalSQLite, s.proposalPG
}

// AddProposal registra uma proposta de alteração de Markdown para revisão humana (ADR-069).
func (s *Server) AddProposal(p NoteProposal) {
	if err := s.AddProposalWithError(p); err != nil && s.logger != nil {
		s.logger.Printf("erro ao persistir proposta %q: %v", p.ID, err)
	}
}

// AddProposalWithError valida, normaliza e persiste uma proposta no backend configurado (PostgreSQL/SQLite) ou em RAM como fallback.
func (s *Server) AddProposalWithError(p NoteProposal) error {
	norm, err := normalizeNoteProposal(p)
	if err != nil {
		return err
	}

	s.mu.RLock()
	pg := s.proposalPG
	sq := s.proposalSQLite
	s.mu.RUnlock()

	if pg == nil && sq == nil {
		s.mu.Lock()
		s.proposals = append(s.proposals, norm)
		s.mu.Unlock()
		return nil
	}

	ctx := context.Background()
	rec := proposalToRecord(norm)
	if pg != nil {
		if err := pg.InsertProposal(ctx, rec); err != nil {
			return err
		}
	}
	if sq != nil {
		if err := db.InsertProposal(ctx, sq, rec); err != nil {
			return err
		}
	}
	return nil
}

// ListProposals retorna propostas persistidas (filtráveis por repository e status).
func (s *Server) ListProposals(ctx context.Context, repository, status string) ([]NoteProposal, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	s.mu.RLock()
	pg := s.proposalPG
	sq := s.proposalSQLite
	s.mu.RUnlock()

	if pg != nil {
		recs, err := pg.ListProposals(ctx, repository, status)
		if err != nil {
			return nil, err
		}
		return recordsToProposals(recs), nil
	}
	if sq != nil {
		recs, err := db.ListProposals(ctx, sq, repository, status)
		if err != nil {
			return nil, err
		}
		return recordsToProposals(recs), nil
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	repoFilter := strings.TrimSpace(repository)
	statusFilter := strings.TrimSpace(status)
	out := make([]NoteProposal, 0, len(s.proposals))
	for _, p := range s.proposals {
		if repoFilter != "" && p.Repository != repoFilter {
			continue
		}
		if statusFilter != "" && p.Status != statusFilter {
			continue
		}
		out = append(out, cloneNoteProposal(p))
	}
	return out, nil
}

// Proposals retorna uma cópia das propostas registradas nesta instância ou persistidas no banco.
func (s *Server) Proposals() []NoteProposal {
	list, err := s.ListProposals(context.Background(), "", "")
	if err != nil {
		if s.logger != nil {
			s.logger.Printf("erro ao listar propostas: %v", err)
		}
		return []NoteProposal{}
	}
	return list
}

// UpdateProposalStatus atualiza o status de uma proposta existente no backend configurado.
func (s *Server) UpdateProposalStatus(ctx context.Context, id, status string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	cleanID := strings.TrimSpace(id)
	cleanStatus := strings.TrimSpace(status)
	if cleanID == "" || cleanStatus == "" {
		return fmt.Errorf("id e status são obrigatórios")
	}

	s.mu.RLock()
	pg := s.proposalPG
	sq := s.proposalSQLite
	s.mu.RUnlock()

	if pg == nil && sq == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		for i := range s.proposals {
			if s.proposals[i].ID == cleanID {
				s.proposals[i].Status = cleanStatus
				return nil
			}
		}
		return fmt.Errorf("proposta %q não encontrada: %w", cleanID, sql.ErrNoRows)
	}

	if pg != nil {
		if err := pg.UpdateProposalStatus(ctx, cleanID, cleanStatus); err != nil {
			return err
		}
	}
	if sq != nil {
		if err := db.UpdateProposalStatus(ctx, sq, cleanID, cleanStatus); err != nil {
			return err
		}
	}
	return nil
}

func normalizeNoteProposal(p NoteProposal) (NoteProposal, error) {
	files := p.TargetFiles
	if len(files) == 0 && strings.TrimSpace(p.TargetPath) != "" {
		files = []string{p.TargetPath}
	}
	rec := store.NoteProposalRecord{
		ID:          p.ID,
		Repository:  p.Repository,
		TargetFiles: files,
		Operation:   p.Operation,
		Title:       p.Title,
		Heading:     p.Heading,
		Content:     p.Content,
		Status:      p.Status,
		CreatedAt:   p.CreatedAt,
	}
	if strings.TrimSpace(rec.ID) == "" {
		rec.ID = newCortexID("prop")
	}
	if strings.TrimSpace(rec.Repository) == "" {
		rec.Repository = "repo_local"
	}
	if strings.TrimSpace(rec.Operation) == "" {
		rec.Operation = "write"
	}
	if strings.TrimSpace(rec.CreatedAt) == "" {
		rec.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	prepared, _, err := store.PrepareProposalRecord(rec)
	if err != nil {
		return NoteProposal{}, err
	}
	return recordToProposal(prepared), nil
}

func proposalToRecord(p NoteProposal) store.NoteProposalRecord {
	files := p.TargetFiles
	if len(files) == 0 && strings.TrimSpace(p.TargetPath) != "" {
		files = []string{p.TargetPath}
	}
	return store.NoteProposalRecord{
		ID:          p.ID,
		Repository:  p.Repository,
		TargetFiles: append([]string(nil), files...),
		Operation:   p.Operation,
		Title:       p.Title,
		Heading:     p.Heading,
		Content:     p.Content,
		Status:      p.Status,
		CreatedAt:   p.CreatedAt,
	}
}

func recordToProposal(rec store.NoteProposalRecord) NoteProposal {
	files := append([]string(nil), rec.TargetFiles...)
	if files == nil {
		files = []string{}
	}
	targetPath := ""
	if len(files) > 0 {
		targetPath = files[0]
	}
	return NoteProposal{
		ID:          rec.ID,
		Repository:  rec.Repository,
		TargetFiles: files,
		TargetPath:  targetPath,
		Operation:   rec.Operation,
		Title:       rec.Title,
		Heading:     rec.Heading,
		Content:     rec.Content,
		Status:      rec.Status,
		CreatedAt:   rec.CreatedAt,
	}
}

func recordsToProposals(recs []store.NoteProposalRecord) []NoteProposal {
	out := make([]NoteProposal, 0, len(recs))
	for _, rec := range recs {
		out = append(out, recordToProposal(rec))
	}
	return out
}

func cloneNoteProposal(p NoteProposal) NoteProposal {
	cp := p
	if cp.TargetFiles == nil {
		cp.TargetFiles = []string{}
	} else {
		cp.TargetFiles = append([]string(nil), cp.TargetFiles...)
	}
	if cp.TargetPath == "" && len(cp.TargetFiles) > 0 {
		cp.TargetPath = cp.TargetFiles[0]
	}
	return cp
}

// RegisterHandler registra um método JSON-RPC customizado
func (s *Server) RegisterHandler(method string, h HandlerFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[method] = h
}

// Run executa o loop de leitura e despacho de mensagens até EOF ou cancelamento do contexto
func (s *Server) Run(ctx context.Context) error {
	s.logger.Printf("Servidor MCP '%s' v%s iniciado", s.name, s.version)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		req, err := s.reader.ReadRequest()
		if err != nil {
			if err == io.EOF {
				s.logger.Println("Cliente desconectou (EOF)")
				return nil
			}

			if rpcErr, ok := err.(*Error); ok {
				_ = s.writer.WriteResponse(NewErrorResponse(nil, rpcErr.Code, rpcErr.Message, rpcErr.Data))
				continue
			}

			s.logger.Printf("Erro de leitura: %v", err)
			return err
		}

		s.dispatch(ctx, req)
	}
}

// HandleRequest processa uma requisição JSON-RPC e retorna a resposta MCP correspondente
func (s *Server) HandleRequest(ctx context.Context, req *Request) *Response {
	s.mu.RLock()
	handler, exists := s.handlers[req.Method]
	s.mu.RUnlock()

	if !exists {
		if req.IsNotification() {
			return nil
		}
		return NewErrorResponse(req.ID, CodeMethodNotFound, fmt.Sprintf("Método '%s' não encontrado", req.Method), nil)
	}

	result, err := handler(ctx, req.Params)
	if req.IsNotification() {
		return nil
	}

	if err != nil {
		if mcpErr, ok := err.(*Error); ok {
			return NewErrorResponse(req.ID, mcpErr.Code, mcpErr.Message, mcpErr.Data)
		}
		return NewErrorResponse(req.ID, CodeInternalError, err.Error(), nil)
	}

	return NewSuccessResponse(req.ID, result)
}

// Name retorna o nome configurado do servidor MCP
func (s *Server) Name() string {
	return s.name
}

// Version retorna a versão do servidor MCP
func (s *Server) Version() string {
	return s.version
}

func (s *Server) dispatch(ctx context.Context, req *Request) {
	resp := s.HandleRequest(ctx, req)
	if resp != nil {
		_ = s.writer.WriteResponse(resp)
	}
}

func (s *Server) handleInitialize(ctx context.Context, params json.RawMessage) (any, error) {
	s.mu.Lock()
	s.initialized = true
	s.mu.Unlock()

	protoVer := ProtocolVersion
	if len(params) > 0 {
		var initParams InitializeParams
		if err := json.Unmarshal(params, &initParams); err == nil && initParams.ProtocolVersion != "" {
			reqVer := strings.TrimSpace(initParams.ProtocolVersion)
			// Suporte a 2025-06-18 (introdução do structuredContent) e 2024-11-05 (baseline) (ADR-067, ISSUE-023)
			if reqVer == "2025-06-18" || reqVer == "2024-11-05" {
				protoVer = reqVer
			}
		}
	}

	return InitializeResult{
		ProtocolVersion: protoVer,
		Capabilities: ServerCapabilities{
			Tools: &ToolsCapability{ListChanged: false},
		},
		ServerInfo: Implementation{
			Name:    s.name,
			Version: s.version,
		},
	}, nil
}

func (s *Server) handleInitialized(ctx context.Context, params json.RawMessage) (any, error) {
	s.logger.Println("Cliente confirmou inicialização")
	return nil, nil
}

func (s *Server) handlePing(ctx context.Context, params json.RawMessage) (any, error) {
	return map[string]any{}, nil
}
