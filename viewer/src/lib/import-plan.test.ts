import { describe, expect, it } from "vitest"
import {
  ACCEPTED_EXTENSIONS,
  UNSUPPORTED_EXTENSION_MESSAGE,
  buildCanonicalFrontmatter,
  buildObsidianMarkdown,
  detectFormat,
  findCanvasNode,
  joinVaultPath,
  normalizeRelativePath,
  parseObsidianEnvelope,
  planImport,
  plannedEntries,
  rejectedEntries,
  resolveBatchNotes,
  resolveConflictPath,
  validateCanvasDocument,
} from "./import-plan"

describe("detectFormat (T2 — ADR-076 D-2)", () => {
  it("reconhece as quatro extensões aceitas, sem diferenciar maiúsculas", () => {
    expect(detectFormat("nota.md")).toBe("md")
    expect(detectFormat("nota.MD")).toBe("md")
    expect(detectFormat("nota.txt")).toBe("txt")
    expect(detectFormat("mapa.canvas")).toBe("canvas")
    expect(detectFormat("nota.json")).toBe("json")
  })

  it("rejeita extensões fora da lista e arquivos sem extensão", () => {
    expect(detectFormat("foto.png")).toBeNull()
    expect(detectFormat("arquivo")).toBeNull()
    expect(detectFormat(".gitignore")).toBeNull()
    expect(detectFormat("nota.md.bak")).toBeNull()
  })
})

describe("normalizeRelativePath (T1 — ADR-076 §Consequências)", () => {
  it("normaliza caminhos relativos e remove segmentos vazios", () => {
    expect(normalizeRelativePath("notes/assunto.md")).toBe("notes/assunto.md")
    expect(normalizeRelativePath("notes//sub/./a.md")).toBe("notes/sub/a.md")
    expect(normalizeRelativePath("  notas/x.md  ")).toBe("notas/x.md")
  })

  it("rejeita caminho absoluto, unidade, barra invertida e travessia '..'", () => {
    expect(normalizeRelativePath("/etc/passwd.md")).toBeNull()
    expect(normalizeRelativePath("\\evil.md")).toBeNull()
    expect(normalizeRelativePath("C:\\evil.md")).toBeNull()
    expect(normalizeRelativePath("d:/evil.md")).toBeNull()
    expect(normalizeRelativePath("../evil.md")).toBeNull()
    expect(normalizeRelativePath("notes/../../secret.md")).toBeNull()
    expect(normalizeRelativePath("notes\\sub\\a.md")).toBeNull()
    expect(normalizeRelativePath("")).toBeNull()
    expect(normalizeRelativePath("...")).toBe("...")
  })
})

describe("joinVaultPath", () => {
  it("junta pasta e arquivo e rejeita entradas inseguras", () => {
    expect(joinVaultPath("notes", "a.md")).toBe("notes/a.md")
    expect(joinVaultPath("", "a.md")).toBe("a.md")
    expect(joinVaultPath("notes", "../a.md")).toBeNull()
    expect(joinVaultPath("../notes", "a.md")).toBeNull()
  })
})

describe("parseObsidianEnvelope (T2 — AC-07-01)", () => {
  it("aceita apenas envelope com 'content' e 'frontmatter'", () => {
    const envelope = parseObsidianEnvelope(
      JSON.stringify({ content: "# Corpo", frontmatter: { tags: ["x"] } })
    )
    expect(envelope?.content).toBe("# Corpo")
    expect(envelope?.frontmatter).toEqual({ tags: ["x"] })
  })

  it("rejeita JSON genérico, array e frontmatter ausente", () => {
    expect(parseObsidianEnvelope(JSON.stringify({ foo: "bar" }))).toBeNull()
    expect(parseObsidianEnvelope(JSON.stringify([1, 2, 3]))).toBeNull()
    expect(parseObsidianEnvelope(JSON.stringify({ content: "x" }))).toBeNull()
    expect(parseObsidianEnvelope(JSON.stringify({ frontmatter: {} }))).toBeNull()
    expect(parseObsidianEnvelope("nao é json")).toBeNull()
  })
})

describe("buildObsidianMarkdown (AC-07-02, AC-07-03)", () => {
  it("preserva o frontmatter de origem e usa o content como corpo", () => {
    const envelope = parseObsidianEnvelope(
      JSON.stringify({
        content: "# Nota\n\nCorpo.",
        frontmatter: { title: "T", tags: ["a"], unknown_key: 42 },
      })
    )!
    const markdown = buildObsidianMarkdown(envelope)
    expect(markdown).toContain('title: "T"')
    expect(markdown).toContain('tags: ["a"]')
    expect(markdown).toContain("unknown_key: 42")
    expect(markdown).toContain("# Nota")
    expect(markdown.startsWith("---\n")).toBe(true)
  })
})

