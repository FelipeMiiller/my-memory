// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest"
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react"
import { FileDropzone, FilePicker, readDroppedFiles } from "./file-dropzone"

interface FakeEntry {
  isFile: boolean
  isDirectory: boolean
  name: string
  fullPath: string
  file?: (cb: (file: File) => void, err: (e: unknown) => void) => void
  createReader?: () => {
    readEntries: (
      cb: (entries: FakeEntry[]) => void,
      err: (e: unknown) => void
    ) => void
  }
}

/** Cria um `File` com conteúdo textual. */
function makeFile(name: string, content: string): File {
  return new File([content], name, { type: "text/plain" })
}

/** Cria uma entrada de arquivo falsa. */
function fileEntry(name: string, content: string, fullPath?: string): FakeEntry {
  const file = makeFile(name, content)
  return {
    isFile: true,
    isDirectory: false,
    name,
    fullPath: fullPath ?? `/raiz/${name}`,
    file: (cb) => cb(file),
  }
}

/** Cria uma entrada de diretório falsa com as entradas filhas. */
function dirEntry(name: string, children: FakeEntry[], fullPath?: string): FakeEntry {
  return {
    isFile: false,
    isDirectory: true,
    name,
    fullPath: fullPath ?? `/raiz/${name}`,
    createReader: () => {
      let done = false
      return {
        readEntries: (cb) => {
          if (done) {
            cb([])
            return
          }
          done = true
          cb(children)
        },
      }
    },
  }
}
/** Monta um `DataTransfer` falso com entradas do sistema de arquivos. */
function makeDataTransfer(entries: FakeEntry[]): DataTransfer {
  const items = entries.map((entry) => ({
    kind: "file",
    webkitGetAsEntry: () => entry,
  })) as unknown as DataTransferItem[]
  return {
    items,
    files: [],
  } as unknown as DataTransfer
}

