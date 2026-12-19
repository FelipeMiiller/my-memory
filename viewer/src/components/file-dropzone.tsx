import * as React from "react"
import { FolderOpen, Upload } from "lucide-react"
import {
  ACCEPTED_EXTENSIONS,
  detectFormat,
  UNSUPPORTED_EXTENSION_MESSAGE,
} from "@/lib/import-plan"
import type { ImportCandidate } from "@/lib/import-plan"

/**
 * Área de arrastar-e-soltar da importação de arquivos (ADR-076 D-1).
 *
 * O componente é **agnóstico de onde vem o arquivo**: ele entrega
 * candidatos (caminho relativo + conteúdo) e o plano é montado em outro
 * lugar (`@/lib/import-plan`). Isso mantém a regra de importação testável
 * sem DOM e deixa a UI só com a mecânica de drop.
 *
 * Regras que moram aqui (e não no planejador):
 *  - **Drop solto** com extensão não suportada é **erro explícito** (AC-01-04).
 *  - **Diretório** arrastado recria a árvore e ignora silenciosamente os
 *    formatos não suportados, reportando a contagem (AC-02-02, AC-02-03).
 *  - Link simbólico em ciclo interrompe a descida, sem laço infinito (AC-02-04).
 */

/** Resultado de um drop aceito. */
export interface DropImport {
  /** Candidatos válidos para o planejador. */
  candidates: ImportCandidate[]
  /** Quantidade de arquivos ignorados (recursão de diretório). */
  ignored: number
}

/** Resultado da leitura de um `DataTransfer`. */
export interface DroppedFiles {
  /** Candidatos válidos para o planejador. */
  candidates: ImportCandidate[]
  /** Arquivos ignorados porque o formato não é suportado (recursão). */
  ignored: number
  /**
   * Arquivos soltos rejeitados por formato não suportado (AC-01-04).
   *
   * A diferença entre `ignored` e `rejected` é a regra do ADR-076: dentro
   * de uma pasta o formato não suportado é **ignorado silenciosamente**
   * (AC-02-03); **solt** no editor, ele é um **erro explícito** (AC-01-04).
   */
  rejected: string[]
}

/** Propriedades do componente. */
export interface FileDropzoneProps {
  /** Chamado quando há arquivos válidos para importar. */
  onImport: (result: DropImport) => void
  /** Chamado quando o drop é rejeitado com mensagem explícita. */
  onError: (message: string) => void
  /** Desabilita a área (ex: repositório somente-leitura, ADR-069). */
  disabled?: boolean
  /** Conteúdo exibido dentro da área. */
  children?: React.ReactNode
  /** Classe CSS extra do container. */
  className?: string
}

/** Profundidade máxima da recursão de diretório (trava de segurança). */
const MAX_DIRECTORY_DEPTH = 32

/**
 * Lê todos os arquivos de um `DataTransfer`, expandindo diretórios.
 *
 * A API `webkitGetAsEntry` é a única forma de atravessar diretórios no
 * browser — mas ela **devolve `null`** mesmo quando a função existe (items
 * sintéticos, alguns Origins, e casos reais). Descartar o item nesse caso
 * perderia o arquivo em silêncio, então o fallback por `dataTransfer.files`
 * é usado **por item**, não só quando a API está ausente.
 */
