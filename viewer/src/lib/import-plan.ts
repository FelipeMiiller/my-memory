/**
 * Planejador de importação de arquivos (ADR-076 D-1, D-2, D-3).
 *
 * Funções puras, sem DOM: recebem a lista de arquivos já lidos pelo browser
 * e a pasta de destino, e devolvem o plano de gravação (caminho de destino por
 * arquivo, formato detectado, motivo da rejeição).
 *
 * O plano é a **única** fonte de verdade sobre o que vai para o vault: a UI
 * (dropzone + diálogo de conflito) só executa o que o plano aprovou, e a
 * gravação acontece pelo caminho sancionado (`memory_write_note`).
 *
 * Decisões implementadas aqui (ADR-076):
 *   - D-1: arquivo solto cai na pasta selecionada; pasta arrastada recria a
 *     árvore relativa sob a pasta de destino.
 *   - D-2: formatos aceitos — `.md`, `.txt`, `.canvas`, `.json` (Obsidian).
 *   - D-3: conflito é resolvido **por arquivo** (sobrescrever / renomear /
 *     pular), nunca em lote.
 */

/** Formatos aceitos na importação (ADR-076 D-2). */
export type ImportFormat = "md" | "txt" | "canvas" | "json"

/** Extensão final do arquivo gravado, por formato de origem. */
const TARGET_EXTENSION: Record<ImportFormat, string> = {
  md: ".md",
  txt: ".md",
  json: ".md",
  canvas: ".canvas",
}

/** Extensão de origem → formato detectado (ADR-076 D-2). */
const FORMAT_BY_EXTENSION: Record<string, ImportFormat> = {
  ".md": "md",
  ".txt": "txt",
  ".canvas": "canvas",
  ".json": "json",
}

/** Lista de extensões aceitas, usada na mensagem de rejeição (AC-01-04). */
export const ACCEPTED_EXTENSIONS = [".md", ".txt", ".canvas", ".json"] as const

/** Mensagem explícita de rejeição por extensão não suportada (AC-01-04). */
export const UNSUPPORTED_EXTENSION_MESSAGE = `Extensão não suportada. Formatos aceitos: ${ACCEPTED_EXTENSIONS.join(", ")}.`

/** Arquivo candidato à importação, já lido pelo browser. */
export interface ImportCandidate {
  /**
   * Caminho relativo ao diretório de origem, com "/" como separador.
   * Para arquivo solto, é apenas o nome do arquivo.
   */
  relativePath: string
  /** Conteúdo textual do arquivo. */
  content: string
}

/** Uma entrada do plano de importação. */
export interface ImportPlanEntry {
  /** Caminho relativo do arquivo de origem. */
  sourcePath: string
  /** Caminho final no vault, relativo à raiz do repositório. */
  targetPath: string
  /** Formato detectado pelo nome do arquivo. */
  format: ImportFormat
  /** `planned` entra no plano; `rejected` foi barrado com `reason`. */
  status: "planned" | "rejected"
  /** Motivo da rejeição (extensão, caminho inválido, envelope inválido). */
  reason?: string
}

/** Plano completo de uma importação. */
export interface ImportPlan {
  /** Pasta de destino dentro do vault ("" = raiz). */
  destinationFolder: string
  /** Todas as entradas, na ordem de processamento. */
  entries: ImportPlanEntry[]
}

/** Resultado da detecção do envelope de nota do Obsidian (ADR-076 D-2). */
export interface ObsidianEnvelope {
  /** Corpo Markdown da nota. */
  content: string
  /** Frontmatter de origem, preservado como está (AC-07-02). */
  frontmatter: Record<string, unknown>
}

/** Resultado da validação de um documento JSON Canvas 1.0. */
export interface CanvasValidation {
  /** `true` quando o documento é um canvas válido. */
  ok: boolean
  /** Mensagem de erro quando `ok` é `false`. */
  error?: string
  /** Quantidade de nós do mapa. */
  nodes?: number
  /** Quantidade de arestas do mapa. */
  edges?: number
  /** Id do nó raiz do mapa (primeiro nó sem arestas de entrada). */
  rootNodeId?: string
}

/** Detecta o formato pelo nome do arquivo (ADR-076 D-2). */
export function detectFormat(fileName: string): ImportFormat | null {
  const lower = fileName.toLowerCase()
  const dot = lower.lastIndexOf(".")
  if (dot <= 0) return null
  return FORMAT_BY_EXTENSION[lower.slice(dot)] ?? null
}

/**
 * Normaliza e valida um caminho relativo ao vault.
 *
 * Rejeita caminho absoluto, unidade de disco (`C:`), barra invertida e
 * travessia `..` (ADR-076 §Consequências: "o importador valida e normaliza
 * todo caminho antes de escrever"). Devolve `null` quando o caminho é
 * inseguro.
 */