describe("readDroppedFiles (T5 — AC-02-01..04)", () => {
  it("lê arquivos soltos preservando o nome como caminho relativo", async () => {
    const dataTransfer = makeDataTransfer([
      fileEntry("nota.md", "# Nota"),
      fileEntry("outro.txt", "texto"),
    ])
    const result = await readDroppedFiles(dataTransfer)
    expect(result.candidates.map((c) => c.relativePath)).toEqual([
      "nota.md",
      "outro.txt",
    ])
    expect(result.candidates[0].content).toBe("# Nota")
    expect(result.ignored).toBe(0)
    expect(result.rejected).toEqual([])
  })

  it("recria a árvore de diretórios com a hierarquia relativa", async () => {
    const dataTransfer = makeDataTransfer([
      dirEntry("pasta", [
        fileEntry("a.md", "# A", "/raiz/pasta/a.md"),
        dirEntry("sub", [fileEntry("b.md", "# B", "/raiz/pasta/sub/b.md")], "/raiz/pasta/sub"),
      ]),
    ])
    const result = await readDroppedFiles(dataTransfer)
    expect(result.candidates.map((c) => c.relativePath)).toEqual([
      "pasta/a.md",
      "pasta/sub/b.md",
    ])
  })
  it("ignora silenciosamente formato não suportado dentro de diretório e conta", async () => {
    const dataTransfer = makeDataTransfer([
      dirEntry("pasta", [
        fileEntry("a.md", "# A", "/raiz/pasta/a.md"),
        fileEntry("foto.png", "bin", "/raiz/pasta/foto.png"),
      ]),
    ])
    const result = await readDroppedFiles(dataTransfer)
    expect(result.candidates.map((c) => c.relativePath)).toEqual(["pasta/a.md"])
    expect(result.ignored).toBe(1)
    expect(result.rejected).toEqual([])
  })

  it("rejeita com mensagem explícita o arquivo solto de formato não suportado", async () => {
    const dataTransfer = makeDataTransfer([fileEntry("foto.png", "bin")])
    const result = await readDroppedFiles(dataTransfer)
    expect(result.candidates).toEqual([])
    expect(result.rejected).toEqual(["foto.png"])
    expect(result.ignored).toBe(0)
  })

  it("interrompe a descida diante de ciclo de link simbólico", async () => {
    // O diretório "loop" referencia a si mesmo pelo mesmo fullPath.
    const loop: FakeEntry = {
      isFile: false,
      isDirectory: true,
      name: "loop",
      fullPath: "/raiz/loop",
      createReader: () => {
        let done = false
        return {
          readEntries: (cb) => {
            if (done) {
              cb([])
              return
            }
            done = true
            cb([fileEntry("a.md", "# A", "/raiz/loop/a.md"), loop])
          },
        }
      },
    }
    const dataTransfer = makeDataTransfer([loop])
    const result = await readDroppedFiles(dataTransfer)
    // O ciclo não pode gerar laço infinito: a descida para no segundo
    // encountered do mesmo fullPath.
    expect(result.candidates.length).toBeLessThanOrEqual(1)
    expect(result.candidates.map((c) => c.relativePath)).toEqual(["loop/a.md"])
  })

  it("usa o fallback de dataTransfer.files quando não há webkitGetAsEntry", async () => {
    const file = makeFile("solto.md", "# Solto")
    const dataTransfer = {
      items: [],
      files: [file],
    } as unknown as DataTransfer
    const result = await readDroppedFiles(dataTransfer)
    expect(result.candidates).toEqual([
      { relativePath: "solto.md", content: "# Solto" },
    ])
  })

  /**
   * Regressão do bug real observado na auditoria black-box: o browser
   * expõe `webkitGetAsEntry` mas devolve `null` para o item. O código
   * antigo descartava o item em silêncio — o drop não importava nada e
   * nenhuma mensagem aparecia.
   *
   * O caso que expõe o bug é o `dataTransfer.files` **vazio**: o item
   * carrega o arquivo, mas a lista de arquivos não o reflete. Com a lista
   * preenchida, o fallback final mascararia a falha.
   */
  it("não descarta o arquivo quando webkitGetAsEntry existe mas devolve null", async () => {
    const file = makeFile("nota.md", "# Nota")
    const dataTransfer = {
      items: [
        {
          kind: "file",
          webkitGetAsEntry: () => null,
          getAsFile: () => file,
        },
      ],
      files: [],
    } as unknown as DataTransfer
    const result = await readDroppedFiles(dataTransfer)
    expect(result.candidates).toEqual([
      { relativePath: "nota.md", content: "# Nota" },
    ])
    expect(result.rejected).toEqual([])
  })

  it("rejeita com mensagem explícita o arquivo de formato não suportado quando a entrada devolve null", async () => {
    const file = makeFile("arquivo.exe", "bin")
    const dataTransfer = {
      items: [
        {
          kind: "file",
          webkitGetAsEntry: () => null,
          getAsFile: () => file,
        },
      ],
      files: [],
    } as unknown as DataTransfer
    const result = await readDroppedFiles(dataTransfer)
    expect(result.candidates).toEqual([])
    expect(result.rejected).toEqual(["arquivo.exe"])
  })

  it("não duplica o arquivo quando a entrada do sistema de arquivos é consumida", async () => {
    // O browser entrega o MESMO objeto `File` em `dataTransfer.files` e
    // dentro da entrada do sistema de arquivos. Ler os dois duplicaria a
    // nota na importação.
    const file = makeFile("nota.md", "# Nota")
    const entry: FakeEntry = {
      isFile: true,
      isDirectory: false,
      name: "nota.md",
      fullPath: "/raiz/nota.md",
      file: (cb) => cb(file),
    }
    const dataTransfer = {
      items: [
        {
          kind: "file",
          webkitGetAsEntry: () => entry,
          getAsFile: () => file,
        },
      ],
      files: [file],
    } as unknown as DataTransfer
    const result = await readDroppedFiles(dataTransfer)
    expect(result.candidates).toHaveLength(1)
  })
})

