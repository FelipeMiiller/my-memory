// Package auth provides Phase 1 authentication for Memory:
// PWA password login with signed session cookie + CSRF, and
// MCP Bearer tokens verified by SHA-256 hash.
package auth

import (
	"context"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

const (
	SessionCookie = "memory_session"
	CSRFHeader    = "X-CSRF-Token"
)

// Guard holds auth configuration. Zero value is unusable; use New.
type Guard struct {
	passwordHash string
	secret       []byte
	tokenHashes  map[string]string // sha256 hex -> actor (legacy file)
	TokenLookup  func(ctx context.Context, hash string) (actor, scope string, ok bool)
	ttl          time.Duration
	secure       bool
	now          func() time.Time
}

// Config for New.
type Config struct {
	PasswordHash string            // pbkdf2-sha256$iter$saltB64$hashB64
	Secret       []byte            // >= 32 bytes
	TokenHashes  map[string]string // sha256 hex -> actor (legacy file)
	TokenLookup  func(ctx context.Context, hash string) (actor, scope string, ok bool)
	TTL          time.Duration
	Secure       bool
}

func New(cfg Config) (*Guard, error) {
	if cfg.PasswordHash == "" {
		return nil, errors.New("auth: password hash required")
	}
	if len(cfg.Secret) < 32 {
		return nil, errors.New("auth: session secret must be >= 32 bytes")
	}
	if cfg.TTL <= 0 {
		cfg.TTL = 168 * time.Hour
	}
	return &Guard{passwordHash: cfg.PasswordHash, secret: cfg.Secret,
		tokenHashes: cfg.TokenHashes, TokenLookup: cfg.TokenLookup, ttl: cfg.TTL, secure: cfg.Secure, now: time.Now}, nil
}

// FromEnv builds a Guard from *_FILE secrets. Returns (nil, nil) when
// PWA_PASSWORD_HASH_FILE is unset (local dev without auth).
func FromEnv() (*Guard, error) {
	hashFile := os.Getenv("PWA_PASSWORD_HASH_FILE")
	if hashFile == "" {
		return nil, nil
	}
	hash, err := readSecret(hashFile)
	if err != nil {
		return nil, err
	}
	secret, err := readSecret(os.Getenv("SESSION_SECRET_FILE"))
	if err != nil {
		return nil, err
	}
	tokens := map[string]string{}
	if f := os.Getenv("MCP_TOKEN_HASHES_FILE"); f != "" {
		raw, err := readSecret(f)
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(raw, "\n") {
			parts := strings.Fields(strings.TrimSpace(line))
			if len(parts) == 2 {
				tokens[strings.ToLower(parts[0])] = parts[1]
			}
		}
	}
	ttl := 168 * time.Hour
	if v := os.Getenv("SESSION_TTL_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			ttl = time.Duration(n) * time.Hour
		}
	}
	return New(Config{PasswordHash: hash, Secret: []byte(secret), TokenHashes: tokens,
		TTL: ttl, Secure: os.Getenv("COOKIE_SECURE") != "false"})
}

func readSecret(path string) (string, error) {
	if path == "" {
		return "", errors.New("auth: secret file path empty")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("auth: read secret: %w", err)
	}
	return strings.TrimSpace(string(b)), nil
}