describe("buildCanonicalFrontmatter (ADR-076 — .txt recebe taxonomia)", () => {
  it("gera category, summary, tags e date", () => {
    const fm = buildCanonicalFrontmatter({
      category: "memory",
      summary: "resumo",
      tags: ["x"],
      date: "2026-12-05",
    })
    expect(fm).toContain('category: "memory"')
    expect(fm).toContain('summary: "resumo"')
    expect(fm).toContain('tags: ["x"]')
    expect(fm).toContain('date: "2026-12-05"')
  })
})

describe("validateCanvasDocument (T2 — AC-06-01)", () => {
  const valid = JSON.stringify({
    nodes: [
      { id: "a", type: "text", x: 0, y: 0, width: 100, height: 50, text: "raiz" },
      { id: "b", type: "file", x: 10, y: 10, width: 100, height: 50, file: "n.md" },
    ],
    edges: [{ id: "e1", fromNode: "a", toNode: "b" }],
  })

  it("aceita um canvas válido e devolve o nó raiz", () => {
    const result = validateCanvasDocument(valid)
    expect(result.ok).toBe(true)
    expect(result.nodes).toBe(2)
    expect(result.edges).toBe(1)
    expect(result.rootNodeId).toBe("a")
  })

  it("rejeita JSON malformado, nodes ausente e aresta órfã", () => {
    expect(validateCanvasDocument("nao é json").ok).toBe(false)
    expect(validateCanvasDocument(JSON.stringify({ edges: [] })).ok).toBe(false)
    expect(
      validateCanvasDocument(
        JSON.stringify({
          nodes: [{ id: "a", type: "text", x: 0, y: 0, width: 1, height: 1 }],
          edges: [{ id: "e", fromNode: "a", toNode: "z" }],
        })
      ).ok
    ).toBe(false)
  })

  it("rejeita id duplicado, tipo desconhecido e geometria ausente", () => {
    expect(
      validateCanvasDocument(
        JSON.stringify({
          nodes: [
            { id: "a", type: "text", x: 0, y: 0, width: 1, height: 1 },
            { id: "a", type: "text", x: 0, y: 0, width: 1, height: 1 },
          ],
        })
      ).ok
    ).toBe(false)
    expect(
      validateCanvasDocument(
        JSON.stringify({ nodes: [{ id: "a", type: "zzz", x: 0, y: 0, width: 1, height: 1 }] })
      ).ok
    ).toBe(false)
    expect(
      validateCanvasDocument(JSON.stringify({ nodes: [{ id: "a", type: "text" }] })).ok
    ).toBe(false)
  })
})

describe("findCanvasNode", () => {
  it("encontra o nó pelo id e devolve null quando não existe", () => {
    const raw = JSON.stringify({
      nodes: [{ id: "a", type: "text", x: 0, y: 0, width: 1, height: 1, text: "raiz" }],
    })
    expect(findCanvasNode(raw, "a")?.text).toBe("raiz")
    expect(findCanvasNode(raw, "zzz")).toBeNull()
    expect(findCanvasNode("nao é json", "a")).toBeNull()
  })
})

describe("planImport (T1 — AC-01-03, AC-01-04, AC-02-02)", () => {
  it("mapeia arquivo solto para a pasta de destino", () => {
    const plan = planImport(
      [{ relativePath: "a.md", content: "# A" }],
      { destinationFolder: "notes/2026" }
    )
    expect(plan.entries).toHaveLength(1)
    expect(plan.entries[0].targetPath).toBe("notes/2026/a.md")
    expect(plan.entries[0].status).toBe("planned")
  })

  it("usa a raiz do cofre quando não há pasta de destino", () => {
    const plan = planImport([{ relativePath: "a.md", content: "" }], {
      destinationFolder: "",
    })
    expect(plan.entries[0].targetPath).toBe("a.md")
  })

  it("recria a árvore relativa ao arrastar uma pasta", () => {
    const plan = planImport(
      [
        { relativePath: "vault/sub/a.md", content: "# A" },
        { relativePath: "vault/sub/deep/b.md", content: "# B" },
      ],
      { destinationFolder: "notes" }
    )
    expect(plan.entries[0].targetPath).toBe("notes/vault/sub/a.md")
    expect(plan.entries[1].targetPath).toBe("notes/vault/sub/deep/b.md")
  })

  it("converte a extensão de .txt e .json para .md e mantém .canvas", () => {
    const plan = planImport(
      [
        { relativePath: "a.txt", content: "texto" },
        {
          relativePath: "b.json",
          content: JSON.stringify({ content: "x", frontmatter: {} }),
        },
        { relativePath: "m.canvas", content: JSON.stringify({ nodes: [], edges: [] }) },
      ],
      { destinationFolder: "" }
    )
    expect(plan.entries.map((e) => e.targetPath)).toEqual([
      "a.md",
      "b.md",
      "m.canvas",
    ])
  })

  it("rejeita extensão não suportada com mensagem explícita", () => {
    const plan = planImport([{ relativePath: "foto.png", content: "" }], {
      destinationFolder: "",
    })
    expect(plan.entries[0].status).toBe("rejected")
    expect(plan.entries[0].reason).toBe(UNSUPPORTED_EXTENSION_MESSAGE)
    for (const ext of ACCEPTED_EXTENSIONS) {
      expect(UNSUPPORTED_EXTENSION_MESSAGE).toContain(ext)
    }
  })

  it("rejeita caminho inseguro com motivo explícito", () => {
    const plan = planImport([{ relativePath: "../fora.md", content: "" }], {
      destinationFolder: "",
    })
    expect(plan.entries[0].status).toBe("rejected")
    expect(plan.entries[0].reason).toContain("..")
  })

  it("rejeita .json que não é nota do Obsidian", () => {
    const plan = planImport([{ relativePath: "x.json", content: '{"a":1}' }], {
      destinationFolder: "",
    })
    expect(plan.entries[0].status).toBe("rejected")
    expect(plan.entries[0].reason).toContain("Obsidian")
  })

  it("rejeita .canvas inválido", () => {
    const plan = planImport([{ relativePath: "x.canvas", content: "{" }], {
      destinationFolder: "",
    })
    expect(plan.entries[0].status).toBe("rejected")
    expect(plan.entries[0].reason).toContain("JSON Canvas")
  })

  it("separa entradas planejadas de rejeitadas", () => {
    const plan = planImport(
      [
        { relativePath: "ok.md", content: "" },
        { relativePath: "ruim.png", content: "" },
      ],
      { destinationFolder: "" }
    )
    expect(plannedEntries(plan)).toHaveLength(1)
    expect(rejectedEntries(plan)).toHaveLength(1)
  })
})

