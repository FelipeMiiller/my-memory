import * as React from "react"
import { createFileRoute, useNavigate } from "@tanstack/react-router"
import type { ErrorComponentProps } from "@tanstack/react-router"
import {
  ChevronDown,
  ChevronRight,
  Download,
  Eye,
  FileText,
  Link2,
  Lock,
  Plus,
  Save,
  Star,
  Upload,
} from "lucide-react"
import { NoteMarkdown } from "@/components/note-markdown"
import { ToolPayload } from "@/components/tool-payload"
import {
  EmptyState,
  ErrorState,
  KeyValue,
  Loading,
  Panel,
} from "@/components/ui-kit"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Badge } from "@/components/ui/badge"
import { Textarea } from "@/components/ui/textarea"
import { FileDropzone, FilePicker } from "@/components/file-dropzone"
import type { DropImport } from "@/components/file-dropzone"
import {
  ImportConflictDialog,
} from "@/components/import-conflict-dialog"
import type {
  ConflictResolution,
  ImportConflict,
} from "@/components/import-conflict-dialog"
import { formatBytes, formatUnixDate } from "@/lib/format"
import { describeUnknownError } from "@/lib/errors"
import {
  MARKDOWN_TOOLBAR_ACTIONS,
  addTagToFrontmatter,
  applyMarkdownFormat,
  validateRelativeNotePath,
} from "@/lib/note-editor"
import {
  ACCEPTED_EXTENSIONS,
  buildCanonicalFrontmatter,
  buildObsidianMarkdown,
  parseObsidianEnvelope,
  planImport,
  plannedEntries,
  rejectedEntries,
  resolveBatchNotes,
} from "@/lib/import-plan"
import type {
  ImportCandidate,
  ImportFormat,
} from "@/lib/import-plan"
import {
  deriveExportFileName,
  prepareNotesExport,
  summarizeExport,
} from "@/lib/note-export"
import { validateNotesSearch } from "@/lib/note-search"
import {
  useFileMetadata,
  useNoteContent,
  useNoteOutline,
  useVaultFiles,
  useWriteNote,
  useWriteNotesBatch,
} from "@/lib/queries"
import {
  useAddNoteTag,
  useNoteTags,
  useNotesSummary,
  useWikilinks,
} from "@/lib/cortex-client"
import { useViewerStore } from "@/store/viewer-store"

export const Route = createFileRoute("/notes")({
  component: NotesRoute,
  validateSearch: (search: Record<string, unknown>) =>
    validateNotesSearch(search),
  errorComponent: NotesError,
})

type EditorViewMode = "read" | "split" | "edit"
type NoteListFilter = "all" | "recent" | "favorites"
type InspectorTab = "metadata" | "tags" | "backlinks"

/**
 * Uma nota pronta para gravação, com o conteúdo já convertido no formato
 * final do vault.
 */
interface PreparedImportNote {
  /** Caminho final no vault, relativo à raiz do repositório. */
  path: string
  /** Conteúdo final (Markdown com frontmatter, ou JSON Canvas cru). */
  content: string
  /** Formato detectado do arquivo de origem. */
  format: ImportFormat
  /** `true` quando o arquivo de origem já existe no destino. */
  conflict: boolean
}

/** Lote de importação em andamento (ADR-076 D-1, D-3). */
interface PendingImport {
  /** Todas as entradas do plano, na ordem de processamento. */
  entries: PreparedImportNote[]
  /** Caminhos já ocupados no vault — usada para calcular o nome de renomeação. */
  taken: string[]
  /** Resoluções já decididas pelo usuário, por caminho. */
  resolutions: Map<string, ConflictResolution>
  /** Quantidade de arquivos ignorados na recursão de diretório. */
  ignored: number
}

/**
 * Converte um candidato do drop no conteúdo final que será gravado.
 *
 * O `.md` entra como está (o frontmatter de origem é mesclado pelo
 * backend). O `.txt` recebe o frontmatter canônico do importador. O `.json`
 * do Obsidian vira Markdown com o frontmatter de origem preservado. O
 * `.canvas` é o JSON cru do mapa espacial.
 */
function prepareImportContent(
  candidate: ImportCandidate,
  format: ImportFormat
): { content: string; format: ImportFormat } {
  if (format === "canvas") {
    return { content: candidate.content, format }
  }
  if (format === "json") {
    const envelope = parseObsidianEnvelope(candidate.content)
    if (!envelope) return { content: candidate.content, format }
    return { content: buildObsidianMarkdown(envelope), format: "md" }
  }
  if (format === "txt") {
    const summary = candidate.content.trim().split("\n")[0]?.slice(0, 160) ?? ""
    const frontmatter = buildCanonicalFrontmatter({
      category: "resource",
      summary,
      tags: ["importado"],
      date: new Date().toISOString().slice(0, 10),
    })
    return { content: `${frontmatter}\n\n${candidate.content.trim()}`, format: "md" }
  }
  return { content: candidate.content, format: "md" }
}

/**
 * Baixa um texto como arquivo no browser.
 *
 * Não há escrita direta em disco pelo browser no fluxo de *importação*
 * (D-6): a exportação é o oposto — o conteúdo sai do vault para a máquina do
 * usuário.
 */
function downloadTextFile(fileName: string, content: string): boolean {
  try {
    const blob = new Blob([content], { type: "text/markdown;charset=utf-8" })
    const url = URL.createObjectURL(blob)
    const anchor = document.createElement("a")
    anchor.href = url
    anchor.download = fileName
    document.body.appendChild(anchor)
    anchor.click()
    document.body.removeChild(anchor)
    URL.revokeObjectURL(url)
    return true
  } catch {
    return false
  }
}

interface ParsedFrontmatter {
  title?: string
  category?: string
  summary?: string
  tags: string[]
  raw: string
}

