// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { SettingsDialog } from "./settings-dialog"
import { useAuthStore } from "@/store/auth-store"

describe("SettingsDialog (fluxo de autenticação por PIN)", () => {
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
    vi.restoreAllMocks()
  })

  it("não renderiza nada quando open=false", () => {
    const { container } = render(
      <SettingsDialog open={false} onClose={() => {}} />
    )
    expect(container.innerHTML).toBe("")
  })

  it("exibe tela bloqueada, rejeita PIN inválido, desbloqueia com '1234' e bloqueia com 'Bloquear e Sair'", () => {
    const onClose = vi.fn()
    render(<SettingsDialog open={true} onClose={onClose} />)

    // Estado inicial bloqueado
    expect(screen.getByText("Configurações do Cérebro")).toBeTruthy()
    const pinInput = screen.getByPlaceholderText("Digite o PIN de acesso...")
    const accessBtn = screen.getByRole("button", {
      name: /Acessar Configurações/i,
    })

    // Tentativa com PIN vazio
    fireEvent.click(accessBtn)
    expect(screen.getByText(/PIN incorreto\. Tente novamente\./i)).toBeTruthy()
    expect(useAuthStore.getState().isAuthenticated).toBe(false)

    // Tentativa com PIN inválido
    fireEvent.change(pinInput, { target: { value: "9999" } })
    fireEvent.click(accessBtn)
    expect(screen.getByText(/PIN incorreto\. Tente novamente\./i)).toBeTruthy()
    expect(useAuthStore.getState().isAuthenticated).toBe(false)

    // Login com PIN padrão válido "1234"
    fireEvent.change(pinInput, { target: { value: "1234" } })
    fireEvent.click(accessBtn)

    expect(useAuthStore.getState().isAuthenticated).toBe(true)
    expect(screen.getByText("Configurações do Cérebro & GitHub")).toBeTruthy()
    expect(
      screen.getByText(/Sincronização com GitHub \(Padrão Obsidian Git\)/i)
    ).toBeTruthy()

    // Salva configurações e valida persistência no store
    const tokenInput = screen.getByPlaceholderText("github_pat_...")
    fireEvent.change(tokenInput, { target: { value: "github_pat_test_token" } })
    fireEvent.click(screen.getByRole("button", { name: /Salvar Configurações/i }))

    expect(useAuthStore.getState().settings.githubToken).toBe(
      "github_pat_test_token"
    )
    expect(useAuthStore.getState().isConfigured).toBe(true)
    expect(
      screen.getByText("Configurações do Cérebro salvas com sucesso!")
    ).toBeTruthy()

    // Clica em "Bloquear e Sair" para voltar à tela de PIN
    const lockBtn = screen.getByRole("button", { name: "Bloquear e Sair" })
    fireEvent.click(lockBtn)

    expect(useAuthStore.getState().isAuthenticated).toBe(false)
    expect(screen.getByText("Configurações do Cérebro")).toBeTruthy()
    expect(
      screen.getByPlaceholderText("Digite o PIN de acesso...")
    ).toBeTruthy()
  })
})
