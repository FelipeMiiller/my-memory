import * as React from "react"
import { createFileRoute, useNavigate } from "@tanstack/react-router"
import type { ErrorComponentProps } from "@tanstack/react-router"
import {
  FileText,
  Plus,
  Save,
  Eye,
  Columns2,
  Code,
  Bold,
  Italic,
  Strikethrough,
  Heading2,
  Heading3,
  Braces,
  Type,
  ChevronDown,
  ChevronRight,
  Star,
  Tag,
  Link2,
  Lock,
  GitPullRequest,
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
import { formatBytes, formatUnixDate } from "@/lib/format"
import { describeUnknownError } from "@/lib/errors"
import { validateNotesSearch } from "@/lib/note-search"
import {
  useFileMetadata,
  useNoteContent,
  useNoteOutline,
  useVaultFiles,
  useWriteNote,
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

interface ParsedFrontmatter {
  title?: string
  category?: string
  summary?: string
  tags: string[]
  raw: string
}

function parseFrontmatter(content: string): ParsedFrontmatter | null {
  const normalized = content.replace(/\r\n/g, "\n")
  if (!normalized.startsWith("---\n")) return null
  const endIdx = normalized.indexOf("\n---\n", 4)
  if (endIdx === -1) return null
  const raw = normalized.slice(4, endIdx)
  const result: ParsedFrontmatter = { tags: [], raw }
  for (const line of raw.split("\n")) {
    const trimmed = line.trim()
    if (trimmed.startsWith("title:")) {
      result.title = trimmed.slice(6).trim().replace(/^["']|["']$/g, "")
    } else if (trimmed.startsWith("category:")) {
      result.category = trimmed.slice(9).trim().replace(/^["']|["']$/g, "")
    } else if (trimmed.startsWith("summary:")) {
      result.summary = trimmed.slice(8).trim().replace(/^["']|["']$/g, "")
    } else if (trimmed.startsWith("tags:")) {
      const val = trimmed.slice(5).trim().replace(/^\[|\]$/g, "")
      result.tags = val
        .split(",")
        .map((t) => t.trim().replace(/^["']|["']$/g, ""))
        .filter(Boolean)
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

function NotesRoute() {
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
  const notesSummary = useNotesSummary(
    activeScope === "central" ? "repo_central" : activeRepoId,
    folderFilter
  )
  const note = useNoteContent(selectedPath)
  const outline = useNoteOutline(selectedPath)
  const metadata = useFileMetadata(selectedPath)
  const writeNoteMutation = useWriteNote()

  // Estado do Editor FrankMD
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

    const start = textarea.selectionStart
    const end = textarea.selectionEnd
    const selectedText = draftContent.substring(start, end)
    const textToInsert = selectedText || placeholder

    const newContent =
      draftContent.substring(0, start) +
      before +
      textToInsert +
      after +
      draftContent.substring(end)

    setDraftState({
      path: selectedPath,
      content: newContent,
      dirty: true,
      baseline: loadedContent,
    })

    setTimeout(() => {
      textarea.focus()
      const newCursorPos = start + before.length + textToInsert.length
      textarea.setSelectionRange(newCursorPos, newCursorPos)
    }, 0)
  }

  async function handleCreateNewNote(e: React.FormEvent) {
    e.preventDefault()
    if (isReadOnlyRepo) return
    let path = newNotePath.trim()
    if (!path) return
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
      setDraftState(null)
      setFeedbackState(null)
      selectPath(path)
      void navigate({ to: "/notes", search: { path, anchor: "", block: "" } })
    } catch (err: unknown) {
      alert(`Erro ao criar nota: ${err instanceof Error ? err.message : String(err)}`)
    }
  }

  async function handleAddTag(e: React.FormEvent) {
    e.preventDefault()
    const tag = newTagInput.trim()
    if (!tag || !selectedPath || isReadOnlyRepo) return
    try {
      await addNoteTagMutation.mutateAsync({ path: selectedPath, tag })
      setNewTagInput("")
    } catch {
      // handled by mutation state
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
    <div className="grid gap-3 lg:grid-cols-[16rem_1fr_17rem]">
      {/* PAINEL ESQUERDO: + Nova Nota, Filtros, Tags e Documentos */}
      <div className="space-y-3">
        <Panel
          title="Cérebro & Notas"
          description={`${notesSummary.data?.total_notes ?? files.data?.structured?.length ?? 0} notas`}
          actions={
            <Button
              type="button"
              size="sm"
              disabled={isReadOnlyRepo}
              onClick={() => setNewNoteOpen(true)}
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
                  className={`rounded px-2 py-1 font-medium transition-colors cursor-pointer ${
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
                    <ul className="max-h-72 space-y-1 overflow-auto pr-1">
                      {filteredDocuments.map((document) => (
                        <li key={document.id} className="flex items-center gap-1">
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
      </div>

      {/* PAINEL CENTRAL: Editor FrankMD com Números de Linha, YAML Colapsável e Wikilinks */}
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
            <GitPullRequest className="h-4 w-4 shrink-0 text-amber-500" />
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
                {selectedPath || "Editor FrankMD — Selecione ou crie uma nota"}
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
                    { id: "read", icon: Eye, label: "Leitura" },
                    { id: "split", icon: Columns2, label: "Split" },
                    { id: "edit", icon: Code, label: "Editor" },
                  ] as const
                ).map((m) => (
                  <button
                    key={m.id}
                    type="button"
                    onClick={() => setViewMode(m.id)}
                    className={`flex items-center gap-1 rounded px-2 py-1 cursor-pointer ${
                      viewMode === m.id
                        ? "bg-primary text-primary-foreground font-medium"
                        : "text-muted-foreground hover:text-foreground"
                    }`}
                  >
                    <m.icon className="h-3.5 w-3.5" />
                    <span className="hidden sm:inline">{m.label}</span>
                  </button>
                ))}
              </div>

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

          {/* Toolbar FrankMD sempre visível no modo edit/split */}
          {viewMode !== "read" && (
            <div className="flex flex-wrap items-center gap-1 border-b border-border bg-background px-3 py-1.5 text-xs relative">
              <button
                type="button"
                disabled={isReadOnlyRepo}
                onClick={() => insertFormat("## ", "", "Título H2")}
                className="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-40"
                title="H2"
              >
                <Heading2 className="h-3.5 w-3.5" />
              </button>
              <button
                type="button"
                disabled={isReadOnlyRepo}
                onClick={() => insertFormat("### ", "", "Título H3")}
                className="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-40"
                title="H3"
              >
                <Heading3 className="h-3.5 w-3.5" />
              </button>
              <div className="h-4 w-px bg-border mx-0.5" />
              <button
                type="button"
                disabled={isReadOnlyRepo}
                onClick={() => insertFormat("**", "**", "negrito")}
                className="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-40"
                title="Negrito (B)"
              >
                <Bold className="h-3.5 w-3.5" />
              </button>
              <button
                type="button"
                disabled={isReadOnlyRepo}
                onClick={() => insertFormat("*", "*", "itálico")}
                className="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-40"
                title="Itálico (I)"
              >
                <Italic className="h-3.5 w-3.5" />
              </button>
              <button
                type="button"
                disabled={isReadOnlyRepo}
                onClick={() => insertFormat("~~", "~~", "tachado")}
                className="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-40"
                title="Tachado (S)"
              >
                <Strikethrough className="h-3.5 w-3.5" />
              </button>
              <div className="h-4 w-px bg-border mx-0.5" />
              <button
                type="button"
                disabled={isReadOnlyRepo}
                onClick={() => insertFormat("`", "`", "código")}
                className="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-40"
                title="Código (</>)"
              >
                <Code className="h-3.5 w-3.5" />
              </button>
              <button
                type="button"
                disabled={isReadOnlyRepo}
                onClick={() => insertFormat("```json\n", "\n```", "{}")}
                className="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-40"
                title="Bloco Estruturado ({})"
              >
                <Braces className="h-3.5 w-3.5" />
              </button>
              <button
                type="button"
                disabled={isReadOnlyRepo}
                onClick={() => insertFormat("> [!NOTE]\n> ", "", "Texto")}
                className="rounded p-1 text-muted-foreground hover:bg-muted hover:text-foreground disabled:opacity-40"
                title="Callout / Texto (T)"
              >
                <Type className="h-3.5 w-3.5" />
              </button>
              <div className="h-4 w-px bg-border mx-0.5" />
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
      <div className="space-y-3">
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
                      <Tag className="h-3 w-3 text-primary" />
                      <span>{t.tag}</span>
                      <span className="text-[10px] opacity-70">{t.count}</span>
                    </Badge>
                  ))}
                </div>
              )}
            </div>
          )}

          {inspectorTab === "backlinks" && (
            <div className="space-y-2">
              {(noteTagsQuery.data?.backlinks ?? []).length === 0 ? (
                <EmptyState message="Nenhum backlink encontrado para esta nota ou tag." />
              ) : (
                <ul className="space-y-1">
                  {(noteTagsQuery.data?.backlinks ?? []).map((bl) => (
                    <li key={bl.id}>
                      <button
                        type="button"
                        onClick={() => handleSelect(bl.path)}
                        className="w-full flex items-center gap-1.5 rounded-md border border-border/60 px-2.5 py-1.5 text-left text-xs hover:bg-accent cursor-pointer"
                      >
                        <Link2 className="h-3.5 w-3.5 shrink-0 text-primary" />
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
              )}
            </div>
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
                  required
                  placeholder="notes/meu-novo-assunto.md"
                  value={newNotePath}
                  onChange={(e) => setNewNotePath(e.target.value)}
                  className="font-mono text-xs"
                />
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
