import * as React from "react"
import { Maximize2, Brain, Settings } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { useHealth } from "@/lib/queries"
import { useViewerStore } from "@/store/viewer-store"

/**
 * Nome curto do repositório para o Side Panel.
 *
 * O painel tem 380 px: o nome completo ("Repositório Local (my-memory)")
 * é truncado pelo seletor nativo e fica ilegível. O parêntese é o
 * sufixo que o servidor acrescenta, e ele quase sempre é redundante.
 */
function shortRepoName(name: string): string {
  const withoutSuffix = name.replace(/\s*\([^)]*\)\s*$/, "").trim()
  let base = withoutSuffix || name
  base = base.replace(/^Reposit[oó]rio\s+/i, "")
  const slash = base.lastIndexOf("/")
  const tail = slash >= 0 ? base.slice(slash + 1) : base
  return tail.length > 14 ? `${tail.slice(0, 13)}…` : tail
}

/**
 * Barra superior do **plugin Chrome** (ADR-070, ADR-074 §1).
 *
 * Deliberadamente **não** é a `CortexTopBar` da PWA: o plugin não expõe as
 * rotas `/notes`, `/graph`, `/code` nem `/drift`, então oferecer esses
 * destinos seria prometer navegação que não existe no bundle.
 *
 * O que sobra no Side Panel é o essencial: identidade, status do MCP,
 * seletor de repositório, configurações e a expansão para aba cheia.
 */
export function PluginTopBar() {
  const health = useHealth()
  const { activeRepoId, activeScope, setActiveRepo, setSettingsOpen } =
    useViewerStore()

  const isMcpOnline =
    health.isSuccess &&
    (health.data?.status === "healthy" || health.data?.status === "ok")

  const repositories = React.useMemo(() => {
    const raw = health.data?.repositories
    const list =
      raw && raw.length > 0
        ? raw.slice()
        : [
            {
              id: "repo_central",
              name: "Cérebro",
              scope: "central",
            },
            {
              id: health.data?.default_repo || "default_repo",
              name: "Local",
              scope: "repo",
              is_default: true,
            },
          ]

    if (!list.some((r) => r.scope === "central" || r.id === "repo_central")) {
      list.unshift({
        id: "repo_central",
        name: "Cérebro",
        scope: "central",
      })
    }
    if (!list.some((r) => r.scope !== "central" && r.id !== "repo_central")) {
      list.push({
        id: health.data?.default_repo || "default_repo",
        name: "Local",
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

  function handleExpandFullTab() {
    window.open(window.location.href, "_blank")
  }

  return (
    <header className="sticky top-0 z-40 flex items-center justify-between gap-2 px-3 py-2 bg-[#111827] border-b border-[#374151] select-none shrink-0">
      <div className="flex items-center gap-2 min-w-0">
        <div className="h-6 w-6 rounded-lg bg-gradient-to-tr from-[#A855F7] to-[#C084FC] flex items-center justify-center shadow-sm shrink-0">
          <Brain className="h-3.5 w-3.5 text-white" />
        </div>
        <span className="font-semibold text-xs tracking-tight text-white truncate">
          <span className="text-[#A855F7]">Cortex</span>
        </span>

        <button
          type="button"
          onClick={() => setSettingsOpen(true)}
          title={
            isMcpOnline
              ? `MCP v${health.data?.version ?? ""} (${health.data?.tools_count ?? 0} tools)`
              : "MCP desconectado — clique para configurar URL"
          }
          className="cursor-pointer"
        >
          <Badge
            variant="outline"
            className={`text-[10px] px-1.5 py-0 gap-1 font-medium transition-colors ${
              isMcpOnline
                ? "border-emerald-500/40 text-emerald-400 bg-emerald-500/10"
                : health.isPending
                ? "border-amber-500/40 text-amber-400 bg-amber-500/10"
                : "border-red-500/40 text-red-400 bg-red-500/10"
            }`}
          >
            <span
              className={`h-1.5 w-1.5 rounded-full ${
                isMcpOnline
                  ? "bg-emerald-400 animate-pulse"
                  : health.isPending
                  ? "bg-amber-400 animate-pulse"
                  : "bg-red-400"
              }`}
            />
            {isMcpOnline ? "MCP Online" : health.isPending ? "Conectando..." : "MCP Offline"}
          </Badge>
        </button>
      </div>

      <div className="flex items-center gap-1.5 shrink-0">
        <select
          aria-label="Repositório Ativo"
          value={selectedRepoId}
          onChange={handleRepoChange}
          className="h-6 max-w-[110px] truncate rounded-md border border-[#374151] bg-[#1F2937] px-1.5 text-[11px] font-medium text-[#F9FAFB] outline-none hover:border-[#A855F7]/60 focus:border-[#A855F7] cursor-pointer"
        >
          {repositories.map((repo) => (
            <option key={repo.id} value={repo.id}>
              {shortRepoName(repo.name)}
            </option>
          ))}
        </select>

        <button
          type="button"
          onClick={() => setSettingsOpen(true)}
          className="p-1.5 text-[#94A3B8] hover:text-white rounded-md hover:bg-[#1F2937] transition-colors cursor-pointer"
          title="Configurações do Cérebro"
        >
          <Settings className="h-3.5 w-3.5" />
        </button>

        <button
          type="button"
          onClick={handleExpandFullTab}
          className="p-1.5 text-[#94A3B8] hover:text-white rounded-md hover:bg-[#1F2937] transition-colors cursor-pointer"
          title="Expandir em aba cheia"
        >
          <Maximize2 className="h-3.5 w-3.5" />
        </button>
      </div>
    </header>
  )
}
