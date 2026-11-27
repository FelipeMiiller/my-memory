package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/FelipeMiiller/my-memory/internal/compiler"
	"github.com/FelipeMiiller/my-memory/internal/parser"
	"github.com/FelipeMiiller/my-memory/internal/store"
	"github.com/FelipeMiiller/my-memory/internal/writer"
)

// NoteProposal representa uma proposta de criação/edição de Markdown gerada
// pelo MCP quando o alvo pertence a um repositório de código (ADR-069).
type NoteProposal struct {
	ID          string   `json:"id"`
	Repository  string   `json:"repository"`
	TargetFiles []string `json:"target_files"`
	TargetPath  string   `json:"target_path,omitempty"`
	Operation   string   `json:"operation"`
	Title       string   `json:"title,omitempty"`
	Heading     string   `json:"heading,omitempty"`
	Content     string   `json:"content"`
	Status      string   `json:"status"`
	CreatedAt   string   `json:"created_at"`
}

// ProposalRecorder registra uma proposta de alteração para revisão humana.
type ProposalRecorder func(NoteProposal)

// isCentralRepository identifica se o repositório alvo é o Cérebro (repo_central / central).
func isCentralRepository(repository string) bool {
	repo := strings.ToLower(strings.TrimSpace(repository))
	return repo == "repo_central" || repo == "central"
}

// isCodeRepositoryTarget verifica se o repositório alvo é um repositório de código
// sujeito à imutabilidade de Markdown pelo MCP (ADR-069). Apenas o Cérebro
// (`repo_central` / `central`) permite escrita direta em `.md`; vazio falha fechado.
func isCodeRepositoryTarget(repository string) bool {
	return !isCentralRepository(repository)
}

// resolveWriteGuard aplica a guarda ADR-069 em todas as ferramentas de escrita:
//  1. Resolve repository efetivo (arg explícito ou defaultRepository do servidor).
//  2. Qualquer repositório != repo_central/central bloqueia escrita em disco e gera proposta.
//  3. Quando repository efetivo é vazio, exige vaultRoot explícito (!= "" e != ".")
//     — protegendo contra escrita acidental no diretório corrente (".").
func resolveWriteGuard(rawRepo string, defaultRepoFn func() string, rawVaultRoot, defaultVaultRoot string) (bool, string) {
	effectiveRepo := strings.TrimSpace(rawRepo)
	if effectiveRepo == "" && defaultRepoFn != nil {
		effectiveRepo = strings.TrimSpace(defaultRepoFn())
	}

	if effectiveRepo != "" {
		return isCodeRepositoryTarget(effectiveRepo), effectiveRepo
	}

	trimmedRawVault := strings.TrimSpace(rawVaultRoot)
	trimmedDefaultVault := strings.TrimSpace(defaultVaultRoot)
	if trimmedRawVault == "" && (trimmedDefaultVault == "" || trimmedDefaultVault == ".") {
		return true, "repo_local"
	}
	if trimmedRawVault == "." {
		return true, "repo_local"
	}
	return false, ""
}

func resolveTargetVaultRoot(rawVaultRoot, defaultVaultRoot, resolvedRepo string, cerebroPathFn func() string) string {
	if trimmed := strings.TrimSpace(rawVaultRoot); trimmed != "" {
		return trimmed
	}
	if isCentralRepository(resolvedRepo) && cerebroPathFn != nil {
		if cp := strings.TrimSpace(cerebroPathFn()); cp != "" {
			return cp
		}
	}
	if trimmed := strings.TrimSpace(defaultVaultRoot); trimmed != "" {
		return trimmed
	}
	return "."
}