describe("resolveConflictPath (T3 — AC-03-02)", () => {
  it("gera o sufixo -importado e incrementa até achar nome livre", () => {
    expect(resolveConflictPath("notes/a.md", [])).toBe("notes/a-importado.md")
    expect(resolveConflictPath("notes/a.md", ["notes/a-importado.md"])).toBe(
      "notes/a-importado-2.md"
    )
    expect(
      resolveConflictPath("notes/a.md", [
        "notes/a-importado.md",
        "notes/a-importado-2.md",
      ])
    ).toBe("notes/a-importado-3.md")
  })

  it("preserva a extensão original do arquivo", () => {
    expect(resolveConflictPath("maps/m.canvas", [])).toBe("maps/m-importado.canvas")
  })
})

describe("resolveBatchNotes (T6 — AC-03-02, AC-03-03, AC-03-05)", () => {
  it("omite o arquivo com resolução 'skip' e mantém os demais", () => {
    const resolved = resolveBatchNotes(
      [
        { path: "notes/a.md", content: "A", format: "md", resolution: "skip" },
        { path: "notes/b.md", content: "B", format: "md" },
      ],
      []
    )
    expect(resolved.map((note) => note.path)).toEqual(["notes/b.md"])
  })

  it("marca overwrite apenas o arquivo escolhido para sobrescrita", () => {
    const resolved = resolveBatchNotes(
      [
        { path: "notes/a.md", content: "A", format: "md", resolution: "overwrite" },
        { path: "notes/b.md", content: "B", format: "md" },
      ],
      []
    )
    expect(resolved[0].overwrite).toBe(true)
    expect(resolved[1].overwrite).toBe(false)
  })

  it("não dá o mesmo nome a dois conflitos renomeados no mesmo lote", () => {
    const resolved = resolveBatchNotes(
      [
        { path: "notes/a.md", content: "A", format: "md", resolution: "rename" },
        { path: "notes/b.md", content: "B", format: "md", resolution: "rename" },
      ],
      ["notes/a.md", "notes/b.md"]
    )
    expect(resolved[0].path).toBe("notes/a-importado.md")
    expect(resolved[1].path).toBe("notes/b-importado.md")
  })

  it("incrementa o sufixo quando o nome renomeado já foi ocupado no mesmo lote", () => {
    // Dois arquivos que disputam o MESMO caminho de destino: o segundo
    // renomeado não pode receber o nome que o primeiro acabou de ocupar.
    const resolved = resolveBatchNotes(
      [
        { path: "notes/a.md", content: "A", format: "md", resolution: "rename" },
        { path: "notes/a.md", content: "A2", format: "md", resolution: "rename" },
      ],
      ["notes/a.md"]
    )
    expect(resolved[0].path).toBe("notes/a-importado.md")
    expect(resolved[1].path).toBe("notes/a-importado-2.md")
  })

  it("preserva o formato canvas na resolução", () => {
    const resolved = resolveBatchNotes(
      [{ path: "maps/m.canvas", content: "{}", format: "canvas" }],
      []
    )
    expect(resolved[0].format).toBe("canvas")
  })
})