export function normalizeRelativePath(rawPath: string): string | null {
  const trimmed = rawPath.trim()
  if (!trimmed) return null
  if (trimmed.includes("\\")) return null
  if (trimmed.startsWith("/")) return null
  if (/^[A-Za-z]:/.test(trimmed)) return null

  const segments: string[] = []
  for (const segment of trimmed.split("/")) {
    if (segment === "" || segment === ".") continue
    if (segment === "..") return null
    segments.push(segment)
  }
  if (segments.length === 0) return null
  return segments.join("/")
}

/** Junta a pasta de destino com um caminho relativo, normalizando o resultado. */
export function joinVaultPath(folder: string, relativePath: string): string | null {
  const normalizedFolder = folder.trim() ? normalizeRelativePath(folder) : ""
  if (folder.trim() && !normalizedFolder) return null
  const normalizedRelative = normalizeRelativePath(relativePath)
  if (!normalizedRelative) return null
  return normalizedFolder ? `${normalizedFolder}/${normalizedRelative}` : normalizedRelative
}

/** Substitui a extensão do caminho pela extensão final do formato. */
function withTargetExtension(relativePath: string, format: ImportFormat): string {
  const slash = relativePath.lastIndexOf("/")
  const dir = slash >= 0 ? relativePath.slice(0, slash + 1) : ""
  const base = slash >= 0 ? relativePath.slice(slash + 1) : relativePath
  const dot = base.lastIndexOf(".")
  const stem = dot > 0 ? base.slice(0, dot) : base
  return `${dir}${stem}${TARGET_EXTENSION[format]}`
}

/**
 * Detecta o envelope de nota do Obsidian (`content` + `frontmatter`).
 *
 * Um `.json` que não tem esse par **não** é nota do Obsidian e é rejeitado
 * com mensagem explícita (AC-07-01): aceitar JSON arbitrário produziria lixo
 * no vault.
 */
export function parseObsidianEnvelope(raw: string): ObsidianEnvelope | null {
  let parsed: unknown
  try {
    parsed = JSON.parse(raw)
  } catch {
    return null
  }
  if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) {
    return null
  }
  const envelope = parsed as { content?: unknown; frontmatter?: unknown }
  if (typeof envelope.content !== "string") return null
  if (typeof envelope.frontmatter !== "object" || envelope.frontmatter === null) {
    return null
  }
  if (Array.isArray(envelope.frontmatter)) return null
  return {
    content: envelope.content,
    frontmatter: envelope.frontmatter as Record<string, unknown>,
  }
}

/**
 * Valida um documento contra o schema JSON Canvas 1.0 (AC-06-01).
 *
 * Regras verificadas: `nodes` é lista; cada nó tem `id` único, `type`
 * válido e geometria numérica; nós `file`/`link` carregam seu alvo; `edges`
 * referenciam nós existentes.
 */
export function validateCanvasDocument(raw: string): CanvasValidation {
  let parsed: unknown
  try {
    parsed = JSON.parse(raw)
  } catch (err) {
    return { ok: false, error: `JSON Canvas inválido: ${(err as Error).message}` }
  }
  if (typeof parsed !== "object" || parsed === null || Array.isArray(parsed)) {
    return { ok: false, error: "JSON Canvas inválido: o documento precisa ser um objeto." }
  }
  const doc = parsed as { nodes?: unknown; edges?: unknown }
  if (!Array.isArray(doc.nodes)) {
    return { ok: false, error: "JSON Canvas inválido: 'nodes' ausente ou não é uma lista." }
  }

  const ids = new Set<string>()
  for (const node of doc.nodes) {
    if (typeof node !== "object" || node === null) {
      return { ok: false, error: "JSON Canvas inválido: nó inválido." }
    }
    const n = node as Record<string, unknown>
    if (typeof n.id !== "string" || n.id === "") {
      return { ok: false, error: "JSON Canvas inválido: nó sem 'id'." }
    }
    if (ids.has(n.id)) {
      return { ok: false, error: `JSON Canvas inválido: 'id' de nó duplicado (${n.id}).` }
    }
    ids.add(n.id)
    if (!["text", "file", "link", "group"].includes(String(n.type))) {
      return { ok: false, error: `JSON Canvas inválido: tipo de nó desconhecido (${String(n.type)}).` }
    }
    for (const axis of ["x", "y", "width", "height"]) {
      if (typeof n[axis] !== "number") {
        return { ok: false, error: `JSON Canvas inválido: nó sem '${axis}' numérico.` }
      }
    }
    if (n.type === "file" && typeof n.file !== "string") {
      return { ok: false, error: "JSON Canvas inválido: nó 'file' sem 'file'." }
    }
    if (n.type === "link" && typeof n.url !== "string") {
      return { ok: false, error: "JSON Canvas inválido: nó 'link' sem 'url'." }
    }
  }

  const edges = Array.isArray(doc.edges) ? doc.edges : []
  for (const edge of edges) {
    if (typeof edge !== "object" || edge === null) {
      return { ok: false, error: "JSON Canvas inválido: aresta inválida." }
    }
    const e = edge as Record<string, unknown>
    if (typeof e.id !== "string" || e.id === "") {
      return { ok: false, error: "JSON Canvas inválido: aresta sem 'id'." }
    }
    if (typeof e.fromNode !== "string" || typeof e.toNode !== "string") {
      return { ok: false, error: "JSON Canvas inválido: aresta sem 'fromNode'/'toNode'." }
    }
    if (!ids.has(e.fromNode) || !ids.has(e.toNode)) {
      return { ok: false, error: "JSON Canvas inválido: aresta referencia nó inexistente." }
    }
  }

  const incoming = new Set<string>()
  for (const edge of edges) {
    incoming.add(String((edge as Record<string, unknown>).toNode))
  }
  const root = doc.nodes.find(
    (node) => !incoming.has(String((node as Record<string, unknown>).id))
  ) as Record<string, unknown> | undefined

  return {
    ok: true,
    nodes: doc.nodes.length,
    edges: edges.length,
    rootNodeId: root ? String(root.id) : undefined,
  }
}