export async function readDroppedFiles(
  dataTransfer: DataTransfer
): Promise<DroppedFiles> {
  const candidates: ImportCandidate[] = []
  const rejected: string[] = []
  let ignored = 0

  const items = Array.from(dataTransfer.items ?? [])
  const files = Array.from(dataTransfer.files ?? [])
  const supportsEntries =
    items.length > 0 && typeof items[0]?.webkitGetAsEntry === "function"

  // O mesmo `visited` é compartilhado por todas as raízes do drop: um link
  // simbólico que aponta para um diretório já percorrido é um ciclo.
  const visited = new Set<string>()

  // Arquivos já cobertos por uma entrada do sistema de arquivos: eles não
  // podem ser lidos de novo pelo fallback, sob pena de duplicação.
  const consumed = new Set<File>()

  for (const item of items) {
    const entry = supportsEntries ? item.webkitGetAsEntry?.() : null
    if (!entry) {
      // A entrada não pôde ser obtida. O arquivo correspondente é recuperado
      // pelo `kind`/`index` do item — descartá-lo perderia conteúdo.
      const file = fileForItem(item)
      if (!file) continue
      consumed.add(file)
      const read = await readFlatFile(file)
      if (!read) continue
      if (!detectFormat(file.name)) {
        rejected.push(file.name)
        continue
      }
      candidates.push({ relativePath: file.name, content: read })
      continue
    }
    // A entrada do sistema de arquivos já cobre o arquivo correspondente;
    // marcá-lo evita que o fallback o leia de novo.
    const walked = await walkEntry(entry, "", visited, true, 0, consumed)
    for (const candidate of walked.candidates) {
      candidates.push(candidate)
    }
    for (const name of walked.rejected) {
      rejected.push(name)
    }
    ignored += walked.ignored
  }

  // Arquivos que não vieram de nenhum item (fallback integral, quando a API
  // de entradas não existe ou quando o drop veio de uma origem que não
  // expõe `items`).
  for (const file of files) {
    if (consumed.has(file)) continue
    if (!detectFormat(file.name)) {
      rejected.push(file.name)
      continue
    }
    const content = await file.text()
    candidates.push({ relativePath: file.name, content })
  }

  return { candidates, ignored, rejected }
}

/**
 * Localiza o `File` que corresponde a um `DataTransferItem`.
 *
 * `item.getAsFile()` é a via direta. Quando ela devolve `null` (item de
 * diretório), o item é ignorado — o conteúdo dele é recuperado pela
 * recursão de entradas.
 */
function fileForItem(item: DataTransferItem): File | null {
  if (item.kind !== "file") return null
  return item.getAsFile?.() ?? null
}

/** Lê o conteúdo textual de um `File`, tolerando falha de leitura. */
async function readFlatFile(file: File): Promise<string | null> {
  try {
    return await file.text()
  } catch {
    return null
  }
}

/** Percorre uma entrada do sistema de arquivos, recursivamente. */
async function walkEntry(
  entry: FileSystemEntry,
  prefix: string,
  visited: Set<string>,
  isRoot: boolean,
  depth: number,
  consumed?: Set<File>
): Promise<{ candidates: ImportCandidate[]; ignored: number; rejected: string[] }> {
  const candidates: ImportCandidate[] = []
  const rejected: string[] = []
  let ignored = 0

  // Trava de profundidade: mesmo sem ciclo detectável, uma árvore
  // patológica não pode derrubar o browser.
  if (depth > MAX_DIRECTORY_DEPTH) {
    return { candidates, ignored, rejected }
  }

  // Detecção de ciclo: o mesmo caminho já percorrido significa que a
  // entrada aponta para um ancestral (link simbólico em loop).
  if (entry.fullPath && visited.has(entry.fullPath)) {
    return { candidates, ignored, rejected }
  }
  if (entry.fullPath) {
    visited.add(entry.fullPath)
  }

  if (entry.isFile) {
    const file = await readFileEntry(entry as FileSystemFileEntry)
    if (!file) return { candidates, ignored, rejected }
    // O arquivo foi lido pela entrada do sistema de arquivos: o fallback
    // por `dataTransfer.files` não pode lê-lo de novo.
    consumed?.add(file)
    const relativePath = prefix ? `${prefix}/${file.name}` : file.name
    if (!detectFormat(file.name)) {
      // Drop solto: erro explícito. Dentro de pasta: silêncio.
      if (isRoot) {
        rejected.push(file.name)
      } else {
        ignored += 1
      }
      return { candidates, ignored, rejected }
    }
    const content = await file.text()
    candidates.push({ relativePath, content })
    return { candidates, ignored, rejected }
  }

  if (!entry.isDirectory) {
    return { candidates, ignored, rejected }
  }

  const children = await readDirectoryEntries(
    (entry as FileSystemDirectoryEntry).createReader()
  )
  const dirName = entry.name
  const childPrefix = prefix ? `${prefix}/${dirName}` : dirName
  for (const child of children) {
    const walked = await walkEntry(child, childPrefix, visited, false, depth + 1, consumed)
    for (const candidate of walked.candidates) {
      candidates.push(candidate)
    }
    for (const name of walked.rejected) {
      rejected.push(name)
    }
    ignored += walked.ignored
  }
  return { candidates, ignored, rejected }
}

