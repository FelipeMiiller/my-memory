const BLOCK_TAGS_RE =
  /<(script|iframe|object|embed|style|svg|math|noscript|template|applet)\b[^>]*>[\s\S]*?<\/\1\s*>/gi
const STRAY_DANGEROUS_TAG_RE =
  /<\/?(script|iframe|object|embed|style|svg|math|noscript|template|applet|base|frame|frameset|meta|link)\b[^>]*\/?>/gi
const COMMENT_RE = /<!--[\s\S]*?-->/g
const TAG_RE = /<(\/?)([a-zA-Z0-9:-]+)([^>]*)>/g
const ATTR_RE =
  /([^\s=/>]+)(?:\s*=\s*(?:"([^"]*)"|'([^']*)'|`([^`]*)`|([^\s"'=<>`]+)))?/g

function decodeBasicEntities(input: string): string {
  return input
    .replace(/&#(\d+);?/g, (_m, dec: string) =>
      String.fromCharCode(Number(dec) || 0)
    )
    .replace(/&#x([0-9a-f]+);?/gi, (_m, hex: string) =>
      String.fromCharCode(parseInt(hex, 16) || 0)
    )
    .replace(/&colon;/gi, ":")
    .replace(/&tab;/gi, "\t")
    .replace(/&newline;/gi, "\n")
}

function isUnsafeUri(value: string): boolean {
  const decoded = decodeBasicEntities(value)
    // eslint-disable-next-line no-control-regex
    .replace(/[\u0000-\u0020]+/g, "")
    .toLowerCase()
  if (
    decoded.startsWith("javascript:") ||
    decoded.startsWith("vbscript:") ||
    decoded.startsWith("data:text/html")
  ) {
    return true
  }
  if (decoded.startsWith("data:") && !/^data:image\/(png|jpe?g|gif|webp);/i.test(decoded)) {
    return true
  }
  return false
}

function sanitizeTagAttributes(rawAttrs: string): string {
  if (!rawAttrs.trim()) return ""
  const kept: string[] = []
  ATTR_RE.lastIndex = 0
  let match: RegExpExecArray | null
  while ((match = ATTR_RE.exec(rawAttrs)) !== null) {
    const name = match[1]
    if (!name || name === "/") continue
    const lowerName = name.toLowerCase()
    const val = match[2] ?? match[3] ?? match[4] ?? match[5]

    if (
      lowerName.startsWith("on") ||
      lowerName === "srcdoc" ||
      lowerName === "formaction" ||
      lowerName === "xlink:href"
    ) {
      continue
    }

    if (
      val !== undefined &&
      (lowerName === "href" ||
        lowerName === "src" ||
        lowerName === "action" ||
        lowerName === "poster" ||
        lowerName === "data") &&
      isUnsafeUri(val)
    ) {
      continue
    }

    if (
      lowerName === "style" &&
      val !== undefined &&
      /javascript:|vbscript:|expression\s*\(|data:text\/html/i.test(
        decodeBasicEntities(val)
      )
    ) {
      continue
    }

    if (val === undefined) {
      kept.push(name)
    } else {
      const escaped = val.replace(/"/g, "&quot;")
      kept.push(`${name}="${escaped}"`)
    }
  }
  return kept.length > 0 ? " " + kept.join(" ") : ""
}

/**
 * Sanitiza HTML capturado de páginas web externas, removendo vetores XSS
 * (`<script>`, `<iframe>`, `<object>`, `<embed>`, `<style>`, handlers `on*`
 * e URIs `javascript:` / `data:text/html`) e preservando HTML estrutural seguro.
 */
export function sanitizeCapturedHtml(html: string, maxLength = 6000): string {
  if (typeof html !== "string" || !html) return ""

  let clean = html.replace(COMMENT_RE, "")
  let prev: string
  do {
    prev = clean
    clean = clean.replace(BLOCK_TAGS_RE, "")
  } while (clean !== prev)

  clean = clean.replace(STRAY_DANGEROUS_TAG_RE, "")
  clean = clean.replace(TAG_RE, (_full, slash: string, tag: string, attrs: string) => {
    if (slash) return `</${tag.toLowerCase()}>`
    const selfClose = /\/\s*$/.test(attrs)
    const strippedAttrs = selfClose ? attrs.replace(/\/\s*$/, "") : attrs
    const safeAttrs = sanitizeTagAttributes(strippedAttrs)
    return `<${tag.toLowerCase()}${safeAttrs}${selfClose ? " /" : ""}>`
  })

  if (maxLength > 0 && clean.length > maxLength) {
    clean = clean.slice(0, maxLength).replace(/<[^>]*$/, "")
  }
  return clean.trim()
}
