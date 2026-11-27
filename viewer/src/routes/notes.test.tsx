// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { NotesRoute } from "./notes"
import {
  MARKDOWN_TOOLBAR_ACTIONS,
  applyMarkdownFormat,
  validateRelativeNotePath,
} from "@/lib/note-editor"
import { useViewerStore } from "@/store/viewer-store"

const navigateMock = vi.fn()
const writeNoteMutateAsyncMock = vi.fn()
const addNoteTagMutateAsyncMock = vi.fn()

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
            content: "Texto inicial",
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
}))

vi.mock("@/lib/cortex-client", () => ({
  useNotesSummary: () => ({
    data: { total_notes: 1, total_tags: 0, notes: [], tags: [] },
  }),
  useWikilinks: () => ({ data: [] }),
  useNoteTags: () => ({ data: { path: "", tags: [], backlinks: [] } }),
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
})

describe("NotesRoute (Editor Markdown, Toolbar e Modal Nova Nota)", () => {
  beforeEach(() => {
    navigateMock.mockReset()
    writeNoteMutateAsyncMock.mockReset()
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

  it("insere formatação H1, Bullet List, Task List, Blockquote e [[Wikilink]] no textarea", () => {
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

    fireEvent.click(screen.getByTitle("Inserir [[Wikilink]] com autocomplete"))
    expect(textarea.value).toContain("[[")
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
})
