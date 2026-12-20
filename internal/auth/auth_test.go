package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testGuard(t *testing.T) *Guard {
	t.Helper()
	hash, err := HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("token-abc"))
	g, err := New(Config{PasswordHash: hash, Secret: []byte(strings.Repeat("s", 32)),
		TokenHashes: map[string]string{hex.EncodeToString(sum[:]): "claude"}})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestPasswordAndLoginFlow(t *testing.T) {
	g := testGuard(t)
	if g.VerifyPassword("wrong") {
		t.Fatal("wrong password accepted")
	}
	rec := httptest.NewRecorder()
	g.LoginHandler(rec, httptest.NewRequest("POST", "/api/auth/login",
		strings.NewReader(`{"password":"correct horse"}`)))
	if rec.Code != 200 {
		t.Fatalf("login = %d", rec.Code)
	}
	cookie := rec.Result().Cookies()[0]
	csrf := strings.TrimSpace(strings.Split(rec.Body.String(), `"`)[3])

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	h := g.Middleware(next)

	req := httptest.NewRequest("GET", "/api/cortex/sessions", nil)
	if rec := httptest.NewRecorder(); true {
		h.ServeHTTP(rec, req)
		if rec.Code != 401 {
			t.Fatalf("no session = %d", rec.Code)
		}
	}
	req = httptest.NewRequest("POST", "/api/cortex/sessions", nil)
	req.AddCookie(cookie)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req)
	if rec2.Code != 403 {
		t.Fatalf("no csrf = %d", rec2.Code)
	}
	req.Header.Set(CSRFHeader, csrf)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req)
	if rec3.Code != 200 {
		t.Fatalf("with csrf = %d", rec3.Code)
	}
}

func TestBearer(t *testing.T) {
	g := testGuard(t)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	h := g.Middleware(next)
	for token, want := range map[string]int{"": 401, "Bearer nope": 401, "Bearer token-abc": 200} {
		req := httptest.NewRequest("POST", "/mcp", nil)
		if token != "" {
			req.Header.Set("Authorization", token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%q = %d want %d", token, rec.Code, want)
		}
	}
}
