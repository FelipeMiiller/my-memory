// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"
import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { CortexTopBar } from "./cortex-topbar"
import { useViewerStore } from "@/store/viewer-store"

const navigateMock = vi.fn()
const useHealthMock = vi.fn()

vi.mock("@tanstack/react-router", () => ({
  useNavigate: () => navigateMock,
  useRouterState: ({ select }: { select: (s: { location: { pathname: string } }) => string }) =>
    select({ location: { pathname: "/notes" } }),
}))

vi.mock("@/lib/queries", () => ({
  useHealth: () => useHealthMock(),
}))

describe("CortexTopBar (switcher de repositório / escopo)", () => {
  beforeEach(() => {
    navigateMock.mockReset()
    useHealthMock.mockReset()
    useViewerStore.setState({
      activeRepoId: "repo_central",
      activeScope: "central",
      settingsOpen: false,
    })
  })

  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  it("exibe fallback Cérebro (Obsidian) vs Repositório Local e alterna store", () => {
    useHealthMock.mockReturnValue({
      isSuccess: false,
      isPending: false,
      data: undefined,
    })

    render(<CortexTopBar />)

    const select = screen.getByLabelText("Repositório Ativo") as HTMLSelectElement
    const options = Array.from(select.options).map((o) => ({
      value: o.value,
      label: o.textContent,
    }))

    expect(options).toEqual([
      { value: "repo_central", label: "Cérebro (Obsidian)" },
      { value: "default_repo", label: "Repositório Local" },
    ])
    expect(select.value).toBe("repo_central")

    fireEvent.change(select, { target: { value: "default_repo" } })
    expect(useViewerStore.getState().activeRepoId).toBe("default_repo")
    expect(useViewerStore.getState().activeScope).toBe("repo")

    fireEvent.change(select, { target: { value: "repo_central" } })
    expect(useViewerStore.getState().activeRepoId).toBe("repo_central")
    expect(useViewerStore.getState().activeScope).toBe("central")
  })

  it("usa repositórios retornados por /health e mantém escopo sincronizado", () => {
    useHealthMock.mockReturnValue({
      isSuccess: true,
      isPending: false,
      data: {
        status: "healthy",
        name: "my-memory",
        version: "1.4.0",
        protocol_version: "2024-11-05",
        uptime_seconds: 10,
        default_repo: "repo_abc123",
        tools_count: 26,
        active_sessions: 1,
        repositories: [
          {
            id: "repo_abc123",
            name: "Repositório Local (my-memory)",
            scope: "repo",
            is_default: true,
          },
          {
            id: "repo_central",
            name: "Cérebro (Obsidian)",
            scope: "central",
            is_default: false,
          },
        ],
      },
    })

    render(<CortexTopBar />)

    const select = screen.getByLabelText("Repositório Ativo") as HTMLSelectElement
    expect(Array.from(select.options).map((o) => o.textContent)).toEqual([
      "Cérebro (Obsidian)",
      "Repositório Local (my-memory)",
    ])

    fireEvent.change(select, { target: { value: "repo_abc123" } })
    expect(useViewerStore.getState().activeRepoId).toBe("repo_abc123")
    expect(useViewerStore.getState().activeScope).toBe("repo")
    expect(screen.getByText("MCP Online")).toBeTruthy()
  })

  it("exibe badge 'MCP Offline' quando useHealth falha (AC-02-01)", () => {
    useHealthMock.mockReturnValue({
      isSuccess: false,
      isPending: false,
      isError: true,
      error: new Error("Network error"),
      data: undefined,
    })

    render(<CortexTopBar />)

    expect(screen.getByText("MCP Offline")).toBeTruthy()
  })
})