/** Lê o `File` de uma entrada de arquivo. */
function readFileEntry(entry: FileSystemFileEntry): Promise<File | null> {
  return new Promise((resolve) => {
    entry.file(
      (file) => resolve(file),
      () => resolve(null)
    )
  })
}

/**
 * Lê todas as entradas de um diretório.
 *
 * `readEntries` devolve no máximo ~100 itens por chamada nos navegadores
 * majoritários: o loop continua até a leitura devolver uma lista vazia.
 */
function readDirectoryEntries(
  reader: FileSystemDirectoryReader
): Promise<FileSystemEntry[]> {
  return new Promise((resolve) => {
    const all: FileSystemEntry[] = []
    const readBatch = () => {
      reader.readEntries((entries) => {
        if (entries.length === 0) {
          resolve(all)
          return
        }
        all.push(...entries)
        readBatch()
      }, () => resolve(all))
    }
    readBatch()
  })
}

/**
 * Área de drop com realce visual enquanto o ponteiro está sobre ela
 * (AC-01-02).
 */
export function FileDropzone({
  onImport,
  onError,
  disabled = false,
  children,
  className = "",
}: FileDropzoneProps) {
  const [dragActive, setDragActive] = React.useState(false)
  const depthRef = React.useRef(0)

  function handleDragEnter(event: React.DragEvent<HTMLDivElement>) {
    if (disabled) return
    event.preventDefault()
    depthRef.current += 1
    setDragActive(true)
  }

  function handleDragOver(event: React.DragEvent<HTMLDivElement>) {
    if (disabled) return
    // Sem `preventDefault`, o browser abre o arquivo em vez de soltá-lo.
    event.preventDefault()
    event.dataTransfer.dropEffect = "copy"
  }

  function handleDragLeave(event: React.DragEvent<HTMLDivElement>) {
    if (disabled) return
    event.preventDefault()
    depthRef.current = Math.max(0, depthRef.current - 1)
    if (depthRef.current === 0) {
      setDragActive(false)
    }
  }

  async function handleDrop(event: React.DragEvent<HTMLDivElement>) {
    if (disabled) return
    event.preventDefault()
    depthRef.current = 0
    setDragActive(false)

    const { candidates, ignored, rejected } = await readDroppedFiles(
      event.dataTransfer
    )

    if (candidates.length === 0) {
      if (rejected.length > 0) {
        onError(UNSUPPORTED_EXTENSION_MESSAGE)
      }
      return
    }

    onImport({ candidates, ignored })
  }

  return (
    <div
      data-testid="file-dropzone"
      data-drag-active={dragActive ? "true" : "false"}
      onDragEnter={handleDragEnter}
      onDragOver={handleDragOver}
      onDragLeave={handleDragLeave}
      onDrop={handleDrop}
      className={`rounded-xl border-2 border-dashed transition-colors ${
        dragActive
          ? "border-primary bg-primary/10"
          : "border-border bg-transparent"
      } ${disabled ? "opacity-60" : ""} ${className}`}
    >
      {children ?? (
        <div className="flex items-center gap-2 px-3 py-2 text-xs text-muted-foreground">
          <Upload className="h-3.5 w-3.5 shrink-0" />
          <span>
            Arraste arquivos ou pastas aqui para importar (
            {ACCEPTED_EXTENSIONS.join(", ")})
          </span>
        </div>
      )}
    </div>
  )
}