func formatProposalMarkdown(prop NoteProposal) string {
	trimmed := strings.TrimSpace(prop.Content)
	if strings.HasPrefix(trimmed, "---\n") && strings.Contains(trimmed, "proposta:") {
		return prop.Content
	}

	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("proposta: true\n")
	b.WriteString(fmt.Sprintf("repository: %s\n", prop.Repository))
	b.WriteString(fmt.Sprintf("operation: %s\n", prop.Operation))
	b.WriteString(fmt.Sprintf("status: %s\n", prop.Status))
	if prop.Title != "" {
		b.WriteString(fmt.Sprintf("title: %q\n", prop.Title))
	}
	if prop.Heading != "" {
		b.WriteString(fmt.Sprintf("heading: %q\n", prop.Heading))
	}
	b.WriteString("target_files:\n")
	for _, tf := range prop.TargetFiles {
		b.WriteString(fmt.Sprintf("  - %s\n", tf))
	}
	b.WriteString("tags:\n")
	b.WriteString("  - proposta\n")
	b.WriteString("---\n\n")
	b.WriteString("#proposta\n\n")
	b.WriteString(prop.Content)
	return b.String()
}

func recordCodeRepoProposal(recorder ProposalRecorder, repo, targetPath, op, title, heading, content string) (CallToolResult, error) {
	relPath, err := store.NormalizeProposalPath(targetPath)
	if err != nil {
		return CallToolResult{}, NewError(CodeInvalidParams, fmt.Sprintf("Caminho alvo inválido para proposta (ADR-069/ADR-073): %v", err), nil)
	}

	resolvedRepo := strings.TrimSpace(repo)
	if resolvedRepo == "" {
		resolvedRepo = "repo_local"
	}

	prop := NoteProposal{
		ID:          newCortexID("prop"),
		Repository:  resolvedRepo,
		TargetFiles: []string{relPath},
		TargetPath:  relPath,
		Operation:   op,
		Title:       title,
		Heading:     heading,
		Content:     content,
		Status:      "pending_review",
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	prop.Content = formatProposalMarkdown(prop)
	if recorder != nil {
		recorder(prop)
	}
	msg := fmt.Sprintf(
		"## 🛡️ Escrita Direta Bloqueada (ADR-069)\n\n"+
			"O repositório `%s` é um repositório de código imutável pelo MCP. "+
			"Nenhuma alteração foi gravada em disco.\n\n"+
			"- **Proposta ID:** `%s`\n"+
			"- **proposta:** `true`\n"+
			"- **target_files:** `[\"%s\"]`\n"+
			"- **Arquivo Alvo:** `%s`\n"+
			"- **Operação:** `%s`\n"+
			"- **Status:** `%s` (aguardando revisão humana no Cérebro)\n"+
			"- **Tag:** `#proposta`",
		prop.Repository, prop.ID, relPath, prop.TargetPath, prop.Operation, prop.Status,
	)
	return NewStructuredResult(msg, prop), nil
}

// RawRelation auxilia o unmarshaling de relações em tools/call
type RawRelation struct {
	Target   string `json:"target"`
	Relation string `json:"relation"`
}

// NewMemoryWriteNoteHandler cria o handler executor para memory_write_note
func NewMemoryWriteNoteHandler(engine *compiler.SyncEngine, defaultVaultRoot string) ToolHandlerFunc {
	return NewMemoryWriteNoteHandlerWithProposals(engine, defaultVaultRoot, nil)
}

// NewMemoryWriteNoteHandlerWithProposals cria o handler de escrita aplicando imutabilidade ADR-069.
func NewMemoryWriteNoteHandlerWithProposals(engine *compiler.SyncEngine, defaultVaultRoot string, recorder ProposalRecorder) ToolHandlerFunc {
	return newMemoryWriteNoteHandler(engine, defaultVaultRoot, recorder, nil, nil)
}

func newMemoryWriteNoteHandler(engine *compiler.SyncEngine, defaultVaultRoot string, recorder ProposalRecorder, defaultRepoFn func() string, cerebroPathFn func() string) ToolHandlerFunc {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var raw struct {
			Path       string        `json:"path"`
			Title      string        `json:"title"`
			Content    string        `json:"content"`
			Tags       []string      `json:"tags"`
			Aliases    []string      `json:"aliases"`
			NoteType   string        `json:"note_type"`
			Relations  []RawRelation `json:"relations"`
			Overwrite  bool          `json:"overwrite"`
			Repository string        `json:"repository"`
			VaultRoot  string        `json:"vault_root"`
			// IfMatch is the ADR-044 precondition parameter. nil means
			// "no precondition" (auto-increments revision). When specified,
			// enforces expected_revision == current_revision, returning 409 Conflict
			// and emitting conflict.detected event on mismatch.
			IfMatch *int64 `json:"if_match,omitempty"`
		}

		if len(args) == 0 {
			return nil, NewError(CodeInvalidParams, "Parâmetros obrigatórios ausentes ('path' e 'content')", nil)
		}

		if err := json.Unmarshal(args, &raw); err != nil {
			return nil, NewError(CodeInvalidParams, fmt.Sprintf("Erro ao decodificar argumentos de memory_write_note: %v", err), nil)
		}

		if strings.TrimSpace(raw.Path) == "" {
			return nil, NewError(CodeInvalidParams, "O parâmetro 'path' é obrigatório", nil)
		}
		if strings.TrimSpace(raw.Content) == "" {
			return nil, NewError(CodeInvalidParams, "O parâmetro 'content' não pode ser vazio", nil)
		}

		blocked, resolvedRepo := resolveWriteGuard(raw.Repository, defaultRepoFn, raw.VaultRoot, defaultVaultRoot)
		if blocked {
			return recordCodeRepoProposal(recorder, resolvedRepo, raw.Path, "write", raw.Title, "", raw.Content)
		}

		vRoot := resolveTargetVaultRoot(raw.VaultRoot, defaultVaultRoot, resolvedRepo, cerebroPathFn)

		var parserEdges []parser.EdgeConnection
		for _, r := range raw.Relations {
			target := strings.TrimSpace(r.Target)
			if target != "" {
				rel := strings.TrimSpace(r.Relation)
				if rel == "" {
					rel = "links_to"
				}
				parserEdges = append(parserEdges, parser.EdgeConnection{
					Target:          target,
					Relation:        rel,
					EpistemicStatus: "EXTRACTED",
					Weight:          1.0,
				})
			}
		}

		noteRes, idxRes, err := compiler.WriteAndSyncNoteWithRevision(
			ctx,
			engine,
			vRoot,
			raw.Path,
			raw.Title,
			raw.Content,
			raw.Tags,
			raw.Aliases,
			raw.NoteType,
			parserEdges,
			raw.Overwrite,
			raw.IfMatch,
			"agent:mcp",
		)
		if err != nil {
			if errors.Is(err, writer.ErrPreconditionFailed) {
				return CallToolResult{
					IsError: true,
					Content: []ToolContent{{
						Type: "text",
						Text: fmt.Sprintf("❌ Conflito de revisão (409 Conflict): %v", err),
					}},
				}, nil
			}
			return CallToolResult{
				IsError: true,
				Content: []ToolContent{{
					Type: "text",
					Text: fmt.Sprintf("❌ Erro ao gravar nota: %v", err),
				}},
			}, nil
		}

		var sb strings.Builder
		sb.WriteString("## ✅ Nota Gravada e Sincronizada com Sucesso\n\n")
		sb.WriteString(fmt.Sprintf("- **Caminho:** `%s`\n", noteRes.Path))
		sb.WriteString(fmt.Sprintf("- **Título:** %s\n", noteRes.Title))
		sb.WriteString(fmt.Sprintf("- **Tipo:** `%s`\n", noteRes.Type))
		sb.WriteString(fmt.Sprintf("- **SHA-256:** `%s`\n", noteRes.SHA256))
		if noteRes.Revision > 0 {
			sb.WriteString(fmt.Sprintf("- **Revisão:** `%d`\n", noteRes.Revision))
		}
		if len(noteRes.Tags) > 0 {
			sb.WriteString(fmt.Sprintf("- **Tags:** %s\n", strings.Join(noteRes.Tags, ", ")))
		}
		if len(noteRes.Aliases) > 0 {
			sb.WriteString(fmt.Sprintf("- **Aliases:** %s\n", strings.Join(noteRes.Aliases, ", ")))
		}
		sb.WriteString(fmt.Sprintf("- **Arestas de Grafo:** %d conexões extraídas\n", noteRes.EdgesCount))
		if idxRes != nil {
			sb.WriteString(fmt.Sprintf("- **Status da Indexação:** `%s` (duração: %v)\n", idxRes.Action, idxRes.Duration))
		}
		if noteRes.Overwritten {
			sb.WriteString("- **Sobrescrita:** Sim (arquivo pré-existente substituído)\n")
		}

		return NewTextResult(strings.TrimSpace(sb.String())), nil
	}
}