// VerifyPassword checks password against pbkdf2-sha256 hash.
func (g *Guard) VerifyPassword(password string) bool {
	if strings.HasPrefix(g.passwordHash, "argon2id$") {
		parts := strings.Split(g.passwordHash, "$")
		if len(parts) != 6 {
			return false
		}
		mem, e1 := strconv.ParseUint(parts[1], 10, 32)
		iter, e2 := strconv.ParseUint(parts[2], 10, 32)
		par, e3 := strconv.ParseUint(parts[3], 10, 8)
		salt, e4 := base64.StdEncoding.DecodeString(parts[4])
		want, e5 := base64.StdEncoding.DecodeString(parts[5])
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || e5 != nil || len(want) == 0 {
			return false
		}
		got := argon2.IDKey([]byte(password), salt, uint32(iter), uint32(mem), uint8(par), uint32(len(want)))
		return subtle.ConstantTimeCompare(got, want) == 1
	}
	parts := strings.Split(g.passwordHash, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || iter < 100000 {
		return false
	}
	salt, err1 := base64.StdEncoding.DecodeString(parts[2])
	want, err2 := base64.StdEncoding.DecodeString(parts[3])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iter, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

// HashPassword creates an Argon2id hash (spec 01).
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	const mem, iter, par = 65536, 3, 2
	key := argon2.IDKey([]byte(password), salt, iter, mem, par, 32)
	return fmt.Sprintf("argon2id$%d$%d$%d$%s$%s", mem, iter, par,
		base64.StdEncoding.EncodeToString(salt), base64.StdEncoding.EncodeToString(key)), nil
}

func (g *Guard) sign(payload string) string {
	mac := hmac.New(sha256.New, g.secret)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (g *Guard) newSession() (cookieValue, csrf string) {
	exp := g.now().Add(g.ttl).Unix()
	nonce := make([]byte, 16)
	_, _ = rand.Read(nonce)
	payload := fmt.Sprintf("%d.%s", exp, hex.EncodeToString(nonce))
	cookieValue = payload + "." + g.sign(payload)
	csrf = g.sign("csrf:" + payload)
	return
}

func (g *Guard) validSession(r *http.Request) (payload string, ok bool) {
	c, err := r.Cookie(SessionCookie)
	if err != nil {
		return "", false
	}
	parts := strings.Split(c.Value, ".")
	if len(parts) != 3 {
		return "", false
	}
	payload = parts[0] + "." + parts[1]
	if subtle.ConstantTimeCompare([]byte(g.sign(payload)), []byte(parts[2])) != 1 {
		return "", false
	}
	exp, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || g.now().Unix() > exp {
		return "", false
	}
	return payload, true
}

// Actor returns MCP actor for a valid Bearer token.
func (g *Guard) Actor(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return "", false
	}
	sum := sha256.Sum256([]byte(strings.TrimSpace(h[7:])))
	hash := hex.EncodeToString(sum[:])
	if g.TokenLookup != nil {
		actor, _, ok := g.TokenLookup(r.Context(), hash)
		return actor, ok
	}
	actor, ok := g.tokenHashes[hash]
	return actor, ok
}

// LoginHandler handles POST /api/auth/login {password}.
func (g *Guard) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil ||
		!g.VerifyPassword(body.Password) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	value, csrf := g.newSession()
	http.SetCookie(w, &http.Cookie{Name: SessionCookie, Value: value, Path: "/",
		HttpOnly: true, Secure: g.secure, SameSite: http.SameSiteLaxMode,
		MaxAge: int(g.ttl.Seconds())})
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"csrf_token": csrf})
}

// LogoutHandler clears the session cookie.
func (g *Guard) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: SessionCookie, Value: "", Path: "/",
		HttpOnly: true, Secure: g.secure, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}

// Middleware protects /api/* (session+CSRF on writes) and MCP paths
// (/mcp, /sse, /message: Bearer). Health and login stay open.
func (g *Guard) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimSuffix(r.URL.Path, "/")
		switch {
		case p == "/healthz" || p == "/readyz" || p == "/health" || p == "/api/auth/login":
			next.ServeHTTP(w, r)
		case p == "/mcp" || p == "/sse" || p == "/message":
			if _, ok := g.Actor(r); !ok {
				w.Header().Set("WWW-Authenticate", "Bearer")
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		case strings.HasPrefix(p, "/api/"):
			payload, ok := g.validSession(r)
			if !ok {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				want := g.sign("csrf:" + payload)
				if subtle.ConstantTimeCompare([]byte(want), []byte(r.Header.Get(CSRFHeader))) != 1 {
					http.Error(w, "invalid csrf token", http.StatusForbidden)
					return
				}
			}
			next.ServeHTTP(w, r)
		default:
			next.ServeHTTP(w, r)
		}
	})
}