describe("readFileList e FilePicker (T5 — alternativa acessível ao drop)", () => {
  afterEach(() => {
    cleanup()
  })

  it("importa os arquivos selecionados pelo picker", async () => {
    const onImport = vi.fn()
    render(<FilePicker onImport={onImport} onError={vi.fn()} />)
    const input = screen.getByTestId("file-picker-input") as HTMLInputElement

    const file = makeFile("selecionado.md", "# Selecionado")
    await fireEvent.change(input, { target: { files: [file] } })

    await waitFor(() => {
      expect(onImport).toHaveBeenCalledTimes(1)
    })
    expect(onImport.mock.calls[0][0].candidates).toEqual([
      { relativePath: "selecionado.md", content: "# Selecionado" },
    ])
  })

  it("preserva a árvore relativa ao selecionar uma pasta", async () => {
    const onImport = vi.fn()
    render(
      <FilePicker onImport={onImport} onError={vi.fn()} label="Selecionar pasta" directory />
    )
    const input = screen.getByTestId("file-picker-input") as HTMLInputElement

    const file = makeFile("b.md", "# B")
    Object.defineProperty(file, "webkitRelativePath", {
      value: "pasta/sub/b.md",
    })
    await fireEvent.change(input, { target: { files: [file] } })

    await waitFor(() => {
      expect(onImport).toHaveBeenCalledTimes(1)
    })
    expect(onImport.mock.calls[0][0].candidates[0].relativePath).toBe(
      "pasta/sub/b.md"
    )
  })

  it("ignora formato não suportado dentro de uma pasta selecionada", async () => {
    const onImport = vi.fn()
    render(<FilePicker onImport={onImport} onError={vi.fn()} directory />)
    const input = screen.getByTestId("file-picker-input") as HTMLInputElement

    const file = makeFile("foto.png", "bin")
    Object.defineProperty(file, "webkitRelativePath", {
      value: "pasta/foto.png",
    })
    await fireEvent.change(input, { target: { files: [file] } })

    await waitFor(() => {
      expect(onImport).toHaveBeenCalledTimes(1)
    })
    expect(onImport.mock.calls[0][0].ignored).toBe(1)
    expect(onImport.mock.calls[0][0].candidates).toEqual([])
  })

  it("rejeita com mensagem explícita o arquivo solto de formato não suportado", async () => {
    const onError = vi.fn()
    const onImport = vi.fn()
    render(<FilePicker onImport={onImport} onError={onError} />)
    const input = screen.getByTestId("file-picker-input") as HTMLInputElement

    await fireEvent.change(input, { target: { files: [makeFile("x.exe", "bin")] } })

    await waitFor(() => {
      expect(onError).toHaveBeenCalledTimes(1)
    })
    expect(onError.mock.calls[0][0]).toMatch(/Extensão não suportada/)
    expect(onImport).not.toHaveBeenCalled()
  })

  it("expõe o botão do picker com rótulo acessível", () => {
    render(<FilePicker onImport={vi.fn()} onError={vi.fn()} label="Selecionar pasta" />)
    const button = screen.getByTestId("file-picker-button")
    expect(button.getAttribute("aria-label")).toBe("Selecionar pasta")
    expect(button.textContent).toContain("Selecionar pasta")
  })
})

describe("FileDropzone (T5 — AC-01-01, AC-01-02, AC-01-04)", () => {
  afterEach(() => {
    cleanup()
  })

  it("realça a área enquanto o ponteiro está sobre ela", () => {
    render(<FileDropzone onImport={vi.fn()} onError={vi.fn()} />)
    const zone = screen.getByTestId("file-dropzone")
    expect(zone.getAttribute("data-drag-active")).toBe("false")

    fireEvent.dragEnter(zone)
    expect(zone.getAttribute("data-drag-active")).toBe("true")
    expect(zone.className).toContain("border-primary")

    fireEvent.dragLeave(zone)
    expect(zone.getAttribute("data-drag-active")).toBe("false")
  })

  it("entrega os candidatos ao soltar arquivos válidos", async () => {
    const onImport = vi.fn()
    render(<FileDropzone onImport={onImport} onError={vi.fn()} />)
    const zone = screen.getByTestId("file-dropzone")

    fireEvent.drop(zone, {
      dataTransfer: makeDataTransfer([fileEntry("nota.md", "# Nota")]),
    })

    await waitFor(() => {
      expect(onImport).toHaveBeenCalledTimes(1)
    })
    const result = onImport.mock.calls[0][0]
    expect(result.candidates[0].relativePath).toBe("nota.md")
    expect(result.ignored).toBe(0)
  })

  it("rejeita com mensagem explícita o drop solto de formato não suportado", async () => {
    const onError = vi.fn()
    const onImport = vi.fn()
    render(<FileDropzone onImport={onImport} onError={onError} />)
    const zone = screen.getByTestId("file-dropzone")

    fireEvent.drop(zone, {
      dataTransfer: {
        items: [],
        files: [makeFile("foto.png", "bin")],
      } as unknown as DataTransfer,
    })

    await waitFor(() => {
      expect(onError).toHaveBeenCalledTimes(1)
    })
    expect(onError.mock.calls[0][0]).toMatch(/Extensão não suportada/)
    expect(onError.mock.calls[0][0]).toContain(".md")
    expect(onImport).not.toHaveBeenCalled()
  })

  it("não importa quando está desabilitado", () => {
    const onImport = vi.fn()
    render(<FileDropzone onImport={onImport} onError={vi.fn()} disabled />)
    const zone = screen.getByTestId("file-dropzone")
    fireEvent.dragEnter(zone)
    expect(zone.getAttribute("data-drag-active")).toBe("false")
  })
})
