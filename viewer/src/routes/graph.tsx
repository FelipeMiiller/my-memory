import { useState, useEffect, useMemo, lazy, Suspense } from "react"
import { createFileRoute, useNavigate } from "@tanstack/react-router"
import type { ErrorComponentProps } from "@tanstack/react-router"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { ToolPayload } from "@/components/tool-payload"

const GraphCanvas = lazy(() =>
  import("@/components/graph-canvas").then((m) => ({ default: m.GraphCanvas }))
)
import {
  DataTable,
  EmptyState,
  ErrorState,
  Loading,
  Panel,
  Stat,
} from "@/components/ui-kit"
import { formatPercent, formatScore } from "@/lib/format"
import { describeUnknownError } from "@/lib/errors"
import { useViewerStore } from "@/store/viewer-store"
import {
  useClusters,
  useDegreeHubs,
  useDrift,
  useInsights,
  usePagerankHubs,
  useVisualizeGraph,
} from "@/lib/queries"

const CODE_RELATIONS = new Set([
  "defines",
  "calls",
  "references_code",
  "imports",
  "inherits",
  "uses_type",
  "references",
])

export const Route = createFileRoute("/graph")({
  component: GraphRoute,
  errorComponent: GraphError,
})

export function GraphRoute() {
  const navigate = useNavigate()
  const [selectedNode, setSelectedNode] = useState<string | null>(null)
  const [hiddenTypes, setHiddenTypes] = useState<Record<string, boolean>>({})
  const { activeScope, setActiveScope } = useViewerStore()
  const degree = useDegreeHubs()
  const pagerank = usePagerankHubs()
  const clusters = useClusters()
  const insights = useInsights()
  const drift = useDrift()
  const graph = useVisualizeGraph()

  const { mutate: mutateGraph } = graph

  useEffect(() => {
    mutateGraph({ scope: activeScope })
  }, [activeScope, mutateGraph])

  function openNoteInEditor(nodeId: string) {
    void navigate({
      to: "/notes",
      search: { path: nodeId, anchor: "", block: "" },
    })
  }

  const rawNodes = useMemo(
    () => graph.data?.structured?.nodes ?? [],
    [graph.data?.structured?.nodes]
  )
  const rawEdges = useMemo(
    () => graph.data?.structured?.edges ?? [],
    [graph.data?.structured?.edges]
  )

  // Contadores de tipos de nós para filtro à esquerda
  const typeCounts = useMemo(() => {
    const counts = new Map<string, number>()
    for (const n of rawNodes) {
      const t = n.type || "note"
      counts.set(t, (counts.get(t) ?? 0) + 1)
    }
    return Array.from(counts.entries()).sort((a, b) => b[1] - a[1])
  }, [rawNodes])

  const filteredNodes = useMemo(
    () => rawNodes.filter((n) => !hiddenTypes[n.type || "note"]),
    [rawNodes, hiddenTypes]
  )

  const filteredEdges = useMemo(() => {
    const visibleIds = new Set(filteredNodes.map((n) => n.id))
    return rawEdges.filter((e) => visibleIds.has(e.source) && visibleIds.has(e.target))
  }, [rawEdges, filteredNodes])

  const activeNodeObj = useMemo(
    () => rawNodes.find((n) => n.id === selectedNode) ?? null,
    [rawNodes, selectedNode]
  )

  const backlinks = useMemo(() => {
    if (!selectedNode) return []
    return rawEdges.filter((e) => e.target === selectedNode)
  }, [rawEdges, selectedNode])

  const forwardLinks = useMemo(() => {
    if (!selectedNode) return []
    return rawEdges.filter((e) => e.source === selectedNode)
  }, [rawEdges, selectedNode])

  const codeGraphLinks = useMemo(() => {
    if (!selectedNode) return []
    return filteredEdges.filter(
      (e) =>
        CODE_RELATIONS.has((e.relation || "").toLowerCase()) &&
        (e.source === selectedNode || e.target === selectedNode)
    )
  }, [filteredEdges, selectedNode])

  const matchedNoteDrift = useMemo(() => {
    if (!activeNodeObj) return null
    return (
      drift.data?.structured?.drifted_notes?.find(
        (d) => d.note_id === activeNodeObj.id || d.path === activeNodeObj.id
      ) ?? null
    )
  }, [drift.data?.structured?.drifted_notes, activeNodeObj])

  const matchedUncoveredCode = useMemo(() => {
    if (!activeNodeObj) return null
    return (
      drift.data?.structured?.uncovered_code?.find(
        (c) => c.file_path === activeNodeObj.id
      ) ?? null
    )
  }, [drift.data?.structured?.uncovered_code, activeNodeObj])

  return (
    <div className="space-y-4">
      <Panel
        title="Grafo interativo (Triptych Inspector)"
        description="Filtros de nós, Canvas 2D com física de forças e inspetor de Backlinks / Forward Links."
        actions={
          <Button
            type="button"
            size="sm"
            disabled={graph.isPending}
            onClick={() => graph.mutate({ scope: activeScope })}
          >
            {graph.isPending ? "Carregando…" : "Recarregar grafo"}
          </Button>
        }
      >
        <div className="mb-3 flex flex-wrap items-center justify-between gap-2 border-b border-border/40 pb-3">
          <div className="flex flex-wrap items-center gap-1 rounded-lg bg-muted/60 p-1 text-xs">
            {(
              [
                { id: "central", label: "Cérebro (Obsidian)" },
                { id: "repo", label: "Repositório Local" },
                { id: "all", label: "Unificado" },
              ] as const
            ).map((s) => (
              <button
                key={s.id}
                type="button"
                onClick={() => setActiveScope(s.id)}
                className={`rounded-md px-2.5 py-1 font-medium transition-colors cursor-pointer ${
                  activeScope === s.id
                    ? "bg-background text-foreground shadow-xs font-semibold"
                    : "text-muted-foreground hover:text-foreground"
                }`}
              >
                {s.label}
              </button>
            ))}
          </div>
        </div>

        {graph.isPending && !graph.data ? (
          <Loading />
        ) : graph.isError ? (
          <ErrorState message={graph.error.message} />
        ) : graph.data ? (
          <ToolPayload result={graph.data}>
            {(result) => (
              <div className="space-y-3">
                <div className="grid grid-cols-2 gap-2 sm:grid-cols-6">
                  <Stat label="Escopo" value={result.scope ?? activeScope} />
                  <Stat
                    label="Repositório"
                    value={result.repository || (activeScope === "central" ? "repo_central" : "repo")}
                  />
                  <Stat label="Nós" value={filteredNodes.length} />
                  <Stat label="Arestas" value={filteredEdges.length} />
                  <Stat label="Hubs" value={result.hub_count} />
                  <Stat label="Densidade" value={formatScore(result.density)} />
                </div>

                {/* Layout Triptych responsivo: 1 coluna no Side Panel 380px, 3 colunas em tela cheia */}
                <div className="grid grid-cols-1 gap-3 lg:grid-cols-[13rem_1fr_17rem]">
                  {/* Coluna Esquerda: Filtros de Nós + Legenda */}
                  <div className="rounded-xl border border-border bg-card p-3 space-y-3 text-xs">
                    <div className="flex items-center gap-1.5 font-semibold text-foreground">
                      <span>Tipos de Nós</span>
                    </div>

                    {typeCounts.length === 0 ? (
                      <p className="text-muted-foreground text-[11px]">Nenhum tipo disponível.</p>
                    ) : (
                      <ul className="space-y-1">
                        {typeCounts.map(([type, count]) => {
                          const visible = !hiddenTypes[type]
                          return (
                            <li key={type}>
                              <label className="flex items-center justify-between gap-2 rounded px-1.5 py-1 hover:bg-accent cursor-pointer">
                                <span className="flex items-center gap-1.5 truncate">
                                  <input
                                    type="checkbox"
                                    checked={visible}
                                    onChange={() =>
                                      setHiddenTypes((prev) => ({
                                        ...prev,
                                        [type]: !prev[type],
                                      }))
                                    }
                                    className="accent-primary"
                                  />
                                  <span className="truncate">{type}</span>
                                </span>
                                <Badge variant="secondary" className="text-[10px] px-1.5 py-0">
                                  {count}
                                </Badge>
                              </label>
                            </li>
                          )
                        })}
                      </ul>
                    )}

                    <div className="pt-2 border-t border-border space-y-1.5">
                      <p className="font-semibold text-foreground">Legenda de Conexões</p>
                      <div className="space-y-1 text-[11px] text-muted-foreground">
                        <div className="flex items-center gap-2">
                          <span className="h-2 w-4 rounded-full bg-purple-500" />
                          <span>links_to (Wikilink)</span>
                        </div>
                        <div className="flex items-center gap-2">
                          <span className="h-2 w-4 rounded-full bg-emerald-500" />
                          <span>defines / calls (AST)</span>
                        </div>
                        <div className="flex items-center gap-2">
                          <span className="h-2 w-4 rounded-full bg-amber-500" />
                          <span>mentions / tag</span>
                        </div>
                      </div>
                    </div>
                  </div>

                  {/* Coluna Central: Canvas 2D */}
                  <div className="min-w-0">
                    <Suspense fallback={<Loading />}>
                      <GraphCanvas
                        nodes={filteredNodes}
                        edges={filteredEdges}
                        selectedNodeId={selectedNode}
                        onSelectNode={(node) => setSelectedNode(node.id)}
                        onOpenNote={openNoteInEditor}
                        height={460}
                      />
                    </Suspense>
                  </div>

                  {/* Coluna Direita: Triptych Inspector */}
                  <div className="rounded-xl border border-border bg-card p-3 space-y-3 text-xs">
                    <div className="font-semibold text-foreground border-b border-border pb-2">
                      Triptych Inspector
                    </div>

                    {!activeNodeObj ? (
                      <EmptyState message="Clique em um nó no grafo para inspecionar tags, Backlinks e Forward Links." />
                    ) : (
                      <div className="space-y-3">
                        <div>
                          <p className="font-semibold text-sm text-foreground break-words">
                            {activeNodeObj.title || activeNodeObj.id}
                          </p>
                          <p className="text-[11px] font-mono text-muted-foreground break-all mt-0.5">
                            {activeNodeObj.id}
                          </p>
                          <div className="mt-1.5 flex flex-wrap gap-1">
                            <Badge variant="outline" className="text-[10px]">
                              {activeNodeObj.type}
                            </Badge>
                            {activeNodeObj.tags?.map((t) => (
                              <Badge key={t} variant="secondary" className="text-[10px]">
                                #{t}
                              </Badge>
                            ))}
                          </div>
                        </div>

                        <Button
                          type="button"
                          size="sm"
                          className="w-full gap-1.5 text-xs"
                          onClick={() => openNoteInEditor(activeNodeObj.id)}
                        >
                          <span>Abrir Nota no Editor</span>
                        </Button>

                        <div className="space-y-1.5 pt-2 border-t border-border">
                          <p className="font-semibold text-foreground">
                            Backlinks ({backlinks.length})
                          </p>
                          {backlinks.length === 0 ? (
                            <p className="text-[11px] text-muted-foreground">Nenhum backlink.</p>
                          ) : (
                            <ul className="max-h-32 overflow-y-auto space-y-1">
                              {backlinks.map((e, i) => (
                                <li key={`${e.source}-${i}`}>
                                  <button
                                    type="button"
                                    onClick={() => setSelectedNode(e.source)}
                                    className="w-full text-left rounded px-2 py-1 text-[11px] font-mono hover:bg-accent truncate cursor-pointer"
                                  >
                                    {e.source}
                                  </button>
                                </li>
                              ))}
                            </ul>
                          )}
                        </div>

                        <div className="space-y-1.5 pt-2 border-t border-border">
                          <p className="font-semibold text-foreground">
                            Forward Links ({forwardLinks.length})
                          </p>
                          {forwardLinks.length === 0 ? (
                            <p className="text-[11px] text-muted-foreground">Nenhum forward link.</p>
                          ) : (
                            <ul className="max-h-32 overflow-y-auto space-y-1">
                              {forwardLinks.map((e, i) => (
                                <li key={`${e.target}-${i}`}>
                                  <button
                                    type="button"
                                    onClick={() => setSelectedNode(e.target)}
                                    className="w-full text-left rounded px-2 py-1 text-[11px] font-mono hover:bg-accent truncate cursor-pointer"
                                  >
                                    {e.target}
                                  </button>
                                </li>
                              ))}
                            </ul>
                          )}
                        </div>

                        <div className="space-y-1.5 pt-2 border-t border-border">
                          <p className="font-semibold text-foreground">Semantic Drift</p>
                          {drift.isPending ? (
                            <p className="text-[11px] text-muted-foreground">Analisando drift...</p>
                          ) : matchedNoteDrift ? (
                            <div className="rounded border border-amber-500/30 bg-amber-500/10 p-2 space-y-1 text-[11px]">
                              <div className="flex items-center justify-between gap-1">
                                <Badge variant="outline" className="text-[10px] border-amber-500/40 text-amber-300">
                                  {matchedNoteDrift.severity}
                                </Badge>
                                <span className="font-mono text-muted-foreground">
                                  {matchedNoteDrift.commits_behind} commits atrás
                                </span>
                              </div>
                              <p className="text-foreground">{matchedNoteDrift.reason}</p>
                            </div>
                          ) : matchedUncoveredCode ? (
                            <div className="rounded border border-amber-500/30 bg-amber-500/10 p-2 space-y-1 text-[11px]">
                              <Badge variant="outline" className="text-[10px]">
                                {matchedUncoveredCode.status}
                              </Badge>
                              <p className="text-foreground">{matchedUncoveredCode.suggested_action}</p>
                            </div>
                          ) : (
                            <p className="text-[11px] text-muted-foreground">
                              Sem drift detectado para este nó.
                            </p>
                          )}
                        </div>

                        <div className="space-y-1.5 pt-2 border-t border-border">
                          <div className="flex items-center justify-between gap-1">
                            <p className="font-semibold text-foreground">
                              Code Graph links ({codeGraphLinks.length})
                            </p>
                            <button
                              type="button"
                              onClick={() => void navigate({ to: "/code" })}
                              className="text-[10px] text-primary hover:underline cursor-pointer"
                            >
                              Code Graph ↗
                            </button>
                          </div>
                          {codeGraphLinks.length === 0 ? (
                            <p className="text-[11px] text-muted-foreground">
                              Nenhum vínculo AST para este nó.
                            </p>
                          ) : (
                            <ul className="max-h-28 overflow-y-auto space-y-1">
                              {codeGraphLinks.map((e, i) => {
                                const peer = e.source === activeNodeObj.id ? e.target : e.source
                                return (
                                  <li key={`${peer}-${e.relation}-${i}`}>
                                    <button
                                      type="button"
                                      onClick={() => setSelectedNode(peer)}
                                      className="w-full flex items-center justify-between gap-1.5 rounded px-2 py-1 text-[11px] font-mono hover:bg-accent cursor-pointer"
                                    >
                                      <span className="truncate">{peer}</span>
                                      <Badge variant="outline" className="text-[9px] px-1 py-0 shrink-0">
                                        {e.relation}
                                      </Badge>
                                    </button>
                                  </li>
                                )
                              })}
                            </ul>
                          )}
                        </div>
                      </div>
                    )}
                  </div>
                </div>
              </div>
            )}
          </ToolPayload>
        ) : (
          <div className="py-8 text-center">
            <Button type="button" onClick={() => graph.mutate({ scope: activeScope })}>
              Carregar Grafo Interativo
            </Button>
          </div>
        )}
      </Panel>

      <Panel
        title="Nós centrais — grau"
        description="memory_get_hubs (algorithm=degree): os hubs por grau total."
      >
        {degree.isPending ? (
          <Loading />
        ) : degree.isError ? (
          <ErrorState message={degree.error.message} />
        ) : (
          <ToolPayload result={degree.data}>
            {(hubs) =>
              hubs.length === 0 ? (
                <EmptyState message="Nenhum nó central encontrado no grafo." />
              ) : (
                <DataTable
                  headers={["#", "Nó", "Entrada", "Saída", "Grau total"]}
                  rows={hubs.map((hub, index) => [
                    String(index + 1),
                    hub.name || hub.id,
                    String(hub.in_degree),
                    String(hub.out_degree),
                    String(hub.total_degree),
                  ])}
                />
              )
            }
          </ToolPayload>
        )}
      </Panel>

      <Panel
        title="Nós centrais — PageRank"
        description="memory_get_hubs (algorithm=pagerank): a autoridade de cada nó."
      >
        {pagerank.isPending ? (
          <Loading />
        ) : pagerank.isError ? (
          <ErrorState message={pagerank.error.message} />
        ) : (
          <ToolPayload result={pagerank.data}>
            {(nodes) =>
              nodes.length === 0 ? (
                <EmptyState message="Nenhum PageRank calculado." />
              ) : (
                <DataTable
                  headers={["Rank", "Nó", "Score", "Entrada", "Saída"]}
                  rows={nodes.map((node) => [
                    String(node.rank),
                    node.name || node.id,
                    formatScore(node.score, 6),
                    String(node.in_degree),
                    String(node.out_degree),
                  ])}
                />
              )
            }
          </ToolPayload>
        )}
      </Panel>

      <Panel
        title="Comunidades"
        description="memory_get_clusters: label propagation e modularidade Newman-Girvan."
      >
        {clusters.isPending ? (
          <Loading />
        ) : clusters.isError ? (
          <ErrorState message={clusters.error.message} />
        ) : (
          <ToolPayload result={clusters.data}>
            {(result) => (
              <div className="space-y-3">
                <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
                  <Stat label="Modularidade (Q)" value={formatScore(result.modularity)} />
                  <Stat label="Nós" value={result.total_nodes ?? "—"} />
                  <Stat label="Arestas" value={result.total_edges ?? "—"} />
                  <Stat label="Comunidades" value={result.communities.length} />
                </div>
                {result.communities.length === 0 ? (
                  <EmptyState message="Nenhuma comunidade com o tamanho mínimo solicitado." />
                ) : (
                  <DataTable
                    headers={["ID", "Líder", "Tamanho", "Tipo dominante", "Membros"]}
                    rows={result.communities.map((community) => [
                      String(community.id),
                      community.lead_node,
                      String(community.size),
                      community.dominant_type ?? "—",
                      community.members.slice(0, 8).join(", ") +
                        (community.members.length > 8
                          ? ` +${community.members.length - 8}`
                          : ""),
                    ])}
                  />
                )}
              </div>
            )}
          </ToolPayload>
        )}
      </Panel>

      <Panel
        title="Conexões latentes"
        description="memory_get_insights: pares counterintuitive ligados por similaridade, sem link direto."
      >
        {insights.isPending ? (
          <Loading />
        ) : insights.isError ? (
          <ErrorState message={insights.error.message} />
        ) : (
          <ToolPayload result={insights.data}>
            {(connections) =>
              connections.length === 0 ? (
                <EmptyState message="Nenhuma conexão inesperada encontrada." />
              ) : (
                <DataTable
                  headers={["Origem", "Destino", "Similaridade", "Por quê"]}
                  rows={connections.map((connection) => [
                    connection.source_name || connection.source_id,
                    connection.target_name || connection.target_id,
                    formatPercent(connection.similarity),
                    connection.reason,
                  ])}
                />
              )
            }
          </ToolPayload>
        )}
      </Panel>
    </div>
  )
}

function GraphError({ error }: ErrorComponentProps) {
  return (
    <ErrorState
      title="Erro na rota do Grafo"
      message={describeUnknownError(error)}
    />
  )
}
