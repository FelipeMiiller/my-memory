import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { useAuthStore } from "./auth-store"

function createMemoryStorage(): Storage {
  const store = new Map<string, string>()
  return {
    get length() {
      return store.size
    },
    clear() {
      store.clear()
    },
    getItem(key: string) {
      return store.get(key) ?? null
    },
    key(index: number) {
      return Array.from(store.keys())[index] ?? null
    },
    removeItem(key: string) {
      store.delete(key)
    },
    setItem(key: string, value: string) {
      store.set(key, String(value))
    },
  }
}

describe("useAuthStore (PIN Auth & Settings)", () => {
  let storage: Storage

  beforeEach(() => {
    storage = createMemoryStorage()
    vi.stubGlobal("localStorage", storage)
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
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it("rejeita PIN incorreto e mantém isAuthenticated=false", () => {
    const ok = useAuthStore.getState().login("0000")

    expect(ok).toBe(false)
    expect(useAuthStore.getState().isAuthenticated).toBe(false)
  })

  it("rejeita PIN vazio mesmo se adminPin estiver vazio", () => {
    expect(useAuthStore.getState().login("")).toBe(false)
    expect(useAuthStore.getState().isAuthenticated).toBe(false)

    useAuthStore.setState({ adminPin: "" })
    expect(useAuthStore.getState().login("")).toBe(false)
    expect(useAuthStore.getState().isAuthenticated).toBe(false)
  })

  it("desbloqueia com o PIN padrão '1234' e bloqueia com logout()", () => {
    const ok = useAuthStore.getState().login("1234")
    expect(ok).toBe(true)
    expect(useAuthStore.getState().isAuthenticated).toBe(true)

    useAuthStore.getState().logout()
    expect(useAuthStore.getState().isAuthenticated).toBe(false)
  })

  it("ignora PIN vazio ou apenas espaços em setAdminPin() e persiste novo PIN válido", () => {
    useAuthStore.getState().setAdminPin("")
    useAuthStore.getState().setAdminPin("   ")

    expect(useAuthStore.getState().adminPin).toBe("1234")
    expect(useAuthStore.getState().isAuthenticated).toBe(false)
    expect(storage.getItem("mymemory_admin_auth")).toBeNull()

    useAuthStore.getState().setAdminPin("9876")

    expect(useAuthStore.getState().adminPin).toBe("9876")
    expect(useAuthStore.getState().isAuthenticated).toBe(true)
    expect(storage.getItem("mymemory_admin_auth")).toBe("9876")

    useAuthStore.getState().logout()
    expect(useAuthStore.getState().login("1234")).toBe(false)
    expect(useAuthStore.getState().login("9876")).toBe(true)
  })

  it("atualiza repo, token, branch, autoSync e flag isConfigured em updateSettings()", () => {
    useAuthStore.getState().updateSettings({
      githubRepo: "https://github.com/org/my-brain.git",
      githubToken: "github_pat_abc123",
      githubBranch: "develop",
      autoSync: false,
    })

    const state = useAuthStore.getState()
    expect(state.settings).toEqual({
      githubRepo: "https://github.com/org/my-brain.git",
      githubToken: "github_pat_abc123",
      githubBranch: "develop",
      autoSync: false,
    })
    expect(state.isConfigured).toBe(true)

    const persisted = JSON.parse(storage.getItem("mymemory_settings") ?? "{}")
    expect(persisted.githubToken).toBe("github_pat_abc123")
    expect(persisted.githubBranch).toBe("develop")
    expect(persisted.autoSync).toBe(false)

    useAuthStore.getState().updateSettings({ githubToken: "" })
    expect(useAuthStore.getState().isConfigured).toBe(false)
  })
})
