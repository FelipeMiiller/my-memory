package main

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/FelipeMiiller/my-memory/internal/config"
)

func TestResolveCerebroPath_Precedence(t *testing.T) {
	globalDir := t.TempDir()
	t.Setenv(config.GlobalConfigDirEnv, globalDir)
	t.Setenv("MY_MEMORY_CEREBRO_PATH", "")

	flagDir := filepath.Join(t.TempDir(), "flag-cerebro")
	envDir := filepath.Join(t.TempDir(), "env-cerebro")
	globalCerebroDir := filepath.Join(t.TempDir(), "global-cerebro")
	localCerebroDir := filepath.Join(t.TempDir(), "local-cerebro")

	if err := config.SaveGlobalConfig(&config.GlobalConfig{
		Version: 1,
		CentralVault: config.CentralVaultConfig{
			Path: globalCerebroDir,
		},
	}); err != nil {
		t.Fatalf("SaveGlobalConfig falhou: %v", err)
	}

	localCfg := &config.Config{
		CentralVault: config.CentralVaultConfig{
			Path: localCerebroDir,
		},
	}

	// 1. Flag --cerebro-path vence MY_MEMORY_CEREBRO_PATH, config global e config local
	t.Setenv("MY_MEMORY_CEREBRO_PATH", envDir)
	mcpFlags := flag.NewFlagSet("mcp-test", flag.ContinueOnError)
	cerebroFlag := mcpFlags.String("cerebro-path", "", "")
	if err := mcpFlags.Parse([]string{"--cerebro-path", flagDir}); err != nil {
		t.Fatalf("Parse --cerebro-path falhou: %v", err)
	}
	if got := resolveCerebroPath(*cerebroFlag, localCfg); got != flagDir {
		t.Errorf("esperava flag %q vencer precedência, obteve %q", flagDir, got)
	}

	// 2. MY_MEMORY_CEREBRO_PATH vence config global e config local quando flag está vazia/espaços
	if got := resolveCerebroPath("   ", localCfg); got != envDir {
		t.Errorf("esperava MY_MEMORY_CEREBRO_PATH %q vencer config, obteve %q", envDir, got)
	}

	// 3. central_vault.path do config global vence config local quando flag e env estão vazios
	t.Setenv("MY_MEMORY_CEREBRO_PATH", "  ")
	if got := resolveCerebroPath("", localCfg); got != globalCerebroDir {
		t.Errorf("esperava global central_vault.path %q vencer local, obteve %q", globalCerebroDir, got)
	}

	// 4. central_vault.path do config local atua como fallback quando config global não define path
	if err := config.SaveGlobalConfig(&config.GlobalConfig{Version: 1}); err != nil {
		t.Fatalf("SaveGlobalConfig vazio falhou: %v", err)
	}
	if got := resolveCerebroPath("", localCfg); got != localCerebroDir {
		t.Errorf("esperava local central_vault.path %q como fallback, obteve %q", localCerebroDir, got)
	}

	// 5. Sem nenhuma fonte configurada retorna string vazia
	if got := resolveCerebroPath("", &config.Config{}); got != "" {
		t.Errorf("esperava string vazia sem fontes, obteve %q", got)
	}
	if got := resolveCerebroPath("", nil); got != "" {
		t.Errorf("esperava string vazia com mcpCfg nil, obteve %q", got)
	}

	// 6. Expande prefixo "~/" corretamente
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		wantHome := filepath.Join(home, "CerebroCentral")
		if got := resolveCerebroPath("~/CerebroCentral", nil); got != wantHome {
			t.Errorf("esperava expansão de '~/' para %q, obteve %q", wantHome, got)
		}
	}
}