export function parseFrontmatter(content: string): ParsedFrontmatter | null {
  const normalized = content.replace(/\r\n/g, "\n")
  if (!normalized.startsWith("---\n")) return null
  const endIdx = normalized.indexOf("\n---\n", 4)
  if (endIdx === -1) return null
  const raw = normalized.slice(4, endIdx)
  const result: ParsedFrontmatter = { tags: [], raw }
  const lines = raw.split("\n")
  for (let index = 0; index < lines.length; index += 1) {
    const line = lines[index]
    const trimmed = line.trim()
    if (trimmed.startsWith("title:")) {
      result.title = trimmed.slice(6).trim().replace(/^["']|["']$/g, "")
    } else if (trimmed.startsWith("category:")) {
      result.category = trimmed.slice(9).trim().replace(/^["']|["']$/g, "")
    } else if (trimmed.startsWith("summary:")) {
      result.summary = trimmed.slice(8).trim().replace(/^["']|["']$/g, "")
    } else if (trimmed.startsWith("tags:")) {
      const inline = trimmed.slice(5).trim()
      if (inline && inline !== "[]") {
        // Forma inline: `tags: [a, b]`
        result.tags = inline
          .replace(/^\[|\]$/g, "")
          .split(",")
          .map((t) => t.trim().replace(/^["']|["']$/g, ""))
          .filter(Boolean)
        continue
      }
      // Forma de bloco: `tags:` seguido de `- item` indentado. É a forma
      // que o backend escreve — sem ela, uma nota importada (ou gravada
      // pelo writer) aparecia sem tags no inspetor.
      const block: string[] = []
      let cursor = index + 1
      while (cursor < lines.length) {
        const candidate = lines[cursor]
        const candidateTrimmed = candidate.trim()
        if (!candidateTrimmed.startsWith("- ")) break
        block.push(candidateTrimmed.slice(2).trim().replace(/^["']|["']$/g, ""))
        cursor += 1
      }
      result.tags = block.filter(Boolean)
      index = cursor - 1
    }
  }
  return result
}

function loadFavorites(): string[] {
  try {
    const raw = window.localStorage?.getItem("cortex_favorite_notes")
    return raw ? (JSON.parse(raw) as string[]) : []
  } catch {
    return []
  }
}

const TOOLBAR_LABELS: Record<string, string> = {
  bold: "B",
  italic: "I",
  strike: "S",
  ul: "•",
  task: "☑",
  quote: "❝",
  code: "</>",
  json: "{}",
  callout: "T",
}

function BacklinksList({
  items,
  onSelect,
  emptyMessage,
}: {
  items: Array<{ id: string; path: string; title: string }>
  onSelect: (path: string) => void
  emptyMessage: string
}) {
  if (items.length === 0) return <EmptyState message={emptyMessage} />
  return (
    <ul className="max-h-40 space-y-1 overflow-auto">
      {items.map((bl) => (
        <li key={bl.id || bl.path}>
          <button
            type="button"
            onClick={() => onSelect(bl.path)}
            className="w-full flex items-center gap-1.5 rounded px-2 py-1 text-left text-xs hover:bg-accent cursor-pointer"
          >
            <Link2 className="h-3 w-3 shrink-0 text-primary" />
            <div className="min-w-0">
              <div className="font-medium truncate">{bl.title || bl.path}</div>
              <div className="text-[10px] font-mono text-muted-foreground truncate">
                {bl.path}
              </div>
            </div>
          </button>
        </li>
      ))}
    </ul>
  )
}

export function NotesRoute() {
  const navigate = useNavigate()
  const search = Route.useSearch()

  const extFilter = useViewerStore((state) => state.extFilter)
  const folderFilter = useViewerStore((state) => state.folderFilter)
  const selectedPath = useViewerStore((state) => state.selectedPath)
  const activeScope = useViewerStore((state) => state.activeScope)
  const activeRepoId = useViewerStore((state) => state.activeRepoId)
  const setFolderFilter = useViewerStore((state) => state.setFolderFilter)
  const selectPath = useViewerStore((state) => state.selectPath)

  // ADR-069: escrita direta permitida apenas no Cérebro (repo_central)
  const isReadOnlyRepo = activeScope !== "central" && activeRepoId !== "repo_central"

  const files = useVaultFiles(extFilter, folderFilter)
  const filesQuery = files
  const notesSummary = useNotesSummary(
    activeScope === "central" ? "repo_central" : activeRepoId,
    folderFilter
  )
  const note = useNoteContent(selectedPath)
  const outline = useNoteOutline(selectedPath)
  const metadata = useFileMetadata(selectedPath)
  const writeNoteMutation = useWriteNote()
  const writeNotesBatchMutation = useWriteNotesBatch()

  // Importação por arrastar-e-soltar (ADR-076 D-1)
  const [importFeedback, setImportFeedback] = React.useState<string | null>(null)
  const [importConflict, setImportConflict] = React.useState<ImportConflict | null>(
    null
  )
  /** Lote pendente: candidatos + destino + resoluções já decididas. */
  const [pendingImport, setPendingImport] = React.useState<PendingImport | null>(
    null
  )

  // Exportação de notas (ADR-076 D-1)
  const [selectedPaths, setSelectedPaths] = React.useState<string[]>([])

  // Estado do Editor Markdown
  const [viewMode, setViewMode] = React.useState<EditorViewMode>("split")
  const [draftState, setDraftState] = React.useState<{
    path: string
    content: string
    dirty: boolean
    baseline: string | undefined
  } | null>(null)
  const [feedbackState, setFeedbackState] = React.useState<{
    path: string
    message: string
  } | null>(null)
  const [yamlExpanded, setYamlExpanded] = React.useState(true)
  const textareaRef = React.useRef<HTMLTextAreaElement>(null)

  // Filtros da esquerda e Inspetor da direita
  const [listFilter, setListFilter] = React.useState<NoteListFilter>("all")
  const [selectedTagFilter, setSelectedTagFilter] = React.useState<string>("")
  const [favorites, setFavorites] = React.useState<string[]>(loadFavorites)
  const [inspectorTab, setInspectorTab] = React.useState<InspectorTab>("metadata")
  const [tagSearch, setTagSearch] = React.useState("")
  const [newTagInput, setNewTagInput] = React.useState("")

  // Autocomplete [[Wikilink]]
  const [wikilinkQuery, setWikilinkQuery] = React.useState<string | null>(null)
  const wikilinkSuggestions = useWikilinks(
    wikilinkQuery ?? "",
    undefined,
    wikilinkQuery !== null
  )

  const noteTagsQuery = useNoteTags(selectedPath, selectedTagFilter || undefined)
  const addNoteTagMutation = useAddNoteTag()

  // Modal de Nova Nota
  const [newNoteOpen, setNewNoteOpen] = React.useState(false)
  const [newNotePath, setNewNotePath] = React.useState("")
  const [newNoteTitle, setNewNoteTitle] = React.useState("")
  const [newNoteCategory, setNewNoteCategory] = React.useState("memory")
  const [newNoteTags, setNewNoteTags] = React.useState("")
  const [newNoteError, setNewNoteError] = React.useState<string | null>(null)

  const loadedContent = note.data?.structured?.content
  const activeDraft =
    draftState !== null && draftState.path === selectedPath ? draftState : null
  const isDirty = activeDraft?.dirty ?? false
  const useSavedDraft =
    activeDraft !== null &&
    !activeDraft.dirty &&
    loadedContent === activeDraft.baseline
  const draftContent =
    activeDraft !== null && (activeDraft.dirty || useSavedDraft)
      ? activeDraft.content
      : (loadedContent ?? "")
  const saveFeedback =
    feedbackState !== null && feedbackState.path === selectedPath
      ? feedbackState.message
      : null

  React.useEffect(() => {
    if (search.path !== "" && search.path !== selectedPath) {
      selectPath(search.path)
    }
  }, [search.path, selectedPath, selectPath])

  const parsedYaml = React.useMemo(() => parseFrontmatter(draftContent), [draftContent])
  const lineCount = React.useMemo(
    () => Math.max(1, draftContent.split("\n").length),
    [draftContent]
  )

  /* ---------------------------------------------------------------------- */
  /* Importação por arrastar-e-soltar (ADR-076 D-1, D-2, D-3)               */
  /* ---------------------------------------------------------------------- */

  /**
   * Pasta de destino da importação: a pasta da nota selecionada no editor;
   * sem seleção, a **raiz do cofre**.
   */
  const importDestinationFolder = React.useMemo(() => {
    if (selectedPath === "") return ""
    const slash = selectedPath.lastIndexOf("/")
    return slash > 0 ? selectedPath.slice(0, slash) : ""
  }, [selectedPath])

  /** Caminhos já existentes no vault, para detectar conflito de nome. */
  const existingVaultPaths = React.useMemo(
    () => (files.data?.structured ?? []).map((doc) => doc.path),
    [files.data?.structured]
  )

  /**
   * Caminhos gravados nesta sessão.
   *
   * A lista do vault só é revalidada depois que o índice processa a escrita,
   * o que é assíncrono. Sem esta memória local, um segundo drop do mesmo
   * nome — feito logo após o primeiro — não veria o conflito e sobrescreveria
   * o arquivo sem perguntar (D-3).
   */
  const [importedPaths, setImportedPaths] = React.useState<Set<string>>(
    () => new Set<string>()
  )

  /**
   * Caminhos com gravação **em andamento**.
   *
   * Sem isso, um segundo drop rápido do mesmo nome — antes de o primeiro
   * terminar de gravar — não veria conflito e sobrescreveria o arquivo sem
   * perguntar (D-3).
   */
  const [inFlightPaths, setInFlightPaths] = React.useState<Set<string>>(
    () => new Set<string>()
  )

  const knownVaultPaths = React.useMemo(
    () =>
      new Set([...existingVaultPaths, ...importedPaths, ...inFlightPaths]),
    [existingVaultPaths, importedPaths, inFlightPaths]
  )

  function handleDropImport(result: DropImport) {
    if (isReadOnlyRepo) {
      setImportFeedback(
        "Importação bloqueada: escrita em repositório de código (ADR-069)."
      )
      return
    }

    // Uma nova importação descarta a resolução de conflito pendente: o
    // diálogo anterior não pode ficar aberto sobre a mensagem nova, nem
    // misturar o arquivo antigo com o novo.
    setImportConflict(null)
    setPendingImport(null)

    const plan = planImport(result.candidates, {
      destinationFolder: importDestinationFolder,
    })
    const rejected = rejectedEntries(plan)
    if (rejected.length > 0) {
      setImportFeedback(
        `Importação barrada: ${rejected[0].reason} (${rejected.length} arquivo(s))`
      )
      return
    }

    if (result.candidates.length === 0) {
      setImportFeedback(
        result.ignored > 0
          ? `Nenhum arquivo importável: ${result.ignored} arquivo(s) ignorado(s) por formato não suportado.`
          : "Nenhum arquivo importável encontrado."
      )
      return
    }

    const entries: PreparedImportNote[] = plannedEntries(plan).map((entry) => {
      const candidate = result.candidates.find(
        (c) => c.relativePath === entry.sourcePath
      )
      const prepared = candidate
        ? prepareImportContent(candidate, entry.format)
        : { content: "", format: entry.format }
      return {
        path: entry.targetPath,
        content: prepared.content,
        format: prepared.format,
        conflict: knownVaultPaths.has(entry.targetPath),
      }
    })

    if (entries.length === 0) {
      setImportFeedback("Nenhum arquivo importável encontrado.")
      return
    }

    const pending: PendingImport = {
      entries,
      taken: [...knownVaultPaths],
      resolutions: new Map(),
      ignored: result.ignored,
    }
    setPendingImport(pending)

    // Arquivos sem conflito entram direto; os conflitantes esperam a decisão.
    const firstConflict = entries.find((entry) => entry.conflict)
    if (!firstConflict) {
      // Feedback imediato: a gravação no Postgres pode levar segundos, e o
      // usuário precisa saber que o drop foi aceito (AC-01-08).
      setImportFeedback(
        `Importando ${entries.length} arquivo(s) no Cérebro…`
      )
      void runImport(pending)
      return
    }
    setImportConflict({
      path: firstConflict.path,
      sourcePath: firstConflict.path,
    })
  }

  /**
   * Executa o lote de importação pelo caminho sancionado
   * (`memory_write_note`, ADR-076 D-6).
   */
  async function runImport(pending: PendingImport) {
    const notes = resolveBatchNotes(
      pending.entries.map((entry) => ({
        path: entry.path,
        content: entry.content,
        format: entry.format,
        resolution: pending.resolutions.get(entry.path),
      })),
      pending.taken
    )

    if (notes.length === 0) {
      setPendingImport(null)
      setImportConflict(null)
      setImportFeedback("Importação cancelada: todos os arquivos foram pulados.")
      return
    }

    try {
      // O feedback anterior é limpo: a mensagem precisa refletir **esta**
      // execução, não a anterior.
      setImportFeedback(
        `Importando ${notes.length} arquivo(s) no Cérebro…`
      )
      // Os caminhos entram como "em voo" antes da gravação: um drop
      // paralelo do mesmo nome tem de ver o conflito (D-3).
      setInFlightPaths((previous) => {
        const next = new Set(previous)
        for (const note of notes) {
          next.add(note.path)
        }
        return next
      })
      const result = await writeNotesBatchMutation.mutateAsync({
        notes,
        repository: "repo_central",
      })
      const written = result.structured?.written ?? notes.length
      // Os caminhos gravados entram na memória local: um drop seguinte do
      // mesmo nome tem de detectar o conflito mesmo antes de o índice
      // revalidar a lista de documentos (D-3).
      setImportedPaths((previous) => {
        const next = new Set(previous)
        for (const note of notes) {
          next.add(note.path)
        }
        return next
      })
      // A lista de documentos é revalidada para que a nota importada
      // apareça sem exigir recarregamento. A revalidação é assíncrona e
      // pode demorar (Postgres remoto) — ela não pode bloquear a mensagem
      // de retorno.
      void filesQuery.refetch().catch(() => undefined)
      const gravados = notes
        .map((note) => note.path)
        .slice(0, 3)
        .join(", ")
      const resto = notes.length > 3 ? ` (+${notes.length - 3})` : ""
      setImportFeedback(
        `Importação concluída: ${written} arquivo(s) gravado(s) no Cérebro — ${gravados}${resto}.` +
          (pending.ignored > 0 ? ` ${pending.ignored} ignorado(s).` : "")
      )
    } catch (err: unknown) {
      setImportFeedback(
        `Erro ao importar: ${err instanceof Error ? err.message : String(err)}`
      )
    } finally {
      // Os caminhos em voo migram para os já gravados — ou são liberados,
      // se a gravação falhou.
      setInFlightPaths((previous) => {
        const next = new Set(previous)
        for (const note of notes) {
          next.delete(note.path)
        }
        return next
      })
      setPendingImport(null)
      setImportConflict(null)
    }
  }

  /** Aplica a escolha do usuário ao conflito exibido (D-3). */
  function handleResolveConflict(resolution: ConflictResolution) {
    if (!pendingImport || !importConflict) return
    const resolutions = new Map(pendingImport.resolutions)
    resolutions.set(importConflict.path, resolution)

    const updated: PendingImport = { ...pendingImport, resolutions }

    // Próximo conflito pendente, ou execução do lote.
    const nextConflict = updated.entries.find(
      (entry) => entry.conflict && !resolutions.has(entry.path)
    )
    if (nextConflict) {
      setPendingImport(updated)
      setImportConflict({ path: nextConflict.path, sourcePath: nextConflict.path })
      return
    }
    setPendingImport(updated)
    void runImport(updated)
  }

  /* ---------------------------------------------------------------------- */
  /* Exportação de notas (ADR-076 D-1)                                      */
  /* ---------------------------------------------------------------------- */

  /** Exporta a nota aberta no editor (AC-04-01..04). */
  function handleExportCurrent() {
    if (!selectedPath) return
    const ok = downloadTextFile(
      deriveExportFileName(selectedPath),
      draftContent
    )
    setImportFeedback(
      ok
        ? `Nota exportada: ${deriveExportFileName(selectedPath)}`
        : "Falha ao exportar a nota."
    )
  }

  /** Exporta as notas selecionadas na lista (AC-05-01..03). */
  function handleExportSelected() {
    const paths = selectedPaths
    if (paths.length === 0) {
      setImportFeedback("Selecione ao menos uma nota para exportar.")
      return
    }
    const documents = files.data?.structured ?? []
    const notes = paths
      .map((path) => documents.find((doc) => doc.path === path))
      .filter((doc): doc is NonNullable<typeof doc> => Boolean(doc))
      .map((doc) => ({
        path: doc.path,
        content: doc.path === selectedPath ? draftContent : "",
      }))

    const exported = prepareNotesExport(notes)
    const results = exported.map((note) => ({
      ok: downloadTextFile(note.fileName, note.content),
    }))
    const summary = summarizeExport(results)
    setSelectedPaths([])
    setImportFeedback(
      `Exportação concluída: ${summary.exported} nota(s) exportada(s), ${summary.failed} falha(s).`
    )
  }

  function toggleSelectedPath(path: string) {
    setSelectedPaths((prev) =>
      prev.includes(path) ? prev.filter((p) => p !== path) : [...prev, path]
    )
  }

  function toggleFavorite(path: string) {
    setFavorites((prev) => {
      const next = prev.includes(path) ? prev.filter((p) => p !== path) : [...prev, path]
      try {
        window.localStorage?.setItem("cortex_favorite_notes", JSON.stringify(next))
      } catch {
        // ignore storage errors
      }
      return next
    })
  }

  function handleSelect(path: string) {
    if (isDirty) {
      if (
        !window.confirm(
          "Você possui alterações não salvas. Deseja descartar e alternar de nota?"
        )
      ) {
        return
      }
    }
    setDraftState(null)
    setFeedbackState(null)
    selectPath(path)
    void navigate({ to: "/notes", search: { path, anchor: "", block: "" } })
  }

  function handleContentChange(e: React.ChangeEvent<HTMLTextAreaElement>) {
    const val = e.target.value
    setDraftState({
      path: selectedPath,
      content: val,
      dirty: true,
      baseline: loadedContent,
    })
    setFeedbackState(null)

    const cursor = e.target.selectionStart
    const beforeCursor = val.slice(0, cursor)
    const match = beforeCursor.match(/\[\[([^\][\n]*)$/)
    if (match) {
      setWikilinkQuery(match[1])
    } else {
      setWikilinkQuery(null)
    }
  }

  function applyWikilinkSuggestion(targetPath: string) {
    const textarea = textareaRef.current
    if (!textarea) return
    const cursor = textarea.selectionStart
    const before = draftContent.slice(0, cursor)
    const after = draftContent.slice(cursor)
    const openIdx = before.lastIndexOf("[[")
    if (openIdx === -1) return

    const slug = targetPath.replace(/\.md$/, "")
    const updated = `${before.slice(0, openIdx)}[[${slug}]]${after}`
    setDraftState({
      path: selectedPath,
      content: updated,
      dirty: true,
      baseline: loadedContent,
    })
    setWikilinkQuery(null)
    setTimeout(() => {
      textarea.focus()
      const pos = openIdx + slug.length + 4
      textarea.setSelectionRange(pos, pos)
    }, 0)
  }

  async function handleSave() {
    if (!selectedPath || isReadOnlyRepo) return
    const targetPath = selectedPath
    const contentToSave = draftContent
    try {
      await writeNoteMutation.mutateAsync({
        path: targetPath,
        content: contentToSave,
        overwrite: true,
        repository: "repo_central",
      })
      setDraftState({
        path: targetPath,
        content: contentToSave,
        dirty: false,
        baseline: loadedContent,
      })
      setFeedbackState({ path: targetPath, message: "Salvo com sucesso!" })
      setTimeout(() => {
        setFeedbackState((prev) =>
          prev?.path === targetPath && prev.message === "Salvo com sucesso!"
            ? null
            : prev
        )
      }, 3500)
    } catch (err: unknown) {
      setFeedbackState({
        path: targetPath,
        message: `Erro ao salvar: ${err instanceof Error ? err.message : String(err)}`,
      })
    }
  }

  React.useEffect(() => {
    function handleKeyDown(e: KeyboardEvent) {
      if ((e.ctrlKey || e.metaKey) && e.key === "s") {
        e.preventDefault()
        if (isDirty && !isReadOnlyRepo && !writeNoteMutation.isPending) {
          void handleSave()
        }
      }
    }
    window.addEventListener("keydown", handleKeyDown)
    return () => window.removeEventListener("keydown", handleKeyDown)
  })

  function insertFormat(before: string, after = "", placeholder = "") {
    if (isReadOnlyRepo) return
    const textarea = textareaRef.current
    if (!textarea) return

    const res = applyMarkdownFormat(
      draftContent,
      textarea.selectionStart,
      textarea.selectionEnd,
      before,
      after,
      placeholder
    )

    setDraftState({
      path: selectedPath,
      content: res.content,
      dirty: true,
      baseline: loadedContent,
    })

    setTimeout(() => {
      textarea.focus()
      textarea.setSelectionRange(res.cursor, res.cursor)
    }, 0)
  }

  async function handleCreateNewNote(e: React.FormEvent) {
    e.preventDefault()
    if (isReadOnlyRepo) return
    const pathError = validateRelativeNotePath(newNotePath)
    if (pathError) {
      setNewNoteError(pathError)
      return
    }
    setNewNoteError(null)
    let path = newNotePath.trim()
    if (!path.endsWith(".md")) path += ".md"

    const title = newNoteTitle.trim() || path.replace(/\.md$/, "")
    const tags = newNoteTags
      .split(",")
      .map((t) => t.trim().replace(/^#/, ""))
      .filter(Boolean)

    const initialFrontmatter = [
      "---",
      `title: "${title}"`,
      `category: ${newNoteCategory}`,
      `summary: "Resumo da nota"`,
      tags.length > 0 ? `tags: [${tags.join(", ")}]` : `tags: []`,
      "---",
      "",
      `# ${title}`,
      "",
      "Comece a escrever sua nota aqui com suporte a [[wikilinks]] e Markdown Obsidian...",
      "",
    ].join("\n")

    try {
      await writeNoteMutation.mutateAsync({
        path,
        title,
        content: initialFrontmatter,
        tags,
        noteType: newNoteCategory,
        overwrite: false,
        repository: "repo_central",
      })
      setNewNoteOpen(false)
      setNewNotePath("")
      setNewNoteTitle("")
      setNewNoteTags("")
      setNewNoteError(null)
      setDraftState(null)
      setFeedbackState(null)
      selectPath(path)
      void navigate({ to: "/notes", search: { path, anchor: "", block: "" } })
    } catch (err: unknown) {
      setNewNoteError(
        `Erro ao criar nota: ${err instanceof Error ? err.message : String(err)}`
      )
    }
  }

  async function handleAddTag(e: React.FormEvent) {
    e.preventDefault()
    const tag = newTagInput.trim()
    if (!tag || !selectedPath || isReadOnlyRepo) return
    const fallbackTitle =
      parsedYaml?.title ||
      selectedPath.split("/").pop()?.replace(/\.md$/, "") ||
      "Nota"
    const { content: nextContent, tags: nextTags } = addTagToFrontmatter(
      draftContent,
      tag,
      fallbackTitle
    )
    const targetPath = selectedPath
    try {
      await writeNoteMutation.mutateAsync({
        path: targetPath,
        content: nextContent,
        tags: nextTags,
        overwrite: true,
        repository: "repo_central",
      })
      try {
        await addNoteTagMutation.mutateAsync({ path: targetPath, tag })
      } catch {
        // fallback caso endpoint REST de tags esteja indisponível
      }
      setDraftState({
        path: targetPath,
        content: nextContent,
        dirty: false,
        baseline: loadedContent,
      })
      setNewTagInput("")
      setFeedbackState({ path: targetPath, message: "🟢 Salvo" })
    } catch (err: unknown) {
      setFeedbackState({
        path: targetPath,
        message: `Erro ao salvar tag: ${err instanceof Error ? err.message : String(err)}`,
      })
    }
  }

  const isProposalNote = React.useMemo(() => {
    if (!draftContent) return false
    return (
      draftContent.includes("proposta:") ||
      draftContent.includes("target_files:") ||
      draftContent.includes("#proposta") ||
      draftContent.includes("#proposal")
    )
  }, [draftContent])

  const filteredDocuments = React.useMemo(() => {
    const docs = files.data?.structured ?? []
    let result = [...docs]
    if (listFilter === "recent") {
      result.sort((a, b) => (b.mtime ?? 0) - (a.mtime ?? 0))
      result = result.slice(0, 20)
    } else if (listFilter === "favorites") {
      result = result.filter((d) => favorites.includes(d.path))
    }
    return result
  }, [files.data?.structured, listFilter, favorites])

  const visibleTags = React.useMemo(() => {
    const all = noteTagsQuery.data?.tags ?? []
    const q = tagSearch.trim().toLowerCase()
    if (!q) return all
    return all.filter((t) => t.tag.toLowerCase().includes(q) || t.key.includes(q))
  }, [noteTagsQuery.data?.tags, tagSearch])

  return (
    // `min-w-0` nos painéis: sem ele, o conteúdo mais largo (títulos de nota,
    // tags) força a coluna a exceder a viewport em telas estreitas, e o
    // texto é cortado sem elipse.
    <div className="grid min-w-0 gap-3 lg:grid-cols-[16rem_minmax(0,1fr)_17rem]">
      {/* PAINEL ESQUERDO: + Nova Nota, Filtros, Tags e Documentos */}
      <div className="min-w-0 space-y-3">
        <Panel
          title="Cérebro & Notas"
          description={`${notesSummary.data?.total_notes ?? files.data?.structured?.length ?? 0} notas`}
          actions={
            <Button
              type="button"
              size="sm"
              disabled={isReadOnlyRepo}
              onClick={() => {
                setNewNoteError(null)
                setNewNoteOpen(true)
              }}
              className="gap-1 h-7 text-xs"
              title={isReadOnlyRepo ? "Escrita bloqueada em repositórios de código (ADR-069)" : "Criar nota no Cérebro"}
            >
              <Plus className="h-3.5 w-3.5" />
              <span>Nova Nota</span>
            </Button>
          }
        >
          <div className="space-y-2">
            <div className="grid grid-cols-3 gap-1 rounded-lg bg-muted p-0.5 text-[11px]">
              {(
                [
                  { id: "all", label: "Todas" },
                  { id: "recent", label: "Recentes" },
                  { id: "favorites", label: "Favoritas" },
                ] as const
              ).map((tab) => (
                <button
                  key={tab.id}
                  type="button"
                  onClick={() => setListFilter(tab.id)}
                  className={`min-w-0 truncate rounded px-2 py-1 font-medium transition-colors cursor-pointer ${
                    listFilter === tab.id
                      ? "bg-background text-foreground shadow-2xs"
                      : "text-muted-foreground hover:text-foreground"
                  }`}
                >
                  {tab.label}
                </button>
              ))}
            </div>

            <Input
              value={folderFilter}
              onChange={(event) => setFolderFilter(event.target.value.trim())}
              placeholder="Filtrar pasta (ex: docs/adr)"
              className="font-mono text-xs h-8"
            />
          </div>

          <div className="mt-3">
            {files.isPending ? (
              <Loading />
            ) : files.isError ? (
              <ErrorState message={files.error.message} />
            ) : (
              <ToolPayload result={files.data}>
                {() =>
                  filteredDocuments.length === 0 ? (
                    <EmptyState message="Nenhuma nota encontrada." />
                  ) : (
                    // `pb-2` evita que o último item da lista fique cortado
                    // pela borda inferior do container com rolagem.
                    <ul className="max-h-72 space-y-1 overflow-auto pr-1 pb-2">
                      {filteredDocuments.map((document) => (
                        <li key={document.id} className="flex items-center gap-1">
                          <input
                            type="checkbox"
                            checked={selectedPaths.includes(document.path)}
                            onChange={() => toggleSelectedPath(document.path)}
                            aria-label={`Selecionar ${document.path}`}
                            className="h-3 w-3 shrink-0 accent-primary cursor-pointer"
                          />
                          <button
                            type="button"
                            onClick={() => handleSelect(document.path)}
                            className={
                              document.path === selectedPath
                                ? "flex-1 min-w-0 rounded-md bg-secondary px-2 py-1.5 text-left text-xs font-medium text-secondary-foreground"
                                : "flex-1 min-w-0 rounded-md px-2 py-1.5 text-left text-xs hover:bg-accent text-muted-foreground hover:text-foreground transition-colors"
                            }
                          >
                            <div className="flex items-center gap-1.5">
                              <FileText className="h-3 w-3 shrink-0 text-primary" />
                              <span className="truncate font-medium">
                                {document.title || document.path}
                              </span>
                            </div>
                            <span className="block truncate pl-4.5 text-[10px] text-muted-foreground font-mono">
                              {document.path}
                            </span>
                          </button>
                          <button
                            type="button"
                            onClick={() => toggleFavorite(document.path)}
                            className="p-1 text-muted-foreground hover:text-amber-400 cursor-pointer"
                            title="Favoritar nota"
                          >
                            <Star
                              className={`h-3 w-3 ${
                                favorites.includes(document.path)
                                  ? "fill-amber-400 text-amber-400"
                                  : ""
                              }`}
                            />
                          </button>
                        </li>
                      ))}
                    </ul>
                  )
                }
              </ToolPayload>
            )}
          </div>

          <div className="mt-2 flex items-center justify-between gap-2">
            <span className="text-[10px] text-muted-foreground">
              {selectedPaths.length} selecionada(s)
            </span>
            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={selectedPaths.length === 0}
              onClick={handleExportSelected}
              className="gap-1 h-7 text-xs"
              title="Exportar as notas selecionadas como arquivos .md"
            >
              <Download className="h-3.5 w-3.5" />
              <span>Exportar selecionados</span>
            </Button>
          </div>
        </Panel>

        <Panel
          title="Tags do Vault"
          description={`${notesSummary.data?.total_tags ?? 0} tags indexadas`}
        >
          {(notesSummary.data?.tags ?? []).length === 0 ? (
            <EmptyState message="Nenhuma tag indexada." />
          ) : (
            <div className="flex flex-wrap gap-1.5 max-h-40 overflow-auto">
              {(notesSummary.data?.tags ?? []).map((t) => (
                <button
                  key={t.key}
                  type="button"
                  onClick={() =>
                    setSelectedTagFilter((prev) => (prev === t.key ? "" : t.key))
                  }
                  className={`inline-flex items-center gap-1 rounded-md border px-2 py-0.5 text-[11px] cursor-pointer transition-colors ${
                    selectedTagFilter === t.key
                      ? "border-primary bg-primary/15 text-primary font-semibold"
                      : "border-border bg-background text-muted-foreground hover:text-foreground"
                  }`}
                >
                  <span>{t.tag}</span>
                  <span className="text-[10px] opacity-70">{t.count}</span>
                </button>
              ))}
            </div>
          )}
        </Panel>

        <Panel
          title="Backlinks"
          description={`${noteTagsQuery.data?.backlinks?.length ?? 0} referências`}
        >
          <BacklinksList
            items={noteTagsQuery.data?.backlinks ?? []}
            onSelect={handleSelect}
            emptyMessage="Nenhum backlink."
          />
        </Panel>
      </div>

      {/* PAINEL CENTRAL: Editor Markdown com Números de Linha, YAML Colapsável e Wikilinks */}
      <div className="space-y-3 min-w-0">
        {isReadOnlyRepo && (
          <div className="flex items-center gap-2.5 rounded-lg border border-amber-500/40 bg-amber-500/10 p-3 text-xs text-amber-300">
            <Lock className="h-4 w-4 shrink-0 text-amber-400" />
            <div>
              <p className="font-semibold">Repositório Somente Leitura (ADR-069)</p>
              <p className="text-[11px] opacity-90">
                Arquivos em <code>{activeRepoId}</code> não podem ser modificados diretamente. Alterne para o <strong>Cérebro (repo_central)</strong> para criar ou editar notas.
              </p>
            </div>
          </div>
        )}

        {isProposalNote && (
          <div className="flex items-center gap-3 rounded-lg border border-amber-500/30 bg-amber-500/10 p-3 text-xs text-amber-300">
            <div>
              <p className="font-semibold">Proposta de Alteração (ADR-069)</p>
              <p className="text-[11px] opacity-90">
                Nota de revisão no Cérebro referenciando arquivos do repositório.
              </p>
            </div>
          </div>
        )}

        <div className="rounded-xl border border-border bg-card text-card-foreground shadow-xs overflow-hidden">
          {/* Cabeçalho */}
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-border bg-muted/40 px-3 py-2">
            <div className="flex items-center gap-2 min-w-0">
              <FileText className="h-4 w-4 text-primary shrink-0" />
              <span className="font-semibold text-xs truncate">
                {selectedPath || "Editor Markdown — Selecione ou crie uma nota"}
              </span>
              {isDirty && (
                <Badge variant="secondary" className="text-[10px] bg-amber-500/15 text-amber-400">
                  Alterado
                </Badge>
              )}
            </div>

            <div className="flex items-center gap-2">
              {saveFeedback && (
                <span
                  className={`text-xs font-medium ${
                    saveFeedback.startsWith("Erro") ? "text-destructive" : "text-emerald-400"
                  }`}
                >
                  {saveFeedback}
                </span>
              )}

              <div className="flex items-center rounded-lg border border-border bg-background p-0.5 text-xs">
                {(
                  [
                    { id: "read", label: "Leitura" },
                    { id: "split", label: "Split" },
                    { id: "edit", label: "Editor" },
                  ] as const
                ).map((m) => (
                  <button
                    key={m.id}
                    type="button"
                    aria-label={m.label}
                    title={m.label}
                    onClick={() => setViewMode(m.id)}
                    className={`flex items-center gap-1 rounded px-2 py-1 cursor-pointer ${
                      viewMode === m.id
                        ? "bg-primary text-primary-foreground font-medium"
                        : "text-muted-foreground hover:text-foreground"
                    }`}
                  >
                    {m.id === "read" && <Eye className="h-3.5 w-3.5" />}
                    <span>{m.label}</span>
                  </button>
                ))}
              </div>

              <Button
                type="button"
                size="sm"
                disabled={!selectedPath || isReadOnlyRepo || writeNoteMutation.isPending}
                onClick={handleExportCurrent}
                className="gap-1 h-7 text-xs"
                title="Exportar a nota aberta como arquivo .md"
              >
                <Download className="h-3.5 w-3.5" />
                <span>Exportar</span>
              </Button>

              <Button
                type="button"
                size="sm"
                disabled={!selectedPath || !isDirty || isReadOnlyRepo || writeNoteMutation.isPending}
                onClick={() => void handleSave()}
                className="gap-1 h-7 text-xs"
              >
                <Save className="h-3.5 w-3.5" />
                <span>{writeNoteMutation.isPending ? "Salvando…" : "Salvar"}</span>
              </Button>
            </div>
          </div>

          {/* Área de arrastar-e-soltar (ADR-076 D-1) */}
          <div className="border-b border-border bg-background px-3 py-2">
            <FileDropzone
              disabled={isReadOnlyRepo}
              onImport={handleDropImport}
              onError={(message) => setImportFeedback(message)}
            >
              <div className="flex flex-wrap items-center gap-x-2 gap-y-1 px-3 py-1.5 text-xs text-muted-foreground">
                <Upload className="h-3.5 w-3.5 shrink-0" />
                <span>
                  Arrastar arquivos ou pastas para importar em{" "}
                  <code className="font-mono">
                    {importDestinationFolder || "notes"}
                  </code>
                </span>
                <span className="text-[11px]">
                  — aceitos:{" "}
                  <code className="font-mono">
                    {ACCEPTED_EXTENSIONS.join(", ")}
                  </code>
                </span>
              </div>
            </FileDropzone>
            <div className="mt-1 flex flex-wrap items-center gap-1.5">
              <FilePicker
                disabled={isReadOnlyRepo}
                onImport={handleDropImport}
                onError={(message) => setImportFeedback(message)}
                label="Selecionar arquivos"
              />
              <FilePicker
                disabled={isReadOnlyRepo}
                onImport={handleDropImport}
                onError={(message) => setImportFeedback(message)}
                label="Selecionar pasta"
                directory
              />
            </div>
            {importFeedback && (
              <p
                role="status"
                className="mt-1 text-[11px] text-muted-foreground"
              >
                {importFeedback}
              </p>
            )}
          </div>

          {/* Toolbar Markdown sempre visível no modo edit/split */}
          {viewMode !== "read" && (
            <div className="flex flex-wrap items-center gap-1 border-b border-border bg-background px-3 py-1.5 text-xs relative">
              {MARKDOWN_TOOLBAR_ACTIONS.map((action) => (
                <React.Fragment key={action.id}>
                  <button
                    type="button"
                    disabled={isReadOnlyRepo}
                    onClick={() =>
                      insertFormat(action.before, action.after, action.placeholder)
                    }
                    className="rounded px-1.5 py-1 text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-40"
                    title={action.title}
                    aria-label={action.title}
                  >
                    <span className="font-mono text-[10px] font-bold leading-none">
                      {TOOLBAR_LABELS[action.id] ?? action.title}
                    </span>
                  </button>
                  {action.dividerAfter && <div className="h-4 w-px bg-border mx-0.5" />}
                </React.Fragment>
              ))}
              <button
                type="button"
                disabled={isReadOnlyRepo}
                onClick={() => {
                  insertFormat("[[", "", "")
                  setWikilinkQuery("")
                }}
                className="rounded px-1.5 py-0.5 font-mono text-[11px] font-semibold text-primary hover:bg-primary/10 disabled:opacity-40"
                title="Inserir [[Wikilink]] com autocomplete"
              >
                [[Wikilink]]
              </button>

              {/* Dropdown de autocomplete [[Wikilink]] */}
              {wikilinkQuery !== null && (
                <div className="absolute left-3 top-full z-30 mt-1 w-72 rounded-lg border border-border bg-popover p-1.5 shadow-xl">
                  <div className="flex items-center justify-between px-2 py-1 text-[10px] text-muted-foreground border-b border-border/60 mb-1">
                    <span>Sugestões de [[Wikilink]]</span>
                    <button
                      type="button"
                      onClick={() => setWikilinkQuery(null)}
                      className="hover:text-foreground cursor-pointer"
                    >
                      Fechar
                    </button>
                  </div>
                  {(wikilinkSuggestions.data ?? []).length === 0 ? (
                    <p className="px-2 py-1.5 text-[11px] text-muted-foreground">
                      Nenhuma nota correspondente.
                    </p>
                  ) : (
                    <ul className="max-h-44 overflow-y-auto space-y-0.5">
                      {(wikilinkSuggestions.data ?? []).map((s) => (
                        <li key={s.path}>
                          <button
                            type="button"
                            onClick={() => applyWikilinkSuggestion(s.path)}
                            className="w-full text-left rounded px-2 py-1 text-xs hover:bg-accent cursor-pointer"
                          >
                            <div className="font-medium truncate">{s.label}</div>
                            <div className="text-[10px] font-mono text-muted-foreground truncate">
                              {s.path}
                            </div>
                          </button>
                        </li>
                      ))}
                    </ul>
                  )}
                </div>
              )}
            </div>
          )}

          {/* Corpo do Editor */}
          {selectedPath === "" ? (
            <div className="p-6">
              <EmptyState message="Escolha um documento à esquerda ou clique em '+ Nova Nota' para criar uma nota no Cérebro." />
            </div>
          ) : note.isPending ? (
            <div className="p-6">
              <Loading />
            </div>
          ) : note.isError ? (
            <div className="p-6">
              <ErrorState message={note.error.message} />
            </div>
          ) : (
            <div className="p-3 space-y-3">
              {/* Bloco Frontmatter YAML Colapsável */}
              {parsedYaml && (
                <div className="rounded-lg border border-border bg-muted/30 text-xs">
                  <button
                    type="button"
                    onClick={() => setYamlExpanded((v) => !v)}
                    className="w-full flex items-center justify-between px-3 py-1.5 font-medium text-muted-foreground hover:text-foreground cursor-pointer"
                  >
                    <span className="flex items-center gap-1.5">
                      {yamlExpanded ? (
                        <ChevronDown className="h-3.5 w-3.5" />
                      ) : (
                        <ChevronRight className="h-3.5 w-3.5" />
                      )}
                      <span>Frontmatter YAML</span>
                    </span>
                    <span className="font-mono text-[10px]">{parsedYaml.category || "note"}</span>
                  </button>
                  {yamlExpanded && (
                    <div className="border-t border-border/60 px-3 py-2 grid grid-cols-1 sm:grid-cols-2 gap-2 text-[11px]">
                      <div>
                        <span className="text-muted-foreground">title:</span>{" "}
                        <span className="font-medium">{parsedYaml.title || "—"}</span>
                      </div>
                      <div>
                        <span className="text-muted-foreground">category:</span>{" "}
                        <span className="font-mono">{parsedYaml.category || "—"}</span>
                      </div>
                      <div className="sm:col-span-2">
                        <span className="text-muted-foreground">summary:</span>{" "}
                        <span>{parsedYaml.summary || "—"}</span>
                      </div>
                      <div className="sm:col-span-2 flex flex-wrap items-center gap-1">
                        <span className="text-muted-foreground">tags:</span>
                        {parsedYaml.tags.length === 0 ? (
                          <span>—</span>
                        ) : (
                          parsedYaml.tags.map((t) => (
                            <Badge key={t} variant="outline" className="text-[10px] py-0">
                              #{t}
                            </Badge>
                          ))
                        )}
                      </div>
                    </div>
                  )}
                </div>
              )}

              <div className={viewMode === "split" ? "grid gap-4 lg:grid-cols-2" : "w-full"}>
                {/* Editor com Gutter de Números de Linha */}
                {(viewMode === "split" || viewMode === "edit") && (
                  <div className="flex rounded-lg border border-border bg-background overflow-hidden min-h-[420px]">
                    <div
                      aria-hidden="true"
                      className="select-none bg-muted/40 border-r border-border px-2 py-2 text-right font-mono text-[11px] leading-relaxed text-muted-foreground min-w-[2.5rem]"
                    >
                      {Array.from({ length: lineCount }, (_, i) => (
                        <div key={i}>{i + 1}</div>
                      ))}
                    </div>
                    <Textarea
                      ref={textareaRef}
                      value={draftContent}
                      readOnly={isReadOnlyRepo}
                      onChange={handleContentChange}
                      rows={Math.max(20, lineCount)}
                      placeholder="Digite seu markdown aqui... Use [[ para autocomplete de wikilinks."
                      className="border-0 rounded-none focus-visible:ring-0 font-mono text-xs leading-relaxed resize-none min-h-[420px]"
                    />
                  </div>
                )}

                {/* Live Preview */}
                {(viewMode === "split" || viewMode === "read") && (
                  <div className="rounded-lg border border-border bg-card p-4 min-h-[420px] max-h-[700px] overflow-auto">
                    <NoteMarkdown content={draftContent} />
                  </div>
                )}
              </div>
            </div>
          )}
        </div>
      </div>

      {/* PAINEL DIREITO: Abas [Metadados], [Tags] (+ Nova Tag), [Backlinks] */}
      <div className="min-w-0 space-y-3">
        <Panel title="Inspetor da Nota" description="Metadados, Tags e Backlinks">
          <div className="grid grid-cols-3 gap-1 rounded-lg bg-muted p-0.5 text-[11px] mb-3">
            {(
              [
                { id: "metadata", label: "Metadados" },
                { id: "tags", label: "Tags" },
                { id: "backlinks", label: "Backlinks" },
              ] as const
            ).map((t) => (
              <button
                key={t.id}
                type="button"
                onClick={() => setInspectorTab(t.id)}
                className={`rounded px-2 py-1 font-medium transition-colors cursor-pointer ${
                  inspectorTab === t.id
                    ? "bg-background text-foreground shadow-2xs"
                    : "text-muted-foreground hover:text-foreground"
                }`}
              >
                {t.label}
              </button>
            ))}
          </div>

          {inspectorTab === "metadata" && (
            <div className="space-y-3">
              {selectedPath === "" ? (
                <EmptyState message="Selecione uma nota para ver metadados." />
              ) : metadata.isPending ? (
                <Loading />
              ) : metadata.isError ? (
                <ErrorState message={metadata.error.message} />
              ) : (
                <ToolPayload result={metadata.data}>
                  {(result) => (
                    <div className="divide-y divide-border text-xs">
                      <KeyValue label="Path" value={result.path} />
                      <KeyValue label="Título" value={result.title || "—"} />
                      <KeyValue label="Tamanho" value={formatBytes(result.size)} />
                      <KeyValue label="Modificado" value={formatUnixDate(result.mtime)} />
                    </div>
                  )}
                </ToolPayload>
              )}

              {selectedPath !== "" && outline.data?.structured && outline.data.structured.length > 0 && (
                <div className="pt-2 border-t border-border">
                  <p className="text-[11px] font-semibold text-muted-foreground mb-1.5">
                    Outline ({outline.data.structured.length})
                  </p>
                  <ul className="space-y-1">
                    {outline.data.structured.map((h, i) => (
                      <li
                        key={`${h.level}-${i}`}
                        style={{ paddingLeft: `${(h.level - 1) * 8}px` }}
                        className="text-xs truncate"
                      >
                        <span className="font-mono text-[10px] text-muted-foreground">h{h.level}</span>{" "}
                        {h.text}
                      </li>
                    ))}
                  </ul>
                </div>
              )}
            </div>
          )}

          {inspectorTab === "tags" && (
            <div className="space-y-3">
              <Input
                value={tagSearch}
                onChange={(e) => setTagSearch(e.target.value)}
                placeholder="Buscar tags..."
                className="h-8 text-xs"
              />

              <form onSubmit={handleAddTag} className="flex gap-1.5">
                <Input
                  value={newTagInput}
                  disabled={!selectedPath || isReadOnlyRepo}
                  onChange={(e) => setNewTagInput(e.target.value)}
                  placeholder="#nova-tag"
                  className="h-8 text-xs font-mono"
                />
                <Button
                  type="submit"
                  size="sm"
                  disabled={!selectedPath || !newTagInput.trim() || isReadOnlyRepo || addNoteTagMutation.isPending}
                  className="h-8 px-2.5 text-xs shrink-0"
                >
                  + Nova Tag
                </Button>
              </form>

              {visibleTags.length === 0 ? (
                <EmptyState message="Nenhuma tag associada." />
              ) : (
                <div className="flex flex-wrap gap-1.5">
                  {visibleTags.map((t) => (
                    <Badge key={t.key} variant="secondary" className="gap-1 text-xs">
                      <span>{t.tag}</span>
                      <span className="text-[10px] opacity-70">{t.count}</span>
                    </Badge>
                  ))}
                </div>
              )}
            </div>
          )}

          {inspectorTab === "backlinks" && (
            <BacklinksList
              items={noteTagsQuery.data?.backlinks ?? []}
              onSelect={handleSelect}
              emptyMessage="Nenhum backlink encontrado para esta nota ou tag."
            />
          )}
        </Panel>
      </div>

      {/* Modal de Criação de Nova Nota */}
      {newNoteOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-background/80 backdrop-blur-xs p-4">
          <div className="w-full max-w-md rounded-xl border border-border bg-card p-6 shadow-lg">
            <h3 className="text-base font-semibold text-foreground mb-1">
              Criar Nova Nota no Cérebro
            </h3>
            <p className="text-xs text-muted-foreground mb-4">
              Caminhos devem ser relativos à raiz do vault (ex: notes/assunto.md).
            </p>

            <form onSubmit={handleCreateNewNote} className="space-y-3">
              <div>
                <label className="block text-xs font-medium text-foreground mb-1">
                  Caminho do Arquivo (relativo)
                </label>
                <Input
                  placeholder="notes/meu-novo-assunto.md"
                  value={newNotePath}
                  onChange={(e) => {
                    setNewNotePath(e.target.value)
                    setNewNoteError(null)
                  }}
                  className="font-mono text-xs"
                />
                {newNoteError && (
                  <p role="alert" className="mt-1 text-xs text-destructive">
                    {newNoteError}
                  </p>
                )}
              </div>

              <div>
                <label className="block text-xs font-medium text-foreground mb-1">
                  Título
                </label>
                <Input
                  placeholder="Ex: Arquitetura de Comunicação MCP"
                  value={newNoteTitle}
                  onChange={(e) => setNewNoteTitle(e.target.value)}
                  className="text-xs"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-foreground mb-1">
                  Categoria (Taxonomia L0)
                </label>
                <select
                  value={newNoteCategory}
                  onChange={(e) => setNewNoteCategory(e.target.value)}
                  className="w-full rounded-lg border border-input bg-background px-2.5 py-1.5 text-xs outline-none"
                >
                  <option value="memory">memory (conceito, lição)</option>
                  <option value="resource">resource (referência, spec)</option>
                  <option value="skill">skill (guia de instrução)</option>
                </select>
              </div>

              <div>
                <label className="block text-xs font-medium text-foreground mb-1">
                  Tags (separadas por vírgula)
                </label>
                <Input
                  placeholder="mcp, arquitetura, obsidian"
                  value={newNoteTags}
                  onChange={(e) => setNewNoteTags(e.target.value)}
                  className="text-xs"
                />
              </div>

              <div className="flex justify-end gap-2 pt-2">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => setNewNoteOpen(false)}
                >
                  Cancelar
                </Button>
                <Button type="submit" size="sm" disabled={writeNoteMutation.isPending}>
                  {writeNoteMutation.isPending ? "Criando…" : "Criar Nota"}
                </Button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Diálogo de conflito de importação (ADR-076 D-3) */}
      <ImportConflictDialog
        conflict={importConflict}
        pending={
          pendingImport
            ? pendingImport.entries.filter(
                (entry) =>
                  entry.conflict && !pendingImport.resolutions.has(entry.path)
              ).length
            : 0
        }
        onResolve={handleResolveConflict}
        onCancel={() => {
          setPendingImport(null)
          setImportConflict(null)
          setImportFeedback("Importação cancelada.")
        }}
      />
    </div>
  )
}

function NotesError({ error }: ErrorComponentProps) {
  return (
    <ErrorState
      title="Erro na rota de Notas"
      message={describeUnknownError(error)}
    />
  )
}
