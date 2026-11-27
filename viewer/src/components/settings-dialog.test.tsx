// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { SettingsDialog } from "./settings-dialog"
import { useAuthStore } from "@/store/auth-store"

function renderSettings(open: boolean, onClose = () => {}) {
  const qc = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  return render(
    <QueryClientProvider client={qc}>
      <SettingsDialog open={open} onClose={onClose} />
    </QueryClientProvider>
  )
}

describe("SettingsDialog (fluxo de autenticação por PIN, Autonomia e LLM DB)", () => {
  beforeEach(() => {
    window.localStorage.clear()
    useAuthStore.setState({
      isAuthenticated: false,
      adminPin: "1234",
      isConfigured: false,
      settings: {
        githubRepo: "https://github.com/usuario/cerebro.git",
        githubToken: "",
        githubBranch: "main",
        autoSync: true,
      },
    })
  })

  afterEach(() => {
    cleanup()
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it("não renderiza nada quando open=false", () => {
    const { container } = renderSettings(false)
    expect(container.innerHTML).toBe("")
  })

  it("exibe tela bloqueada, rejeita PIN inválido, desbloqueia com '1234' e bloqueia com 'Bloquear e Sair'", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () =>
        new Response(
          JSON.stringify({
            autonomy: "confirmation",
            autonomy_mode: "confirmation",
            playwright_enabled: false,
            llm_provider: "builtin",
            llm_base_url: "",
            llm_model: "",
            has_api_key: false,
            allowed_domains: [],
            blocked_domains: [],
            updated_at: "2026-11-27T00:00:00Z",
          }),
          { status: 200, headers: { "Content-Type": "application/json" } }
        )
      )
    )

    renderSettings(true)

    expect(screen.getByText("Configurações do Cérebro")).toBeTruthy()
    const pinInput = screen.getByPlaceholderText("Digite o PIN de acesso...")
    const accessBtn = screen.getByRole("button", {
      name: /Acessar Configurações/i,
    })

    fireEvent.click(accessBtn)
    expect(screen.getByText(/PIN incorreto\. Tente novamente\./i)).toBeTruthy()
    expect(useAuthStore.getState().isAuthenticated).toBe(false)

    fireEvent.change(pinInput, { target: { value: "9999" } })
    fireEvent.click(accessBtn)
    expect(screen.getByText(/PIN incorreto\. Tente novamente\./i)).toBeTruthy()
    expect(useAuthStore.getState().isAuthenticated).toBe(false)

    fireEvent.change(pinInput, { target: { value: "1234" } })
    fireEvent.click(accessBtn)

    expect(useAuthStore.getState().isAuthenticated).toBe(true)
    expect(screen.getByText("Configurações do Cérebro & GitHub")).toBeTruthy()

    const tokenInput = screen.getByPlaceholderText("github_pat_...")
    fireEvent.change(tokenInput, { target: { value: "github_pat_test_token" } })
    fireEvent.click(screen.getByRole("button", { name: /Salvar Configurações/i }))

    await waitFor(() => {
      expect(
        screen.getByText("Configurações do Cérebro salvas com sucesso!")
      ).toBeTruthy()
    })
    expect(useAuthStore.getState().settings.githubToken).toBe("github_pat_test_token")
    expect(useAuthStore.getState().isConfigured).toBe(true)

    const lockBtn = screen.getByRole("button", { name: "Bloquear e Sair" })
    fireEvent.click(lockBtn)

    expect(useAuthStore.getState().isAuthenticated).toBe(false)
    expect(screen.getByText("Configurações do Cérebro")).toBeTruthy()
  })

  it("carrega config DB mascarada e persiste autonomia e provedor LLM via PUT /api/cortex/config", async () => {
    const fetchMock = vi.fn(async (_url: string, init?: RequestInit) => {
      if (init?.method === "PUT") {
        const body = JSON.parse(init.body as string) as Record<string, unknown>
        return new Response(
          JSON.stringify({
            autonomy: body.autonomy ?? "autonomous",
            autonomy_mode: body.autonomy ?? "autonomous",
            playwright_enabled: false,
            llm_provider: body.llm_provider ?? "openai",
            llm_base_url: body.llm_base_url ?? "https://api.openai.com/v1",
            llm_model: body.llm_model ?? "gpt-4o-mini",
            llm_api_key_masked: body.clear_api_key ? "" : "sk-...9999",
            has_api_key: !body.clear_api_key,
            allowed_domains: [],
            blocked_domains: [],
            updated_at: "2026-11-27T01:00:00Z",
          }),
          { status: 200, headers: { "Content-Type": "application/json" } }
        )
      }
      return new Response(
        JSON.stringify({
          autonomy: "confirmation",
          autonomy_mode: "confirmation",
          playwright_enabled: false,
          llm_provider: "openai",
          llm_base_url: "https://api.openai.com/v1",
          llm_model: "gpt-4o-mini",
          llm_api_key_masked: "sk-...4321",
          has_api_key: true,
          allowed_domains: [],
          blocked_domains: [],
          updated_at: "2026-11-27T00:00:00Z",
        }),
        { status: 200, headers: { "Content-Type": "application/json" } }
      )
    })
    vi.stubGlobal("fetch", fetchMock)

    renderSettings(true)
    fireEvent.change(screen.getByPlaceholderText("Digite o PIN de acesso..."), {
      target: { value: "1234" },
    })
    fireEvent.click(screen.getByRole("button", { name: /Acessar Configurações/i }))

    await waitFor(() => {
      expect(screen.getByText("Chave ativa: sk-...4321")).toBeTruthy()
    })

    const apiKeyInput = screen.getByLabelText("API Key LLM") as HTMLInputElement
    expect(apiKeyInput.value).toBe("")

    fireEvent.change(screen.getByLabelText("Autonomia do Cortex"), {
      target: { value: "autonomous" },
    })
    fireEvent.change(screen.getByLabelText("Provedor LLM"), {
      target: { value: "ollama" },
    })
    fireEvent.change(screen.getByLabelText("Modelo LLM"), {
      target: { value: "llama3.1" },
    })
    fireEvent.change(apiKeyInput, { target: { value: "sk-new-secret-9999" } })
    fireEvent.click(screen.getByRole("button", { name: /Salvar Configurações/i }))

    await waitFor(() => {
      const putCall = fetchMock.mock.calls.find(
        ([, init]) => init?.method === "PUT"
      )
      expect(putCall).toBeTruthy()
      const payload = JSON.parse(putCall![1]!.body as string)
      expect(payload).toMatchObject({
        autonomy: "autonomous",
        autonomy_mode: "autonomous",
        llm_provider: "ollama",
        llm_model: "llama3.1",
        llm_api_key: "sk-new-secret-9999",
      })
    })
  })
})
