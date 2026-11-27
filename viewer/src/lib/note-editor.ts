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