/**
 * Converte um envelope do Obsidian em Markdown com frontmatter preservado
 * (AC-07-02).
 *
 * O frontmatter de origem é serializado em YAML flow — chaves desconhecidas
 * continuam no arquivo, e o `mergeFrontmatter` do backend (ISSUE-013) mescla
 * o frontmatter canônico por cima sem perder nenhuma delas.
 */
export function buildObsidianMarkdown(envelope: ObsidianEnvelope): string {
  return `${renderFrontmatter(envelope.frontmatter)}\n${envelope.content.replace(/^\n+/, "")}`
}

/**
 * Monta o frontmatter canônico do importador (ADR-076: `.txt` recebe
 * `category`, `summary`, `tags` e `date`).
 */
export function buildCanonicalFrontmatter(options: {
  category?: string
  summary?: string
  tags?: string[]
  date?: string
}): string {
  const fields: Record<string, unknown> = {
    category: options.category ?? "resource",
    summary: options.summary ?? "",
    tags: options.tags ?? [],
    date: options.date ?? "",
  }
  return renderFrontmatter(fields)
}

/** Serializa um objeto em YAML flow (válido para `yaml.v3`). */
function renderFrontmatter(fields: Record<string, unknown>): string {
  const lines = Object.entries(fields).map(
    ([key, value]) => `${key}: ${renderYamlValue(value)}`
  )
  return `---\n${lines.join("\n")}\n---`
}

/** Renderiza um valor JSON como valor YAML. */
function renderYamlValue(value: unknown): string {
  if (value === null || value === undefined) return "null"
  if (typeof value === "string") return JSON.stringify(value)
  if (typeof value === "number" || typeof value === "boolean") return String(value)
  return JSON.stringify(value)
}

/**
 * Monta o plano de importação de um conjunto de arquivos.
 *
 * Cada candidato é classificado em `planned` ou `rejected` (com o motivo).
 * Um `.json` que não é envelope do Obsidian e um `.canvas` inválido são
 * **rejeitados** — diferente da recursão de diretório, onde formatos não
 * suportados são ignorados silenciosamente (AC-02-03) e o drop solto é erro
 * explícito (AC-01-04).
 */
export function planImport(
  candidates: ImportCandidate[],
  options: { destinationFolder: string }
): ImportPlan {
  const destinationFolder = options.destinationFolder.trim()
    ? (normalizeRelativePath(options.destinationFolder) ?? "")
    : ""

  const entries: ImportPlanEntry[] = candidates.map((candidate) => {
    const relativePath = normalizeRelativePath(candidate.relativePath)
    if (!relativePath) {
      return {
        sourcePath: candidate.relativePath,
        targetPath: "",
        format: "md",
        status: "rejected",
        reason:
          "Caminho inválido: use caminho relativo sem '/', '\\', unidade (C:) ou '..'.",
      }
    }

    const baseName = relativePath.slice(relativePath.lastIndexOf("/") + 1)
    const format = detectFormat(baseName)
    if (!format) {
      return {
        sourcePath: relativePath,
        targetPath: "",
        format: "md",
        status: "rejected",
        reason: UNSUPPORTED_EXTENSION_MESSAGE,
      }
    }

    if (format === "json" && !parseObsidianEnvelope(candidate.content)) {
      return {
        sourcePath: relativePath,
        targetPath: "",
        format,
        status: "rejected",
        reason:
          "JSON inválido para importação: o arquivo precisa ser uma nota do Obsidian com 'content' e 'frontmatter'.",
      }
    }

    if (format === "canvas") {
      const validation = validateCanvasDocument(candidate.content)
      if (!validation.ok) {
        return {
          sourcePath: relativePath,
          targetPath: "",
          format,
          status: "rejected",
          reason: validation.error ?? "JSON Canvas inválido.",
        }
      }
    }

    const targetPath = joinVaultPath(
      destinationFolder,
      withTargetExtension(relativePath, format)
    )
    if (!targetPath) {
      return {
        sourcePath: relativePath,
        targetPath: "",
        format,
        status: "rejected",
        reason:
          "Caminho inválido: use caminho relativo sem '/', '\\', unidade (C:) ou '..'.",
      }
    }

    return { sourcePath: relativePath, targetPath, format, status: "planned" }
  })

  return { destinationFolder, entries }
}

