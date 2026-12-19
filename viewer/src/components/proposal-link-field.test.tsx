// @vitest-environment jsdom
import { beforeEach, describe, expect, it, vi } from "vitest"
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { ProposalLinkField } from "./proposal-link-field"

const useWikilinksMock = vi.fn()

vi.mock("@/lib/cortex-client", () => ({
  useWikilinks: (...args: unknown[]) => useWikilinksMock(...args),
}))

interface Suggestion {
  path: string
  title: string
  label: string
}

describe("ProposalLinkField (vínculo a documento — ADR-075 D-2)", () => {
  let suggestions: Suggestion[]

  beforeEach(() => {
    cleanup()
    suggestions = []
    useWikilinksMock.mockReset()
    useWikilinksMock.mockImplementation(() => ({ data: suggestions }))
  })

  it("consulta o repositório onde a anotação será gravada (repo_central)", async () => {
    // A anotação é SEMPRE gravada em `repo_central` (ADR-069). Sem informar o
    // repositório, o backend usaria o repositório padrão (o de código) e o
    // usuário escolheria um documento que não existe onde a nota vai parar —
    // a aresta nasceria órfã.
    render(<ProposalLinkField onChange={vi.fn()} />)

    const input = screen.getByPlaceholderText("Buscar por título…")
    fireEvent.change(input, { target: { value: "arquitetura" } })

    await waitFor(() => {
      expect(useWikilinksMock).toHaveBeenCalled()
    })
    // A última chamada é a que reflete o texto digitado.
    const calls = useWikilinksMock.mock.calls
    const [query, repository, enabled] = calls[calls.length - 1]
    expect(query).toBe("arquitetura")
    expect(repository).toBe("repo_central")
    expect(enabled).toBe(true)
  })

  it("não oferece títulos que não formam um wikilink válido", async () => {
    // O parser Go usa `#` como âncora e `|` como alias: um título com esses
    // caracteres TRUNCA o destino em `[[rel:links_to:<título>]]` e a aresta
    // nasceria quebrada.
    suggestions = [
      { path: "docs/ok.md", title: "Documento Válido", label: "Documento Válido" },
      { path: "docs/hash.md", title: "Notas sobre C#", label: "Notas sobre C#" },
      { path: "docs/pipe.md", title: "A | B", label: "A | B" },
    ]

    render(<ProposalLinkField onChange={vi.fn()} />)

    const input = screen.getByPlaceholderText("Buscar por título…")
    fireEvent.change(input, { target: { value: "doc" } })
    fireEvent.focus(input)

    await waitFor(() => {
      expect(screen.getByText("Documento Válido")).toBeTruthy()
    })
    expect(screen.queryByText("Notas sobre C#")).toBeNull()
    expect(screen.queryByText("A | B")).toBeNull()
  })

  it("devolve o título escolhido e permite remover o vínculo", async () => {
    const onChange = vi.fn()
    suggestions = [
      { path: "docs/ok.md", title: "Documento Válido", label: "Documento Válido" },
    ]

    render(<ProposalLinkField onChange={onChange} />)

    const input = screen.getByPlaceholderText("Buscar por título…")
    fireEvent.change(input, { target: { value: "doc" } })
    fireEvent.focus(input)

    const option = await screen.findByText("Documento Válido")
    fireEvent.mouseDown(option)
    fireEvent.click(option)

    expect(onChange).toHaveBeenCalledWith("Documento Válido")

    // Com o vínculo escolhido, o campo vira um chip e o X o remove.
    cleanup()
    const onClear = vi.fn()
    render(<ProposalLinkField value="Documento Válido" onChange={onClear} />)
    expect(screen.getByText("[[Documento Válido]]")).toBeTruthy()
    fireEvent.click(screen.getByTitle("Remover vínculo"))
    expect(onClear).toHaveBeenCalledWith(undefined)
  })
})
