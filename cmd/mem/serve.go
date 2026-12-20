package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/FelipeMiiller/my-memory/internal/auth"
	"github.com/FelipeMiiller/my-memory/internal/indexer"
	"github.com/FelipeMiiller/my-memory/internal/memorydb"
	"github.com/FelipeMiiller/my-memory/internal/minio"
	"github.com/FelipeMiiller/my-memory/internal/notes"
)

// runServe is the Phase 1 container entrypoint: health, auth, and
// Bearer-gated MCP placeholder until the Memory store lands.
func runServe() error {
	addr := os.Getenv("APP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	guard, err := auth.FromEnv()
	if err != nil {
		return err
	}
	ctx := context.Background()
	db, err := memorydb.Open(ctx)
	if err != nil {
		return err
	}
	if db != nil {
		defer db.Close()
		if err := memorydb.Migrate(ctx, db); err != nil {
			return err
		}
	}
	objects, err := minio.FromEnv()
	if err != nil {
		return err
	}
	if objects != nil {
		if err := objects.CheckVersioning(ctx); err != nil {
			return err
		}
	}
	if guard != nil && db != nil {
		guard.TokenLookup = func(ctx context.Context, hash string) (string, string, bool) {
			var actor, scope string
			err := db.QueryRowContext(ctx, `UPDATE mcp_tokens SET last_used_at=now()
				WHERE token_hash=$1 AND revoked_at IS NULL
				AND (expires_at IS NULL OR expires_at>now())
				RETURNING actor,scope`, hash).Scan(&actor, &scope)
			return actor, scope, err == nil
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if db != nil {
			if err := db.PingContext(r.Context()); err != nil {
				http.Error(w, "postgres down", http.StatusServiceUnavailable)
				return
			}
		}
		if objects != nil {
			if err := objects.CheckVersioning(r.Context()); err != nil {
				http.Error(w, "minio down", http.StatusServiceUnavailable)
				return
			}
		}
		w.WriteHeader(http.StatusOK)
	})
	if guard != nil {
		mux.HandleFunc("/api/auth/login", guard.LoginHandler)
		mux.HandleFunc("/api/auth/logout", guard.LogoutHandler)
	}
	if db != nil && objects != nil {
		svc := &notes.Service{DB: db, Objects: objects}
		mux.HandleFunc("/api/notes/", svc.Handler)
		// Indexing uses the embedded ONNX MiniLM only (ADR-035), never
		// Ollama. Without the onnx build/artifacts, jobs stay pending.
		if emb, err := newBuiltinEmbedder(nil); err == nil {
			worker := &indexer.Worker{DB: db, Objects: objects, Embedder: emb}
			go func() { _ = worker.Run(ctx) }()
		} else {
			fmt.Fprintf(os.Stderr, "indexer off (ONNX unavailable): %v\n", err)
		}
	}
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "mcp store not ready", http.StatusServiceUnavailable)
	})
	if pwa := pwaHandler(os.Getenv("PWA_DIR")); pwa != nil {
		mux.Handle("/", pwa)
	}
	var handler http.Handler = mux
	if guard != nil {
		handler = guard.Middleware(handler)
	}
	srv := &http.Server{Addr: addr, Handler: handler,
		ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 120 * time.Second}
	fmt.Fprintf(os.Stderr, "memory serve listening on %s (auth=%v)\n", addr, guard != nil)
	return srv.ListenAndServe()
}

// pwaHandler serves the built PWA (dist-pwa) with SPA fallback.
// Empty dir means the container default /app/dist-pwa. Returns nil
// when no build is present (local dev without the viewer build).
func pwaHandler(dir string) http.Handler {
	if dir == "" {
		dir = "/app/dist-pwa"
	}
	index := filepath.Join(dir, "index.html")
	if _, err := os.Stat(index); err != nil {
		return nil
	}
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clean := path.Clean("/" + r.URL.Path)
		if clean != "/" {
			full := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(clean, "/")))
			if info, err := os.Stat(full); err == nil && !info.IsDir() {
				files.ServeHTTP(w, r)
				return
			}
			// Missing asset (has an extension) is a real 404, not the SPA.
			if path.Ext(clean) != "" {
				http.NotFound(w, r)
				return
			}
		}
		http.ServeFile(w, r, index)
	})
}
