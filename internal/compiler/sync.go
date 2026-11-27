package compiler

import (
	"context"
	"database/sql"
	"fmt"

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
