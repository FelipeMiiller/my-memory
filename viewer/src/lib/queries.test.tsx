// @vitest-environment jsdom
import { beforeEach, describe, expect, it, vi } from "vitest"
import { renderHook, waitFor } from "@testing-library/react"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import * as React from "react"
import { useWriteNote } from "./queries"

const callToolMock = vi.fn()

vi.mock("./mcp-client", () => ({
  callTool: (...args: unknown[]) => callToolMock(...args),
}))

function wrapper({ children }: { children: React.ReactNode }) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>
}

describe("useWriteNote (vínculo opcional a documento — ADR-075 D-2)", () => {
  beforeEach(() => {
    callToolMock.mockReset()
    callToolMock.mockResolvedValue({ text: "ok", structured: null })
  })

  it("omite `relations` quando a anotação não tem vínculo", async () => {
    const { result } = renderHook(() => useWriteNote(), { wrapper })

    await result.current.mutateAsync({
      path: "notes/capturas/2026-12-04-avulsa.md",
      title: "Anotação avulsa",
      content: "---\ntitle: \"Anotação avulsa\"\n---\n\ntexto",
      tags: ["captura"],
      noteType: "memory",
      overwrite: true,
      repository: "repo_central",
    })

    await waitFor(() => {
      expect(callToolMock).toHaveBeenCalledTimes(1)
    })
    const [toolName, args] = callToolMock.mock.calls[0]
    expect(toolName).toBe("memory_write_note")
    expect(args).not.toHaveProperty("relations")
  })

  it("envia `relations` tipada quando a anotação é vinculada a um documento", async () => {
    const { result } = renderHook(() => useWriteNote(), { wrapper })

    await result.current.mutateAsync({
      path: "notes/capturas/2026-12-04-vinculada.md",
      title: "Anotação vinculada",
      content: "---\ntitle: \"Anotação vinculada\"\n---\n\ntexto",
      tags: ["captura"],
      noteType: "memory",
      relations: [{ target: "ADR-074", relation: "links_to" }],
      overwrite: true,
      repository: "repo_central",
    })

    await waitFor(() => {
      expect(callToolMock).toHaveBeenCalledTimes(1)
    })
    const [, args] = callToolMock.mock.calls[0]
    expect(args.relations).toEqual([{ target: "ADR-074", relation: "links_to" }])
  })

  it("usa a relação padrão `links_to` quando o vínculo não declara o tipo", async () => {
    const { result } = renderHook(() => useWriteNote(), { wrapper })

    await result.current.mutateAsync({
      path: "notes/capturas/2026-12-04-padrao.md",
      content: "texto",
      relations: [{ target: "ADR-075" }],
    })

    await waitFor(() => {
      expect(callToolMock).toHaveBeenCalledTimes(1)
    })
    const [, args] = callToolMock.mock.calls[0]
    expect(args.relations).toEqual([{ target: "ADR-075", relation: "links_to" }])
  })
})
