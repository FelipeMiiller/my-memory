import * as React from "react"
import {
  AlertCircle,
  Check,
  ChevronDown,
  ChevronRight,
  Crosshair,
  Layers,
  Mic,
  Save,
  Send,
  Sparkles,
  Wrench,
  X,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Textarea } from "@/components/ui/textarea"
import { Switch } from "@/components/ui/switch"
import { ScrollArea } from "@/components/ui/scroll-area"
import { ProposalLinkField } from "@/components/proposal-link-field"
import { callTool } from "@/lib/mcp-client"
import {
  cortexChat,
  useCortexConfig,
  useCortexSkills,
  useCortexTaskAction,
  useCortexTasks,
  useUpdateCortexConfig,
  type AutonomyMode,
} from "@/lib/cortex-client"
import { useWriteNote } from "@/lib/queries"
import { sanitizeCapturedHtml } from "@/lib/sanitize"
import { useViewerStore } from "@/store/viewer-store"

export interface CortexAssistantProps {
  mode?: "sidepanel" | "full"
}

export type DomActionName =
  | "browser_click"
  | "browser_fill"
  | "browser_scroll"
  | "browser_inspect_state"

interface ToolCallInfo {
  tool: string
  params: Record<string, unknown>
  status: "executing" | "done" | "error"
  resultSummary?: string
}

interface ProposalData {
  path: string
  category: string
  tags: string[]
  summary: string
  body: string
  /** URL de origem da captura — vai para o frontmatter (ADR-075 D-4). */
  source?: string
  /** Instante da captura (ISO-8601) — vai para o frontmatter. */
  capturedAt?: string
  /** Título do documento ao qual a anotação será vinculada (opcional). */
  linkedDocument?: string
  /** Status da indexação devolvido pela tool (`created`, `updated`, ...). */
  indexStatus?: string
  saved?: boolean
  error?: string
}

interface DomGateData {
  action: DomActionName
  params: Record<string, unknown>
  status: "pending" | "approved" | "rejected"
  result?: string
  error?: string
}

interface Message {
  id: string
  sender: "user" | "cortex"
  time: string
  content: string
  type?: "text" | "proposal" | "tool_call" | "dom_gate"
  toolCall?: ToolCallInfo
  proposalData?: ProposalData
  domGate?: DomGateData
}

interface CapturedPageData {
  title: string
  url: string
  domain: string
  selection: string
  contextText: string
  fullText: string
  html: string
  links: Array<{ text: string; href: string }>
  media: Array<{ alt: string; src: string }>
  wordCount: number
  collapsedCount: number
  screenshotDataUrl?: string
}

interface SpeechRecognitionLike {
  lang: string
  continuous: boolean
  interimResults: boolean
  onresult: ((event: { results: ArrayLike<ArrayLike<{ transcript: string }>> }) => void) | null
  onerror: ((event: { error: string }) => void) | null
  start: () => void
  stop: () => void
}

type ChromeRuntimeReply = {
  ok?: boolean
  data?: CapturedPageData
  error?: string
  dataUrl?: string
  action?: string
  state?: unknown
}

type ChromeApis = {
  runtime?: {
    sendMessage: (
      message: Record<string, unknown>,
      callback?: (response: ChromeRuntimeReply) => void
    ) => void
    lastError?: { message?: string }
  }
}

const rawResultSchema = {
  safeParse: (data: unknown) => ({ success: true as const, data }),
}

/**
 * Extrai o status da indexação do texto devolvido por `memory_write_note`.
 *
 * A tool responde em Markdown, com a linha
 * `- **Status da Indexação:** \`created\` (duração: 1ms)`. O card de proposta
 * mostra esse status para que o usuário veja que a anotação **entrou** no
 * banco — e não apenas que um arquivo apareceu no disco (ADR-075 D-1).
 */
export function extractIndexStatus(toolText: string): string | undefined {
  const match = /Status da Indexação:\*\*\s*`?([a-z_]+)`?/i.exec(toolText ?? "")
  return match ? match[1] : undefined
}

const C_MODAL =
  "absolute inset-x-2 bottom-2 bg-[#1F2937] border-2 border-[#A855F7]/60 rounded-xl p-3 shadow-2xl z-30 flex flex-col gap-2.5"
const C_INPUT =
  "w-full bg-[#0B0D14] border border-[#374151] rounded px-2 py-1 text-[10px] text-white focus:border-[#A855F7] outline-none"
const C_BTN_PRIMARY = "h-7 text-xs bg-[#A855F7] hover:bg-[#9333EA] text-white gap-1"
const C_PANEL_BAR = "px-3 py-2 bg-[#111827]/95 border-b border-[#374151] text-[10px] shrink-0"
const C_CHIP =
  "flex items-center gap-1 text-[10px] text-purple-300 hover:text-white bg-[#1F2937] border border-[#374151] rounded px-2 py-0.5 cursor-pointer"

const AUTONOMY_OPTS = [
  { id: "assisted", label: "Assistido" },
  { id: "confirmation", label: "Confirmação" },
  { id: "autonomous", label: "Autônomo" },
] as const

const CAPTURE_MODES = [
  { id: "selection", title: "Seleção", desc: "Trecho destacado" },
  { id: "context", title: "Contexto", desc: "Conteúdo principal", badge: "Padrão" },
  { id: "full", title: "Página Inteira", desc: "Artigo completo" },
] as const

const PREVIEW_TABS = ["resumo", "texto", "html", "links", "midias"] as const
const WAVE_BARS = [40, 70, 30, 90, 60, 100, 45, 80, 65, 95, 50, 85, 30, 75, 55, 90]

function nowTime(): string {
  return new Date().toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" })
}

function getChromeApis(): ChromeApis | null {
  if (typeof window === "undefined") return null
  return (window as unknown as { chrome?: ChromeApis }).chrome ?? null
}

function sendChromeMessage(message: Record<string, unknown>): Promise<ChromeRuntimeReply | null> {
  return new Promise((resolve) => {
    const chromeApis = getChromeApis()
    if (!chromeApis?.runtime?.sendMessage) {
      resolve(null)
      return
    }
    try {
      chromeApis.runtime.sendMessage(message, (reply) => {
        if (chromeApis.runtime?.lastError) {
          resolve({ ok: false, error: chromeApis.runtime.lastError.message })
          return
        }
        resolve(reply ?? null)
      })
    } catch (err) {
      resolve({ ok: false, error: err instanceof Error ? err.message : String(err) })
    }
  })
}

export function sendDomAction(
  action: DomActionName,
  params: Record<string, unknown> = {}
): Promise<ChromeRuntimeReply> {
  return sendChromeMessage({ type: "DOM_ACTION", action, params }).then(
    (reply) => reply ?? { ok: false, error: "Extensão Chrome indisponível para ação DOM." }
  )
}

