// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest"
import { cleanup, fireEvent, render, screen } from "@testing-library/react"
import { ImportConflictDialog } from "./import-conflict-dialog"

describe("ImportConflictDialog (T6 — AC-03-01, AC-03-04)", () => {
  afterEach(() => {
    cleanup()
  })

  it("não renderiza quando não há conflito", () => {
    const { container } = render(
      <ImportConflictDialog
        conflict={null}
        pending={0}
        onResolve={vi.fn()}
        onCancel={vi.fn()}
      />
    )
    expect(container.firstChild).toBeNull()
  })

  it("exibe as três escolhas de D-3 para o conflito exibido", () => {
    const onResolve = vi.fn()
    render(
      <ImportConflictDialog
        conflict={{ path: "notes/alvo.md", sourcePath: "alvo.md" }}
        pending={1}
        onResolve={onResolve}
        onCancel={vi.fn()}
      />
    )

    expect(screen.getByText("notes/alvo.md")).toBeTruthy()
    expect(screen.getByText("origem: alvo.md")).toBeTruthy()

    fireEvent.click(screen.getByRole("button", { name: "Sobrescrever" }))
    expect(onResolve).toHaveBeenCalledWith("overwrite")

    fireEvent.click(screen.getByRole("button", { name: "Renomear" }))
    expect(onResolve).toHaveBeenCalledWith("rename")

    fireEvent.click(screen.getByRole("button", { name: "Pular" }))
    expect(onResolve).toHaveBeenCalledWith("skip")
  })

  it("cancela a importação a pedido do usuário", () => {
    const onCancel = vi.fn()
    render(
      <ImportConflictDialog
        conflict={{ path: "notes/alvo.md" }}
        pending={1}
        onResolve={vi.fn()}
        onCancel={onCancel}
      />
    )
    fireEvent.click(screen.getByRole("button", { name: "Cancelar importação" }))
    expect(onCancel).toHaveBeenCalledTimes(1)
  })

  it("informa quantos conflitos ainda estão pendentes", () => {
    render(
      <ImportConflictDialog
        conflict={{ path: "notes/alvo.md" }}
        pending={3}
        onResolve={vi.fn()}
        onCancel={vi.fn()}
      />
    )
    expect(screen.getByText(/3 conflito\(s\) pendente\(s\)/)).toBeTruthy()
  })
})