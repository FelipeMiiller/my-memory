// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { CortexAssistant } from "./cortex-assistant"
import type { AutonomyMode, CortexTask } from "@/lib/cortex-client"

const cortexChatMock = vi.fn()
const updateConfigMutateMock = vi.fn()
const taskActionMutateMock = vi.fn()
const writeNoteMutateAsyncMock = vi.fn()

let mockConfigAutonomy: AutonomyMode = "confirmation"
let mockTasks: CortexTask[] = []
let mockWikilinkSuggestions: Array<{ path: string; title: string; label: string }> = []

vi.mock("@/lib/cortex-client", () => ({
  cortexChat: (...args: unknown[]) => cortexChatMock(...args),
  useCortexConfig: () => ({
    data: {
      autonomy: mockConfigAutonomy,
      autonomy_mode: mockConfigAutonomy,
      playwright_enabled: false,
      llm_provider: "builtin",
      llm_base_url: "",
      llm_model: "",
      has_api_key: false,
      allowed_domains: [],
      blocked_domains: [],
      updated_at: "2026-11-27T00:00:00Z",
    },
  }),
  useUpdateCortexConfig: () => ({ mutate: updateConfigMutateMock }),
  useCortexTasks: () => ({ data: mockTasks }),
  useCortexTaskAction: () => ({ isPending: false, mutate: taskActionMutateMock }),
  useCortexSkills: () => ({
    data: [
      {
        id: "mymemory",
        name: "mymemory",
        domains: ["*"],
        description: "Skill principal",
        enabled: true,
        path: "skills/mymemory/SKILL.md",
      },
    ],
  }),
  useWikilinks: () => ({ data: mockWikilinkSuggestions }),
}))

vi.mock("@/lib/queries", () => ({
  useWriteNote: () => ({ isPending: false, mutateAsync: writeNoteMutateAsyncMock }),
}))