// NewMemoryAppendSectionHandler cria o handler executor para memory_append_section
func NewMemoryAppendSectionHandler(engine *compiler.SyncEngine, defaultVaultRoot string) ToolHandlerFunc {
	return NewMemoryAppendSectionHandlerWithProposals(engine, defaultVaultRoot, nil)
}

// NewMemoryAppendSectionHandlerWithProposals cria o handler de append aplicando imutabilidade ADR-069.
func NewMemoryAppendSectionHandlerWithProposals(engine *compiler.SyncEngine, defaultVaultRoot string, recorder ProposalRecorder) ToolHandlerFunc {
	return newMemoryAppendSectionHandler(engine, defaultVaultRoot, recorder, nil, nil)
}

func newMemoryAppendSectionHandler(engine *compiler.SyncEngine, defaultVaultRoot string, recorder ProposalRecorder, defaultRepoFn func() string, cerebroPathFn func() string) ToolHandlerFunc {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var raw struct {
			Path            string `json:"path"`
			Heading         string `json:"heading"`
			Content         string `json:"content"`
			CreateIfMissing *bool  `json:"create_if_missing"`
			Repository      string `json:"repository"`
			VaultRoot       string `json:"vault_root"`
			IfMatch         *int64 `json:"if_match,omitempty"`
		}

		if len(args) == 0 {
			return nil, NewError(CodeInvalidParams, "Parâmetros obrigatórios ausentes ('path', 'heading', 'content')", nil)
		}

		if err := json.Unmarshal(args, &raw); err != nil {
			return nil, NewError(CodeInvalidParams, fmt.Sprintf("Erro ao decodificar argumentos de memory_append_section: %v", err), nil)
		}

		if strings.TrimSpace(raw.Path) == "" {
			return nil, NewError(CodeInvalidParams, "O parâmetro 'path' é obrigatório", nil)
		}
		if strings.TrimSpace(raw.Heading) == "" {
			return nil, NewError(CodeInvalidParams, "O parâmetro 'heading' é obrigatório", nil)
		}
		if strings.TrimSpace(raw.Content) == "" {
			return nil, NewError(CodeInvalidParams, "O parâmetro 'content' não pode ser vazio", nil)
		}

		blocked, resolvedRepo := resolveWriteGuard(raw.Repository, defaultRepoFn, raw.VaultRoot, defaultVaultRoot)
		if blocked {
			return recordCodeRepoProposal(recorder, resolvedRepo, raw.Path, "append", "", raw.Heading, raw.Content)
		}

		createIfMissing := true
		if raw.CreateIfMissing != nil {
			createIfMissing = *raw.CreateIfMissing
		}

		vRoot := resolveTargetVaultRoot(raw.VaultRoot, defaultVaultRoot, resolvedRepo, cerebroPathFn)

		noteRes, idxRes, err := compiler.AppendAndSyncSectionWithRevision(
			ctx,
			engine,
			vRoot,
			raw.Path,
			raw.Heading,
			raw.Content,
			createIfMissing,
			raw.IfMatch,
			"agent:mcp",
		)
		if err != nil {
			if errors.Is(err, writer.ErrPreconditionFailed) {
				return CallToolResult{
					IsError: true,
					Content: []ToolContent{{
						Type: "text",
						Text: fmt.Sprintf("❌ Conflito de revisão (409 Conflict): %v", err),
					}},
				}, nil
			}
			return CallToolResult{
				IsError: true,
				Content: []ToolContent{{
					Type: "text",
					Text: fmt.Sprintf("❌ Erro ao anexar seção: %v", err),
				}},
			}, nil
		}

		var sb strings.Builder
		sb.WriteString("## 📝 Seção Anexada e Sincronizada com Sucesso\n\n")
		sb.WriteString(fmt.Sprintf("- **Caminho:** `%s`\n", noteRes.Path))
		sb.WriteString(fmt.Sprintf("- **Cabeçalho:** `%s`\n", raw.Heading))
		sb.WriteString(fmt.Sprintf("- **Título da Nota:** %s\n", noteRes.Title))
		sb.WriteString(fmt.Sprintf("- **SHA-256 Atualizado:** `%s`\n", noteRes.SHA256))
		if noteRes.Revision > 0 {
			sb.WriteString(fmt.Sprintf("- **Revisão:** `%d`\n", noteRes.Revision))
		}
		sb.WriteString(fmt.Sprintf("- **Total de Arestas:** %d conexões\n", noteRes.EdgesCount))
		if idxRes != nil {
			sb.WriteString(fmt.Sprintf("- **Status da Indexação:** `%s` (duração: %v)\n", idxRes.Action, idxRes.Duration))
		}

		return NewTextResult(strings.TrimSpace(sb.String())), nil
	}
}

