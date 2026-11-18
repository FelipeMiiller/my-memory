package graphview

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"

	"github.com/FelipeMiiller/my-memory/internal/deeplink"
)

// VisOptions define as opções de renderização do motor vis-network.
type VisOptions struct {
	PhysicsAuto bool
}

// VisNode representa um nó formatado para o dataset da vis-network.
type VisNode struct {
	ID          string  `json:"id"`
	Label       string  `json:"label"`
	Color       string  `json:"color"`
	Value       float64 `json:"value"`
	Title       string  `json:"title"`
	PageRank    float64 `json:"pageRank"`
	CommunityID int     `json:"communityId"`
	IsRoot      bool    `json:"isRoot"`
	DeepLink    string  `json:"deepLink,omitempty"`
}

// VisEdge representa uma aresta formatada para o dataset da vis-network.
type VisEdge struct {
	From  string  `json:"from"`
	To    string  `json:"to"`
	Width float64 `json:"width"`
	Color string  `json:"color"`
	Title string  `json:"title,omitempty"`
}

type visTemplateData struct {
	Title              string
	Repository         string
	Version            string
	Stats              GraphStats
	FormattedUpdatedAt string
	NodesJSON          template.JS
	EdgesJSON          template.JS
	PhysicsEnabled     bool
	EmptyVault         bool
}

const visHTMLTemplate = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
  <meta charset="UTF-8">
  <meta http-equiv="Content-Type" content="text/html; charset=UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{ .Title }} (vis-network {{ .Version }})</title>
  <script src="vis-network.min.js"></script>
  <style>
    :root {
      --bg: #090d16;
      --bg-surface: #0f172a;
      --border: #1e293b;
      --text: #f8fafc;
      --text-muted: #94a3b8;
      --accent: #38bdf8;
    }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      background-color: var(--bg);
      color: var(--text);
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Helvetica, Arial, sans-serif;
      overflow: hidden;
      width: 100vw;
      height: 100vh;
      user-select: none;
    }
    #network {
      width: 100%;
      height: 100%;
    }
    header {
      position: absolute;
      top: 16px;
      left: 16px;
      z-index: 10;
      background: rgba(15, 23, 42, 0.85);
      backdrop-filter: blur(8px);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 12px 18px;
      display: flex;
      flex-direction: column;
      gap: 6px;
      box-shadow: 0 4px 20px rgba(0, 0, 0, 0.4);
    }
    h1 {
      font-size: 1.15rem;
      font-weight: 600;
      color: #fff;
    }
    .meta {
      font-size: 0.8rem;
      color: var(--text-muted);
    }
    .stats-bar {
      display: flex;
      gap: 12px;
      margin-top: 4px;
      font-size: 0.75rem;
      color: var(--accent);
    }
    #details {
      position: absolute;
      bottom: 16px;
      right: 16px;
      z-index: 10;
      background: rgba(15, 23, 42, 0.9);
      backdrop-filter: blur(8px);
      border: 1px solid var(--border);
      border-radius: 10px;
      padding: 12px 16px;
      max-width: 320px;
      display: none;
    }
    #details h3 {
      font-size: 0.95rem;
      color: #fff;
      margin-bottom: 6px;
    }
    #details p {
      font-size: 0.8rem;
      color: var(--text-muted);
      margin: 3px 0;
    }
    #details a {
      display: inline-block;
      margin-top: 6px;
      font-size: 0.8rem;
      color: var(--accent);
      text-decoration: none;
    }
    #details a:hover {
      text-decoration: underline;
    }
    .empty-msg {
      position: absolute;
      top: 50%;
      left: 50%;
      transform: translate(-50%, -50%);
      text-align: center;
      color: var(--text-muted);
      font-size: 1.1rem;
    }
  </style>
