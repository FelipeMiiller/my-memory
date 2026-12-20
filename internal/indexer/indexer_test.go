package indexer

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/FelipeMiiller/my-memory/internal/embedder"
)

func TestParseNoteFrontmatterTitleTagsLinks(t *testing.T) {
	content := "---\ntitle: Minha Nota\ntags: [Go, backend]\nstatus: active\n---\n\n# Ignorado\n\nTexto com [[Outra Nota]] e [[Outra Nota]] e #extra.\n\n## Seção\n\nMais texto.\n"
	note := parseNote("pasta/nota.md", content)
	if note.title != "Minha Nota" {
		t.Fatalf("title=%q", note.title)
	}
	if note.links["Outra Nota"] != 2 {
		t.Fatalf("links=%v", note.links)
	}
	keys := map[string]bool{}
	for _, tag := range note.tags {
		keys[tag.key] = true
	}
	for _, want := range []string{"go", "backend", "extra"} {
		if !keys[want] {
			t.Fatalf("missing tag %q in %v", want, note.tags)
		}
	}
	if len(note.properties) != 1 || note.properties[0].key != "status" {
		t.Fatalf("properties=%v", note.properties)
	}
	for _, c := range note.chunks {
		if strings.Contains(c.content, "title:") {
			t.Fatalf("frontmatter leaked into chunk: %q", c.content)
		}
		if c.startByte < strings.Index(content, "# Ignorado") {
			t.Fatalf("chunk starts inside frontmatter: %+v", c)
		}
	}
	last := note.chunks[len(note.chunks)-1]
	if last.headingPath != "Ignorado > Seção" {
		t.Fatalf("headingPath=%q", last.headingPath)
	}
}

func TestParseNoteTitleFallbacks(t *testing.T) {
	if got := parseNote("a/b.md", "# Título H1\n\ncorpo").title; got != "Título H1" {
		t.Fatalf("h1 title=%q", got)
	}
	if got := parseNote("a/minha-nota.md", "sem heading").title; got != "minha-nota" {
		t.Fatalf("filename title=%q", got)
	}
	if got := parseNote("a/b.md", ""); len(got.chunks) != 0 {
		t.Fatalf("empty note chunks=%v", got.chunks)
	}
}

func TestChunkCapAndOverlap(t *testing.T) {
	long := strings.Repeat("x", chunkCap*2+100)
	parts := splitBlock(long)
	if len(parts) < 2 {
		t.Fatalf("parts=%d", len(parts))
	}
	for _, p := range parts {
		if utf8.RuneCountInString(p) > chunkCap {
			t.Fatalf("part over cap: %d", utf8.RuneCountInString(p))
		}
	}
	// Overlap: second window repeats the tail of the first.
	if !strings.HasSuffix(parts[0], parts[1][:chunkOverlap]) {
		t.Fatal("missing overlap between windows")
	}
}

func TestVectorLiteral(t *testing.T) {
	vec := make([]float32, embedder.EmbeddingDim)
	vec[0] = 3
	vec[1] = 4
	lit, err := vectorLiteral(vec)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(lit, "[0.6,0.8,") {
		t.Fatalf("not normalized: %.40s", lit)
	}
	if _, err := vectorLiteral(make([]float32, 10)); err == nil {
		t.Fatal("wrong dim accepted")
	}
	if _, err := vectorLiteral(make([]float32, embedder.EmbeddingDim)); err == nil {
		t.Fatal("zero vector accepted")
	}
	nan := make([]float32, embedder.EmbeddingDim)
	nan[0] = float32(math.NaN())
	if _, err := vectorLiteral(nan); err == nil {
		t.Fatal("NaN accepted")
	}
}

func TestBackoffCaps(t *testing.T) {
	if backoff(1) >= backoff(3) {
		t.Fatal("backoff not growing")
	}
	if backoff(20) > 5*60*1e9 {
		t.Fatalf("backoff over cap: %v", backoff(20))
	}
}