/** Entradas do plano que entram de fato no vault. */
export function plannedEntries(plan: ImportPlan): ImportPlanEntry[] {
  return plan.entries.filter((entry) => entry.status === "planned")
}

/** Entradas do plano barradas, com o motivo. */
export function rejectedEntries(plan: ImportPlan): ImportPlanEntry[] {
  return plan.entries.filter((entry) => entry.status === "rejected")
}

/**
 * Gera um nome livre para o caso de conflito com a ação **renomear**
 * (AC-03-02).
 *
 * A sequência é `arquivo-importado.md`, `arquivo-importado-2.md`,
 * `arquivo-importado-3.md`, … — o sufixo original (`.md`) é preservado.
 */
export function resolveConflictPath(
  targetPath: string,
  taken: Iterable<string>
): string {
  const occupied = new Set(taken)
  const slash = targetPath.lastIndexOf("/")
  const dir = slash >= 0 ? targetPath.slice(0, slash + 1) : ""
  const base = slash >= 0 ? targetPath.slice(slash + 1) : targetPath
  const dot = base.lastIndexOf(".")
  const stem = dot > 0 ? base.slice(0, dot) : base
  const ext = dot > 0 ? base.slice(dot) : ""

  const first = `${dir}${stem}-importado${ext}`
  if (!occupied.has(first)) return first
  for (let index = 2; index < 10_000; index++) {
    const candidate = `${dir}${stem}-importado-${index}${ext}`
    if (!occupied.has(candidate)) return candidate
  }
  return first
}

/**
 * Aplica as escolhas de conflito a um lote e resolve os caminhos finais
 * (ADR-076 D-3).
 *
 * O conjunto de nomes ocupados cresce a cada renomeação: dois arquivos
 * conflitantes no **mesmo lote** não podem receber o mesmo nome.
 *
 * Função pura — a regra fica testável fora do React.
 */
export interface ConflictResolutionEntry {
  /** Caminho de destino original. */
  path: string
  /** Conteúdo pronto para gravação. */
  content: string
  /** Formato do conteúdo. */
  format: ImportFormat
  /** Decisão do usuário para este arquivo. */
  resolution?: "overwrite" | "rename" | "skip"
}

/** Uma nota do lote pronta para gravação. */
export interface ResolvedBatchNote {
  /** Caminho final no vault. */
  path: string
  /** Conteúdo a gravar. */
  content: string
  /** Formato do conteúdo. */
  format: "md" | "canvas"
  /** Indica sobreposição de arquivo existente. */
  overwrite: boolean
}

/**
 * Resolve o lote final a partir das decisões de conflito.
 *
 * Arquivos com resolução `skip` são **omitidos** — os demais continuam
 * sendo importados (AC-03-03).
 */
export function resolveBatchNotes(
  entries: ConflictResolutionEntry[],
  taken: Iterable<string>
): ResolvedBatchNote[] {
  const occupied = new Set(taken)
  const resolved: ResolvedBatchNote[] = []

  for (const entry of entries) {
    if (entry.resolution === "skip") continue
    const targetPath =
      entry.resolution === "rename"
        ? resolveConflictPath(entry.path, occupied)
        : entry.path
    occupied.add(targetPath)
    resolved.push({
      path: targetPath,
      content: entry.content,
      format: entry.format === "canvas" ? "canvas" : "md",
      overwrite: entry.resolution === "overwrite",
    })
  }

  return resolved
}

/** Índice de um nó em um canvas pelo seu id. */
export function findCanvasNode(
  raw: string,
  nodeId: string
): Record<string, unknown> | null {
  try {
    const parsed = JSON.parse(raw) as { nodes?: unknown }
    if (!Array.isArray(parsed.nodes)) return null
    const node = parsed.nodes.find(
      (candidate) =>
        typeof candidate === "object" &&
        candidate !== null &&
        (candidate as Record<string, unknown>).id === nodeId
    )
    return (node as Record<string, unknown>) ?? null
  } catch {
    return null
  }
}