describe("CortexAssistant (T18)", () => {
  beforeEach(() => {
    mockConfigAutonomy = "confirmation"
    mockTasks = []
    mockWikilinkSuggestions = []
    cortexChatMock.mockReset()
    updateConfigMutateMock.mockReset()
    taskActionMutateMock.mockReset()
    writeNoteMutateAsyncMock.mockReset()
    Element.prototype.scrollIntoView = vi.fn()
  })

  afterEach(() => {
    cleanup()
    delete (window as unknown as { chrome?: unknown }).chrome
    vi.restoreAllMocks()
  })

  it("renderiza tool_call cards, proposta ADR-069 editável e exige clique para salvar", async () => {
    cortexChatMock.mockResolvedValue({
      session_id: "sess_1",
      message_id: "msg_1",
      reply: "Síntese concluída.",
      autonomy: "confirmation",
      tool_calls: [
        {
          tool: "memory_search",
          params: { query: "ADR" },
          status: "done",
          result_summary: "3 notas encontradas",
        },
        {
          tool: "memory_doctor",
          params: {},
          status: "error",
          result_summary: "timeout",
        },
      ],
      proposal: {
        path: "notes/adr-resumo.md",
        category: "resource",
        tags: ["adr", "cortex"],
        summary: "Resumo ADR",
        body: "Conteúdo inicial da proposta",
      },
    })
    writeNoteMutateAsyncMock.mockResolvedValue({ text: "ok" })

    render(<CortexAssistant />)

    const input = screen.getByPlaceholderText("Digite sua mensagem...")
    fireEvent.change(input, { target: { value: "salve resumo dos ADRs" } })
    fireEvent.click(screen.getByTitle("Enviar"))

    await waitFor(() => {
      expect(screen.getByText("Tool Call: memory_search")).toBeTruthy()
    })
    expect(screen.getByText("Tool Call: memory_doctor")).toBeTruthy()
    expect(screen.getByText("3 notas encontradas")).toBeTruthy()
    expect(screen.getByText("timeout")).toBeTruthy()
    expect(screen.getByText("Síntese concluída.")).toBeTruthy()
    expect(screen.getByText("Proposta de Memória — ADR-069")).toBeTruthy()

    // Escrita só ocorre após aprovação explícita do usuário
    expect(writeNoteMutateAsyncMock).not.toHaveBeenCalled()

    const saveBtn = screen.getByRole("button", { name: /Salvar no Cérebro/i })
    fireEvent.click(saveBtn)

    await waitFor(() => {
      expect(writeNoteMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    expect(writeNoteMutateAsyncMock).toHaveBeenCalledWith(
      expect.objectContaining({
        path: "notes/adr-resumo.md",
        repository: "repo_central",
        overwrite: true,
      })
    )
  })

  it("salva a anotação avulsa sem `relations` e registra a proveniência no frontmatter (ADR-075)", async () => {
    cortexChatMock.mockResolvedValue({
      session_id: "sess_1",
      message_id: "msg_1",
      reply: "Anotação pronta.",
      autonomy: "confirmation",
      proposal: {
        path: "notes/capturas/2026-12-04-artigo.md",
        category: "memory",
        tags: ["captura"],
        summary: "Resumo da captura",
        body: "Conteúdo capturado",
        source: "https://exemplo.artigo/post",
        captured_at: "2026-12-04T17:33:27Z",
      },
    })
    writeNoteMutateAsyncMock.mockResolvedValue({
      text: "## ✅ Nota Gravada\n- **Status da Indexação:** `created` (duração: 3ms)",
    })

    render(<CortexAssistant />)

    fireEvent.change(screen.getByPlaceholderText("Digite sua mensagem..."), {
      target: { value: "salve a captura" },
    })
    fireEvent.click(screen.getByTitle("Enviar"))

    await waitFor(() => {
      expect(screen.getByText("Proposta de Memória — ADR-069")).toBeTruthy()
    })

    // O campo de vínculo é opcional e começa vazio.
    expect(screen.getByPlaceholderText("Buscar por título…")).toBeTruthy()

    fireEvent.click(screen.getByRole("button", { name: /Salvar no Cérebro/i }))

    await waitFor(() => {
      expect(writeNoteMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    const payload = writeNoteMutateAsyncMock.mock.calls[0][0]
    expect(payload).not.toHaveProperty("relations")
    expect(payload.content).toContain('source: "https://exemplo.artigo/post"')
    expect(payload.content).toContain('captured_at: "2026-12-04T17:33:27Z"')
    expect(payload.content).toContain("category: memory")

    // O card reporta que a anotação entrou no banco.
    await waitFor(() => {
      expect(screen.getByText(/Indexada no banco/)).toBeTruthy()
    })
    expect(screen.getByText(/sem vínculo \(anotação avulsa\)/)).toBeTruthy()
  })

  it("vincula a anotação a um documento existente via `relations` (ADR-075)", async () => {
    mockWikilinkSuggestions = [
      { path: "docs/adr/074-plugin.md", title: "ADR-074", label: "ADR-074" },
    ]
    cortexChatMock.mockResolvedValue({
      session_id: "sess_1",
      message_id: "msg_1",
      reply: "Anotação pronta.",
      autonomy: "confirmation",
      proposal: {
        path: "notes/capturas/2026-12-04-vinculada.md",
        category: "memory",
        tags: ["captura"],
        summary: "Resumo",
        body: "Conteúdo",
      },
    })
    writeNoteMutateAsyncMock.mockResolvedValue({ text: "ok" })

    render(<CortexAssistant />)

    fireEvent.change(screen.getByPlaceholderText("Digite sua mensagem..."), {
      target: { value: "salve a captura" },
    })
    fireEvent.click(screen.getByTitle("Enviar"))

    await waitFor(() => {
      expect(screen.getByText("Proposta de Memória — ADR-069")).toBeTruthy()
    })

    const search = screen.getByPlaceholderText("Buscar por título…")
    fireEvent.change(search, { target: { value: "ADR" } })
    fireEvent.focus(search)

    const option = await screen.findByText("ADR-074")
    fireEvent.mouseDown(option)
    fireEvent.click(option)

    await waitFor(() => {
      expect(screen.getByText("[[ADR-074]]")).toBeTruthy()
    })

    fireEvent.click(screen.getByRole("button", { name: /Salvar no Cérebro/i }))

    await waitFor(() => {
      expect(writeNoteMutateAsyncMock).toHaveBeenCalledTimes(1)
    })
    expect(writeNoteMutateAsyncMock.mock.calls[0][0].relations).toEqual([
      { target: "ADR-074", relation: "links_to" },
    ])
  })

  it("exibe checklist de task.steps com Aprovar Passo e Rejeitar", () => {    mockTasks = [
      {
        id: "task_1",
        title: "Capturar documentação",
        status: "running",
        current_step: 0,
        created_at: "2026-11-27T00:00:00Z",
        updated_at: "2026-11-27T00:00:00Z",
        steps: [
          { id: "step_1", title: "Extrair DOM", status: "pending" },
          { id: "step_2", title: "Gravar nota", status: "completed" },
        ],
      },
    ]

    render(<CortexAssistant />)

    expect(screen.getByText("Extrair DOM")).toBeTruthy()
    expect(screen.getByText("Gravar nota")).toBeTruthy()

    fireEvent.click(screen.getByRole("button", { name: "Aprovar Passo" }))
    expect(taskActionMutateMock).toHaveBeenCalledWith({
      task_id: "task_1",
      action: "approve_step",
      step_id: "step_1",
    })

    fireEvent.click(screen.getByRole("button", { name: "Rejeitar" }))
    expect(taskActionMutateMock).toHaveBeenCalledWith({
      task_id: "task_1",
      action: "reject_step",
      step_id: "step_1",
    })
  })

  it("aplica gate de aprovação DOM em confirmation/assisted e executa direto em autonomous", async () => {
    const sendMessageMock = vi.fn((_msg, cb?: (res: unknown) => void) => {
      cb?.({ ok: true, action: "browser_scroll", state: { scrollY: 480 } })
    })
    ;(window as unknown as { chrome: unknown }).chrome = {
      runtime: { sendMessage: sendMessageMock },
    }

    mockConfigAutonomy = "confirmation"
    const { rerender } = render(<CortexAssistant />)

    fireEvent.click(screen.getByRole("button", { name: /Ação DOM/i }))
    fireEvent.click(screen.getByRole("button", { name: "Rolar Página" }))

    expect(sendMessageMock).not.toHaveBeenCalled()
    expect(screen.getByText(/Aprovar Ação DOM: browser_scroll/i)).toBeTruthy()

    fireEvent.click(screen.getByRole("button", { name: "Aprovar Ação DOM" }))
    await waitFor(() => {
      expect(sendMessageMock).toHaveBeenCalledWith(
        {
          type: "DOM_ACTION",
          action: "browser_scroll",
          params: { direction: "down", deltaY: 480 },
        },
        expect.any(Function)
      )
    })

    sendMessageMock.mockClear()
    mockConfigAutonomy = "autonomous"
    rerender(<CortexAssistant />)
    fireEvent.click(screen.getByRole("button", { name: "Rolar Página" }))

    await waitFor(() => {
      expect(sendMessageMock).toHaveBeenCalledTimes(1)
    })
  })

  it("sanitiza HTML nas 5 abas de prévia e captura screenshot via CAPTURE_VISIBLE_TAB", async () => {
    const sendMessageMock = vi.fn((msg: { type: string }, cb?: (res: unknown) => void) => {
      if (msg.type === "SMART_CAPTURE") {
        cb?.({
          ok: true,
          data: {
            title: "Página Teste",
            url: "https://example.com",
            domain: "example.com",
            selection: "",
            contextText: "Conteúdo principal",
            fullText: "Conteúdo completo",
            html: '<script>alert(1)</script><p onclick="bad()">Seguro</p>',
            links: [{ text: "Docs", href: "https://example.com/docs" }],
            media: [{ alt: "Logo", src: "https://example.com/logo.png" }],
            wordCount: 2,
            collapsedCount: 0,
          },
        })
        return
      }
      if (msg.type === "CAPTURE_VISIBLE_TAB") {
        cb?.({ ok: true, dataUrl: "data:image/png;base64,AAA" })
      }
    })
    ;(window as unknown as { chrome: unknown }).chrome = {
      runtime: { sendMessage: sendMessageMock },
    }

    render(<CortexAssistant />)
    fireEvent.click(screen.getByTitle("Smart Capture (Capturar página atual)"))
    await waitFor(() => {
      expect(screen.getByText("Página Teste")).toBeTruthy()
    })

    fireEvent.click(screen.getByRole("button", { name: /Capturar e Pré-visualizar/i }))
    await waitFor(() => {
      expect(screen.getByText("Prévia da Captura")).toBeTruthy()
    })

    for (const label of ["resumo", "texto", "html", "Links (1)", "Mídias (1)"]) {
      expect(screen.getByRole("button", { name: label })).toBeTruthy()
    }

    fireEvent.click(screen.getByRole("button", { name: "html" }))
    expect(screen.getByText("<p>Seguro</p>")).toBeTruthy()

    fireEvent.click(screen.getByRole("button", { name: "Capturar Screenshot" }))
    await waitFor(() => {
      expect(sendMessageMock).toHaveBeenCalledWith(
        { type: "CAPTURE_VISIBLE_TAB", format: "png" },
        expect.any(Function)
      )
    })
    const img = screen.getByAltText("Screenshot da aba") as HTMLImageElement
    expect(img.src).toBe("data:image/png;base64,AAA")
  })
})