// NewMemoryCompileNoteHandler cria o handler executor para memory_compile_note (Compile-not-Retrieve)
func NewMemoryCompileNoteHandler(engine *compiler.SyncEngine, searchFn AdvancedSearchFunc, defaultVaultRoot string) ToolHandlerFunc {
	return NewMemoryCompileNoteHandlerWithProposals(engine, searchFn, defaultVaultRoot, nil)
}

// NewMemoryCompileNoteHandlerWithProposals cria o handler de compilação aplicando imutabilidade ADR-069.
func NewMemoryCompileNoteHandlerWithProposals(engine *compiler.SyncEngine, searchFn AdvancedSearchFunc, defaultVaultRoot string, recorder ProposalRecorder) ToolHandlerFunc {
	return newMemoryCompileNoteHandler(engine, searchFn, defaultVaultRoot, recorder, nil, nil)
}

func newMemoryCompileNoteHandler(engine *compiler.SyncEngine, searchFn AdvancedSearchFunc, defaultVaultRoot string, recorder ProposalRecorder, defaultRepoFn func() string, cerebroPathFn func() string) ToolHandlerFunc {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var raw struct {
			Topic      string        `json:"topic"`
			TargetPath string        `json:"target_path"`
			Title      string        `json:"title"`
			SearchMode string        `json:"search_mode"`
			Limit      int           `json:"limit"`
			Tags       []string      `json:"tags"`
			Relations  []RawRelation `json:"relations"`
			Overwrite  bool          `json:"overwrite"`
			Repository string        `json:"repository"`
			VaultRoot  string        `json:"vault_root"`
		}

		if len(args) == 0 {
			return nil, NewError(CodeInvalidParams, "Parâmetros obrigatórios ausentes ('topic' e 'target_path')", nil)
		}

		if err := json.Unmarshal(args, &raw); err != nil {
			return nil, NewError(CodeInvalidParams, fmt.Sprintf("Erro ao decodificar argumentos de memory_compile_note: %v", err), nil)
		}

		if strings.TrimSpace(raw.Topic) == "" {
			return nil, NewError(CodeInvalidParams, "O parâmetro 'topic' é obrigatório", nil)
		}
		if strings.TrimSpace(raw.TargetPath) == "" {
			return nil, NewError(CodeInvalidParams, "O parâmetro 'target_path' é obrigatório", nil)
		}

		blocked, resolvedRepo := resolveWriteGuard(raw.Repository, defaultRepoFn, raw.VaultRoot, defaultVaultRoot)
		if blocked {
			return recordCodeRepoProposal(recorder, resolvedRepo, raw.TargetPath, "compile", raw.Title, "", raw.Topic)
		}

		searchMode := raw.SearchMode
		if searchMode == "" {
			searchMode = "hybrid"
		}
		limit := raw.Limit
		if limit <= 0 {
			limit = 5
		}

		vRoot := resolveTargetVaultRoot(raw.VaultRoot, defaultVaultRoot, resolvedRepo, cerebroPathFn)

		var sources []compiler.CompiledSource
		if searchFn != nil {
			searchResults, err := searchFn(ctx, SearchParams{
				Repo:  raw.Repository,
				Query: raw.Topic,
				Mode:  searchMode,
				Limit: limit,
				K:     60,
			})
			if err == nil {
				for _, sr := range searchResults {
					sources = append(sources, compiler.CompiledSource{
						DocPath: sr.DocumentID,
						Title:   sr.DocumentID,
						Content: sr.Content,
						Score:   sr.Score,
					})
				}
			}
		}

		var parserEdges []parser.EdgeConnection
		for _, r := range raw.Relations {
			target := strings.TrimSpace(r.Target)
			if target != "" {
				rel := strings.TrimSpace(r.Relation)
				if rel == "" {
					rel = "links_to"
				}
				parserEdges = append(parserEdges, parser.EdgeConnection{
					Target:          target,
					Relation:        rel,
					EpistemicStatus: "EXTRACTED",
					Weight:          1.0,
				})
			}
		}

		noteRes, idxRes, err := compiler.CompileAndSyncTopicNote(
			ctx,
			engine,
			vRoot,
			raw.TargetPath,
			raw.Title,
			raw.Topic,
			sources,
			raw.Tags,
			parserEdges,
			raw.Overwrite,
		)
		if err != nil {
			return CallToolResult{
				IsError: true,
				Content: []ToolContent{{
					Type: "text",
					Text: fmt.Sprintf("❌ Erro ao compilar nota: %v", err),
				}},
			}, nil
		}

		var sb strings.Builder
		sb.WriteString("## 🧠 Conhecimento Compilado com Sucesso (Compile-not-Retrieve)\n\n")
		sb.WriteString(fmt.Sprintf("- **Tópico:** `%s`\n", raw.Topic))
		sb.WriteString(fmt.Sprintf("- **Caminho de Destino:** `%s`\n", noteRes.Path))
		sb.WriteString(fmt.Sprintf("- **Título:** %s\n", noteRes.Title))
		sb.WriteString(fmt.Sprintf("- **Fontes Agregadas:** %d fragmento(s)\n", len(sources)))
		sb.WriteString(fmt.Sprintf("- **SHA-256:** `%s`\n", noteRes.SHA256))
		sb.WriteString(fmt.Sprintf("- **Conexões e Backlinks:** %d arestas geradas\n", noteRes.EdgesCount))
		if idxRes != nil {
			sb.WriteString(fmt.Sprintf("- **Status da Indexação:** `%s` (duração: %v)\n", idxRes.Action, idxRes.Duration))
		}

		return NewTextResult(strings.TrimSpace(sb.String())), nil
	}
}

// SetCompilerEngine registra ou atualiza os executores de escrita e compilação no servidor MCP
func (s *Server) SetCompilerEngine(engine *compiler.SyncEngine, searchFn AdvancedSearchFunc, defaultVaultRoot string) {
	if engine != nil && (engine.PGStore != nil || engine.SQLiteDB != nil) {
		s.SetProposalBackend(engine.PGStore, engine.SQLiteDB)
	}
	s.RegisterToolHandler("memory_write_note", newMemoryWriteNoteHandler(engine, defaultVaultRoot, s.AddProposal, s.DefaultRepository, s.CerebroPath))
	s.RegisterToolHandler("memory_append_section", newMemoryAppendSectionHandler(engine, defaultVaultRoot, s.AddProposal, s.DefaultRepository, s.CerebroPath))
	s.RegisterToolHandler("memory_compile_note", newMemoryCompileNoteHandler(engine, searchFn, defaultVaultRoot, s.AddProposal, s.DefaultRepository, s.CerebroPath))
}
