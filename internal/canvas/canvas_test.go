package canvas

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateID(t *testing.T) {
	id1 := GenerateID()
	id2 := GenerateID()

	if len(id1) != 16 {
		t.Errorf("ID gerado deve ter 16 caracteres hex, obteve %d (%s)", len(id1), id1)
	}
	if id1 == id2 {
		t.Errorf("IDs consecutivos não devem colidir: %s == %s", id1, id2)
	}
}

func TestFromNeighbors(t *testing.T) {
	center := "Arquitetura"
	neighbors := []string{"Autenticacao", "Banco de Dados", "Cache Redis", "Fila RabbitMQ"}

	c := FromNeighbors(center, neighbors)

	// Deve ter 1 nó central + 4 vizinhos = 5 nós
	if len(c.Nodes) != 5 {
		t.Fatalf("Esperava 5 nós, obteve %d", len(c.Nodes))
	}

	// Deve ter 4 arestas (1 do centro para cada vizinho)
	if len(c.Edges) != 4 {
		t.Fatalf("Esperava 4 arestas, obteve %d", len(c.Edges))
	}

	// Verifica se todos os nós têm IDs únicos
	nodeIDs := make(map[string]bool)
	for _, n := range c.Nodes {
		if nodeIDs[n.ID] {
			t.Errorf("ID de nó duplicado encontrado: %s", n.ID)
		}
		nodeIDs[n.ID] = true
	}

	// Verifica se as arestas apontam para nós que realmente existem (integridade referencial)
	for _, e := range c.Edges {
		if !nodeIDs[e.FromNode] {
			t.Errorf("fromNode %s não existe na lista de nós", e.FromNode)
		}
		if !nodeIDs[e.ToNode] {
			t.Errorf("toNode %s não existe na lista de nós", e.ToNode)
		}
		if e.ToEnd != "arrow" {
			t.Errorf("Esperava toEnd='arrow', obteve %s", e.ToEnd)
		}
	}

	// Valida serialização JSON
	data, err := c.ToJSON()
	if err != nil {
		t.Fatalf("Erro ao serializar JSON Canvas: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("JSON gerado inválido: %v", err)
	}

	if _, ok := parsed["nodes"]; !ok {
		t.Errorf("Chave 'nodes' ausente no JSON gerado")
	}
	if _, ok := parsed["edges"]; !ok {
		t.Errorf("Chave 'edges' ausente no JSON gerado")
	}
}

func TestSaveToFile(t *testing.T) {
	c := FromNeighbors("NotaCentral", []string{"Vizinho1"})

	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.canvas")

	if err := c.SaveToFile(filePath); err != nil {
		t.Fatalf("Falha ao salvar canvas: %v", err)
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Falha ao ler arquivo salvo: %v", err)
	}

	if !strings.Contains(string(content), "NotaCentral.md") {
		t.Errorf("Conteúdo não contém o nó esperado: %s", string(content))
	}
}

func TestValidate_AceitaCanvasValido(t *testing.T) {
	raw := `{"nodes":[{"id":"raiz","type":"text","x":0,"y":0,"width":100,"height":50,"text":"Raiz"},{"id":"n1","type":"file","x":10,"y":10,"width":100,"height":50,"file":"notes/alvo.md"}],"edges":[{"id":"e1","fromNode":"raiz","toNode":"n1"}]}`

	parsed, err := Validate([]byte(raw))
	if err != nil {
		t.Fatalf("Validate rejeitou canvas válido: %v", err)
	}
	if len(parsed.Nodes) != 2 {
		t.Errorf("nós = %d, esperava 2", len(parsed.Nodes))
	}
	if len(parsed.Edges) != 1 {
		t.Errorf("arestas = %d, esperava 1", len(parsed.Edges))
	}
	if root := parsed.RootNodeID(); root != "raiz" {
		t.Errorf("nó raiz = %q, esperava 'raiz'", root)
	}
	files := parsed.ReferencedFiles()
	if len(files) != 1 || files[0] != "notes/alvo.md" {
		t.Errorf("arquivos referenciados = %v, esperava [notes/alvo.md]", files)
	}
}

func TestValidate_RejeitaCanvasInvalido(t *testing.T) {
	cases := map[string]string{
		"json malformado":   `{"nodes":`,
		"sem nodes":         `{"edges":[]}`,
		"nodes nao lista":   `{"nodes":{}}`,
		"id duplicado":      `{"nodes":[{"id":"a","type":"text","x":0,"y":0,"width":1,"height":1},{"id":"a","type":"text","x":0,"y":0,"width":1,"height":1}]}`,
		"tipo desconhecido": `{"nodes":[{"id":"a","type":"zzz","x":0,"y":0,"width":1,"height":1}]}`,
		"geometria ausente": `{"nodes":[{"id":"a","type":"text"}]}`,
		"file sem file":     `{"nodes":[{"id":"a","type":"file","x":0,"y":0,"width":1,"height":1}]}`,
		"link sem url":      `{"nodes":[{"id":"a","type":"link","x":0,"y":0,"width":1,"height":1}]}`,
		"aresta orfa":       `{"nodes":[{"id":"a","type":"text","x":0,"y":0,"width":1,"height":1}],"edges":[{"id":"e","fromNode":"a","toNode":"z"}]}`,
		"aresta sem id":     `{"nodes":[{"id":"a","type":"text","x":0,"y":0,"width":1,"height":1}],"edges":[{"fromNode":"a","toNode":"a"}]}`,
	}

	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := Validate([]byte(raw)); err == nil {
				t.Errorf("Validate aceitou canvas inválido (%s)", name)
			}
		})
	}
}

func TestRootNodeID_SemRaiz(t *testing.T) {
	// Todo nó tem aresta de entrada: não há raiz.
	raw := `{"nodes":[{"id":"a","type":"text","x":0,"y":0,"width":1,"height":1},{"id":"b","type":"text","x":0,"y":0,"width":1,"height":1}],"edges":[{"id":"e","fromNode":"b","toNode":"a"}]}`
	parsed, err := Validate([]byte(raw))
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if root := parsed.RootNodeID(); root != "b" {
		t.Errorf("nó raiz = %q, esperava 'b' (nó sem aresta de entrada)", root)
	}

	empty := &Canvas{}
	if root := empty.RootNodeID(); root != "" {
		t.Errorf("nó raiz de canvas vazio = %q, esperava vazio", root)
	}
}

func TestReferencedFiles_Deduplica(t *testing.T) {
	raw := `{"nodes":[{"id":"a","type":"file","x":0,"y":0,"width":1,"height":1,"file":"x.md"},{"id":"b","type":"file","x":0,"y":0,"width":1,"height":1,"file":"x.md"},{"id":"c","type":"text","x":0,"y":0,"width":1,"height":1}]}`
	parsed, err := Validate([]byte(raw))
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	files := parsed.ReferencedFiles()
	if len(files) != 1 || files[0] != "x.md" {
		t.Errorf("arquivos referenciados = %v, esperava [x.md]", files)
	}
}
