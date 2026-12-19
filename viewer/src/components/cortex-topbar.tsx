import * as React from "react"
import { useNavigate, useRouterState } from "@tanstack/react-router"
import {
  Activity,
  Brain,
  ChevronDown,
  Code2,
  FileText,
  LayoutDashboard,
  Maximize2,
  Network,
  Settings,
  Sparkles,
} from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { useHealth } from "@/lib/queries"
import type { RepositoryItem } from "@/lib/schemas"
import { useViewerStore } from "@/store/viewer-store"

/**
 * Barra de navegação superior unificada do My-Memory | Cortex (Telas 1, 6, 7, 8 e 9).
 * Substitui a sidebar vertical duplicada e garante consistência visual 100% em todas as rotas.
 */
export function CortexTopBar() {
  const navigate = useNavigate()
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const { activeRepoId, activeScope, setActiveRepo, setSettingsOpen } =
    useViewerStore()
  const health = useHealth()
  const [moreOpen, setMoreOpen] = React.useState(false)
  const menuRef = React.useRef<HTMLDivElement>(null)

  const isMcpOnline =
    health.isSuccess &&
    (health.data?.status === "healthy" || health.data?.status === "ok")

  const repositories: RepositoryItem[] = React.useMemo(() => {
    const raw = health.data?.repositories
    const list =
      raw && raw.length > 0
        ? raw.slice()
        : [
            {
              id: "repo_central",
              name: "Cérebro (Obsidian)",
              scope: "central",
            },
            {
              id: health.data?.default_repo || "default_repo",
              name: "Repositório Local",
              scope: "repo",
              is_default: true,
            },
          ]

    if (!list.some((r) => r.scope === "central" || r.id === "repo_central")) {
      list.unshift({
        id: "repo_central",
        name: "Cérebro (Obsidian)",
        scope: "central",
      })
    }
    if (!list.some((r) => r.scope !== "central" && r.id !== "repo_central")) {
      list.push({
        id: health.data?.default_repo || "default_repo",
        name: "Repositório Local",
        scope: "repo",
        is_default: true,
      })
    }

    return list.sort((a, b) => {
      if (a.scope === "central" || a.id === "repo_central") return -1
      if (b.scope === "central" || b.id === "repo_central") return 1
      if (a.is_default) return -1
      if (b.is_default) return 1
      return 0
    })
  }, [health.data])

  const selectedRepoId = React.useMemo(() => {
    const match = repositories.find((r) => r.id === activeRepoId)
    if (match) return match.id
    const targetScope = activeScope === "central" ? "central" : "repo"
    return (
      repositories.find((r) => r.scope === targetScope)?.id ??
      repositories[0]?.id ??
      "repo_central"
    )
  }, [repositories, activeRepoId, activeScope])

  function handleRepoChange(e: React.ChangeEvent<HTMLSelectElement>) {
    const repoId = e.target.value
    const repo = repositories.find((r) => r.id === repoId)
    const scope =
      repo?.scope === "central" || repoId === "repo_central" ? "central" : "repo"
    setActiveRepo(repoId, scope)
  }

  React.useEffect(() => {
    function handleOutsideClick(e: MouseEvent) {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setMoreOpen(false)
      }
    }
    document.addEventListener("mousedown", handleOutsideClick)
    return () => document.removeEventListener("mousedown", handleOutsideClick)
  }, [])

  const activeTab = React.useMemo(() => {
    if (pathname.startsWith("/cortex")) return "cortex"
    if (pathname.startsWith("/notes")) return "notes"
    if (pathname.startsWith("/graph")) return "graph"
    if (pathname.startsWith("/code") || pathname.startsWith("/drift") || pathname === "/") {
      return "more"
    }
    return "cortex"
  }, [pathname])

  function handleExpandFullTab() {
    window.open(window.location.href, "_blank")
  }

  return (
    <header className="sticky top-0 z-40 flex flex-col bg-[#111827] border-b border-[#374151] select-none shrink-0">
      {/* Linha Superior: Identidade + Status MCP + Expandir */}
      <div className="flex items-center justify-between gap-2 px-3 py-2 border-b border-[#374151]/50">
        <div className="flex items-center gap-2 min-w-0 flex-1">
          <button
            type="button"
            onClick={() => void navigate({ to: "/cortex" })}
            className="flex items-center gap-2 cursor-pointer group min-w-0"
          >
            <div className="h-6 w-6 rounded-lg bg-gradient-to-tr from-[#A855F7] to-[#C084FC] flex items-center justify-center shadow-sm shrink-0">
              <Brain className="h-3.5 w-3.5 text-white" />
            </div>
            <span className="font-semibold text-xs tracking-tight text-white flex items-center gap-1 min-w-0">
              <span className="truncate">My-Memory</span>
              {/* Em telas estreitas o sufixo é omitido: o `truncate` do
                  container cortaria o glifo no meio, sem reticências. */}
              <span className="hidden sm:inline text-[#A855F7]">| Cortex</span>
            </span>
          </button>

          <button
            type="button"
            onClick={() => setSettingsOpen(true)}
            title={
              isMcpOnline
                ? `MCP v${health.data?.version ?? ""} (${health.data?.tools_count ?? 0} tools)`
                : "MCP desconectado — clique para configurar URL"
            }
            className="cursor-pointer shrink-0"
          >
            <Badge
              variant="outline"
              className={`text-[10px] px-1.5 py-0 gap-1 font-medium transition-colors max-w-[92px] truncate ${
                isMcpOnline
                  ? "border-emerald-500/40 text-emerald-400 bg-emerald-500/10"
                  : health.isPending
                  ? "border-amber-500/40 text-amber-400 bg-amber-500/10"
                  : "border-red-500/40 text-red-400 bg-red-500/10"
              }`}
            >
              <span
                className={`h-1.5 w-1.5 rounded-full shrink-0 ${
                  isMcpOnline
                    ? "bg-emerald-400 animate-pulse"
                    : health.isPending
                    ? "bg-amber-400 animate-pulse"
                    : "bg-red-400"
                }`}
              />
              <span className="truncate">
                {isMcpOnline ? "MCP Online" : health.isPending ? "Conectando..." : "MCP Offline"}
              </span>
            </Badge>
          </button>
        </div>

        <div className="flex items-center gap-1.5 shrink-0">
          <select
            aria-label="Repositório Ativo"
            value={selectedRepoId}
            onChange={handleRepoChange}
            className="h-6 max-w-[120px] sm:max-w-[190px] truncate rounded-md border border-[#374151] bg-[#1F2937] px-1.5 text-[11px] font-medium text-[#F9FAFB] outline-none hover:border-[#A855F7]/60 focus:border-[#A855F7] cursor-pointer"
          >
            {repositories.map((repo) => (
              <option key={repo.id} value={repo.id}>
                {repo.name}
              </option>
            ))}
          </select>

          <button
            type="button"
            onClick={handleExpandFullTab}
            className="p-1.5 text-[#94A3B8] hover:text-white rounded-md hover:bg-[#1F2937] transition-colors cursor-pointer"
            title="Expandir em aba cheia"
          >
            <Maximize2 className="h-3.5 w-3.5" />
          </button>
        </div>
      </div>

      {/* Linha Inferior: Navegação Horizontal Enxuta (Tela 9) */}
      <nav className="flex items-center justify-between px-2 py-1 bg-[#111827]/95 text-xs">
        <div className="flex items-center gap-1 overflow-x-auto no-scrollbar py-0.5">
          <button
            type="button"
            onClick={() => void navigate({ to: "/cortex" })}
            className={`flex items-center gap-1.5 px-2.5 py-1 rounded-md transition-all font-medium cursor-pointer shrink-0 ${
              activeTab === "cortex"
                ? "bg-[#A855F7] text-white shadow-xs"
                : "text-[#94A3B8] hover:text-white hover:bg-[#1F2937]"
            }`}
          >
            <Sparkles className="h-3 w-3" />
            <span>Cortex</span>
          </button>

          <button
            type="button"
            onClick={() =>
              void navigate({ to: "/notes", search: { path: "", anchor: "", block: "" } })
            }
            className={`flex items-center gap-1.5 px-2.5 py-1 rounded-md transition-all font-medium cursor-pointer shrink-0 ${
              activeTab === "notes"
                ? "bg-[#A855F7] text-white shadow-xs"
                : "text-[#94A3B8] hover:text-white hover:bg-[#1F2937]"
            }`}
          >
            <FileText className="h-3 w-3" />
            <span>Notas</span>
          </button>

          <button
            type="button"
            onClick={() => void navigate({ to: "/graph" })}
            className={`flex items-center gap-1.5 px-2.5 py-1 rounded-md transition-all font-medium cursor-pointer shrink-0 ${
              activeTab === "graph"
                ? "bg-[#A855F7] text-white shadow-xs"
                : "text-[#94A3B8] hover:text-white hover:bg-[#1F2937]"
            }`}
          >
            <Network className="h-3 w-3" />
            <span>Grafo</span>
          </button>

          <button
            type="button"
            onClick={() => setSettingsOpen(true)}
            className="flex items-center gap-1.5 px-2.5 py-1 rounded-md transition-all font-medium text-[#94A3B8] hover:text-white hover:bg-[#1F2937] cursor-pointer shrink-0"
          >
            <Settings className="h-3 w-3" />
            <span>Config</span>
          </button>
        </div>

        {/* Menu Dropdown "Mais ▾" (Tela 8) */}
        <div className="relative shrink-0" ref={menuRef}>
          <button
            type="button"
            onClick={() => setMoreOpen((prev) => !prev)}
            className={`flex items-center gap-1 px-2 py-1 rounded-md text-[11px] font-medium cursor-pointer transition-colors ${
              activeTab === "more"
                ? "bg-[#A855F7]/20 text-[#C084FC]"
                : "text-[#94A3B8] hover:text-white hover:bg-[#1F2937]"
            }`}
          >
            <span>Mais</span>
            <ChevronDown className="h-3 w-3" />
          </button>

          {moreOpen && (
            <div className="absolute right-0 top-full mt-1 w-48 bg-[#1F2937] border border-[#374151] rounded-lg shadow-2xl z-50 py-1 text-xs text-[#F9FAFB]">
              <button
                type="button"
                onClick={() => {
                  setMoreOpen(false)
                  void navigate({ to: "/code" })
                }}
                className="w-full flex items-center gap-2 px-3 py-2 hover:bg-[#A855F7]/20 hover:text-white text-left cursor-pointer"
              >
                <Code2 className="h-3.5 w-3.5 text-[#C084FC]" />
                <span>Code Graph (Código)</span>
              </button>
              <button
                type="button"
                onClick={() => {
                  setMoreOpen(false)
                  void navigate({ to: "/drift" })
                }}
                className="w-full flex items-center gap-2 px-3 py-2 hover:bg-[#A855F7]/20 hover:text-white text-left cursor-pointer"
              >
                <Activity className="h-3.5 w-3.5 text-amber-400" />
                <span>Drift Semântico</span>
              </button>
              <div className="my-1 border-t border-[#374151]" />
              <button
                type="button"
                onClick={() => {
                  setMoreOpen(false)
                  void navigate({ to: "/" })
                }}
                className="w-full flex items-center gap-2 px-3 py-2 hover:bg-[#A855F7]/20 hover:text-white text-left cursor-pointer"
              >
                <LayoutDashboard className="h-3.5 w-3.5 text-emerald-400" />
                <span>Overview MCP</span>
              </button>
            </div>
          )}
        </div>
      </nav>
    </header>
  )
}
