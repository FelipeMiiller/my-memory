import * as React from "react"
import { Link, useRouterState } from "@tanstack/react-router"
import {
  LayoutDashboard,
  Network,
  FileText,
  Activity,
  Code2,
  BookOpen,
  FolderGit2,
  ChevronsUpDown,
  Check,
  Sparkles,
  Sun,
  Moon,
  Laptop,
  Radio,
  Settings,
  Lock,
  Unlock,
} from "lucide-react"
import { useHealth } from "@/lib/queries"
import type { RepositoryItem } from "@/lib/schemas"
import { useViewerStore } from "@/store/viewer-store"
import { useAuthStore } from "@/store/auth-store"
import { useTheme } from "@/components/theme-provider"

const NAV_ITEMS = [
  { to: "/cortex", label: "Cortex", icon: Sparkles },
  { to: "/", label: "Overview", icon: LayoutDashboard },
  { to: "/graph", label: "Grafo", icon: Network },
  { to: "/notes", label: "Notas", icon: FileText },
  { to: "/drift", label: "Drift", icon: Activity },
  { to: "/code", label: "Código", icon: Code2 },
] as const

export function AppSidebar() {
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })

  const { data: health } = useHealth()
  const { theme, setTheme } = useTheme()
  const {
    activeRepoId,
    activeScope,
    setActiveRepo,
    sidebarOpen,
    setSettingsOpen,
  } = useViewerStore()
  const { isAuthenticated } = useAuthStore()

  const [dropdownOpen, setDropdownOpen] = React.useState(false)
  const dropdownRef = React.useRef<HTMLDivElement>(null)

  // Lista de repositórios do servidor MCP com fallback gracioso e ordenação
  const repositories: RepositoryItem[] = React.useMemo(() => {
    let list: RepositoryItem[] = []
    if (health?.repositories && health.repositories.length > 0) {
      list = health.repositories.filter(
        (r) =>
          r.id === "repo_central" ||
          r.id === (health.default_repo || "repo_e4c8f3b1a2d5") ||
          (r.docs_count ?? 0) > 0 ||
          (r.nodes_count ?? 0) > 10
      )
    }
    if (list.length === 0) {
      const defaultRepo = health?.default_repo || "repo_e4c8f3b1a2d5"
      list = [
        {
          id: "repo_central",
          name: "Cérebro (Obsidian)",
          scope: "central",
          docs_count: 108,
          nodes_count: 133,
          is_default: false,
        },
        {
          id: defaultRepo,
          name: "Repositório Local (my-memory)",
          scope: "repo",
          docs_count: 350,
          nodes_count: 3801,
          is_default: true,
        },
      ]
    }
    return list.slice().sort((a, b) => {
      if (a.scope === "central") return -1
      if (b.scope === "central") return 1
      if (a.is_default) return -1
      if (b.is_default) return 1
      return 0
    })
  }, [health])

  // Repositório atualmente selecionado
  const currentRepo = React.useMemo(() => {
    const found = repositories.find((r) => r.id === activeRepoId)
    if (found) return found
    if (activeScope === "central") {
      return (
        repositories.find((r) => r.scope === "central") || repositories[0]
      )
    }
    return repositories.find((r) => r.scope === "repo") || repositories[0]
  }, [repositories, activeRepoId, activeScope])

  // Fecha o dropdown ao clicar fora
  React.useEffect(() => {
    function handleClickOutside(event: MouseEvent) {
      if (
        dropdownRef.current &&
        !dropdownRef.current.contains(event.target as Node)
      ) {
        setDropdownOpen(false)
      }
    }
    document.addEventListener("mousedown", handleClickOutside)
    return () => document.removeEventListener("mousedown", handleClickOutside)
  }, [])

  return (
    <aside
      className={`fixed inset-y-0 left-0 z-30 flex w-64 flex-col border-r border-sidebar-border bg-sidebar text-sidebar-foreground transition-transform duration-200 ease-in-out md:static md:translate-x-0 ${
        sidebarOpen ? "translate-x-0" : "-translate-x-full"
      }`}
    >
      {/* Cabeçalho da Sidebar: Marca e Switcher de Repositório */}
      <div className="flex flex-col gap-3 border-b border-sidebar-border p-4">
        <div className="flex items-center justify-between">
          <Link to="/" className="flex items-center gap-2.5 font-semibold">
            <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary text-primary-foreground shadow-xs">
              <Sparkles className="h-4 w-4" />
            </div>
            <div className="flex flex-col">
              <span className="text-sm font-semibold tracking-tight text-sidebar-foreground">
                my-memory
              </span>
              <span className="text-[10px] text-muted-foreground">
                Repository Brain v1.4.0
              </span>
            </div>
          </Link>
          <span className="flex h-2 w-2 rounded-full bg-emerald-500" title="MCP Conectado" />
        </div>

        {/* Repositório Switcher (shadcn TeamSwitcher pattern) */}
        <div className="relative" ref={dropdownRef}>
          <button
            type="button"
            onClick={() => setDropdownOpen(!dropdownOpen)}
            className="flex w-full items-center justify-between gap-2 rounded-lg border border-sidebar-border bg-sidebar-accent/40 p-2 text-left text-xs transition-colors hover:bg-sidebar-accent hover:text-sidebar-accent-foreground"
            aria-expanded={dropdownOpen}
          >
            <div className="flex items-center gap-2 overflow-hidden">
              <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded bg-background text-foreground shadow-2xs">
                {currentRepo.scope === "central" ? (
                  <BookOpen className="h-3.5 w-3.5 text-indigo-500 dark:text-indigo-400" />
                ) : (
                  <FolderGit2 className="h-3.5 w-3.5 text-emerald-500 dark:text-emerald-400" />
                )}
              </div>
              <div className="flex flex-col truncate">
                <span className="truncate font-medium leading-tight">
                  {currentRepo.name}
                </span>
                <span className="truncate text-[10px] text-muted-foreground font-mono">
                  {currentRepo.id}
                </span>
              </div>
            </div>
            <ChevronsUpDown className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
          </button>

          {/* Menu Dropdown de Seleção de Repositórios */}
          {dropdownOpen && (
            <div className="absolute top-full left-0 z-50 mt-1.5 w-full rounded-lg border border-sidebar-border bg-popover p-1 text-popover-foreground shadow-md animate-in fade-in-0 zoom-in-95">
              <div className="px-2 py-1.5 text-[10px] font-semibold text-muted-foreground uppercase tracking-wider">
                Alternar Repositório
              </div>
              <div className="flex flex-col gap-0.5">
                {repositories.map((repo) => {
                  const isSelected =
                    repo.id === currentRepo.id ||
                    (repo.scope === currentRepo.scope &&
                      repo.id === activeRepoId)
                  return (
                    <button
                      key={repo.id}
                      type="button"
                      onClick={() => {
                        setActiveRepo(
                          repo.id,
                          repo.scope as "central" | "repo"
                        )
                        setDropdownOpen(false)
                      }}
                      className={`flex w-full items-center justify-between gap-2 rounded-md px-2 py-1.5 text-xs transition-colors ${
                        isSelected
                          ? "bg-accent text-accent-foreground font-medium"
                          : "hover:bg-accent/60 text-muted-foreground hover:text-foreground"
                      }`}
                    >
                      <div className="flex items-center gap-2 overflow-hidden">
                        {repo.scope === "central" ? (
                          <BookOpen className="h-3.5 w-3.5 shrink-0 text-indigo-500" />
                        ) : (
                          <FolderGit2 className="h-3.5 w-3.5 shrink-0 text-emerald-500" />
                        )}
                        <div className="flex flex-col text-left truncate">
                          <span className="truncate leading-tight">
                            {repo.name}
                          </span>
                          <span className="text-[10px] text-muted-foreground font-mono truncate">
                            {repo.id}
                            {repo.nodes_count
                              ? ` • ${repo.nodes_count} nós`
                              : ""}
                          </span>
                        </div>
                      </div>
                      {isSelected && (
                        <Check className="h-3.5 w-3.5 shrink-0 text-primary" />
                      )}
                    </button>
                  )
                })}
              </div>
            </div>
          )}
        </div>
      </div>

      {/* Navegação Principal */}
      <div className="flex-1 overflow-y-auto px-3 py-4 space-y-6">
        <div>
          <div className="px-3 mb-2 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
            Plataforma
          </div>
          <nav className="flex flex-col gap-1">
            {NAV_ITEMS.map((item) => {
              const active =
                item.to === "/"
                  ? pathname === "/"
                  : pathname.startsWith(item.to)
              const Icon = item.icon
              return (
                <Link
                  key={item.to}
                  to={item.to}
                  className={`flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors ${
                    active
                      ? "bg-sidebar-accent text-sidebar-accent-foreground font-medium shadow-2xs"
                      : "text-muted-foreground hover:bg-sidebar-accent/50 hover:text-sidebar-foreground"
                  }`}
                >
                  <Icon className="h-4 w-4 shrink-0" />
                  <span>{item.label}</span>
                </Link>
              )
            })}
          </nav>
        </div>

        {/* Lista Rápida de Repositórios */}
        <div>
          <div className="px-3 mb-2 text-[11px] font-semibold text-muted-foreground uppercase tracking-wider">
            Repositórios
          </div>
          <div className="flex flex-col gap-1">
            {repositories.map((repo) => {
              const isSelected = repo.id === currentRepo.id
              return (
                <button
                  key={repo.id}
                  type="button"
                  onClick={() =>
                    setActiveRepo(repo.id, repo.scope as "central" | "repo")
                  }
                  className={`flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-xs transition-colors ${
                    isSelected
                      ? "bg-sidebar-accent/70 text-sidebar-accent-foreground font-medium"
                      : "text-muted-foreground hover:bg-sidebar-accent/30 hover:text-sidebar-foreground"
                  }`}
                >
                  <div className="flex items-center gap-2.5 truncate">
                    {repo.scope === "central" ? (
                      <BookOpen className="h-3.5 w-3.5 shrink-0 text-indigo-500" />
                    ) : (
                      <FolderGit2 className="h-3.5 w-3.5 shrink-0 text-emerald-500" />
                    )}
                    <div className="flex flex-col truncate">
                      <span className="truncate">{repo.name}</span>
                      <span className="text-[10px] text-muted-foreground font-mono">
                        {repo.scope === "central" ? "Obsidian Vault" : "AST Code"}
                      </span>
                    </div>
                  </div>
                  {repo.nodes_count ? (
                    <span className="rounded bg-background/80 px-1.5 py-0.5 text-[10px] tabular-nums font-mono text-muted-foreground border border-sidebar-border">
                      {repo.nodes_count}
                    </span>
                  ) : null}
                </button>
              )
            })}
          </div>
        </div>
      </div>

      {/* Rodapé da Sidebar: Status do MCP e Tema */}
      <div className="border-t border-sidebar-border p-3 space-y-3">
        <div className="rounded-lg border border-sidebar-border bg-sidebar-accent/30 p-2.5 text-xs text-muted-foreground space-y-1">
          <div className="flex items-center justify-between font-medium text-foreground">
            <span className="flex items-center gap-1.5">
              <Radio className="h-3 w-3 text-emerald-500" />
              MCP Server
            </span>
            <span className="rounded bg-emerald-500/10 px-1 py-0.2 text-[10px] font-semibold text-emerald-600 dark:text-emerald-400">
              Online
            </span>
          </div>
          <div className="flex items-center justify-between text-[11px]">
            <span>Ferramentas:</span>
            <span className="font-mono">{health?.tools_count || 26}</span>
          </div>
          <div className="flex items-center justify-between text-[11px]">
            <span>Engine:</span>
            <span className="font-mono">Postgres (pgvector)</span>
          </div>
        </div>

        {/* Botão de Configurações do Cérebro */}
        <button
          type="button"
          onClick={() => setSettingsOpen(true)}
          className="flex w-full items-center justify-between rounded-lg border border-sidebar-border bg-sidebar-accent/40 px-3 py-2 text-xs font-medium text-sidebar-foreground hover:bg-sidebar-accent transition-colors cursor-pointer"
        >
          <div className="flex items-center gap-2">
            <Settings className="h-4 w-4 text-primary" />
            <span>Configurações</span>
          </div>
          {isAuthenticated ? (
            <span title="Desbloqueado">
              <Unlock className="h-3.5 w-3.5 text-emerald-500" />
            </span>
          ) : (
            <span title="Bloqueado por PIN">
              <Lock className="h-3.5 w-3.5 text-muted-foreground" />
            </span>
          )}
        </button>

        {/* Toggle de Tema (Shadcn style) */}
        <div className="flex items-center justify-between rounded-lg border border-sidebar-border bg-sidebar-accent/20 p-1">
          <button
            type="button"
            onClick={() => setTheme("light")}
            className={`flex flex-1 items-center justify-center rounded py-1 text-xs transition-colors ${
              theme === "light"
                ? "bg-background text-foreground shadow-2xs font-medium"
                : "text-muted-foreground hover:text-foreground"
            }`}
            title="Tema Claro"
          >
            <Sun className="h-3.5 w-3.5" />
          </button>
          <button
            type="button"
            onClick={() => setTheme("dark")}
            className={`flex flex-1 items-center justify-center rounded py-1 text-xs transition-colors ${
              theme === "dark"
                ? "bg-background text-foreground shadow-2xs font-medium"
                : "text-muted-foreground hover:text-foreground"
            }`}
            title="Tema Escuro"
          >
            <Moon className="h-3.5 w-3.5" />
          </button>
          <button
            type="button"
            onClick={() => setTheme("system")}
            className={`flex flex-1 items-center justify-center rounded py-1 text-xs transition-colors ${
              theme === "system"
                ? "bg-background text-foreground shadow-2xs font-medium"
                : "text-muted-foreground hover:text-foreground"
            }`}
            title="Tema do Sistema"
          >
            <Laptop className="h-3.5 w-3.5" />
          </button>
        </div>
      </div>
    </aside>
  )
}