/**
 * Lê um `FileList` selecionado pelo picker de arquivos.
 *
 * O caminho relativo de cada arquivo vem de `webkitRelativePath` — que o
 * browser preenche quando o input tem `webkitdirectory`. Sem ele (seleção de
 * arquivos soltos), o caminho é apenas o nome do arquivo.
 *
 * A leitura é **a mesma** que a do drop: os dois alimentam a mesma fila de
 * importação (ADR-076 §1 — "um único caminho de código, dois gatilhos").
 */
export async function readFileList(
  fileList: FileList | File[]
): Promise<DroppedFiles> {
  const candidates: ImportCandidate[] = []
  const rejected: string[] = []
  let ignored = 0

  for (const file of Array.from(fileList)) {
    const relativePath =
      (file as File & { webkitRelativePath?: string }).webkitRelativePath ||
      file.name
    if (!detectFormat(file.name)) {
      // Seleção de pasta ignora formato não suportado; seleção de arquivo
      // solto rejeita explicitamente (AC-02-03 vs AC-01-04).
      if (relativePath.includes("/")) {
        ignored += 1
        continue
      }
      rejected.push(file.name)
      continue
    }
    const content = await readFlatFile(file)
    if (content === null) continue
    candidates.push({ relativePath, content })
  }

  return { candidates, ignored, rejected }
}

/** Propriedades do picker de arquivos. */
export interface FilePickerProps {
  /** Chamado quando há arquivos válidos para importar. */
  onImport: (result: DropImport) => void
  /** Chamado quando a seleção é rejeitada com mensagem explícita. */
  onError: (message: string) => void
  /** Desabilita o controle (ex: repositório somente-leitura, ADR-069). */
  disabled?: boolean
  /** Rótulo do botão de seleção de arquivos. */
  label?: string
  /** Permite selecionar um diretório inteiro (recria a árvore, AC-02-01). */
  directory?: boolean
}

/**
 * Picker de arquivos — alternativa acessível ao arrastar-e-soltar
 * (ADR-076 §1).
 *
 * Arrastar e soltar é impossível por teclado e por toque; sem este
 * controle, a importação seria inacessível para boa parte do usuário.
 */
export function FilePicker({
  onImport,
  onError,
  disabled = false,
  label = "Selecionar arquivos",
  directory = false,
}: FilePickerProps) {
  const inputRef = React.useRef<HTMLInputElement>(null)

  async function handleChange(event: React.ChangeEvent<HTMLInputElement>) {
    const fileList = event.target.files
    if (!fileList || fileList.length === 0) return

    const { candidates, ignored, rejected } = await readFileList(fileList)
    // Permite reescolher o mesmo arquivo em seguida.
    event.target.value = ""

    if (candidates.length === 0) {
      if (rejected.length > 0) {
        onError(UNSUPPORTED_EXTENSION_MESSAGE)
      } else if (ignored > 0) {
        // Nada importável, mas houve arquivos ignorados: o usuário precisa
        // saber que a seleção aconteceu.
        onImport({ candidates: [], ignored })
      }
      return
    }
    onImport({ candidates, ignored })
  }

  return (
    <>
      <input
        ref={inputRef}
        type="file"
        multiple
        data-testid="file-picker-input"
        aria-label={label}
        disabled={disabled}
        onChange={handleChange}
        {...(directory ? { webkitdirectory: "" } : {})}
        className="sr-only"
        accept={ACCEPTED_EXTENSIONS.join(",")}
      />
      <button
        type="button"
        data-testid="file-picker-button"
        disabled={disabled}
        onClick={() => inputRef.current?.click()}
        aria-label={label}
        className="inline-flex items-center gap-1 rounded-md border border-border bg-background px-2 py-1 text-[11px] text-muted-foreground transition-colors hover:bg-muted hover:text-foreground disabled:opacity-40 disabled:cursor-not-allowed"
      >
        <FolderOpen className="h-3.5 w-3.5" />
        <span>{label}</span>
      </button>
    </>
  )
}
