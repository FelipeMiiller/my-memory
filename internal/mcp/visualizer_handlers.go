package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/FelipeMiiller/my-memory/internal/graphview"
)

// GraphViewFunc define a assinatura para construção do grafo visual
type GraphViewFunc func(ctx context.Context, repo, rootNode string, maxDepth int, scope string) (*graphview.GraphView, error)

// VisualizeGraphResult é o structuredContent de memory_visualize_graph (ADR-068).
//
// structuredContent: {url?: string, path?: string, scope?: string, repository?: string, total_nodes: number, total_edges: number, hub_count: number, density: number, nodes: Node[], edges: Edge[]}
type VisualizeGraphResult struct {
	URL        string           `json:"url,omitempty"`
	Path       string           `json:"path,omitempty"`
	Scope      string           `json:"scope,omitempty"`
	Repository string           `json:"repository,omitempty"`
	TotalNodes int              `json:"total_nodes"`
	TotalEdges int              `json:"total_edges"`
	HubCount   int              `json:"hub_count"`
	Density    float64          `json:"density"`
	Nodes      []graphview.Node `json:"nodes"`
	Edges      []graphview.Edge `json:"edges"`
}

// NewMemoryVisualizeGraphHandler instancia o handler da ferramenta memory_visualize_graph.
func NewMemoryVisualizeGraphHandler(gvFn GraphViewFunc, defaultRoot string, baseURL func() string) ToolHandlerFunc {
	return func(ctx context.Context, args json.RawMessage) (any, error) {
		var rawMap map[string]json.RawMessage
		if err := json.Unmarshal(args, &rawMap); err != nil {
			return nil, NewError(CodeInvalidParams, "Parâmetros inválidos para memory_visualize_graph", err.Error())
		}

		var rootNode, outputPath, repo, scope string
		maxDepth := 2

		if rawRoot, ok := rawMap["root_node"]; ok {
			_ = json.Unmarshal(rawRoot, &rootNode)
		}
		if rawDepth, ok := rawMap["max_depth"]; ok {
			_ = json.Unmarshal(rawDepth, &maxDepth)
		}
		if rawOut, ok := rawMap["output_path"]; ok {
			_ = json.Unmarshal(rawOut, &outputPath)
		}
		if rawRepo, ok := rawMap["repository"]; ok {
			_ = json.Unmarshal(rawRepo, &repo)
		}
		if rawScope, ok := rawMap["scope"]; ok {
			_ = json.Unmarshal(rawScope, &scope)
		}
		if scope == "" {
			scope = "central"
		}

		var gv *graphview.GraphView
		var err error

		if gvFn != nil {
			gv, err = gvFn(ctx, repo, rootNode, maxDepth, scope)
			if err != nil {
				return nil, NewError(CodeInternalError, "Falha ao construir grafo da memória", err.Error())
			}
		} else {
			// Fallback vazio seguro
			gv = graphview.BuildGraphView(nil, nil, rootNode, maxDepth, repo, scope)
		}

		// Se outputPath for explicitamente solicitado, salva em JSON
		var savedPath string
		if outputPath != "" {
			graphDir := GraphArtifactsDir(defaultRoot)
			if err := os.MkdirAll(graphDir, 0o755); err != nil {
				return nil, NewError(CodeInternalError, "Falha ao preparar o diretório de artefatos do grafo", err.Error())
			}
			fileName := artifactFileName(outputPath)
			savedPath = filepath.Join(graphDir, fileName)
			if err := graphview.ExportJSON(gv, savedPath); err != nil {
				return nil, NewError(CodeInternalError, "Falha ao exportar dados JSON do grafo", err.Error())
			}
		}

		// A URL aponta para a rota da SPA React (/graph) servida pelo transporte HTTP (ADR-059, ADR-068)
		servedURL := ""
		if baseURL != nil {
			if b := strings.TrimRight(baseURL(), "/"); b != "" {
				servedURL = b + "/graph"
				params := url.Values{}
				if scope != "" && scope != "central" {
					params.Set("scope", scope)
				}
				if rootNode != "" {
					params.Set("root", rootNode)
				}
				if len(params) > 0 {
					servedURL += "?" + params.Encode()
				}
			}
		}

		var sb strings.Builder
		sb.WriteString("### 🌐 Visualização Interativa do Grafo (SPA React)\n\n")
		if servedURL != "" {
			sb.WriteString(fmt.Sprintf("- **URL Servida**: %s\n", servedURL))
		}
		if savedPath != "" {
			absPath, _ := filepath.Abs(savedPath)
			sb.WriteString(fmt.Sprintf("- **Arquivo JSON**: `%s`\n", absPath))
		}
		if gv.Repository != "" {
			sb.WriteString(fmt.Sprintf("- **Repositório**: `%s`\n", gv.Repository))
		}
		if gv.Scope != "" {
			sb.WriteString(fmt.Sprintf("- **Escopo**: `%s`\n", gv.Scope))
		}
		sb.WriteString(fmt.Sprintf("- **Total de Nós**: %d\n", gv.Stats.TotalNodes))
		sb.WriteString(fmt.Sprintf("- **Total de Arestas**: %d\n", gv.Stats.TotalEdges))
		sb.WriteString(fmt.Sprintf("- **Nós Centrais (Hubs)**: %d\n", gv.Stats.HubCount))
		sb.WriteString(fmt.Sprintf("- **Densidade**: %.4f\n", gv.Stats.Density))
		if rootNode != "" {
			sb.WriteString(fmt.Sprintf("- **Nó Raiz Focado**: `%s` (Profundidade: %d)\n", rootNode, maxDepth))
		}
		sb.WriteString("\n*Os dados do grafo são renderizados interativamente diretamente na SPA React com física de forças, busca em tempo real e filtros.*")

		nodes := gv.Nodes
		if nodes == nil {
			nodes = make([]graphview.Node, 0)
		}
		edges := gv.Edges
		if edges == nil {
			edges = make([]graphview.Edge, 0)
		}

		structured := VisualizeGraphResult{
			Scope:      gv.Scope,
			Repository: gv.Repository,
			TotalNodes: gv.Stats.TotalNodes,
			TotalEdges: gv.Stats.TotalEdges,
			HubCount:   gv.Stats.HubCount,
			Density:    gv.Stats.Density,
			Nodes:      nodes,
			Edges:      edges,
		}
		if servedURL != "" {
			structured.URL = servedURL
		}
		if savedPath != "" {
			absPath, _ := filepath.Abs(savedPath)
			structured.Path = absPath
		}

		return NewStructuredResult(sb.String(), structured), nil
	}
}

// artifactFileName extrai o nome do arquivo de um output_path pedido
func artifactFileName(outputPath string) string {
	name := filepath.Base(filepath.FromSlash(outputPath))
	name = strings.ReplaceAll(name, "\\", "_")
	name = strings.ReplaceAll(name, "/", "_")
	if name == "" || name == "." || name == ".." {
		return "graph.json"
	}
	return name
}

// SetGraphViewHandler registra ou atualiza o handler de visualização de grafo no servidor MCP
func (s *Server) SetGraphViewHandler(gvFn GraphViewFunc, defaultRoot string) {
	s.RegisterTool(ToolMemoryVisualizeGraph, NewMemoryVisualizeGraphHandler(gvFn, defaultRoot, s.BaseURL))
}
