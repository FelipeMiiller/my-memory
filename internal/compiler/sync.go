package compiler

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/FelipeMiiller/my-memory/internal/embedder"
	"github.com/FelipeMiiller/my-memory/internal/event_runtime"
	"github.com/FelipeMiiller/my-memory/internal/parser"
	"github.com/FelipeMiiller/my-memory/internal/store"
	"github.com/FelipeMiiller/my-memory/internal/turboquant"
	"github.com/FelipeMiiller/my-memory/internal/watcher"
	"github.com/FelipeMiiller/my-memory/internal/writer"
)

// SyncEngine gerencia a sincronização cirúrgica de notas com a camada de persistência
type SyncEngine struct {
	SQLiteDB *sql.DB
	PGStore  *store.PostgresStore
	Emb      embedder.Embedder
	TQ       *turboquant.Quantizer
	RepoSlug string
	Writer   *writer.Writer
}

// NewSyncEngine cria uma nova instância de SyncEngine
func NewSyncEngine(database *sql.DB, pgStore *store.PostgresStore, emb embedder.Embedder, tq *turboquant.Quantizer, repoSlug string) *SyncEngine {
	var w *writer.Writer
	if database != nil {
		w = writer.New(database, event_runtime.NewLog(database))
	}
	return &SyncEngine{
		SQLiteDB: database,
		PGStore:  pgStore,
		Emb:      emb,
		TQ:       tq,
		RepoSlug: repoSlug,
		Writer:   w,
	}
}

// SyncFileWithRoot executa a indexação cirúrgica síncrona resolvendo o ID relativo à raiz do vault.
func (s *SyncEngine) SyncFileWithRoot(ctx context.Context, vaultRoot, absPath string) (*watcher.IndexResult, error) {
	if s == nil {
		docID := absPath
		if vaultRoot != "" {
			docID = watcher.ResolveRelativeDocID(vaultRoot, absPath)
		}
		return &watcher.IndexResult{Action: "skipped", DocID: docID}, nil
	}

	if s.PGStore != nil {
		repo := s.RepoSlug
		if repo == "" {
			repo = "default"
		}
		res, err := watcher.IndexSingleFilePostgresWithRoot(ctx, s.PGStore, s.Emb, repo, vaultRoot, absPath, true)
		if err != nil {
			return nil, fmt.Errorf("falha ao sincronizar cirurgicamente no PostgreSQL: %w", err)
		}
		return res, nil
	}

	if s.SQLiteDB != nil {
		res, err := watcher.IndexSingleFileSQLiteWithRoot(ctx, s.SQLiteDB, s.Emb, s.TQ, vaultRoot, absPath, true)
		if err != nil {
			return nil, fmt.Errorf("falha ao sincronizar cirurgicamente no SQLite: %w", err)
		}
		return res, nil
	}

	return &watcher.IndexResult{Action: "skipped", DocID: watcher.ResolveRelativeDocID(vaultRoot, absPath)}, nil
}

// SyncFile executa a indexação cirúrgica síncrona de um arquivo no storage ativo
func (s *SyncEngine) SyncFile(ctx context.Context, absPath string) (*watcher.IndexResult, error) {
	if s == nil {
		return &watcher.IndexResult{Action: "skipped", DocID: absPath}, nil
	}

	if s.PGStore != nil {
		repo := s.RepoSlug
		if repo == "" {
			repo = "default"
		}
		res, err := watcher.IndexSingleFilePostgres(ctx, s.PGStore, s.Emb, repo, absPath, true)
		if err != nil {
			return nil, fmt.Errorf("falha ao sincronizar cirurgicamente no PostgreSQL: %w", err)
		}
		return res, nil
	}

	if s.SQLiteDB != nil {
		res, err := watcher.IndexSingleFileSQLite(ctx, s.SQLiteDB, s.Emb, s.TQ, absPath, true)
		if err != nil {
			return nil, fmt.Errorf("falha ao sincronizar cirurgicamente no SQLite: %w", err)
		}
		return res, nil
	}

	return &watcher.IndexResult{Action: "skipped", DocID: absPath}, nil
}

// BatchNoteInput descreve uma nota do lote de importação (ADR-076 D-6).
type BatchNoteInput struct {
	// Path é o caminho relativo da nota no vault.
	Path string
	// Title é o título opcional da nota.
	Title string
	// Content é o corpo Markdown já com o frontmatter de origem.
	Content string
	// Tags são as tags conceituais da nota.
	Tags []string
	// Aliases são os títulos alternativos da nota.
	Aliases []string
	// NoteType é a classificação da nota (ex: "concept").
	NoteType string
	// Relations são as arestas tipadas da nota.
	Relations []parser.EdgeConnection
	// Overwrite permite substituir um arquivo pré-existente.
	Overwrite bool
}