</head>
<body>
  <header>
    <h1>{{ .Title }}</h1>
    <div class="meta">Engine: vis-network v{{ .Version }} &bull; Repo: {{ .Repository }} &bull; Atualizado: {{ .FormattedUpdatedAt }}</div>
    <div class="stats-bar">
      <span>Nós: {{ .Stats.TotalNodes }}</span>
      <span>Arestas: {{ .Stats.TotalEdges }}</span>
      <span>Densidade: {{ printf "%.4f" .Stats.Density }}</span>
      <span>Comunidades: {{ .Stats.CommunityCount }}</span>
      <span>Modularidade Q: {{ printf "%.4f" .Stats.Modularity }}</span>
    </div>
  </header>

  {{ if .EmptyVault }}
  <div class="empty-msg">
    <h2>O vault não tem documentos indexados</h2>
    <p style="margin-top: 8px; font-size: 0.9rem;">Execute <code>mem index</code> para indexar suas notas antes de gerar a visualização.</p>
  </div>
  {{ else }}
  <div id="network"></div>
  <div id="details">
    <h3 id="det-label"></h3>
    <p id="det-id"></p>
    <p id="det-pagerank"></p>
    <p id="det-community"></p>
    <div id="det-link-container"></div>
  </div>

  <script>
    const rawNodes = {{ .NodesJSON }};
    const rawEdges = {{ .EdgesJSON }};
    const physicsEnabled = {{ .PhysicsEnabled }};

    const nodes = new vis.DataSet(rawNodes.map(n => ({
      id: n.id,
      label: n.label,
      color: {
        background: n.color,
        border: n.isRoot ? '#f59e0b' : '#334155',
        highlight: { background: n.color, border: '#38bdf8' }
      },
      value: n.value,
      title: n.title,
      borderWidth: n.isRoot ? 3 : 1,
      font: { color: '#f8fafc', size: 12, face: 'sans-serif' },
      pageRank: n.pageRank,
      communityId: n.communityId,
      deepLink: n.deepLink
    })));

    const edges = new vis.DataSet(rawEdges.map(e => ({
      from: e.from,
      to: e.to,
      width: Math.max(1, e.width),
      color: { color: e.color || '#475569', highlight: '#38bdf8' },
      arrows: 'to',
      title: e.title
    })));

    const container = document.getElementById('network');
    const data = { nodes, edges };
    const options = {
      physics: {
        enabled: physicsEnabled,
        solver: 'forceAtlas2Based',
        forceAtlas2Based: {
          gravitationalConstant: -50,
          centralGravity: 0.01,
          springLength: 100,
          springConstant: 0.08
        },
        stabilization: { iterations: 100 }
      },
      interaction: {
        hover: true,
        tooltipDelay: 200,
        zoomView: true
      }
    };

    const network = new vis.Network(container, data, options);

    const detailsBox = document.getElementById('details');
    const detLabel = document.getElementById('det-label');
    const detId = document.getElementById('det-id');
    const detPageRank = document.getElementById('det-pagerank');
    const detCommunity = document.getElementById('det-community');
    const detLinkContainer = document.getElementById('det-link-container');

    network.on('click', function(params) {
      if (params.nodes.length > 0) {
        const nodeId = params.nodes[0];
        const node = nodes.get(nodeId);
        if (node) {
          detLabel.textContent = node.label;
          detId.textContent = 'ID: ' + node.id;
          detPageRank.textContent = 'PageRank: ' + (node.pageRank ? node.pageRank.toFixed(6) : '0.000000');
          detCommunity.textContent = 'Comunidade: ' + node.communityId;
          detLinkContainer.innerHTML = '';
          if (node.deepLink) {
            const a = document.createElement('a');
            a.href = node.deepLink;
            a.textContent = 'Abrir no Obsidian \u2197';
            detLinkContainer.appendChild(a);
          }
          detailsBox.style.display = 'block';
        }
      } else {
        detailsBox.style.display = 'none';
      }
    });
  </script>
  {{ end }}