function extractCurrentPageDOM(expand: boolean): CapturedPageData {
  if (expand) {
    for (const btn of Array.from(document.querySelectorAll("button, a"))) {
      if (/ver mais|see more|comentário|comments|replies/i.test(btn.textContent || "")) {
        try {
          ;(btn as HTMLElement).click()
        } catch {
          // ignore
        }
      }
    }
  }
  const selection = window.getSelection()?.toString().trim() || ""
  const mainEl =
    (document.querySelector("main, article, [role='main']") as HTMLElement | null) ||
    document.body
  const rawText = (mainEl?.innerText || document.body?.innerText || "").trim()
  const rawHtml = mainEl?.innerHTML || ""
  return {
    title: document.title || "Página sem título",
    url: window.location.href,
    domain: window.location.hostname || "local",
    selection,
    contextText: rawText.slice(0, 4000),
    fullText: (document.body?.innerText || "").trim().slice(0, 8000),
    html:
      typeof sanitizeCapturedHtml === "function"
        ? sanitizeCapturedHtml(rawHtml, 6000)
        : rawHtml.slice(0, 6000),
    links: Array.from(document.querySelectorAll("a[href]"))
      .slice(0, 15)
      .map((a) => ({
        text: (a.textContent || "").trim() || a.getAttribute("href") || "",
        href: (a as HTMLAnchorElement).href,
      }))
      .filter((l) => l.href.startsWith("http")),
    media: Array.from(document.querySelectorAll("img[src]"))
      .slice(0, 10)
      .map((img) => ({
        alt: (img as HTMLImageElement).alt || "Imagem da página",
        src: (img as HTMLImageElement).src,
      })),
    wordCount: rawText.split(/\s+/).filter(Boolean).length,
    collapsedCount: Array.from(document.querySelectorAll("button")).filter((b) =>
      /ver mais|see more|comentário|comment|replies/i.test(b.textContent || "")
    ).length,
  }
}

