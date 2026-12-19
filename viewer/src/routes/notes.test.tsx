// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { NotesRoute, parseFrontmatter } from "./notes"
import {
  MARKDOWN_TOOLBAR_ACTIONS,
  addTagToFrontmatter,
  applyMarkdownFormat,
  validateRelativeNotePath,
} from "@/lib/note-editor"
import { useViewerStore } from "@/store/viewer-store"

const navigateMock = vi.fn()
const writeNoteMutateAsyncMock = vi.fn()
const writeNotesBatchMutateAsyncMock = vi.fn()
const addNoteTagMutateAsyncMock = vi.fn()

let mockBacklinks = [
  {
    id: "docs/ref.md",
    path: "docs/ref.md",
    title: "Referência Externa",
    mtime: 1_700_000_000,
    size: 80,
  },
]

vi.mock("@tanstack/react-router", () => ({
  createFileRoute: () => (opts: Record<string, unknown>) => ({
    ...opts,
    useSearch: () => ({ path: "", anchor: "", block: "" }),
  }),
  useNavigate: () => navigateMock,
  useRouter: () => ({ navigate: navigateMock }),
}))

vi.mock("@/lib/queries", () => ({
  useVaultFiles: () => ({
    isPending: false,
    isError: false,
    data: {
      text: "",
      structured: [
        {
          id: "notes/demo.md",
          path: "notes/demo.md",
          title: "Nota Demo",
          mtime: 1_700_000_000,
          size: 120,
        },
      ],
      hasStructured: true,
      validationError: null,
    },
  }),
  useNoteContent: (path: string) => ({
    isPending: false,
    isError: false,
    data: path
      ? {
          text: "",
          structured: {
            path,
            title: "Nota Demo",
            content: "---\ntitle: \"Nota Demo\"\ntags: [inicial]\n---\n\nTexto inicial",
          },
          hasStructured: true,
          validationError: null,
        }
      : undefined,
  }),
  useNoteOutline: () => ({ data: undefined }),
  useFileMetadata: () => ({
    isPending: false,
    isError: false,
    data: {
      text: "",
      structured: {
        path: "notes/demo.md",
        title: "Nota Demo",
        size: 120,
        mtime: 1_700_000_000,
      },
      hasStructured: true,
      validationError: null,
    },
  }),
  useWriteNote: () => ({
    isPending: false,
    mutateAsync: writeNoteMutateAsyncMock,
  }),
  useWriteNotesBatch: () => ({
    isPending: false,
    mutateAsync: writeNotesBatchMutateAsyncMock,
  }),
}))

vi.mock("@/lib/cortex-client", () => ({
  useNotesSummary: () => ({
    data: { total_notes: 1, total_tags: 1, notes: [], tags: [] },
  }),
  useWikilinks: (query: string, _repo?: string, enabled?: boolean) => ({
    data: enabled
      ? [
          {
            path: "docs/adr/001-sqlite.md",
            title: "ADR-001 SQLite",
            label: query ? `ADR-001 (${query})` : "ADR-001 SQLite",
          },
        ]
      : [],
  }),
  useNoteTags: () => ({ data: { path: "notes/demo.md", tags: [], backlinks: mockBacklinks } }),
  useAddNoteTag: () => ({
    isPending: false,
    mutateAsync: addNoteTagMutateAsyncMock,
  }),
}))