// WriteAndSyncNotesBatch grava N notas em UMA transação (ADR-076 D-6).
//
// A atomicidade é a do writer (ADR-044): as N notas e os N envelopes
// `memory.committed` entram no event log juntos, ou nada entra. A indexação
// é cirúrgica e acontece DEPOIS do commit, nota a nota — um arquivo já
// gravado nunca fica sem indexar por causa de falha de indexação.
func WriteAndSyncNotesBatch(
	ctx context.Context,
	sync *SyncEngine,
	vaultRoot string,
	inputs []BatchNoteInput,
	actor string,
) ([]*NoteResult, []*watcher.IndexResult, error) {
	if len(inputs) == 0 {
		return nil, nil, fmt.Errorf("lote de notas vazio")
	}

	prepared := make([]*PreparedNote, 0, len(inputs))
	for _, input := range inputs {
		p, err := PrepareNoteWrite(
			vaultRoot,
			input.Path,
			input.Title,
			input.Content,
			input.Tags,
			input.Aliases,
			input.NoteType,
			input.Relations,
			input.Overwrite,
		)
		if err != nil {
			return nil, nil, err
		}
		prepared = append(prepared, p)
	}

	var w *writer.Writer
	if sync != nil {
		w = sync.Writer
	}

	var writeResults []writer.WriteResult
	if w != nil {
		reqs := make([]writer.WriteRequest, 0, len(prepared))
		for _, p := range prepared {
			// O writer transacional não cria diretórios (a criação é
			// responsabilidade do chamador — ADR-044 §writeMarkdownAtomic).
			if err := os.MkdirAll(filepath.Dir(p.AbsPath), 0755); err != nil {
				return nil, nil, fmt.Errorf("falha ao criar diretório pai '%s': %w", filepath.Dir(p.AbsPath), err)
			}
			posixRel := strings.TrimPrefix(filepath.ToSlash(p.RelPath), "./")
			reqs = append(reqs, writer.WriteRequest{
				DocumentID:   posixRel,
				Path:         p.AbsPath,
				RelativePath: posixRel,
				Content:      p.Content,
				Actor:        actor,
			})
		}
		batchResults, err := w.WriteBatch(ctx, reqs)
		if err != nil {
			return nil, nil, err
		}
		writeResults = batchResults
	} else {
		// Sem writer transacional (motor sem banco), o lote grava direto em
		// disco — o mesmo caminho que o `WriteAtomicNoteWithWriter` usa.
		for _, p := range prepared {
			if err := os.MkdirAll(filepath.Dir(p.AbsPath), 0755); err != nil {
				return nil, nil, fmt.Errorf("falha ao criar diretório pai '%s': %w", filepath.Dir(p.AbsPath), err)
			}
			if err := os.WriteFile(p.AbsPath, p.Content, 0644); err != nil {
				return nil, nil, fmt.Errorf("falha ao gravar arquivo '%s': %w", p.AbsPath, err)
			}
		}
	}

	results := make([]*NoteResult, 0, len(prepared))
	for i, p := range prepared {
		noteRes := noteResultFromPrepared(p)
		if w != nil && i < len(writeResults) {
			noteRes.Revision = writeResults[i].Revision
			noteRes.SHA256 = writeResults[i].ContentHash
		}
		results = append(results, noteRes)
	}

	indexResults := make([]*watcher.IndexResult, 0, len(prepared))
	for _, p := range prepared {
		idxRes, err := sync.SyncFileWithRoot(ctx, vaultRoot, p.AbsPath)
		if err != nil {
			return results, indexResults, fmt.Errorf("notas gravadas, mas falhou na sincronização: %w", err)
		}
		indexResults = append(indexResults, idxRes)
	}

	return results, indexResults, nil
}

// noteResultFromPrepared deriva o resultado de uma nota já preparada.
func noteResultFromPrepared(p *PreparedNote) *NoteResult {
	conns := parser.ExtractConnections(string(p.Content))
	hasher := sha256.New()
	hasher.Write(p.Content)
	shaHex := hex.EncodeToString(hasher.Sum(nil))

	noteTitle := ""
	noteType := ""
	if conns.Frontmatter != nil {
		noteTitle = conns.Frontmatter.Title
		if conns.Frontmatter.Properties != nil {
			if tVal, ok := conns.Frontmatter.Properties["type"].(string); ok {
				noteType = tVal
			}
		}
	}
	if noteTitle == "" {
		baseName := filepath.Base(p.RelPath)
		noteTitle = strings.TrimSuffix(baseName, filepath.Ext(baseName))
	}
	if noteType == "" {
		noteType = "concept"
	}

	return &NoteResult{
		Path:        p.RelPath,
		AbsPath:     p.AbsPath,
		SHA256:      shaHex,
		Title:       noteTitle,
		Type:        noteType,
		Tags:        conns.Tags,
		Aliases:     conns.Aliases,
		Outgoing:    conns.OutgoingLinks,
		EdgesCount:  len(conns.Edges),
		Overwritten: p.Existed,
	}
}

