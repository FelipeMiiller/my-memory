import { create } from "zustand"

const STORAGE_KEY_AUTH = "mymemory_admin_auth"
const STORAGE_KEY_SETTINGS = "mymemory_settings"

export interface BrainSettings {
  githubRepo: string
  githubToken: string
  githubBranch: string
  autoSync: boolean
  mcpAuthHeader?: string
}

export interface AuthState {
  isAuthenticated: boolean
  adminPin: string
  settings: BrainSettings
  isConfigured: boolean

  login: (pin: string) => boolean
  logout: () => void
  setAdminPin: (newPin: string) => void
  updateSettings: (settings: Partial<BrainSettings>) => void
}

function loadInitialSettings(): BrainSettings {
  try {
    const raw = localStorage.getItem(STORAGE_KEY_SETTINGS)
    if (raw) {
      return JSON.parse(raw)
    }
  } catch {
    // fallback
  }
  return {
    githubRepo: "https://github.com/usuario/cerebro.git",
    githubToken: "",
    githubBranch: "main",
    autoSync: true,
  }
}

function loadInitialPin(): string {
  try {
    return localStorage.getItem(STORAGE_KEY_AUTH) || "1234"
  } catch {
    return "1234"
  }
}

export const useAuthStore = create<AuthState>((set, get) => ({
  isAuthenticated: false,
  adminPin: loadInitialPin(),
  settings: loadInitialSettings(),
  isConfigured: !!loadInitialSettings().githubToken,

  login: (pin: string) => {
    const currentPin = get().adminPin
    if (pin === currentPin && currentPin !== "") {
      set({ isAuthenticated: true })
      return true
    }
    return false
  },

  logout: () => {
    set({ isAuthenticated: false })
  },

  setAdminPin: (newPin: string) => {
    if (!newPin.trim()) return
    try {
      localStorage.setItem(STORAGE_KEY_AUTH, newPin)
    } catch {
      // ignore
    }
    set({ adminPin: newPin, isAuthenticated: true })
  },

  updateSettings: (partial) => {
    set((state) => {
      const nextSettings = { ...state.settings, ...partial }
      try {
        localStorage.setItem(STORAGE_KEY_SETTINGS, JSON.stringify(nextSettings))
      } catch {
        // ignore
      }
      return {
        settings: nextSettings,
        isConfigured: !!nextSettings.githubToken,
      }
    })
  },
}))
