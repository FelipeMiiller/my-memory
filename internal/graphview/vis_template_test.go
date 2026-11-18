package graphview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderVis_NoRemoteCDN(t *testing.T) {
	gv := &GraphView{
		Title:      "Test Graph",
		Repository: "test-repo",
		Nodes: []Node{
			{ID: "Note 1.md", Title: "Note 1", Radius: 10, CommunityID: 1},
			{ID: "Note 2.md", Title: "Note 2", Radius: 12, CommunityID: 1},
		},
		Edges: []Edge{
			{Source: "Note 1.md", Target: "Note 2.md", Weight: 1.5, Relation: "links_to"},
		},
	}

	html, err := RenderVis(gv, VisOptions{PhysicsAuto: true})
	if err != nil {
		t.Fatalf("RenderVis falhou: %v", err)
	}

	htmlStr := string(html)

	// Garante que não há chamadas a CDN remota
	forbidden := []string{"unpkg.com", "cdnjs.cloudflare.com", "jsdelivr.net", "http://", "https://"}
	for _, f := range forbidden {
		if strings.Contains(htmlStr, f) {
			t.Errorf("HTML emitido contém referência externa proibida %q", f)
		}
	}

	// Garante que referencia o script local
	if !strings.Contains(htmlStr, `<script src="vis-network.min.js"></script>`) {
		t.Error("HTML não contém tag de script local <script src=\"vis-network.min.js\"></script>")
	}

	// Garante que a versão é registrada
	if !strings.Contains(htmlStr, VisNetworkVersion) {
		t.Errorf("HTML não registra a versão %s da vis-network", VisNetworkVersion)
	}
}

func TestRenderVis_PhysicsThreshold(t *testing.T) {
	// Menos de 30 nós -> física desligada
	gvSmall := &GraphView{
		Nodes: make([]Node, 10),
	}
	for i := range gvSmall.Nodes {
		gvSmall.Nodes[i] = Node{ID: string(rune('a' + i)), Title: "Nó"}
	}
	htmlSmall, err := RenderVis(gvSmall, VisOptions{PhysicsAuto: true})
	if err != nil {
		t.Fatalf("RenderVis small falhou: %v", err)
	}
	if !strings.Contains(string(htmlSmall), "physicsEnabled =  false") && !strings.Contains(string(htmlSmall), "physicsEnabled = false") {
		t.Error("esperava physicsEnabled = false para < 30 nós")
	}

	// 30 nós ou mais -> física ligada
	gvLarge := &GraphView{
		Nodes: make([]Node, 30),
	}
	for i := range gvLarge.Nodes {
		gvLarge.Nodes[i] = Node{ID: string(rune('A' + i)), Title: "Nó"}
	}
	htmlLarge, err := RenderVis(gvLarge, VisOptions{PhysicsAuto: true})
	if err != nil {
		t.Fatalf("RenderVis large falhou: %v", err)
	}
	if !strings.Contains(string(htmlLarge), "physicsEnabled =  true") && !strings.Contains(string(htmlLarge), "physicsEnabled = true") {
		t.Error("esperava physicsEnabled = true para >= 30 nós")
	}
}

func TestRenderVis_EmptyVault(t *testing.T) {
	gvEmpty := &GraphView{
		Nodes: []Node{},
	}
	html, err := RenderVis(gvEmpty, VisOptions{PhysicsAuto: true})
	if err != nil {
		t.Fatalf("RenderVis empty falhou: %v", err)
	}
	htmlStr := string(html)
	if !strings.Contains(htmlStr, "O vault não tem documentos indexados") {
		t.Error("esperava aviso de vault vazio no HTML emitido")
	}
	if strings.Contains(htmlStr, `<div id="network"></div>`) {
		t.Error("vault vazio não deveria renderizar o contêiner #network")
	}
}

func TestExportVis_WritesPairOfFiles(t *testing.T) {
	tmpDir := t.TempDir()
	outHtml := filepath.Join(tmpDir, "sub", "vis_graph.html")

	gv := &GraphView{
		Title: "Export Test",
		Nodes: []Node{{ID: "a", Title: "A"}},
	}

	if err := ExportVis(gv, outHtml); err != nil {
		t.Fatalf("ExportVis falhou: %v", err)
	}

	// Verifica criação do HTML
	htmlData, err := os.ReadFile(outHtml)
	if err != nil {
		t.Fatalf("HTML não foi gravado: %v", err)
	}
	if len(htmlData) == 0 {
		t.Error("HTML gravado está vazio")
	}

	// Verifica criação do asset JS ao lado do HTML
	assetPath := filepath.Join(tmpDir, "sub", "vis-network.min.js")
	assetData, err := os.ReadFile(assetPath)
	if err != nil {
		t.Fatalf("vis-network.min.js não foi gravado ao lado do HTML: %v", err)
	}
	if len(assetData) != len(VisNetworkAsset) {
		t.Errorf("tamanho do asset gravado %d != embutido %d", len(assetData), len(VisNetworkAsset))
	}
}