describe("note-editor helpers", () => {
  it("rejeita caminhos absolutos, letras de unidade e travessia '..'", () => {
    expect(validateRelativeNotePath("")).not.toBeNull()
    expect(validateRelativeNotePath("   ")).not.toBeNull()
    expect(validateRelativeNotePath("/etc/passwd.md")).not.toBeNull()
    expect(validateRelativeNotePath("\\evil.md")).not.toBeNull()
    expect(validateRelativeNotePath("C:\\evil.md")).not.toBeNull()
    expect(validateRelativeNotePath("d:/evil.md")).not.toBeNull()
    expect(validateRelativeNotePath("../evil.md")).not.toBeNull()
    expect(validateRelativeNotePath("..\\evil.md")).not.toBeNull()
    expect(validateRelativeNotePath("notes/../../secret.md")).not.toBeNull()
    expect(validateRelativeNotePath("notes/..")).not.toBeNull()

    expect(validateRelativeNotePath("notes/assunto.md")).toBeNull()
    expect(validateRelativeNotePath("docs/adr/001-sqlite.md")).toBeNull()
    expect(validateRelativeNotePath("notes/v1..v2.md")).toBeNull()
  })

  it("aplica formatação de todas as ações da toolbar", () => {
    expect(MARKDOWN_TOOLBAR_ACTIONS.length).toBe(12)
    const h1 = applyMarkdownFormat("", 0, 0, "# ", "", "Título H1")
    expect(h1.content).toBe("# Título H1")
    const task = applyMarkdownFormat("", 0, 0, "- [ ] ", "", "Tarefa")
    expect(task.content).toBe("- [ ] Tarefa")
  })

  it("addTagToFrontmatter atualiza YAML existente, lista multi-linha e notas sem frontmatter", () => {
    const res1 = addTagToFrontmatter("---\ntitle: \"A\"\ntags: [sqlite]\n---\n\nCorpo", "#adr")
    expect(res1.tags).toEqual(["sqlite", "adr"])
    expect(res1.content).toContain("tags: [sqlite, adr]")

    const dup = addTagToFrontmatter(res1.content, "ADR")
    expect(dup.tags).toEqual(["sqlite", "adr"])

    const multi = addTagToFrontmatter("---\ntags:\n  - um\n  - dois\n---\n\nCorpo", "tres")
    expect(multi.tags).toEqual(["um", "dois", "tres"])
    expect(multi.content).toContain("tags: [um, dois, tres]")

    const noFm = addTagToFrontmatter("# Título", "#nova", "Título")
    expect(noFm.tags).toEqual(["nova"])
    expect(noFm.content).toContain('title: "Título"')
    expect(noFm.content).toContain("tags: [nova]")
  })
})