// WriteRawFile grava um arquivo no vault **sem** frontmatter, de forma
// atômica (tmp + rename) e em UTF-8 sem BOM.
//
// É o caminho dos artefatos que não são notas Markdown — o `.canvas` de
// ADR-076 D-2, por exemplo. O `.canvas` não é indexado como documento (o
// indexador de notas é Markdown), então ele não passa pelo writer
// transacional: ele é materializado e vinculado ao grafo por outro caminho.
func WriteRawFile(vaultRoot, relativePath string, content []byte) (string, string, error) {
	absPath, relPath, err := SafeResolvePath(vaultRoot, relativePath)
	if err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		return "", "", fmt.Errorf("falha ao criar diretório pai '%s': %w", filepath.Dir(absPath), err)
	}
	payload := []byte(strings.TrimPrefix(string(content), "\ufeff"))
	if err := os.WriteFile(absPath, payload, 0644); err != nil {
		return "", "", fmt.Errorf("falha ao gravar arquivo '%s': %w", absPath, err)
	}
	return absPath, relPath, nil
}

// WriteAndSyncNoteWithRevision grava a nota atomicamente respeitando a revisão esperada (ADR-044) e sincroniza
func WriteAndSyncNoteWithRevision(

	ctx context.Context,
	sync *SyncEngine,
	vaultRoot, requestedPath, title, content string,
	tags, aliases []string,
	noteType string,
	relations []parser.EdgeConnection,
	overwrite bool,
	expectedRevision *int64,
	actor string,
) (*NoteResult, *watcher.IndexResult, error) {
	var w *writer.Writer
	if sync != nil {
		w = sync.Writer
	}
	noteRes, err := WriteAtomicNoteWithWriter(ctx, vaultRoot, requestedPath, title, content, tags, aliases, noteType, relations, overwrite, w, expectedRevision, actor)
	if err != nil {
		return nil, nil, err
	}

	indexRes, err := sync.SyncFileWithRoot(ctx, vaultRoot, noteRes.AbsPath)
	if err != nil {
		return noteRes, nil, fmt.Errorf("nota gravada em '%s', mas falhou na sincronização: %w", noteRes.Path, err)
	}

	return noteRes, indexRes, nil
}

// WriteAndSyncNote grava a nota e dispara a sincronização cirúrgica imediata (compatibilidade retroativa)
func WriteAndSyncNote(
	ctx context.Context,
	sync *SyncEngine,
	vaultRoot, requestedPath, title, content string,
	tags, aliases []string,
	noteType string,
	relations []parser.EdgeConnection,
	overwrite bool,
) (*NoteResult, *watcher.IndexResult, error) {
	return WriteAndSyncNoteWithRevision(ctx, sync, vaultRoot, requestedPath, title, content, tags, aliases, noteType, relations, overwrite, nil, "")
}

// AppendAndSyncSectionWithRevision anexa conteúdo sob uma seção respeitando a revisão esperada (ADR-044) e sincroniza
func AppendAndSyncSectionWithRevision(
	ctx context.Context,
	sync *SyncEngine,
	vaultRoot, requestedPath, heading, content string,
	createIfMissing bool,
	expectedRevision *int64,
	actor string,
) (*NoteResult, *watcher.IndexResult, error) {
	var w *writer.Writer
	if sync != nil {
		w = sync.Writer
	}
	noteRes, err := AppendSectionWithWriter(ctx, vaultRoot, requestedPath, heading, content, createIfMissing, w, expectedRevision, actor)
	if err != nil {
		return nil, nil, err
	}

	indexRes, err := sync.SyncFileWithRoot(ctx, vaultRoot, noteRes.AbsPath)
	if err != nil {
		return noteRes, nil, fmt.Errorf("seção anexada em '%s', mas falhou na sincronização: %w", noteRes.Path, err)
	}

	return noteRes, indexRes, nil
}

// AppendAndSyncSection anexa conteúdo sob uma seção e sincroniza cirurgicamente (compatibilidade retroativa)
func AppendAndSyncSection(
	ctx context.Context,
	sync *SyncEngine,
	vaultRoot, requestedPath, heading, content string,
	createIfMissing bool,
) (*NoteResult, *watcher.IndexResult, error) {
	return AppendAndSyncSectionWithRevision(ctx, sync, vaultRoot, requestedPath, heading, content, createIfMissing, nil, "")
}

// CompileAndSyncTopicNote sintetiza resultados de busca, grava a nota e sincroniza com o banco
func CompileAndSyncTopicNote(
	ctx context.Context,
	sync *SyncEngine,
	vaultRoot, requestedPath, title, topic string,
	sources []CompiledSource,
	tags []string,
	relations []parser.EdgeConnection,
	overwrite bool,
) (*NoteResult, *watcher.IndexResult, error) {
	noteRes, err := CompileTopicNote(vaultRoot, requestedPath, title, topic, sources, tags, relations, overwrite)
	if err != nil {
		return nil, nil, err
	}

	indexRes, err := sync.SyncFileWithRoot(ctx, vaultRoot, noteRes.AbsPath)
	if err != nil {
		return noteRes, nil, fmt.Errorf("nota compilada gravada em '%s', mas falhou na sincronização: %w", noteRes.Path, err)
	}

	return noteRes, indexRes, nil
}
