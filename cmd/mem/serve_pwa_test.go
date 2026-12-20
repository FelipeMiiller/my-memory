package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestPWAHandlerServesIndexAndAssets(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("pwa-index"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.js"), []byte("js"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := pwaHandler(dir)
	if h == nil {
		t.Fatal("handler nil with build present")
	}
	for _, tc := range []struct {
		path, want string
		code       int
	}{
		{"/", "pwa-index", 200},
		{"/notes", "pwa-index", 200},
		{"/app.js", "js", 200},
		{"/missing.js", "", 404},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.code {
			t.Errorf("%s: code %d, want %d", tc.path, rec.Code, tc.code)
		}
		if tc.want != "" && rec.Body.String() != tc.want {
			t.Errorf("%s: body %q, want %q", tc.path, rec.Body.String(), tc.want)
		}
	}
	if pwaHandler(t.TempDir()) != nil {
		t.Error("handler should be nil without index.html")
	}
}