describe("NotesRoute (Editor Markdown, Toolbar, Tags YAML, Wikilinks e Backlinks)", () => {
  beforeEach(() => {
    navigateMock.mockReset()
    writeNoteMutateAsyncMock.mockReset()
    writeNotesBatchMutateAsyncMock.mockReset()
    addNoteTagMutateAsyncMock.mockReset()
    mockBacklinks = [
      {
        id: "docs/ref.md",
        path: "docs/ref.md",
        title: "Referência Externa",
        mtime: 1_700_000_000,
        size: 80,
      },
    ]
    useViewerStore.setState({
      activeRepoId: "repo_central",
      activeScope: "central",
      selectedPath: "",
      extFilter: "",
      folderFilter: "",
    })
  })

  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  it("exibe título Editor Markdown sem nome legado e renderiza todos os botões da toolbar", () => {
    useViewerStore.setState({ selectedPath: "" })
    const { container } = render(<NotesRoute />)

    expect(
      screen.getByText("Editor Markdown — Selecione ou crie uma nota")
    ).toBeTruthy()
    expect(container.textContent).not.toMatch(
      new RegExp(["frank", "md"].join(""), "i")
    )

    const expectedTitles = [
      "H1",
      "H2",
      "H3",
      "Negrito (B)",
      "Itálico (I)",
      "Tachado (S)",
      "Bullet List",
      "Task List",
      "Blockquote",
      "Código (</>)",
      "Bloco Estruturado ({})",
      "Callout / Texto (T)",
      "Inserir [[Wikilink]] com autocomplete",
    ]
    for (const title of expectedTitles) {
      expect(screen.getByTitle(title)).toBeTruthy()
    }
  })

  it("insere formatação H1, Bullet List, Task List, Blockquote e autocomplete [[Wikilink]]", () => {
    useViewerStore.setState({ selectedPath: "notes/demo.md" })
    render(<NotesRoute />)

    const textarea = screen.getByPlaceholderText(
      /Digite seu markdown aqui/i
    ) as HTMLTextAreaElement

    textarea.setSelectionRange(textarea.value.length, textarea.value.length)
    fireEvent.click(screen.getByTitle("H1"))
    expect(textarea.value).toContain("# Título H1")

    fireEvent.click(screen.getByTitle("Bullet List"))
    expect(textarea.value).toContain("- Item de lista")

    fireEvent.click(screen.getByTitle("Task List"))
    expect(textarea.value).toContain("- [ ] Tarefa")

    fireEvent.click(screen.getByTitle("Blockquote"))
    expect(textarea.value).toContain("> Citação")

    fireEvent.change(textarea, {
      target: { value: "Veja [[adr", selectionStart: 10 },
    })
    expect(screen.getByText("Sugestões de [[Wikilink]]")).toBeTruthy()
    fireEvent.click(screen.getByText("docs/adr/001-sqlite.md"))
    expect(textarea.value).toContain("[[docs/adr/001-sqlite]]")
  })

  it("adiciona tag no YAML via + Nova Tag, persiste memory_write_note e exibe 🟢 Salvo", async () => {
    writeNoteMutateAsyncMock.mockResolvedValue({ text: "ok" })
    addNoteTagMutateAsyncMock.mockResolvedValue({ tags: ["inicial", "arquitetura"] })
    useViewerStore.setState({ selectedPath: "notes/demo.md" })

    render(<NotesRoute />)

    // Aba Tags -> + Nova Tag
    fireEvent.click(screen.getByRole("button", { name: /^Tags$/ }))
    fireEvent.change(screen.getByPlaceholderText("#nova-tag"), {
      target: { value: "#arquitetura" },
    })
    fireEvent.click(screen.getByRole("button", { name: "+ Nova Tag" }))

    await waitFor(() => {
      expect(writeNoteMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    expect(writeNoteMutateAsyncMock).toHaveBeenCalledWith(
      expect.objectContaining({
        path: "notes/demo.md",
        tags: ["inicial", "arquitetura"],
        overwrite: true,
        repository: "repo_central",
        content: expect.stringContaining("tags: [inicial, arquitetura]"),
      })
    )
    expect(addNoteTagMutateAsyncMock).toHaveBeenCalledWith({
      path: "notes/demo.md",
      tag: "#arquitetura",
    })
    expect(screen.getByText(/Salvo/i)).toBeTruthy()

    // Painel esquerdo exibe Backlinks clicáveis
    const leftBacklink = screen.getByRole("button", { name: /Referência Externa/i })
    fireEvent.click(leftBacklink)
    expect(navigateMock).toHaveBeenCalledWith({
      to: "/notes",
      search: { path: "docs/ref.md", anchor: "", block: "" },
    })
  })

  it("exibe banner somente leitura e bloqueia escrita quando repositório local está ativo", () => {
    useViewerStore.setState({
      activeRepoId: "default_repo",
      activeScope: "repo",
      selectedPath: "notes/demo.md",
    })
    render(<NotesRoute />)

    expect(
      screen.getByText("Repositório Somente Leitura (ADR-069)")
    ).toBeTruthy()
    const newNoteBtn = screen.getByRole("button", { name: /Nova Nota/i }) as HTMLButtonElement
    expect(newNoteBtn.disabled).toBe(true)
    expect((screen.getByTitle("H1") as HTMLButtonElement).disabled).toBe(true)
  })

  it("rejeita caminhos absolutos ou '..' no modal Nova Nota sem chamar writeNoteMutation e aceita caminho relativo", async () => {
    writeNoteMutateAsyncMock.mockResolvedValue({ text: "ok" })
    render(<NotesRoute />)

    fireEvent.click(screen.getByRole("button", { name: /Nova Nota/i }))
    const pathInput = screen.getByPlaceholderText("notes/meu-novo-assunto.md")
    const submitBtn = screen.getByRole("button", { name: "Criar Nota" })

    for (const invalidPath of ["C:\\evil.md", "../evil.md", "/abs.md"]) {
      fireEvent.change(pathInput, { target: { value: invalidPath } })
      fireEvent.click(submitBtn)
      expect(screen.getByRole("alert").textContent).toMatch(/Caminho inválido/i)
      expect(writeNoteMutateAsyncMock).not.toHaveBeenCalled()
    }

    fireEvent.change(pathInput, { target: { value: "notes/nova-ideia.md" } })
    fireEvent.click(submitBtn)

    await waitFor(() => {
      expect(writeNoteMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    expect(writeNoteMutateAsyncMock).toHaveBeenCalledWith(
      expect.objectContaining({
        path: "notes/nova-ideia.md",
        overwrite: false,
        repository: "repo_central",
      })
    )
  })

  it("botão Salvar chama writeNoteMutation com conteúdo editado e exibe 🟢 Salvo", async () => {
    writeNoteMutateAsyncMock.mockResolvedValue({ text: "ok" })
    useViewerStore.setState({ selectedPath: "notes/demo.md" })
    render(<NotesRoute />)

    // Localiza textarea e altera conteúdo para ficar dirty
    const textarea = screen.getByPlaceholderText(
      /Digite seu markdown aqui/i
    ) as HTMLTextAreaElement
    fireEvent.change(textarea, { target: { value: "# Conteúdo Novo\n\nParágrafo editado." } })

    // Clica no botão Salvar
    const saveBtn = screen.getByRole("button", { name: /Salvar/i })
    fireEvent.click(saveBtn)

    await waitFor(() => {
      expect(writeNoteMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    expect(writeNoteMutateAsyncMock).toHaveBeenCalledWith(
      expect.objectContaining({
        path: "notes/demo.md",
        content: expect.stringContaining("Conteúdo Novo"),
        overwrite: true,
        repository: "repo_central",
      })
    )
    expect(screen.getByText(/Salvo/i)).toBeTruthy()
  })

  it("Ctrl+S aciona handleSave quando isDirty e repositório é Cérebro Central", async () => {
    writeNoteMutateAsyncMock.mockResolvedValue({ text: "ok" })
    useViewerStore.setState({ selectedPath: "notes/demo.md" })
    render(<NotesRoute />)

    // Torna dirty
    const textarea = screen.getByPlaceholderText(
      /Digite seu markdown aqui/i
    ) as HTMLTextAreaElement
    fireEvent.change(textarea, { target: { value: "Texto via Ctrl+S" } })

    // Dispara Ctrl+S no window
    fireEvent.keyDown(window, { key: "s", ctrlKey: true })

    await waitFor(() => {
      expect(writeNoteMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    expect(writeNoteMutateAsyncMock).toHaveBeenCalledWith(
      expect.objectContaining({
        path: "notes/demo.md",
        overwrite: true,
      })
    )
  })

  it("modo Split exibe preview Markdown ao vivo enquanto usuário digita", async () => {
    useViewerStore.setState({ selectedPath: "notes/demo.md" })
    render(<NotesRoute />)

    // Clica em Split (já é o default, mas clica para garantir)
    const splitBtn = screen.queryByRole("button", { name: /Split/i })
    if (splitBtn) fireEvent.click(splitBtn)

    const textarea = screen.getByPlaceholderText(
      /Digite seu markdown aqui/i
    ) as HTMLTextAreaElement
    fireEvent.change(textarea, { target: { value: "## Título Split\n\nConteúdo preview." } })

    // O preview .markdown-body deve exibir o H2
    await waitFor(() => {
      const preview = document.querySelector(".markdown-body")
      expect(preview).not.toBeNull()
      expect(preview?.textContent).toContain("Título Split")
    })
  })
})

describe("NotesRoute — Importação por arrastar-e-soltar (T5/T6, ADR-076)", () => {
  beforeEach(() => {
    navigateMock.mockReset()
    writeNoteMutateAsyncMock.mockReset()
    writeNotesBatchMutateAsyncMock.mockReset()
    addNoteTagMutateAsyncMock.mockReset()
    writeNotesBatchMutateAsyncMock.mockResolvedValue({
      text: "ok",
      structured: { written: 1, results: [] },
    })
    useViewerStore.setState({
      activeRepoId: "repo_central",
      activeScope: "central",
      selectedPath: "",
      extFilter: "",
      folderFilter: "",
    })
  })

  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  /** Monta um DataTransfer falso com um arquivo solto. */
  function dropFile(name: string, content: string) {
    return {
      items: [],
      files: [new File([content], name, { type: "text/plain" })],
    } as unknown as DataTransfer
  }

  it("importa um arquivo solto na pasta da nota selecionada e reporta o caminho", async () => {
    useViewerStore.setState({ selectedPath: "docs/adr/demo.md" })
    render(<NotesRoute />)

    fireEvent.drop(screen.getByTestId("file-dropzone"), {
      dataTransfer: dropFile("nova.md", "# Nova"),
    })

    await waitFor(() => {
      expect(writeNotesBatchMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    const payload = writeNotesBatchMutateAsyncMock.mock.calls[0][0]
    expect(payload.repository).toBe("repo_central")
    expect(payload.notes[0].path).toBe("docs/adr/nova.md")
    expect(payload.notes[0].content).toContain("# Nova")
    expect(payload.notes[0].overwrite).toBe(false)
  })

  it("importa na raiz do cofre quando nenhuma nota está selecionada", async () => {
    render(<NotesRoute />)

    fireEvent.drop(screen.getByTestId("file-dropzone"), {
      dataTransfer: dropFile("solta.md", "# Solta"),
    })

    await waitFor(() => {
      expect(writeNotesBatchMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    // Sem nota aberta, o destino é a raiz do cofre — não a subpasta
    // `notes/`. A raiz é o escopo real do vault.
    expect(writeNotesBatchMutateAsyncMock.mock.calls[0][0].notes[0].path).toBe(
      "solta.md"
    )
  })

  it("rejeita drop solto de formato não suportado com mensagem explícita", async () => {
    render(<NotesRoute />)

    fireEvent.drop(screen.getByTestId("file-dropzone"), {
      dataTransfer: dropFile("foto.png", "bin"),
    })

    await waitFor(() => {
      expect(screen.getByText(/Extensão não suportada/)).toBeTruthy()
    })
    expect(writeNotesBatchMutateAsyncMock).not.toHaveBeenCalled()
  })

  it("pergunta o conflito por arquivo e importa o resto sem interrupção", async () => {
    // `notes/demo.md` já existe no índice — importar `demo.md` conflita.
    useViewerStore.setState({ selectedPath: "notes/existente.md" })
    render(<NotesRoute />)

    fireEvent.drop(screen.getByTestId("file-dropzone"), {
      dataTransfer: {
        items: [],
        files: [
          new File(["# Demo"], "demo.md", { type: "text/plain" }),
          new File(["# Livre"], "livre.md", { type: "text/plain" }),
        ],
      } as unknown as DataTransfer,
    })

    await waitFor(() => {
      expect(screen.getByText("Conflito de Importação")).toBeTruthy()
    })
    expect(screen.getAllByText("notes/demo.md").length).toBeGreaterThan(0)
    // Nada foi gravado enquanto o conflito não foi decidido.
    expect(writeNotesBatchMutateAsyncMock).not.toHaveBeenCalled()

    fireEvent.click(screen.getByRole("button", { name: "Pular" }))

    await waitFor(() => {
      expect(writeNotesBatchMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    const notes = writeNotesBatchMutateAsyncMock.mock.calls[0][0].notes
    // O conflitante foi pulado; o demais do lote foi importado.
    expect(notes.map((n: { path: string }) => n.path)).toEqual([
      "notes/livre.md",
    ])
  })

  it("detecta o conflito quando o mesmo nome é importado de novo antes de a primeira gravação terminar", async () => {
    // A gravação no Postgres leva segundos. Um segundo drop do mesmo nome
    // nesse intervalo tem de ver o conflito — senão sobrescreveria o
    // arquivo sem perguntar (D-3).
    let release: (() => void) | undefined
    writeNotesBatchMutateAsyncMock.mockImplementation(
      () =>
        new Promise((resolve) => {
          release = () =>
            resolve({
              structured: {
                written: 1,
                results: [
                  { path: "notes/paralelo.md", title: "paralelo", format: "md", indexed: true },
                ],
              },
            })
        })
    )

    render(<NotesRoute />)
    const zone = screen.getByTestId("file-dropzone")

    fireEvent.drop(zone, {
      dataTransfer: {
        items: [],
        files: [new File(["# Parallel"], "paralelo.md", { type: "text/plain" })],
      } as unknown as DataTransfer,
    })

    await waitFor(() => {
      expect(writeNotesBatchMutateAsyncMock).toHaveBeenCalledTimes(1)
    })

    // Segundo drop do MESMO nome, com a primeira gravação em andamento.
    fireEvent.drop(zone, {
      dataTransfer: {
        items: [],
        files: [new File(["# Parallel 2"], "paralelo.md", { type: "text/plain" })],
      } as unknown as DataTransfer,
    })

    await waitFor(() => {
      expect(screen.getByText("Conflito de Importação")).toBeTruthy()
    })
    // O segundo drop não pode ter gravado nada por conta própria.
    expect(writeNotesBatchMutateAsyncMock).toHaveBeenCalledTimes(1)

    release?.()
  })

  it("sobrescreve o conflito quando o usuário escolhe Sobrescrever", async () => {
    useViewerStore.setState({ selectedPath: "notes/existente.md" })
    render(<NotesRoute />)

    fireEvent.drop(screen.getByTestId("file-dropzone"), {
      dataTransfer: dropFile("demo.md", "# Demo"),
    })

    await waitFor(() => {
      expect(screen.getByText("Conflito de Importação")).toBeTruthy()
    })
    fireEvent.click(screen.getByRole("button", { name: "Sobrescrever" }))

    await waitFor(() => {
      expect(writeNotesBatchMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    const notes = writeNotesBatchMutateAsyncMock.mock.calls[0][0].notes
    expect(notes).toHaveLength(1)
    expect(notes[0].path).toBe("notes/demo.md")
    expect(notes[0].overwrite).toBe(true)
  })

  it("renomeia o conflito com o sufixo -importado", async () => {
    useViewerStore.setState({ selectedPath: "notes/existente.md" })
    render(<NotesRoute />)

    fireEvent.drop(screen.getByTestId("file-dropzone"), {
      dataTransfer: dropFile("demo.md", "# Demo"),
    })

    await waitFor(() => {
      expect(screen.getByText("Conflito de Importação")).toBeTruthy()
    })
    fireEvent.click(screen.getByRole("button", { name: "Renomear" }))

    await waitFor(() => {
      expect(writeNotesBatchMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    const notes = writeNotesBatchMutateAsyncMock.mock.calls[0][0].notes
    expect(notes[0].path).toBe("notes/demo-importado.md")
    expect(notes[0].overwrite).toBe(false)
  })

  it("bloqueia a importação em repositório de código (ADR-069)", async () => {
    useViewerStore.setState({
      activeRepoId: "default_repo",
      activeScope: "repo",
      selectedPath: "",
    })
    render(<NotesRoute />)

    fireEvent.drop(screen.getByTestId("file-dropzone"), {
      dataTransfer: dropFile("nova.md", "# Nova"),
    })

    await waitFor(() => {
      expect(screen.getByText(/ADR-069/)).toBeTruthy()
    })
    expect(writeNotesBatchMutateAsyncMock).not.toHaveBeenCalled()
  })

  it("importa nota do Obsidian preservando o frontmatter de origem", async () => {
    render(<NotesRoute />)

    const obsidian = JSON.stringify({
      content: "# Do Obsidian",
      frontmatter: { title: "Obsidian", custom_key: 42 },
    })
    fireEvent.drop(screen.getByTestId("file-dropzone"), {
      dataTransfer: dropFile("obsidian.json", obsidian),
    })

    await waitFor(() => {
      expect(writeNotesBatchMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    const note = writeNotesBatchMutateAsyncMock.mock.calls[0][0].notes[0]
    expect(note.path).toBe("obsidian.md")
    expect(note.content).toContain("custom_key")
    expect(note.content).toContain("# Do Obsidian")
  })

  it("importa .txt com o frontmatter canônico do importador", async () => {
    render(<NotesRoute />)

    fireEvent.drop(screen.getByTestId("file-dropzone"), {
      dataTransfer: dropFile("texto.txt", "Primeira linha\nSegunda linha"),
    })

    await waitFor(() => {
      expect(writeNotesBatchMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    const note = writeNotesBatchMutateAsyncMock.mock.calls[0][0].notes[0]
    expect(note.path).toBe("texto.md")
    expect(note.content).toContain("category:")
    expect(note.content).toContain("summary:")
    expect(note.content).toContain("Primeira linha")
  })
})

describe("parseFrontmatter (inspetor da nota)", () => {
  it("lê as tags na forma de bloco, que é a que o backend escreve", () => {
    const parsed = parseFrontmatter(
      "---\ncategory: resource\nsummary: Nota de auditoria\ntags:\n  - auditoria\n  - vault\n---\n\n# Corpo\n"
    )
    expect(parsed?.tags).toEqual(["auditoria", "vault"])
    expect(parsed?.category).toBe("resource")
    expect(parsed?.summary).toBe("Nota de auditoria")
  })

  it("lê as tags na forma inline", () => {
    const parsed = parseFrontmatter(
      "---\ncategory: memory\ntags: [alpha, beta]\n---\n\ncorpo\n"
    )
    expect(parsed?.tags).toEqual(["alpha", "beta"])
  })

  it("não confunde uma chave que termina com 'tags:' com a lista de tags", () => {
    const parsed = parseFrontmatter(
      "---\ncategory: memory\nrelated_tags:\n  - nao-e-tag\n---\n\ncorpo\n"
    )
    expect(parsed?.tags).toEqual([])
  })

  it("devolve null quando não há frontmatter", () => {
    expect(parseFrontmatter("sem frontmatter")).toBeNull()
  })
})

describe("NotesRoute — Exportação (T7, ADR-076 D-1)", () => {
  beforeEach(() => {
    navigateMock.mockReset()
    writeNoteMutateAsyncMock.mockReset()
    writeNotesBatchMutateAsyncMock.mockReset()
    addNoteTagMutateAsyncMock.mockReset()
    useViewerStore.setState({
      activeRepoId: "repo_central",
      activeScope: "central",
      selectedPath: "",
      extFilter: "",
      folderFilter: "",
    })
  })

  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  it("exporta a nota aberta com o nome derivado do caminho", async () => {
    const createObjectURL = vi.fn(() => "blob:mock")
    const revokeObjectURL = vi.fn()
    Object.assign(URL, { createObjectURL, revokeObjectURL })
    const clickSpy = vi
      .spyOn(HTMLAnchorElement.prototype, "click")
      .mockImplementation(function (this: HTMLAnchorElement) {
        expect(this.download).toBe("docs-adr-demo.md")
      })

    useViewerStore.setState({ selectedPath: "docs/adr/demo.md" })
    render(<NotesRoute />)

    fireEvent.click(screen.getByRole("button", { name: /Exportar$/i }))

    await waitFor(() => {
      expect(createObjectURL).toHaveBeenCalledTimes(1)
    })
    expect(clickSpy).toHaveBeenCalledTimes(1)
    expect(screen.getByText(/Nota exportada/)).toBeTruthy()
  })

  it("exporta as notas selecionadas e reporta o resumo", async () => {
    const createObjectURL = vi.fn(() => "blob:mock")
    const revokeObjectURL = vi.fn()
    Object.assign(URL, { createObjectURL, revokeObjectURL })
    vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => {})

    render(<NotesRoute />)

    fireEvent.click(screen.getByLabelText("Selecionar notes/demo.md"))
    fireEvent.click(screen.getByRole("button", { name: /Exportar selecionados/i }))

    await waitFor(() => {
      expect(createObjectURL).toHaveBeenCalledTimes(1)
    })
    expect(screen.getByText(/1 nota\(s\) exportada\(s\)/)).toBeTruthy()
  })
})
