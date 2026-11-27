// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { GraphRoute } from "./graph"
import { useViewerStore } from "@/store/viewer-store"

const navigateMock = vi.fn()
const mutateGraphMock = vi.fn()

vi.mock("@tanstack/react-router", () => ({
  createFileRoute: () => (opts: Record<string, unknown>) => opts,
  useNavigate: () => navigateMock,
}))

vi.mock("@/components/graph-canvas", () => ({
  GraphCanvas: ({
    nodes,
    onSelectNode,
  }: {
    nodes: Array<{ id: string; title: string; type: string }>
    onSelectNode?: (n: { id: string; title: string; type: string }) => void
  }) => (
    <div data-testid="mock-graph-canvas">
      {nodes.map((n) => (
        <button key={n.id} type="button" onClick={() => onSelectNode?.(n)}>
          Selecionar {n.id}
        </button>
      ))}
    </div>
  ),
}))

vi.mock("@/lib/queries", () => ({
  useVisualizeGraph: () => ({
    isPending: false,
    isError: false,
    mutate: mutateGraphMock,
    data: {
      text: "",
      hasStructured: true,
      validationError: null,
      structured: {
        scope: "central",
        repository: "repo_central",
        total_nodes: 3,
        total_edges: 3,
        hub_count: 1,
        density: 0.5,
        nodes: [
          {
            id: "docs/adr/001.md",
            title: "ADR-001 SQLite",
            type: "decision",
            tags: ["sqlite", "adr"],
          },
          { id: "notes/hub.md", title: "Hub Note", type: "note" },
          { id: "internal/db/sqlite.go", title: "OpenDB", type: "symbol" },
        ],
        edges: [
          { source: "notes/hub.md", target: "docs/adr/001.md", relation: "links_to" },
          { source: "docs/adr/001.md", target: "notes/hub.md", relation: "supports" },
          {
            source: "docs/adr/001.md",
            target: "internal/db/sqlite.go",
            relation: "defines",
          },
        ],
      },
    },
  }),
  useDrift: () => ({
    isPending: false,
    isError: false,
    data: {
      text: "",
      hasStructured: true,
      validationError: null,
      structured: {
        range: "HEAD~3..HEAD",
        total_commits: 3,
        total_changed_files: 2,
        drifted_notes: [
          {
            note_id: "docs/adr/001.md",
            title: "ADR-001 SQLite",
            path: "docs/adr/001.md",
            drift_score: 75,
            severity: "HIGH",
            commits_behind: 4,
            lines_changed: 30,
            affected_files: ["internal/db/sqlite.go"],
            reason: "Schema SQLite atualizado sem atualizar ADR-001",
            pagerank: 0.2,
          },
        ],
        uncovered_code: [],
        overall_score: 80,
        critical_count: 0,
        high_count: 1,
        medium_count: 0,
        low_count: 0,
      },
    },
  }),
  useDegreeHubs: () => ({ isPending: false, isError: false, data: { text: "", structured: [], hasStructured: true, validationError: null } }),
  usePagerankHubs: () => ({ isPending: false, isError: false, data: { text: "", structured: [], hasStructured: true, validationError: null } }),
  useClusters: () => ({ isPending: false, isError: false, data: { text: "", structured: { communities: [], modularity: 0 }, hasStructured: true, validationError: null } }),
  useInsights: () => ({ isPending: false, isError: false, data: { text: "", structured: [], hasStructured: true, validationError: null } }),
}))

describe("GraphRoute (Triptych Inspector com Drift Semântico & Code Graph links)", () => {
  beforeEach(() => {
    navigateMock.mockReset()
    mutateGraphMock.mockReset()
    useViewerStore.setState({ activeScope: "central", activeRepoId: "repo_central" })
  })

  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  it("exibe Tags, Backlinks, Forward Links, Semantic Drift, Code Graph links e abre editor", async () => {
    render(<GraphRoute />)

    const selectBtn = await screen.findByRole("button", {
      name: "Selecionar docs/adr/001.md",
    })
    fireEvent.click(selectBtn)

    expect(screen.getByText("#sqlite")).toBeTruthy()
    expect(screen.getByText("#adr")).toBeTruthy()
    expect(screen.getByText("Backlinks (1)")).toBeTruthy()
    expect(screen.getByText("Forward Links (2)")).toBeTruthy()

    expect(screen.getByText("Semantic Drift")).toBeTruthy()
    expect(screen.getByText("HIGH")).toBeTruthy()
    expect(
      screen.getByText("Schema SQLite atualizado sem atualizar ADR-001")
    ).toBeTruthy()

    expect(screen.getByText("Code Graph links (1)")).toBeTruthy()
    expect(screen.getByText("defines")).toBeTruthy()

    fireEvent.click(screen.getByRole("button", { name: /Code Graph ↗/i }))
    expect(navigateMock).toHaveBeenCalledWith({ to: "/code" })

    fireEvent.click(screen.getByRole("button", { name: /Abrir Nota no Editor/i }))
    expect(navigateMock).toHaveBeenCalledWith({
      to: "/notes",
      search: { path: "docs/adr/001.md", anchor: "", block: "" },
    })
  })
})
