// Package notes writes raw Markdown to MinIO (source) and indexes the
// pointer in Postgres documents + index_jobs (outbox).
package notes

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/FelipeMiiller/my-memory/internal/embedder"
	"github.com/FelipeMiiller/my-memory/internal/minio"
)

const MaxNoteBytes = 1 << 20

var ErrInvalidPath = errors.New("invalid note path")

func ValidatePath(p string) error {
	if p == "" || len(p) > 512 || !strings.HasSuffix(p, ".md") ||
		strings.HasPrefix(p, "/") || strings.Contains(p, "//") ||
		strings.HasPrefix(p, "_system/") || strings.HasPrefix(p, "assets/") ||
		!utf8.ValidString(p) {
		return ErrInvalidPath
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return ErrInvalidPath
		}
	}
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			return ErrInvalidPath
		}
	}
	return nil
}

type Service struct {
	DB      *sql.DB
	Objects *minio.Client
	Epoch   string
}

func (s *Service) epoch() string {
	if s.Epoch != "" {
		return s.Epoch
	}
	return embedder.Epoch()
}

// Put validates, stores object, upserts documents, enqueues index job.
func (s *Service) Put(ctx context.Context, path string, content []byte, source string) (etag, version string, err error) {
	if err := ValidatePath(path); err != nil {
		return "", "", err
	}
	if len(content) > MaxNoteBytes {
		return "", "", fmt.Errorf("note too large")
	}
	key := "notes/" + path
	etag, version, err = s.Objects.PutObject(ctx, key, content, source)
	if err != nil {
		return "", "", err
	}
	sum := sha256.Sum256(content)
	hash := hex.EncodeToString(sum[:])
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback()
	var gen int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO documents(path,object_key,etag,version_id,content_hash,size_bytes,
		  index_status,object_mtime,index_generation)
		VALUES($1,$2,$3,$4,$5,$6,'pending',now(),1)
		ON CONFLICT(path) DO UPDATE SET etag=EXCLUDED.etag,version_id=EXCLUDED.version_id,
		  content_hash=EXCLUDED.content_hash,size_bytes=EXCLUDED.size_bytes,
		  index_status='pending',object_mtime=now(),deleted_at=NULL,
		  index_generation=documents.index_generation+1,updated_at=now()
		RETURNING index_generation`,
		path, key, etag, version, hash, len(content)).Scan(&gen)
	if err != nil {
		return "", "", err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE index_jobs SET status='done',updated_at=now()
		WHERE path=$1 AND status='pending' AND generation<$2`, path, gen); err != nil {
		return "", "", err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO index_jobs(op,path,object_key,etag,version_id,content_hash,embed_epoch,generation)
		VALUES('upsert',$1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT DO NOTHING`,
		path, key, etag, version, hash, s.epoch(), gen); err != nil {
		return "", "", err
	}
	if err := tx.Commit(); err != nil {
		return "", "", err
	}
	return etag, version, nil
}

func (s *Service) Get(ctx context.Context, path string) ([]byte, string, string, error) {
	if err := ValidatePath(path); err != nil {
		return nil, "", "", err
	}
	return s.Objects.GetObject(ctx, "notes/"+path)
}

// Handler serves PUT/GET /api/notes/{path...}
func (s *Service) Handler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/notes/")
	switch r.Method {
	case http.MethodPut:
		body, err := io.ReadAll(io.LimitReader(r.Body, MaxNoteBytes+1))
		if err != nil {
			http.Error(w, "read body", http.StatusBadRequest)
			return
		}
		if len(body) > MaxNoteBytes {
			http.Error(w, "note too large", http.StatusRequestEntityTooLarge)
			return
		}
		etag, version, err := s.Put(r.Context(), path, body, "pwa")
		if errors.Is(err, ErrInvalidPath) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "put failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"path": path, "etag": etag, "version_id": version})
	case http.MethodGet:
		body, etag, version, err := s.Get(r.Context(), path)
		if errors.Is(err, ErrInvalidPath) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.Header().Set("ETag", etag)
		w.Header().Set("x-amz-version-id", version)
		_, _ = w.Write(body)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

var _ = time.Now
