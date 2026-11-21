import { useState, useEffect } from "react"
import { createFileRoute } from "@tanstack/react-router"
import type { ErrorComponentProps } from "@tanstack/react-router"
import { Button } from "@/components/ui/button"
import { ToolPayload } from "@/components/tool-payload"
import { GraphCanvas } from "@/components/graph-canvas"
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
  useInsights,
  usePagerankHubs,
  useVisualizeGraph,
} from "@/lib/queries"

/**
 * Grafo: visualização interativa em Canvas 2D, nós centrais, comunidades e conexões latentes.
 *
 * Centralização na SPA React (ADR-068): a visualização interativa do grafo com física
 * de forças, pan, zoom, hover tooltip e destaque de nós é renderizada nativamente pelo
 * componente <GraphCanvas />, consumindo `memory_visualize_graph`.
 */
export const Route = createFileRoute("/graph")({
  component: GraphRoute,
  errorComponent: GraphError,
})

function GraphRoute() {
  const [selectedNode, setSelectedNode] = useState<string | null>(null)
  const { activeScope, setActiveScope } = useViewerStore()
  const degree = useDegreeHubs()
  const pagerank = usePagerankHubs()
  const clusters = useClusters()
  const insights = useInsights()
  const graph = useVisualizeGraph()

  const { mutate: mutateGraph } = graph

  // Carrega automaticamente os dados do grafo ao montar ou trocar de escopo
  useEffect(() => {
    mutateGraph({ scope: activeScope })
  }, [activeScope, mutateGraph])

  return (
    <div className="space-y-4">
      <Panel
        title="Grafo interativo"
        description="Visualização em Canvas 2D nativo com física de forças, busca e separação entre Cofre Central e Código (ADR-068)."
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
        <div className="mb-3 flex flex-wrap items-center justify-between gap-3 border-b border-border/40 pb-3">
          <div className="flex items-center gap-1.5 rounded-lg bg-muted/60 p-1 text-xs">
            <button
              type="button"
              onClick={() => setActiveScope("central")}
              className={`rounded-md px-3 py-1 font-medium transition-colors cursor-pointer ${
                activeScope === "central"
                  ? "bg-background text-foreground shadow-xs font-semibold"
                  : "text-muted-foreground hover:text-foreground"
              }`}
            >
              Cofre Central (Obsidian)
            </button>
            <button
              type="button"
              onClick={() => setActiveScope("repo")}
              className={`rounded-md px-3 py-1 font-medium transition-colors cursor-pointer ${
                activeScope === "repo"
                  ? "bg-background text-foreground shadow-xs font-semibold"
                  : "text-muted-foreground hover:text-foreground"
              }`}
            >
              Repositório (Código / AST Graphify)
            </button>
            <button
              type="button"
              onClick={() => setActiveScope("all")}
              className={`rounded-md px-3 py-1 font-medium transition-colors cursor-pointer ${
                activeScope === "all"
                  ? "bg-background text-foreground shadow-xs font-semibold"
                  : "text-muted-foreground hover:text-foreground"
              }`}
            >
              Unificado
            </button>
          </div>
          <p className="text-xs text-muted-foreground">
            {activeScope === "central"
              ? "Obsidian Knowledge Vault: notas conceituais, ADRs, especificações, wikilinks e tags."
              : activeScope === "repo"
                ? "Grafo de Código (Graphify & ai-memory): AST, funções, tipos, imports e chamadas com poda de escala."
                : "Grafo completo com unificação de conceitos de negócio e código-fonte."}
          </p>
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
                  <Stat label="Repositório" value={result.repository || (activeScope === "central" ? "repo_central" : "repositório")} />
                  <Stat label="Nós" value={result.total_nodes} />
                  <Stat label="Arestas" value={result.total_edges} />
                  <Stat label="Hubs" value={result.hub_count} />
                  <Stat label="Densidade" value={formatScore(result.density)} />
                </div>
                <GraphCanvas
                  nodes={result.nodes ?? []}
                  edges={result.edges ?? []}
                  selectedNodeId={selectedNode}
                  onSelectNode={(node) => setSelectedNode(node.id)}
                  height={560}
                />
              </div>
            )}
          </ToolPayload>
        ) : (
          <div className="py-8 text-center">
            <Button
              type="button"
              onClick={() => graph.mutate({ scope: activeScope })}
            >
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
                  <Stat
                    label="Modularidade (Q)"
                    value={formatScore(result.modularity)}
                  />
                  <Stat label="Nós" value={result.total_nodes ?? "—"} />
                  <Stat label="Arestas" value={result.total_edges ?? "—"} />
                  <Stat label="Comunidades" value={result.communities.length} />
                </div>
                {result.communities.length === 0 ? (
                  <EmptyState message="Nenhuma comunidade com o tamanho mínimo solicitado." />
                ) : (
                  <DataTable
                    headers={[
                      "ID",
                      "Líder",
                      "Tamanho",
                      "Tipo dominante",
                      "Membros",
                    ]}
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
