import { describe, expect, it } from "vitest"
import {
  deriveExportFileName,
  prepareNoteExport,
  prepareNotesExport,
  summarizeExport,
} from "./note-export"

describe("deriveExportFileName (T3 — AC-04-03)", () => {
  it("substitui '/' por '-' e preserva a extensão .md", () => {
    expect(deriveExportFileName("docs/adr/075-anotacao.md")).toBe(
      "docs-adr-075-anotacao.md"
    )
    expect(deriveExportFileName("notes/a.md")).toBe("notes-a.md")
    expect(deriveExportFileName("a.md")).toBe("a.md")
  })

  it("acrescenta .md quando o caminho não tem extensão", () => {
    expect(deriveExportFileName("notas/x")).toBe("notas-x.md")
    expect(deriveExportFileName("")).toBe("nota.md")
  })
})

describe("prepareNoteExport (T3 — AC-04-01, AC-04-02)", () => {
  it("preserva o conteúdo completo da nota, incluindo o frontmatter", () => {
    const content = '---\ntitle: "X"\ntags: [a]\n---\n\n# Corpo\n'
    const exported = prepareNoteExport({ path: "notes/x.md", content })
    expect(exported.fileName).toBe("notes-x.md")
    expect(exported.sourcePath).toBe("notes/x.md")
    expect(exported.content).toBe(content)
    expect(exported.content).toContain("title:")
    expect(exported.content).toContain("# Corpo")
  })
})

describe("prepareNotesExport (T7 — AC-05-02)", () => {
  it("gera um arquivo por nota, preservando a ordem", () => {
    const exported = prepareNotesExport([
      { path: "docs/a.md", content: "A" },
      { path: "notes/b.md", content: "B" },
    ])
    expect(exported.map((e) => e.fileName)).toEqual(["docs-a.md", "notes-b.md"])
    expect(exported.map((e) => e.content)).toEqual(["A", "B"])
  })
})

describe("summarizeExport (T7 — AC-05-03)", () => {
  it("conta exportadas e falhas e coleta as mensagens", () => {
    const summary = summarizeExport([
      { ok: true },
      { ok: false, error: "sem permissão" },
      { ok: true },
      { ok: false },
    ])
    expect(summary.exported).toBe(2)
    expect(summary.failed).toBe(2)
    expect(summary.errors).toEqual(["sem permissão", "Falha desconhecida na exportação."])
  })
})
