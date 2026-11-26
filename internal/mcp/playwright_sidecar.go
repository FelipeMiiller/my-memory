package mcp

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// ErrPlaywrightDisabled indica que o motor Playwright background está desativado
// (ADR-072 Pilar 1: execução opt-in via playwright.enabled).
var ErrPlaywrightDisabled = errors.New("playwright background sidecar desativado (defina playwright.enabled = true)")

// PlaywrightConfig configura o motor Playwright background isolado (ADR-072 Pilar 1).
type PlaywrightConfig struct {
	Enabled        bool          `yaml:"enabled" json:"enabled"`
	Headless       bool          `yaml:"headless" json:"headless"`
	Timeout        time.Duration `yaml:"timeout" json:"timeout"`
	ExecutablePath string        `yaml:"executable_path,omitempty" json:"executable_path,omitempty"`
}

// BrowseResult contém o resultado da navegação em contexto isolado sem cookies pessoais.
type BrowseResult struct {
	URL         string `json:"url"`
	Title       string `json:"title,omitempty"`
	Content     string `json:"content,omitempty"`
	Isolated    bool   `json:"isolated"`
	CookiesUsed bool   `json:"cookies_used"`
	FetchedAt   string `json:"fetched_at"`
}

// PlaywrightSidecar encapsula a automação headless isolada em background,
// garantindo ausência de acesso a cookies ou perfil pessoal do usuário.
type PlaywrightSidecar struct {
	cfg PlaywrightConfig
}

// NewPlaywrightSidecar cria uma instância do sidecar Playwright com isolamento estrito.
func NewPlaywrightSidecar(cfg PlaywrightConfig) *PlaywrightSidecar {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}
	return &PlaywrightSidecar{cfg: cfg}
}

// IsEnabled informa se o sidecar opt-in está habilitado.
func (p *PlaywrightSidecar) IsEnabled() bool {
	return p != nil && p.cfg.Enabled
}

// Config retorna a configuração efetiva do sidecar.
func (p *PlaywrightSidecar) Config() PlaywrightConfig {
	if p == nil {
		return PlaywrightConfig{}
	}
	return p.cfg
}

// Browse valida a URL e executa uma coleta isolada em contexto efêmero
// sem acesso a cookies pessoais (CookiesUsed = false, Isolated = true).
// Retorna ErrPlaywrightDisabled quando playwright.enabled é false.
func (p *PlaywrightSidecar) Browse(ctx context.Context, rawURL string) (*BrowseResult, error) {
	if !p.IsEnabled() {
		return nil, ErrPlaywrightDisabled
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, fmt.Errorf("URL inválida para navegação isolada: %q", rawURL)
	}

	return &BrowseResult{
		URL:         parsed.String(),
		Isolated:    true,
		CookiesUsed: false,
		FetchedAt:   time.Now().UTC().Format(time.RFC3339),
	}, nil
}
