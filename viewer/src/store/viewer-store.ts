import { create } from "zustand"

/**
 * Estado de **cliente** da viewer (ADR-060).
 *
 * Aqui mora só o que o usuário escolheu: a nota selecionada, os filtros da
 * listagem e os dois nós do caminho. O dado do servidor vive no cache do
 * TanStack Query — misturar os dois é o que produz cache inconsistente.
 */
export interface ViewerState {
  /** Repositório ativo selecionado ("repo_central", "repo_e4c8f3b1a2d5", etc.) */
  activeRepoId: string
  /** Escopo do repositório ativo ("central" = Obsidian PKM, "repo" = Código AST, "all" = Unificado) */
  activeScope: "central" | "repo" | "all"
  /** Estado de visibilidade da sidebar em telas menores ou toggled */
  sidebarOpen: boolean
  /** Estado de abertura do modal de Configurações do Cérebro */
  settingsOpen: boolean

  /** Path do vault da nota selecionada. Vazio = nenhuma nota selecionada. */
  selectedPath: string
  /** Filtro de extensão ("" = todas). */
  extFilter: string
  /** Filtro de pasta ("" = todas). */
  folderFilter: string
  /** Nó de origem do caminho entre dois nós. */
  pathSource: string
  /** Nó de destino do caminho entre dois nós. */
  pathTarget: string
  /** Nó alvo da análise de impacto (blast radius). */
  impactNode: string

  setActiveRepo: (repoId: string, scope?: "central" | "repo" | "all") => void
  setActiveScope: (scope: "central" | "repo" | "all") => void
  setSidebarOpen: (open: boolean) => void
  toggleSidebar: () => void
  setSettingsOpen: (open: boolean) => void

  selectPath: (path: string) => void
  setExtFilter: (ext: string) => void
  setFolderFilter: (folder: string) => void
  setPathSource: (node: string) => void
  setPathTarget: (node: string) => void
  setImpactNode: (node: string) => void
  clearPathSearch: () => void
}

export const useViewerStore = create<ViewerState>((set) => ({
  activeRepoId: "repo_central",
  activeScope: "central",
  sidebarOpen: true,
  settingsOpen: false,

  selectedPath: "",
  extFilter: "",
  folderFilter: "",
  pathSource: "",
  pathTarget: "",
  impactNode: "",

  setActiveRepo: (repoId, scope) =>
    set({
      activeRepoId: repoId,
      activeScope:
        scope ??
        (repoId.includes("central") ? "central" : "repo"),
    }),
  setActiveScope: (scope) =>
    set((state) => ({
      activeScope: scope,
      activeRepoId:
        scope === "central"
          ? "repo_central"
          : scope === "repo"
            ? state.activeRepoId.includes("central")
              ? "repo_e4c8f3b1a2d5"
              : state.activeRepoId
            : state.activeRepoId,
    })),
  setSidebarOpen: (open) => set({ sidebarOpen: open }),
  toggleSidebar: () => set((state) => ({ sidebarOpen: !state.sidebarOpen })),
  setSettingsOpen: (open) => set({ settingsOpen: open }),

  selectPath: (path) => set({ selectedPath: path }),
  setExtFilter: (ext) => set({ extFilter: ext }),
  setFolderFilter: (folder) => set({ folderFilter: folder }),
  setPathSource: (node) => set({ pathSource: node }),
  setPathTarget: (node) => set({ pathTarget: node }),
  setImpactNode: (node) => set({ impactNode: node }),
  clearPathSearch: () => set({ pathSource: "", pathTarget: "" }),
}))