export function CortexAssistant({ mode: _mode = "sidepanel" }: CortexAssistantProps) {
  const [activeModal, setActiveModal] = React.useState<
    "none" | "recording" | "review-voice" | "smart-capture" | "preview-capture"
  >("none")
  const [messages, setMessages] = React.useState<Message[]>(() => [
    {
      id: "welcome",
      sender: "cortex",
      time: nowTime(),
      content:
        "Olá! Sou o **Cortex**, seu assistente conectado ao **Cérebro (MCP)** e ao navegador. Posso buscar notas e código no repositório, capturar o conteúdo desta página ou propor novas notas para o seu cofre.",
    },
  ])
  const [inputText, setInputText] = React.useState("")
  const [isSending, setIsSending] = React.useState(false)
  const [copiedId, setCopiedId] = React.useState<string | null>(null)

  const [recordingSeconds, setRecordingSeconds] = React.useState(0)
  const [transcribedDraft, setTranscribedDraft] = React.useState("")
  const [voiceEditable, setVoiceEditable] = React.useState(false)
  const [voiceError, setVoiceError] = React.useState<string | null>(null)
  const recognitionRef = React.useRef<SpeechRecognitionLike | null>(null)
  const voiceTextareaRef = React.useRef<HTMLTextAreaElement>(null)

  const [captureMode, setCaptureMode] = React.useState<"selection" | "context" | "full">("context")
  const [expandComments, setExpandComments] = React.useState(false)
  const [previewTab, setPreviewTab] = React.useState<(typeof PREVIEW_TABS)[number]>("resumo")
  const [capturedData, setCapturedData] = React.useState<CapturedPageData | null>(null)
  const [attachedContext, setAttachedContext] = React.useState<CapturedPageData | null>(null)
  const [isCapturing, setIsCapturing] = React.useState(false)
  const [screenshotUrl, setScreenshotUrl] = React.useState<string | null>(null)
  const [screenshotError, setScreenshotError] = React.useState<string | null>(null)

  const [expandedPreviewIds, setExpandedPreviewIds] = React.useState<Record<string, boolean>>({})
  const writeNoteMutation = useWriteNote()
  const scrollEndRef = React.useRef<HTMLDivElement>(null)

  const [sessionId, setSessionId] = React.useState("")
  const [localAutonomy, setLocalAutonomy] = React.useState<AutonomyMode>("confirmation")
  const [skillsOpen, setSkillsOpen] = React.useState(false)
  const [domPanelOpen, setDomPanelOpen] = React.useState(false)
  const [domSelector, setDomSelector] = React.useState("")
  const [domValue, setDomValue] = React.useState("")
  const cortexConfig = useCortexConfig()
  const updateConfigMutation = useUpdateCortexConfig()
  const cortexTasks = useCortexTasks(sessionId || undefined)
  const taskActionMutation = useCortexTaskAction()
  const cortexSkills = useCortexSkills()

  const activeRepoId = useViewerStore((s) => s.activeRepoId)
  const activeAutonomy: AutonomyMode = cortexConfig.data?.autonomy ?? localAutonomy
  const activeTasks = React.useMemo(
    () =>
      (cortexTasks.data ?? []).filter(
        (t) => t.status === "planning" || t.status === "running" || t.status === "paused"
      ),
    [cortexTasks.data]
  )

  React.useEffect(() => {
    scrollEndRef.current?.scrollIntoView({ behavior: "smooth" })
  }, [messages])

  React.useEffect(() => {
    if (activeModal !== "recording") return
    const timer = setInterval(() => setRecordingSeconds((p) => p + 1), 1000)
    return () => clearInterval(timer)
  }, [activeModal])

  function handleChangeAutonomy(mode: AutonomyMode) {
    setLocalAutonomy(mode)
    updateConfigMutation.mutate({ autonomy: mode })
  }

  function handleCopy(text: string, id: string) {
    void navigator.clipboard.writeText(text)
    setCopiedId(id)
    setTimeout(() => setCopiedId(null), 2000)
  }

  function handleStartRecording() {
    setVoiceError(null)
    setRecordingSeconds(0)
    setTranscribedDraft("")
    setVoiceEditable(false)
    setActiveModal("recording")

    const w = typeof window !== "undefined" ? (window as unknown as Record<string, unknown>) : {}
    const Ctor = (w.SpeechRecognition || w.webkitSpeechRecognition || null) as
      | (new () => SpeechRecognitionLike)
      | null
    if (!Ctor) {
      setVoiceError(
        "Reconhecimento de voz nativo não suportado neste ambiente. Você poderá digitar na revisão."
      )
      return
    }
    try {
      const rec = new Ctor()
      rec.lang = "pt-BR"
      rec.continuous = true
      rec.interimResults = true
      rec.onresult = (event) => {
        let full = ""
        for (let i = 0; i < event.results.length; i++) full += event.results[i][0].transcript + " "
        setTranscribedDraft(full.trim())
      }
      rec.onerror = (ev) => setVoiceError(`Microfone: ${ev.error}`)
      rec.start()
      recognitionRef.current = rec
    } catch {
      setVoiceError("Não foi possível acessar o microfone. Você pode revisar ou digitar manualmente.")
    }
  }

  function handleStopRecording() {
    try {
      recognitionRef.current?.stop()
    } catch {
      // ignore
    }
    recognitionRef.current = null
    setActiveModal("review-voice")
  }

  function captureActiveTab(
    mode: "selection" | "context" | "full",
    expand: boolean,
    nextModal: "smart-capture" | "preview-capture"
  ) {
    setIsCapturing(true)
    const finish = (data: CapturedPageData | null) => {
      if (data) {
        setCapturedData({ ...data, html: sanitizeCapturedHtml(data.html || "", 6000) })
      }
      setIsCapturing(false)
      setActiveModal(nextModal)
    }

    const chromeApis = getChromeApis()
    if (!chromeApis?.runtime?.sendMessage) {
      finish(extractCurrentPageDOM(expand))
      return
    }

    void sendChromeMessage({ type: "SMART_CAPTURE", mode, expandComments: expand })
      .then((reply) => {
        if (reply?.ok && reply.data) {
          finish(reply.data)
          return
        }
        if (nextModal === "smart-capture") {
          finish({
            title: "Página protegida pelo Chrome",
            url: "",
            domain: "chrome",
            selection: "",
            contextText:
              reply?.error || "Esta aba (ex.: chrome://) não permite injeção de script de leitura.",
            fullText: "",
            html: "",
            links: [],
            media: [],
            wordCount: 0,
            collapsedCount: 0,
          })
          return
        }
        finish(null)
      })
      .catch(() => finish(nextModal === "smart-capture" ? extractCurrentPageDOM(false) : null))
  }

  async function handleCaptureScreenshot() {
    setScreenshotError(null)
    const reply = await sendChromeMessage({ type: "CAPTURE_VISIBLE_TAB", format: "png" })
    if (reply?.ok && reply.dataUrl) setScreenshotUrl(reply.dataUrl)
    else setScreenshotError(reply?.error || "Falha ao capturar screenshot da aba.")
  }

  async function executeDomActionNow(
    action: DomActionName,
    params: Record<string, unknown>,
    gateMsgId?: string
  ) {
    const res = await sendDomAction(action, params)
    const summary = res.ok
      ? JSON.stringify(res.state ?? res, null, 0).slice(0, 280)
      : res.error || "Erro ao executar ação DOM"

    if (gateMsgId) {
      setMessages((prev) =>
        prev.map((m) =>
          m.id === gateMsgId && m.domGate
            ? {
                ...m,
                domGate: {
                  ...m.domGate,
                  status: "approved",
                  result: res.ok ? summary : undefined,
                  error: res.ok ? undefined : summary,
                },
              }
            : m
        )
      )
      return
    }
    setMessages((prev) => [
      ...prev,
      {
        id: `msg-dom-${Date.now()}`,
        sender: "cortex",
        time: nowTime(),
        type: "tool_call",
        content: `Ação DOM ${action}`,
        toolCall: { tool: action, params, status: res.ok ? "done" : "error", resultSummary: summary },
      },
    ])
  }

  function requestDomAction(action: DomActionName, params: Record<string, unknown> = {}) {
    if (action === "browser_inspect_state" || activeAutonomy === "autonomous") {
      void executeDomActionNow(action, params)
      return
    }
    setMessages((prev) => [
      ...prev,
      {
        id: `msg-dom-gate-${Date.now()}`,
        sender: "cortex",
        time: nowTime(),
        type: "dom_gate",
        content: `Aprovação necessária (${activeAutonomy}) para ação DOM:`,
        domGate: { action, params, status: "pending" },
      },
    ])
  }

  function updateProposal(msgId: string, patch: Partial<ProposalData>) {
    setMessages((prev) =>
      prev.map((m) =>
        m.id === msgId && m.proposalData ? { ...m, proposalData: { ...m.proposalData, ...patch } } : m
      )
    )
  }

  async function handleConfirmSaveMemory(msgId: string, proposal: ProposalData) {
    try {
      const title = proposal.path.split("/").pop()?.replace(/\.md$/, "") || "Nota Capturada"
      // Frontmatter canônico (skill `my-memory-format` §1) + proveniência
      // (ADR-075 D-4): a origem e o instante da captura são metadados, não
      // conteúdo — o corpo fica limpo para a anotação em si.
      const frontmatter: string[] = [
        "---",
        `title: "${title}"`,
        `category: ${proposal.category}`,
        `tags: [${proposal.tags.map((t) => t.replace(/^#/, "")).join(", ")}]`,
        `summary: "${proposal.summary.replace(/"/g, '\\"')}"`,
      ]
      if (proposal.source) {
        frontmatter.push(`source: "${proposal.source.replace(/"/g, '\\"')}"`)
      }
      if (proposal.capturedAt) {
        frontmatter.push(`captured_at: "${proposal.capturedAt}"`)
      }
      frontmatter.push("---")

      const fullContent = [
        ...frontmatter,
        "",
        `# ${title}`,
        "",
        proposal.body || proposal.summary,
        "",
      ].join("\n")

      const result = await writeNoteMutation.mutateAsync({
        path: proposal.path,
        title,
        content: fullContent,
        tags: proposal.tags.map((t) => t.replace(/^#/, "")),
        noteType: proposal.category,
        // Vínculo opcional a um documento existente (ADR-075 D-2). Sem
        // vínculo, a anotação é gravada avulsa — e persiste igual.
        ...(proposal.linkedDocument
          ? { relations: [{ target: proposal.linkedDocument, relation: "links_to" }] }
          : {}),
        overwrite: true,
        repository: "repo_central",
      })
      updateProposal(msgId, {
        saved: true,
        error: undefined,
        indexStatus: extractIndexStatus(result.text),
      })
    } catch (err) {
      updateProposal(msgId, {
        saved: false,
        error: err instanceof Error ? err.message : String(err),
      })
    }
  }

  function buildFallbackProposal(text: string, time: string): Message {
    const slug = (attachedContext?.title || text)
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, "-")
      .replace(/^-|-$/g, "")
      .slice(0, 40)
    const dateStr = new Date().toISOString().slice(0, 10)
    return {
      id: `msg-prop-${Date.now()}`,
      sender: "cortex",
      time,
      type: "proposal",
      content: "Proposta de memória (ADR-069). Revise antes de gravar:",
      proposalData: {
        path: `notes/capturas/${dateStr}-${slug || "nota"}.md`,
        category: "memory",
        tags: ["#captura", "#cortex"],
        summary: attachedContext?.contextText.slice(0, 220) || text,
        body: attachedContext
          ? attachedContext.contextText.slice(0, 1500)
          : text,
        source: attachedContext?.url,
        capturedAt: new Date().toISOString(),
      },
    }
  }

  async function handleSendMessage(textToSend?: string) {
    const text = (textToSend ?? inputText).trim()
    if (!text || isSending) return

    const time = nowTime()
    setMessages((prev) => [
      ...prev,
      {
        id: `msg-${Date.now()}`,
        sender: "user",
        time,
        content: attachedContext ? `${text}\n\n[Contexto anexado: ${attachedContext.title}]` : text,
      },
    ])
    setInputText("")
    setActiveModal("none")
    setIsSending(true)

    const lower = text.toLowerCase()
    try {
      const chatRes = await cortexChat({
        session_id: sessionId || undefined,
        repository: activeRepoId,
        message: text,
        page_context: attachedContext
          ? {
              title: attachedContext.title,
              url: attachedContext.url,
              domain: attachedContext.domain,
              text: attachedContext.contextText,
            }
          : undefined,
        autonomy: activeAutonomy,
      })
      if (chatRes.session_id) setSessionId(chatRes.session_id)

      const incoming: Message[] = []
      const baseTs = Date.now()
      for (const [idx, tc] of (chatRes.tool_calls ?? []).entries()) {
        if (
          (tc.tool === "browser_click" ||
            tc.tool === "browser_fill" ||
            tc.tool === "browser_scroll" ||
            tc.tool === "browser_inspect_state") &&
          tc.status === "pending"
        ) {
          requestDomAction(tc.tool, tc.params ?? {})
          continue
        }
        incoming.push({
          id: `msg-tc-${baseTs}-${idx}`,
          sender: "cortex",
          time,
          type: "tool_call",
          content: `Tool Call: ${tc.tool}`,
          toolCall: {
            tool: tc.tool,
            params: tc.params ?? {},
            status:
              tc.status === "error"
                ? "error"
                : tc.status === "executing"
                ? "executing"
                : "done",
            resultSummary: tc.result_summary,
          },
        })
      }
      if (chatRes.proposal) {
        incoming.push({
          id: `msg-prop-${baseTs}`,
          sender: "cortex",
          time,
          type: "proposal",
          content: "Proposta de memória (ADR-069). Revise antes de gravar:",
          proposalData: {
            path: chatRes.proposal.path,
            category: chatRes.proposal.category || "memory",
            tags: (chatRes.proposal.tags ?? []).map((t) => (t.startsWith("#") ? t : `#${t}`)),
            summary: chatRes.proposal.summary || "",
            body: chatRes.proposal.body || "",
            // Proveniência: a URL da aba capturada vai para o frontmatter,
            // e o corpo fica limpo para o conteúdo (ADR-075 D-4).
            source: chatRes.proposal.source ?? attachedContext?.url,
            capturedAt: chatRes.proposal.captured_at ?? new Date().toISOString(),
          },
        })
      }
      if (chatRes.reply) {
        incoming.push({
          id: chatRes.message_id || `msg-reply-${baseTs}`,
          sender: "cortex",
          time,
          content: chatRes.reply,
        })
      }
      if (incoming.length > 0) setMessages((prev) => [...prev, ...incoming])
      setIsSending(false)
      return
    } catch {
      // Fallback caso /api/cortex/chat esteja indisponível
    }

    if (/salve|salvar|proposta|memória|cérebro/.test(lower)) {
      setMessages((prev) => [...prev, buildFallbackProposal(text, time)])
      setIsSending(false)
      return
    }

    const toolId = `msg-tool-${Date.now()}`
    let toolName = "memory_search"
    let toolArgs: Record<string, unknown> = {
      query: attachedContext ? `${text} ${attachedContext.title}` : text,
      limit: 5,
    }
    if (/doctor|saúde do grafo|diagnóstico/.test(lower)) {
      toolName = "memory_doctor"
      toolArgs = {}
    } else if (/tags|etiquetas/.test(lower)) {
      toolName = "memory_get_tags"
      toolArgs = {}
    }

    setMessages((prev) => [
      ...prev,
      {
        id: toolId,
        sender: "cortex",
        time,
        type: "tool_call",
        content: `Executando ${toolName} no servidor MCP...`,
        toolCall: { tool: toolName, params: toolArgs, status: "executing" },
      },
    ])

    try {
      const res = await callTool(toolName, toolArgs, rawResultSchema)
      const summaryText = res.text || JSON.stringify(res.structured, null, 2)
      setMessages((prev) => [
        ...prev.map((m) =>
          m.id === toolId
            ? {
                ...m,
                toolCall: {
                  tool: toolName,
                  params: toolArgs,
                  status: "done" as const,
                  resultSummary:
                    summaryText.slice(0, 320) + (summaryText.length > 320 ? "..." : ""),
                },
              }
            : m
        ),
        {
          id: `msg-reply-${Date.now()}`,
          sender: "cortex",
          time,
          content: summaryText || "Consulta concluída sem conteúdo textual retornado.",
        },
      ])
    } catch (err) {
      const errMsg = err instanceof Error ? err.message : String(err)
      setMessages((prev) => [
        ...prev.map((m) =>
          m.id === toolId
            ? {
                ...m,
                toolCall: { tool: toolName, params: toolArgs, status: "error" as const, resultSummary: errMsg },
              }
            : m
        ),
        {
          id: `msg-err-${Date.now()}`,
          sender: "cortex",
          time,
          content: `Não foi possível executar \`${toolName}\` no MCP: ${errMsg}. Verifique se \`mem.exe mcp --port 8080\` está ativo ou clique em **Config**.`,
        },
      ])
    } finally {
      setIsSending(false)
    }
  }

  const activeCaptureText =
    captureMode === "selection"
      ? capturedData?.selection || "Nenhum trecho selecionado na página."
      : captureMode === "full"
      ? capturedData?.fullText || capturedData?.contextText || ""
      : capturedData?.contextText || ""

  return (
    <div className="flex flex-col flex-1 min-h-0 bg-[#0B0D14] text-[#F9FAFB] relative">
      {/* Barra compacta de Autonomia, DOM & Skills */}
      <div className="px-3 py-1.5 bg-[#111827] border-b border-[#374151] flex flex-wrap items-center justify-between gap-2 shrink-0 text-[11px]">
        <div className="flex items-center gap-1" role="group" aria-label="Nível de Autonomia">
          <Sparkles className="h-3.5 w-3.5 text-[#A855F7] mr-0.5" />
          {AUTONOMY_OPTS.map((item) => (
            <button
              key={item.id}
              type="button"
              onClick={() => handleChangeAutonomy(item.id)}
              className={`px-2 py-0.5 rounded text-[10px] font-medium transition-colors cursor-pointer ${
                activeAutonomy === item.id
                  ? "bg-[#A855F7] text-white"
                  : "text-slate-400 hover:text-white hover:bg-[#1F2937]"
              }`}
            >
              {item.label}
            </button>
          ))}
        </div>

        <div className="flex items-center gap-1.5">
          <button type="button" onClick={() => setDomPanelOpen((v) => !v)} className={C_CHIP}>
            <Wrench className="h-3 w-3 text-[#A855F7]" />
            <span>Ação DOM</span>
          </button>
          <button type="button" onClick={() => setSkillsOpen((v) => !v)} className={C_CHIP}>
            <Layers className="h-3 w-3 text-[#A855F7]" />
            <span>Skills ({cortexSkills.data?.length ?? 0})</span>
          </button>
        </div>
      </div>

      {domPanelOpen && (
        <div className={`${C_PANEL_BAR} space-y-1.5`}>
          <div className="flex items-center gap-1.5">
            <input
              type="text"
              value={domSelector}
              onChange={(e) => setDomSelector(e.target.value)}
              placeholder="Seletor CSS ou texto (ex: #btn)"
              className={`${C_INPUT} flex-1 font-mono`}
            />
            <input
              type="text"
              value={domValue}
              onChange={(e) => setDomValue(e.target.value)}
              placeholder="Valor"
              className={`${C_INPUT} w-24 font-mono`}
            />
          </div>
          <div className="flex flex-wrap gap-1">
            {(
              [
                ["Inspecionar DOM", "browser_inspect_state", {}],
                ["Rolar Página", "browser_scroll", { direction: "down", deltaY: 480 }],
                ["Clicar Elemento", "browser_click", { selector: domSelector, text: domSelector }],
                [
                  "Preencher Campo",
                  "browser_fill",
                  { selector: domSelector, text: domSelector, value: domValue },
                ],
              ] as const
            ).map(([label, action, params]) => (
              <Button
                key={action}
                type="button"
                size="xs"
                variant="outline"
                onClick={() => requestDomAction(action, params)}
                className="h-6 px-2 text-[10px] border-[#374151] text-slate-200"
              >
                {label}
              </Button>
            ))}
          </div>
        </div>
      )}

      {skillsOpen && (
        <div className={`${C_PANEL_BAR} space-y-1 max-h-36 overflow-y-auto`}>
          {(cortexSkills.data ?? []).length === 0 ? (
            <p className="text-slate-400">Nenhuma skill carregada do servidor.</p>
          ) : (
            (cortexSkills.data ?? []).map((sk) => (
              <div
                key={sk.name}
                className="flex items-start justify-between gap-2 py-0.5 border-b border-[#374151]/40 last:border-0"
              >
                <span className="font-mono text-[#C084FC] font-semibold shrink-0">{sk.name}</span>
                <span className="text-slate-400 truncate">{sk.description || sk.path}</span>
              </div>
            ))
          )}
        </div>
      )}

      {activeTasks.length > 0 && (
        <div className="px-3 py-2 bg-[#1F2937]/90 border-b border-[#A855F7]/30 space-y-2 shrink-0">
          {activeTasks.map((task) => {
            const total = task.steps?.length || 1
            const pct = Math.min(100, Math.round((task.current_step / total) * 100))
            return (
              <div
                key={task.id}
                className="bg-[#111827] border border-[#374151] rounded-lg p-2 space-y-1.5 text-[11px]"
              >
                <div className="flex items-center justify-between gap-2">
                  <span className="font-semibold text-white truncate">{task.title}</span>
                  <Badge
                    variant="outline"
                    className="text-[9px] px-1.5 py-0 border-purple-500/40 text-purple-300"
                  >
                    {task.status} · {task.current_step}/{total}
                  </Badge>
                </div>
                <div className="h-1 w-full bg-[#374151] rounded-full overflow-hidden">
                  <div className="h-full bg-[#A855F7] transition-all" style={{ width: `${pct}%` }} />
                </div>
                {(task.steps ?? []).length > 0 && (
                  <ul className="space-y-1 border-t border-[#374151]/60 pt-1.5">
                    {task.steps.map((step, idx) => (
                      <li
                        key={step.id || idx}
                        className="flex items-center justify-between gap-1.5 text-[10px]"
                      >
                        <div className="flex items-center gap-1.5 min-w-0">
                          <Badge
                            variant="outline"
                            className={`text-[9px] px-1 py-0 shrink-0 ${
                              step.status === "completed"
                                ? "border-emerald-500/40 text-emerald-400"
                                : step.status === "rejected"
                                ? "border-red-500/40 text-red-400"
                                : "border-slate-600 text-slate-300"
                            }`}
                          >
                            {step.status}
                          </Badge>
                          <span className="truncate text-slate-200">{step.title}</span>
                        </div>
                        {step.status !== "completed" && step.status !== "rejected" && (
                          <div className="flex items-center gap-1 shrink-0">
                            <Button
                              type="button"
                              size="xs"
                              variant="outline"
                              disabled={taskActionMutation.isPending}
                              onClick={() =>
                                taskActionMutation.mutate({
                                  task_id: task.id,
                                  action: "approve_step",
                                  step_id: step.id,
                                })
                              }
                              className="h-5 px-1.5 text-[9px] border-[#374151] text-emerald-300 hover:text-white"
                            >
                              Aprovar Passo
                            </Button>
                            <Button
                              type="button"
                              size="xs"
                              variant="outline"
                              disabled={taskActionMutation.isPending}
                              onClick={() =>
                                taskActionMutation.mutate({
                                  task_id: task.id,
                                  action: "reject_step",
                                  step_id: step.id,
                                })
                              }
                              className="h-5 px-1.5 text-[9px] border-[#374151] text-red-400 hover:text-white"
                            >
                              Rejeitar
                            </Button>
                          </div>
                        )}
                      </li>
                    ))}
                  </ul>
                )}
                <div className="flex items-center justify-end gap-1.5">
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    disabled={taskActionMutation.isPending}
                    onClick={() =>
                      taskActionMutation.mutate({
                        task_id: task.id,
                        action: task.status === "paused" ? "resume" : "pause",
                      })
                    }
                    className={`h-6 px-2 text-[10px] border-[#374151] hover:text-white gap-1 ${
                      task.status === "paused" ? "text-emerald-300" : "text-amber-300"
                    }`}
                  >
                    {task.status === "paused" ? "Retomar" : "Pausar"}
                  </Button>
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    disabled={taskActionMutation.isPending}
                    onClick={() => taskActionMutation.mutate({ task_id: task.id, action: "cancel" })}
                    className="h-6 px-2 text-[10px] border-[#374151] text-red-400 hover:text-white gap-1"
                  >
                    <X className="h-2.5 w-2.5" /> Cancelar
                  </Button>
                </div>
              </div>
            )
          })}
        </div>
      )}

      {/* Área de conversação */}
      <div className="flex-1 overflow-hidden relative flex flex-col min-h-0">
        <ScrollArea className="flex-1 px-3 py-2">
          <div className="flex items-center justify-center my-2">
            <span className="text-[10px] text-[#94A3B8] bg-[#111827] px-2.5 py-0.5 rounded-full border border-[#374151]/60">
              Hoje
            </span>
          </div>

          {messages.map((msg) => (
            <div
              key={msg.id}
              className={`flex flex-col my-3 ${msg.sender === "user" ? "items-end" : "items-start"}`}
            >
              {msg.sender === "user" ? (
                <div className="max-w-[85%] bg-[#A855F7]/20 border border-[#A855F7]/40 text-white rounded-2xl rounded-tr-xs p-3 text-xs leading-relaxed shadow-xs whitespace-pre-line">
                  <p>{msg.content}</p>
                  <span className="block text-[10px] text-purple-300/70 text-right mt-1">
                    {msg.time} ✓✓
                  </span>
                </div>
              ) : (
                <div className="max-w-[95%] w-full bg-[#1F2937] border border-[#374151] rounded-2xl rounded-tl-xs p-3 text-xs text-[#F9FAFB] shadow-md space-y-2">
                  <div className="flex items-center gap-1.5 text-[11px] font-semibold text-white">
                    <div className="h-4 w-4 rounded-full bg-[#A855F7] flex items-center justify-center text-[9px] text-white font-bold">
                      C
                    </div>
                    <span>Cortex</span>
                    <Badge
                      variant="outline"
                      className="text-[9px] px-1 py-0 border-purple-500/40 text-purple-300"
                    >
                      IA
                    </Badge>
                    <span className="text-[10px] text-[#94A3B8] ml-auto font-normal">{msg.time}</span>
                  </div>

                  {msg.type === "tool_call" && msg.toolCall ? (
                    <div className="bg-[#111827] border border-[#A855F7]/40 rounded-xl p-2.5 space-y-1.5 text-xs font-mono">
                      <div className="flex items-center justify-between gap-2">
                        <div className="flex items-center gap-1.5 text-[#C084FC] font-semibold text-[11px]">
                          <Wrench className="h-3.5 w-3.5 text-[#A855F7]" />
                          <span>Tool Call: {msg.toolCall.tool}</span>
                        </div>
                        <Badge
                          variant="outline"
                          className={`text-[9px] px-1.5 py-0 gap-1 font-sans ${
                            msg.toolCall.status === "done"
                              ? "border-emerald-500/40 text-emerald-400 bg-emerald-500/10"
                              : msg.toolCall.status === "error"
                              ? "border-red-500/40 text-red-400 bg-red-500/10"
                              : "border-amber-500/40 text-amber-400 bg-amber-500/10"
                          }`}
                        >
                          {msg.toolCall.status === "done"
                            ? "Executado via MCP"
                            : msg.toolCall.status === "error"
                            ? "Erro MCP"
                            : "Executando..."}
                        </Badge>
                      </div>
                      <div className="bg-[#0B0D14] p-2 rounded border border-[#374151] text-[10px] text-slate-300 break-all">
                        <span className="text-[#A855F7] font-semibold">Parâmetros:</span>{" "}
                        {JSON.stringify(msg.toolCall.params)}
                      </div>
                      {msg.toolCall.resultSummary && (
                        <div className="text-[10px] text-slate-300 font-sans bg-[#1F2937]/60 p-2 rounded border border-[#374151]/60 whitespace-pre-wrap">
                          <span
                            className={`font-semibold ${
                              msg.toolCall.status === "error" ? "text-red-400" : "text-emerald-400"
                            }`}
                          >
                            {msg.toolCall.status === "error" ? "Falha:" : "Resultado:"}
                          </span>{" "}
                          {msg.toolCall.resultSummary}
                        </div>
                      )}
                    </div>
                  ) : msg.type === "proposal" && msg.proposalData ? (
                    <div className="bg-[#111827] rounded-xl p-3 border-2 border-[#A855F7]/40 space-y-2.5">
                      <div className="flex items-center gap-2 text-xs font-semibold text-[#A855F7]">
                        <Save className="h-4 w-4" />
                        <span>Proposta de Memória — ADR-069</span>
                      </div>

                      <div className="space-y-2 text-[11px]">
                        <div>
                          <label className="text-[10px] text-[#94A3B8] block mb-0.5">
                            Arquivo (caminho relativo)
                          </label>
                          <input
                            type="text"
                            value={msg.proposalData.path}
                            onChange={(e) => updateProposal(msg.id, { path: e.target.value })}
                            className={`${C_INPUT} font-mono`}
                          />
                        </div>

                        <div className="grid grid-cols-2 gap-2">
                          <div>
                            <label className="text-[10px] text-[#94A3B8] block mb-0.5">
                              Categoria
                            </label>
                            <input
                              type="text"
                              value={msg.proposalData.category}
                              onChange={(e) => updateProposal(msg.id, { category: e.target.value })}
                              className={`${C_INPUT} font-mono`}
                            />
                          </div>
                          <div>
                            <label className="text-[10px] text-[#94A3B8] block mb-0.5">
                              Tags (separadas por vírgula)
                            </label>
                            <input
                              type="text"
                              value={msg.proposalData.tags.join(", ")}
                              onChange={(e) =>
                                updateProposal(msg.id, {
                                  tags: e.target.value
                                    .split(",")
                                    .map((t) => t.trim())
                                    .filter(Boolean),
                                })
                              }
                              className={`${C_INPUT} font-mono text-[#C084FC]`}
                            />
                          </div>
                        </div>

                        <div>
                          <label className="text-[10px] text-[#94A3B8] block mb-0.5">Resumo</label>
                          <input
                            type="text"
                            value={msg.proposalData.summary}
                            onChange={(e) => updateProposal(msg.id, { summary: e.target.value })}
                            className={C_INPUT}
                          />
                        </div>

                        {/* Vínculo opcional a um documento existente (ADR-075 D-2). */}
                        <ProposalLinkField
                          value={msg.proposalData.linkedDocument}
                          onChange={(linkedDocument) =>
                            updateProposal(msg.id, { linkedDocument })
                          }
                        />

                        <div>
                          <button
                            type="button"
                            onClick={() =>
                              setExpandedPreviewIds((p) => ({ ...p, [msg.id]: !p[msg.id] }))
                            }
                            className="flex items-center gap-1 text-[10px] text-[#94A3B8] hover:text-white cursor-pointer"
                          >
                            {expandedPreviewIds[msg.id] ? (
                              <ChevronDown className="h-3 w-3" />
                            ) : (
                              <ChevronRight className="h-3 w-3" />
                            )}
                            <span>Prévia do conteúdo (resumo)</span>
                          </button>
                          {expandedPreviewIds[msg.id] && (
                            <Textarea
                              value={msg.proposalData.body}
                              onChange={(e) => updateProposal(msg.id, { body: e.target.value })}
                              className="mt-1.5 min-h-[80px] text-[10px] bg-[#0B0D14] border-[#374151] text-slate-200"
                            />
                          )}
                        </div>
                      </div>

                      {msg.proposalData.error && (
                        <div className="flex items-center gap-1.5 text-[10px] text-red-400 bg-red-500/10 border border-red-500/30 rounded p-1.5">
                          <AlertCircle className="h-3 w-3 shrink-0" />
                          <span>{msg.proposalData.error}</span>
                        </div>
                      )}

                      {msg.proposalData.saved && msg.proposalData.indexStatus && (
                        <div className="flex items-center gap-1.5 text-[10px] text-emerald-400 bg-emerald-500/10 border border-emerald-500/30 rounded p-1.5">
                          <Check className="h-3 w-3 shrink-0" />
                          <span>
                            Indexada no banco: <code>{msg.proposalData.indexStatus}</code>
                            {msg.proposalData.linkedDocument
                              ? ` · vinculada a [[${msg.proposalData.linkedDocument}]]`
                              : " · sem vínculo (anotação avulsa)"}
                          </span>
                        </div>
                      )}

                      <div className="flex items-center justify-end gap-2 pt-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          className="h-7 text-xs text-slate-400 hover:text-white"
                          onClick={() => setMessages((prev) => prev.filter((m) => m.id !== msg.id))}
                        >
                          Cancelar
                        </Button>
                        <Button
                          size="sm"
                          disabled={writeNoteMutation.isPending || msg.proposalData.saved}
                          onClick={() => void handleConfirmSaveMemory(msg.id, msg.proposalData!)}
                          className={C_BTN_PRIMARY}
                        >
                          <Check className="h-3 w-3" />
                          <span>
                            {writeNoteMutation.isPending
                              ? "Salvando..."
                              : msg.proposalData.saved
                              ? "Salvo no Cérebro!"
                              : "Salvar no Cérebro"}
                          </span>
                        </Button>
                      </div>
                    </div>
                  ) : msg.type === "dom_gate" && msg.domGate ? (
                    <div className="bg-[#111827] border border-amber-500/40 rounded-xl p-2.5 space-y-2 text-xs">
                      <div className="flex items-center justify-between gap-2">
                        <span className="font-semibold text-amber-300 text-[11px]">
                          Aprovar Ação DOM: {msg.domGate.action}
                        </span>
                        <Badge
                          variant="outline"
                          className="text-[9px] px-1.5 py-0 border-amber-500/40 text-amber-300"
                        >
                          {msg.domGate.status}
                        </Badge>
                      </div>
                      <div className="bg-[#0B0D14] p-1.5 rounded border border-[#374151] font-mono text-[10px] text-slate-300 break-all">
                        {JSON.stringify(msg.domGate.params)}
                      </div>
                      {msg.domGate.result && (
                        <div className="text-[10px] text-emerald-400">{msg.domGate.result}</div>
                      )}
                      {msg.domGate.error && (
                        <div className="text-[10px] text-red-400">{msg.domGate.error}</div>
                      )}
                      {msg.domGate.status === "pending" && (
                        <div className="flex items-center justify-end gap-2">
                          <Button
                            type="button"
                            size="xs"
                            variant="outline"
                            onClick={() =>
                              setMessages((prev) =>
                                prev.map((m) =>
                                  m.id === msg.id && m.domGate
                                    ? { ...m, domGate: { ...m.domGate, status: "rejected" } }
                                    : m
                                )
                              )
                            }
                            className="h-6 px-2 text-[10px] border-[#374151] text-red-400"
                          >
                            Recusar
                          </Button>
                          <Button
                            type="button"
                            size="xs"
                            onClick={() =>
                              void executeDomActionNow(
                                msg.domGate!.action,
                                msg.domGate!.params,
                                msg.id
                              )
                            }
                            className="h-6 px-2 text-[10px] bg-[#A855F7] hover:bg-[#9333EA] text-white"
                          >
                            Aprovar Ação DOM
                          </Button>
                        </div>
                      )}
                    </div>
                  ) : (
                    <div className="whitespace-pre-wrap text-slate-200 leading-relaxed">
                      {msg.content}
                    </div>
                  )}

                  <div className="flex items-center justify-end gap-1.5 pt-1 text-[#94A3B8] border-t border-[#374151]/30">
                    <button
                      type="button"
                      onClick={() => handleCopy(msg.content, msg.id)}
                      className="px-1.5 py-0.5 text-[10px] hover:text-white rounded cursor-pointer"
                      title="Copiar texto"
                    >
                      {copiedId === msg.id ? <Check className="h-3 w-3 text-emerald-400" /> : "Copiar"}
                    </button>
                  </div>
                </div>
              )}
            </div>
          ))}
          <div ref={scrollEndRef} />
        </ScrollArea>

        {activeModal === "recording" && (
          <div className={`${C_MODAL} border-[#EF4444]/60 items-center`}>
            <div className="flex items-center justify-between w-full text-xs">
              <div className="flex items-center gap-1.5 text-[#EF4444] font-medium">
                <span className="h-2 w-2 rounded-full bg-[#EF4444] animate-ping" />
                <span>
                  Gravando... 00:{recordingSeconds < 10 ? `0${recordingSeconds}` : recordingSeconds}
                </span>
              </div>
              <Badge variant="outline" className="text-[10px] border-slate-700 text-slate-400 gap-1">
                Transcrição Web Speech
              </Badge>
            </div>
            <div className="flex items-center justify-center gap-1 h-8 w-full">
              {WAVE_BARS.map((h, i) => (
                <div
                  key={i}
                  style={{ height: `${h}%` }}
                  className="w-1 bg-gradient-to-t from-[#A855F7] to-[#C084FC] rounded-full animate-pulse"
                />
              ))}
            </div>
            {transcribedDraft && (
              <p className="text-[11px] text-slate-300 w-full bg-[#111827] p-2 rounded border border-[#374151] line-clamp-2">
                {transcribedDraft}
              </p>
            )}
            <div className="flex items-center gap-3 w-full justify-center pt-1">
              <Button
                variant="outline"
                size="sm"
                onClick={() => {
                  try {
                    recognitionRef.current?.stop()
                  } catch {
                    // ignore
                  }
                  setActiveModal("none")
                }}
                className="h-8 border-[#374151] text-xs text-slate-300 hover:text-white"
              >
                <X className="h-3 w-3 mr-1" /> Cancelar
              </Button>
              <Button
                size="sm"
                onClick={handleStopRecording}
                className="h-8 bg-[#EF4444] hover:bg-red-600 text-white text-xs font-semibold gap-1.5"
              >
                <span className="h-2.5 w-2.5 bg-white inline-block" /> Encerrar Gravação
              </Button>
            </div>
          </div>
        )}

        {activeModal === "review-voice" && (
          <div className={C_MODAL}>
            <div className="flex items-center justify-between text-xs">
              <span className="font-semibold text-purple-300 flex items-center gap-1.5">
                <Sparkles className="h-3.5 w-3.5 text-[#C084FC]" />
                Transcrição para Revisão
              </span>
              <span className="text-[10px] text-slate-400">Não envia automaticamente</span>
            </div>
            {voiceError && (
              <p className="text-[10px] text-amber-300 bg-amber-500/10 border border-amber-500/30 rounded px-2 py-1">
                {voiceError}
              </p>
            )}
            <Textarea
              ref={voiceTextareaRef}
              value={transcribedDraft}
              readOnly={!voiceEditable && transcribedDraft.length > 0}
              placeholder="Digite ou edite sua transcrição..."
              onChange={(e) => setTranscribedDraft(e.target.value)}
              className="min-h-[70px] text-xs bg-[#111827] border-[#374151] text-white resize-none"
            />
            <div className="flex flex-wrap items-center justify-between gap-1 pt-1">
              <div className="flex items-center gap-1">
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={handleStartRecording}
                  className="h-7 text-[11px] text-slate-300 hover:text-white px-2"
                >
                  Regravar
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setVoiceEditable(true)
                    setTimeout(() => voiceTextareaRef.current?.focus(), 0)
                  }}
                  className="h-7 text-[11px] text-purple-300 hover:text-white px-2"
                >
                  Editar
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  onClick={() => {
                    setTranscribedDraft("")
                    setActiveModal("none")
                  }}
                  className="h-7 text-[11px] text-red-400 hover:text-red-300 px-2"
                >
                  Descartar
                </Button>
              </div>
              <Button
                size="sm"
                disabled={!transcribedDraft.trim()}
                onClick={() => void handleSendMessage(transcribedDraft)}
                className={C_BTN_PRIMARY}
              >
                <Send className="h-3 w-3" /> Enviar ao Cortex
              </Button>
            </div>
          </div>
        )}

        {activeModal === "smart-capture" && (
          <div className={C_MODAL}>
            <div className="flex items-center justify-between">
              <span className="font-semibold text-xs text-white flex items-center gap-1.5">
                <Crosshair className="h-3.5 w-3.5 text-[#A855F7]" /> Smart Capture
              </span>
              <button
                type="button"
                onClick={() => setActiveModal("none")}
                className="text-slate-400 hover:text-white cursor-pointer"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            </div>
            <div className="bg-[#111827] p-2 rounded-lg border border-[#374151] flex items-center gap-2">
              <div className="h-6 w-6 rounded bg-[#A855F7]/20 border border-[#A855F7]/40 flex items-center justify-center shrink-0 text-[11px] text-[#C084FC]">
                <Crosshair className="h-3.5 w-3.5" />
              </div>
              <div className="flex-1 min-w-0">
                <p className="text-[11px] font-medium text-white truncate">
                  {isCapturing ? "Lendo página ativa..." : capturedData?.title || "Página atual"}
                </p>
                <p className="text-[10px] text-slate-400 truncate">
                  {capturedData?.url || "Sem URL disponível"}
                </p>
              </div>
            </div>
            <div className="grid grid-cols-3 gap-1.5 text-[11px]">
              {CAPTURE_MODES.map((m) => (
                <button
                  key={m.id}
                  type="button"
                  onClick={() => setCaptureMode(m.id)}
                  className={`p-2 rounded-lg border text-left flex flex-col gap-1 transition-all cursor-pointer ${
                    captureMode === m.id
                      ? "border-[#A855F7] bg-[#A855F7]/15 text-white"
                      : "border-[#374151] bg-[#111827] text-slate-400 hover:text-white"
                  }`}
                >
                  <span className="font-semibold flex items-center justify-between">
                    {m.title}
                    {"badge" in m && (
                      <span className="text-[8px] bg-purple-500/30 text-purple-200 px-1 rounded">
                        {m.badge}
                      </span>
                    )}
                  </span>
                  <span className="text-[9px] text-slate-400 leading-tight">{m.desc}</span>
                </button>
              ))}
            </div>
            <div className="bg-[#F59E0B]/10 border border-[#F59E0B]/30 rounded-lg p-2 flex items-center justify-between gap-2">
              <span className="text-[10px] text-amber-200 leading-tight">
                {capturedData && capturedData.collapsedCount > 0
                  ? `Identificamos ${capturedData.collapsedCount} elementos recolhidos. Expandir no DOM?`
                  : "Expandir automaticamente comentários e seções recolhidas?"}
              </span>
              <Switch checked={expandComments} onCheckedChange={setExpandComments} />
            </div>
            <div className="flex items-center justify-between gap-2 pt-1">
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => void handleCaptureScreenshot()}
                className="h-7 text-xs border-[#374151] text-purple-300"
              >
                Capturar Screenshot
              </Button>
              <div className="flex items-center gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => setActiveModal("none")}
                  className="h-7 text-xs border-[#374151] text-slate-300"
                >
                  Cancelar
                </Button>
                <Button
                  size="sm"
                  disabled={isCapturing}
                  onClick={() => captureActiveTab(captureMode, expandComments, "preview-capture")}
                  className={C_BTN_PRIMARY}
                >
                  {isCapturing ? "Capturando..." : "Capturar e Pré-visualizar"}
                </Button>
              </div>
            </div>
            {screenshotUrl && (
              <img
                src={screenshotUrl}
                alt="Screenshot da aba"
                className="max-h-24 w-full object-contain rounded border border-[#374151]"
              />
            )}
            {screenshotError && <p className="text-[10px] text-amber-300">{screenshotError}</p>}
          </div>
        )}

        {activeModal === "preview-capture" && capturedData && (
          <div className={`${C_MODAL} max-h-[85%] overflow-hidden`}>
            <div className="flex items-center justify-between">
              <span className="font-semibold text-xs text-white">Prévia da Captura</span>
              <button
                type="button"
                onClick={() => setActiveModal("none")}
                className="text-slate-400 hover:text-white cursor-pointer"
              >
                <X className="h-3.5 w-3.5" />
              </button>
            </div>
            <div className="flex items-center gap-1 border-b border-[#374151] pb-1.5 text-[11px] overflow-x-auto">
              {PREVIEW_TABS.map((tab) => (
                <button
                  key={tab}
                  type="button"
                  onClick={() => setPreviewTab(tab)}
                  className={`px-2 py-0.5 rounded capitalize transition-all cursor-pointer shrink-0 ${
                    previewTab === tab
                      ? "bg-[#A855F7] text-white font-medium"
                      : "text-slate-400 hover:text-white"
                  }`}
                >
                  {tab === "links"
                    ? `Links (${capturedData.links.length})`
                    : tab === "midias"
                    ? `Mídias (${capturedData.media.length})`
                    : tab}
                </button>
              ))}
            </div>
            <ScrollArea className="h-40 bg-[#111827] rounded-lg p-2.5 border border-[#374151] text-xs text-slate-300">
              {previewTab === "resumo" && (
                <div className="space-y-1.5 text-[11px]">
                  <p className="font-semibold text-white">{capturedData.title}</p>
                  <p className="text-slate-400">
                    {capturedData.domain} · {capturedData.wordCount} palavras
                  </p>
                  <p className="text-slate-300 whitespace-pre-line">
                    {activeCaptureText.slice(0, 450)}
                    {activeCaptureText.length > 450 ? "..." : ""}
                  </p>
                </div>
              )}
              {previewTab === "texto" && (
                <p className="leading-relaxed text-[11px] whitespace-pre-wrap">{activeCaptureText}</p>
              )}
              {previewTab === "html" && (
                <pre className="text-[10px] font-mono text-purple-300 whitespace-pre-wrap">
                  {capturedData.html || "<!-- Sem HTML capturado -->"}
                </pre>
              )}
              {previewTab === "links" && (
                <ul className="space-y-1 text-[10px] text-purple-300">
                  {capturedData.links.length === 0 ? (
                    <li className="text-slate-400">Nenhum link encontrado.</li>
                  ) : (
                    capturedData.links.map((l, i) => (
                      <li key={i} className="truncate">
                        • {l.text} — {l.href}
                      </li>
                    ))
                  )}
                </ul>
              )}
              {previewTab === "midias" && (
                <ul className="space-y-1 text-[10px] text-slate-300">
                  {capturedData.media.length === 0 ? (
                    <li className="text-slate-400">Nenhuma mídia encontrada.</li>
                  ) : (
                    capturedData.media.map((m, i) => (
                      <li key={i} className="truncate">
                        🖼️ {m.alt} ({m.src})
                      </li>
                    ))
                  )}
                </ul>
              )}
            </ScrollArea>
            {screenshotUrl && (
              <img
                src={screenshotUrl}
                alt="Screenshot da aba"
                className="max-h-24 w-full object-contain rounded border border-[#374151]"
              />
            )}
            {screenshotError && <p className="text-[10px] text-amber-300">{screenshotError}</p>}
            <div className="flex items-center gap-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => void handleCaptureScreenshot()}
                className="h-8 text-xs border-[#374151] text-purple-300 shrink-0"
              >
                Capturar Screenshot
              </Button>
              <Button
                size="sm"
                onClick={() => {
                  setAttachedContext({
                    ...capturedData,
                    screenshotDataUrl: screenshotUrl ?? undefined,
                  })
                  setActiveModal("none")
                }}
                className="flex-1 h-8 text-xs bg-[#A855F7] hover:bg-[#9333EA] text-white gap-1.5"
              >
                <Send className="h-3.5 w-3.5" /> Enviar como Contexto ao Cortex
              </Button>
            </div>
          </div>
        )}
      </div>

      {/* Composer */}
      <div className="p-2.5 bg-[#111827] border-t border-[#374151] shrink-0 space-y-2">
        {attachedContext && (
          <div className="flex items-center justify-between gap-2 bg-[#A855F7]/15 border border-[#A855F7]/40 rounded-lg px-2.5 py-1 text-[11px]">
            <span className="text-purple-200 truncate">
              📎 Contexto: <strong>{attachedContext.title}</strong>
            </span>
            <button
              type="button"
              onClick={() => setAttachedContext(null)}
              className="text-purple-300 hover:text-white cursor-pointer"
            >
              <X className="h-3 w-3" />
            </button>
          </div>
        )}

        <div className="flex items-end gap-1.5 bg-[#1F2937] border border-[#374151] rounded-xl p-1.5 focus-within:border-[#A855F7] transition-colors">
          <button
            type="button"
            onClick={() => {
              setActiveModal("smart-capture")
              captureActiveTab(captureMode, false, "smart-capture")
            }}
            className="p-1.5 text-[#A855F7] hover:bg-[#A855F7]/15 rounded-lg transition-colors cursor-pointer"
            title="Smart Capture (Capturar página atual)"
          >
            <Crosshair className="h-4 w-4" />
          </button>

          <button
            type="button"
            onClick={handleStartRecording}
            className="p-1.5 text-[#94A3B8] hover:text-white hover:bg-[#374151] rounded-lg transition-colors cursor-pointer"
            title="Ditado de Voz"
          >
            <Mic className="h-4 w-4" />
          </button>

          <textarea
            value={inputText}
            onChange={(e) => setInputText(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey) {
                e.preventDefault()
                void handleSendMessage()
              }
            }}
            placeholder="Digite sua mensagem..."
            rows={1}
            className="flex-1 bg-transparent text-xs text-white placeholder-[#94A3B8] focus:outline-none py-1.5 px-1 resize-none max-h-24"
          />

          <button
            type="button"
            disabled={!inputText.trim() || isSending}
            onClick={() => void handleSendMessage()}
            className={`p-1.5 rounded-lg transition-all cursor-pointer ${
              inputText.trim() && !isSending
                ? "bg-[#A855F7] text-white hover:bg-[#9333EA] shadow-sm"
                : "text-[#94A3B8]/50 cursor-not-allowed"
            }`}
            title="Enviar"
          >
            <Send className="h-3.5 w-3.5" />
          </button>
        </div>
      </div>
    </div>
  )
}
