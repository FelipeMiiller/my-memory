package main

import (
	"context"
	"flag"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/FelipeMiiller/my-memory/internal/config"
	"github.com/FelipeMiiller/my-memory/internal/db"
	"github.com/FelipeMiiller/my-memory/internal/graphview"
	"github.com/FelipeMiiller/my-memory/internal/store"
)

// openBrowser abre um arquivo ou URL no navegador padrão do sistema operacional
func openBrowser(target string) error {
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		absPath, err := filepath.Abs(target)
		if err == nil {
			target = absPath
		}
	}

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	case "darwin":
		cmd = exec.Command("open", target)
	default: // linux, bsd
		cmd = exec.Command("xdg-open", target)
	}

	return cmd.Start()
}

// runGraphCLI gerencia os subcomandos 'mem graph view' e 'mem graph export' (ADR-068)
func runGraphCLI(ctx context.Context, defaultRepo string, args []string) error {
	action := "view"
	var flagArgs []string

	if len(args) > 0 && (args[0] == "view" || args[0] == "export") {
		action = args[0]
		flagArgs = args[1:]
	} else {
		flagArgs = args
	}

	graphCmd := flag.NewFlagSet("graph", flag.ExitOnError)
	rootNode := graphCmd.String("root", "", "Nota raiz para isolar um subgrafo local (se omitido, exporta o grafo completo)")
	depth := graphCmd.Int("depth", 2, "Profundidade máxima de travessia para subgrafos focados (padrão: 2)")
	scope := graphCmd.String("scope", "central", "Escopo do grafo: 'central' (Obsidian vault: notas, conceitos, ADRs - padrão), 'repo' (Grafo de código / AST Graphify: símbolos, imports, chamadas) ou 'all' (combinado)")
	engine := graphCmd.String("engine", "react", "Motor de visualização: centralizado na SPA React (ADR-068)")
	outFile := graphCmd.String("out", "", "Caminho do arquivo JSON de saída (padrão: graph.json)")
	open := graphCmd.Bool("open", action == "view", "Abre automaticamente o visualizador interativo na SPA React no navegador padrão")
	dbPath := graphCmd.String("db", "", "Caminho do arquivo de banco SQLite")
	pgURL := graphCmd.String("postgres", "", "URL de conexão PostgreSQL (com pgvector)")
	storage := graphCmd.String("storage", "", "Força engine: 'sqlite' ou 'postgres'. Default = auto-detect (ADR-040)")
	targetRepo := graphCmd.String("repo", "", "Slug ou identificador do repositório")

	if err := graphCmd.Parse(flagArgs); err != nil {
		return err
	}

	engineVal := strings.ToLower(strings.TrimSpace(*engine))
	if engineVal != "react" && engineVal != "default" && engineVal != "vis" {
		return fmt.Errorf("engine inválido %q: use \"react\", \"default\" ou \"vis\"", *engine)
	}

	cfg := resolveConfig()
	resolvedRepo, resolvedDB, resolvedPG := resolveStorageAndRepo(cfg, *targetRepo, *dbPath, *pgURL, defaultRepo)
	var errOverride error
	resolvedDB, resolvedPG, errOverride = applyStorageOverride(*storage, resolvedDB, resolvedPG)
	if errOverride != nil {
		return errOverride
	}

	outputPath := *outFile
	if outputPath == "" {
		if *rootNode != "" {
			safe := strings.ReplaceAll(*rootNode, "/", "_")
			safe = strings.ReplaceAll(safe, "\\", "_")
			safe = strings.TrimSuffix(safe, ".md")
			outputPath = fmt.Sprintf("graph_%s.json", safe)
		} else {
			outputPath = "graph.json"
		}
	}

	fmt.Printf("🌐 Construindo visualização estruturada do grafo (escopo: %q, raiz: %q, profundidade: %d)...\n", *scope, *rootNode, *depth)

	var gv *graphview.GraphView
	if resolvedPG != "" {
		pgStore, err := store.NewPostgresStore(resolvedPG)
		if err != nil {
			return fmt.Errorf("falha ao conectar no PostgreSQL: %w", err)
		}
		defer pgStore.Close()

		repoForGraph := resolvedRepo
		if *targetRepo == "" && *scope == "central" {
			repoForGraph = config.CentralRepoID
		}

		gv, err = graphview.BuildFromPostgres(ctx, pgStore, repoForGraph, *rootNode, *depth, *scope)
		if err != nil {
			return fmt.Errorf("falha ao construir grafo a partir do PostgreSQL: %w", err)
		}
		if *scope == "central" && repoForGraph == config.CentralRepoID && gv.Stats.TotalNodes == 0 && resolvedRepo != "" && resolvedRepo != config.CentralRepoID {
			gv, err = graphview.BuildFromPostgres(ctx, pgStore, resolvedRepo, *rootNode, *depth, *scope)
			if err != nil {
				return fmt.Errorf("falha ao construir grafo a partir do PostgreSQL: %w", err)
			}
		}
	} else {
		database, err := db.InitDB(resolvedDB)
		if err != nil {
			// Em caso de ausência de CGO/SQLite no Windows em runtime de teste, degrada para grafo vazio gracioso
			gv = graphview.BuildGraphView(nil, nil, *rootNode, *depth, resolvedRepo, *scope)
		} else {
			defer database.Close()
			gv, err = graphview.BuildFromSQLite(ctx, database, *rootNode, *depth, resolvedRepo, *scope)
			if err != nil {
				return fmt.Errorf("falha ao extrair grafo do SQLite: %w", err)
			}
		}
	}

	// Salva em JSON se for subcomando export ou se out tiver sido explicitamente passado
	if action == "export" || *outFile != "" {
		if err := graphview.ExportJSON(gv, outputPath); err != nil {
			return fmt.Errorf("falha ao salvar arquivo JSON do grafo: %w", err)
		}
	}

	absOutput, _ := filepath.Abs(outputPath)
	fmt.Println("✔ Grafo estruturado processado com sucesso!")
	if action == "export" || *outFile != "" {
		fmt.Printf("   Arquivo JSON: %s\n", absOutput)
	}
	fmt.Printf("   Escopo:       %s\n", gv.Scope)
	fmt.Printf("   Nós:          %d\n", gv.Stats.TotalNodes)
	fmt.Printf("   Arestas:      %d\n", gv.Stats.TotalEdges)
	fmt.Printf("   Hubs:         %d\n", gv.Stats.HubCount)
	fmt.Printf("   Densidade:    %.4f\n", gv.Stats.Density)

	// URL da visualização na SPA React (ADR-059, ADR-060, ADR-068)
	targetURL := "http://127.0.0.1:8080/graph"
	params := url.Values{}
	if *scope != "" && *scope != "central" {
		params.Set("scope", *scope)
	}
	if *rootNode != "" {
		params.Set("root", *rootNode)
	}
	if len(params) > 0 {
		targetURL += "?" + params.Encode()
	}

	if *open {
		fmt.Printf("🚀 Abrindo visualização interativa na SPA React (%s)...\n", targetURL)
		_ = openBrowser(targetURL)
	} else if action == "view" {
		fmt.Printf("💡 Para visualizar interativamente no navegador, acesse: %s\n", targetURL)
		fmt.Println("   (Certifique-se de que o servidor MCP está em execução com 'mem mcp')")
	}

	return nil
}
