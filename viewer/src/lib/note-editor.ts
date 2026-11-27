export interface ToolbarAction {
  id: string
  title: string
  before: string
  after: string
  placeholder: string
  dividerAfter?: boolean
}

export const MARKDOWN_TOOLBAR_ACTIONS: readonly ToolbarAction[] = [
  { id: "h1", title: "H1", before: "# ", after: "", placeholder: "Título H1" },
  { id: "h2", title: "H2", before: "## ", after: "", placeholder: "Título H2" },
  {
    id: "h3",
    title: "H3",
    before: "### ",
    after: "",
    placeholder: "Título H3",
    dividerAfter: true,
  },
  { id: "bold", title: "Negrito (B)", before: "**", after: "**", placeholder: "negrito" },
  { id: "italic", title: "Itálico (I)", before: "*", after: "*", placeholder: "itálico" },
  {
    id: "strike",
    title: "Tachado (S)",
    before: "~~",
    after: "~~",
    placeholder: "tachado",
    dividerAfter: true,
  },
  {
    id: "ul",
    title: "Bullet List",
    before: "- ",
    after: "",
    placeholder: "Item de lista",
  },
  {
    id: "task",
    title: "Task List",
    before: "- [ ] ",
    after: "",
    placeholder: "Tarefa",
  },
  {
    id: "quote",
    title: "Blockquote",
    before: "> ",
    after: "",
    placeholder: "Citação",
    dividerAfter: true,
  },
  { id: "code", title: "Código (</>)", before: "`", after: "`", placeholder: "código" },
  {
    id: "json",
    title: "Bloco Estruturado ({})",
    before: "```json\n",
    after: "\n```",
    placeholder: "{}",
  },
  {
    id: "callout",
    title: "Callout / Texto (T)",
    before: "> [!NOTE]\n> ",
    after: "",
    placeholder: "Texto",
    dividerAfter: true,
  },
]

export function applyMarkdownFormat(
  content: string,
  start: number,
  end: number,
  before: string,
  after = "",
  placeholder = ""
): { content: string; cursor: number } {
  const selectedText = content.substring(start, end)
  const textToInsert = selectedText || placeholder
  const nextContent =
    content.substring(0, start) +
    before +
    textToInsert +
    after +
    content.substring(end)
  return {
    content: nextContent,
    cursor: start + before.length + textToInsert.length,
  }
}

export function validateRelativeNotePath(rawPath: string): string | null {
  const trimmed = rawPath.trim()
  if (!trimmed) {
    return "Informe um caminho relativo à raiz do vault."
  }
  if (
    trimmed.startsWith("/") ||
    trimmed.startsWith("\\") ||
    /^[A-Za-z]:/.test(trimmed) ||
    /(^|[\\/])\.\.([\\/]|$)/.test(trimmed)
  ) {
    return "Caminho inválido: use caminho relativo sem '/', '\\', unidade (C:) ou '..'."
  }
  return null
}

/**
 * Insere ou atualiza `tags: [...]` no frontmatter YAML de uma nota Markdown,
 * criando um cabeçalho YAML mínimo caso a nota ainda não possua frontmatter.
 */
export function addTagToFrontmatter(
  content: string,
  newTag: string,
  fallbackTitle = "Nota"
): { content: string; tags: string[] } {
  const cleanTag = newTag.trim().replace(/^#/, "")
  const normalized = content.replace(/\r\n/g, "\n")

  if (!normalized.startsWith("---\n")) {
    const tags = cleanTag ? [cleanTag] : []
    if (!cleanTag) return { content, tags }
    const header = [
      "---",
      `title: "${fallbackTitle.replace(/"/g, '\\"')}"`,
      `tags: [${tags.join(", ")}]`,
      "---",
      "",
    ].join("\n")
    return { content: `${header}${normalized}`, tags }
  }

  const endIdx = normalized.indexOf("\n---", 4)
  if (endIdx === -1) {
    const tags = cleanTag ? [cleanTag] : []
    return { content, tags }
  }

  const fmLines = normalized.slice(4, endIdx).split("\n")
  const rest = normalized.slice(endIdx + 4)
  const existingTags: string[] = []
  let tagLineStart = -1
  let tagLineEnd = -1

  for (let i = 0; i < fmLines.length; i++) {
    const trimmed = fmLines[i].trim()
    if (!trimmed.startsWith("tags:")) continue
    tagLineStart = i
    tagLineEnd = i
    const inlineVal = trimmed.slice(5).trim()
    if (inlineVal) {
      const inner = inlineVal.replace(/^\[|\]$/g, "")
      for (const part of inner.split(",")) {
        const t = part.trim().replace(/^["'#]+|["']$/g, "")
        if (t) existingTags.push(t)
      }
    } else {
      for (let j = i + 1; j < fmLines.length; j++) {
        const sub = fmLines[j].trim()
        if (/^-\s+/.test(sub)) {
          const t = sub.replace(/^-\s+/, "").trim().replace(/^["'#]+|["']$/g, "")
          if (t) existingTags.push(t)
          tagLineEnd = j
        } else {
          break
        }
      }
    }
    break
  }

  if (
    cleanTag &&
    !existingTags.some((t) => t.toLowerCase() === cleanTag.toLowerCase())
  ) {
    existingTags.push(cleanTag)
  }

  const updatedTagLine = `tags: [${existingTags.join(", ")}]`
  if (tagLineStart !== -1) {
    fmLines.splice(tagLineStart, tagLineEnd - tagLineStart + 1, updatedTagLine)
  } else {
    fmLines.push(updatedTagLine)
  }

  return {
    content: `---\n${fmLines.join("\n")}\n---${rest}`,
    tags: existingTags,
  }
}