</body>
</html>
`

func resolveVisNodeColor(n Node) string {
	if n.Color != "" {
		return n.Color
	}
	if n.CommunityColor != "" {
		return n.CommunityColor
	}
	if c := GetColorForCommunity(n.CommunityID); c != "" {
		return c
	}
	return "#64748b"
}

// RenderVis converte um *GraphView em bytes HTML utilizando o renderizador vis-network.
func RenderVis(gv *GraphView, opts VisOptions) ([]byte, error) {
	if gv == nil {
		gv = &GraphView{}
	}

	emptyVault := len(gv.Nodes) == 0

	visNodes := make([]VisNode, 0, len(gv.Nodes))
	for _, n := range gv.Nodes {
		val := n.Radius
		if val <= 0 {
			val = 15
		}

		tooltip := fmt.Sprintf("<strong>%s</strong><br>ID: %s<br>PageRank: %.6f<br>Comunidade: %d",
			template.HTMLEscapeString(n.Title),
			template.HTMLEscapeString(n.ID),
			n.PageRank,
			n.CommunityID,
		)

		obsidianLink := ""
		if n.ID != "" {
			links := deeplink.GenerateLinks("", gv.Repository, n.ID, 0)
			obsidianLink = links.Obsidian
		}

		visNodes = append(visNodes, VisNode{
			ID:          n.ID,
			Label:       n.Title,
			Color:       resolveVisNodeColor(n),
			Value:       val,
			Title:       tooltip,
			PageRank:    n.PageRank,
			CommunityID: n.CommunityID,
			IsRoot:      n.IsRoot,
			DeepLink:    obsidianLink,
		})
	}

	visEdges := make([]VisEdge, 0, len(gv.Edges))
	for _, e := range gv.Edges {
		w := e.Weight
		if w <= 0 {
			w = 1.0
		}
		c := e.Color
		if c == "" {
			c = "#475569"
		}
		visEdges = append(visEdges, VisEdge{
			From:  e.Source,
			To:    e.Target,
			Width: w,
			Color: c,
			Title: e.Relation,
		})
	}

	nodesBytes, err := json.Marshal(visNodes)
	if err != nil {
		return nil, fmt.Errorf("falha ao serializar nós vis: %w", err)
	}

	edgesBytes, err := json.Marshal(visEdges)
	if err != nil {
		return nil, fmt.Errorf("falha ao serializar arestas vis: %w", err)
	}

	physics := len(gv.Nodes) >= 30
	if !opts.PhysicsAuto {
		// Se explicitamente configurado de outra forma
	}

	data := visTemplateData{
		Title:              gv.Title,
		Repository:         gv.Repository,
		Version:            VisNetworkVersion,
		Stats:              gv.Stats,
		FormattedUpdatedAt: gv.FormattedUpdatedAt(),
		NodesJSON:          template.JS(nodesBytes),
		EdgesJSON:          template.JS(edgesBytes),
		PhysicsEnabled:     physics,
		EmptyVault:         emptyVault,
	}

	tmpl, err := template.New("visview").Parse(visHTMLTemplate)
	if err != nil {
		return nil, fmt.Errorf("falha ao compilar template vis: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("falha ao renderizar template vis: %w", err)
	}

	return buf.Bytes(), nil
}

// ExportVis gera o arquivo HTML do grafo com o motor vis-network e escreve
// o arquivo JS vendorizado lado a lado no mesmo diretório.
func ExportVis(gv *GraphView, outputPath string) error {
	htmlBytes, err := RenderVis(gv, VisOptions{PhysicsAuto: true})
	if err != nil {
		return err
	}

	dir := filepath.Dir(outputPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("falha ao criar diretório %s: %w", dir, err)
		}
	}

	if err := os.WriteFile(outputPath, htmlBytes, 0644); err != nil {
		return fmt.Errorf("falha ao gravar HTML vis: %w", err)
	}

	assetPath := filepath.Join(dir, "vis-network.min.js")
	if len(VisNetworkAsset) == 0 {
		return fmt.Errorf("asset vis-network.min.js ausente no binário")
	}

	if err := os.WriteFile(assetPath, VisNetworkAsset, 0644); err != nil {
		return fmt.Errorf("falha ao gravar asset vis-network.min.js em %s: %w", assetPath, err)
	}

	return nil
}
