export type ClassValue =
  | string
  | number
  | boolean
  | null
  | undefined
  | ClassValue[]
  | Record<string, boolean | null | undefined>

const TEXT_SIZE_RE = /^text-(?:xs|sm|base|lg|xl|[2-9]xl|\[[\d.]+(?:px|rem|em)\])$/
const FONT_WEIGHT_RE = /^font-(?:thin|extralight|light|normal|medium|semibold|bold|extrabold|black)$/
const FONT_FAMILY_RE = /^font-(?:sans|serif|mono)$/
const BORDER_W_RE = /^border(?:-(?:0|2|4|8|\[\d+px\]))?$/
const RING_W_RE = /^ring(?:-(?:0|1|2|3|4|8|inset))?$/

function splitVariant(token: string): [string, string] {
  let depth = 0
  let lastColon = -1
  for (let i = 0; i < token.length; i++) {
    const ch = token[i]
    if (ch === "[") depth++
    else if (ch === "]" && depth > 0) depth--
    else if (ch === ":" && depth === 0) lastColon = i
  }
  return lastColon === -1
    ? ["", token]
    : [token.slice(0, lastColon + 1), token.slice(lastColon + 1)]
}

function twGroup(token: string): string | null {
  const [prefix, util] = splitVariant(token)
  if (util.startsWith("h-")) return `${prefix}h`
  if (util.startsWith("min-h-")) return `${prefix}min-h`
  if (util.startsWith("w-")) return `${prefix}w`
  if (util.startsWith("min-w-")) return `${prefix}min-w`
  if (util.startsWith("p-")) return `${prefix}p`
  if (util.startsWith("px-")) return `${prefix}px`
  if (util.startsWith("py-")) return `${prefix}py`
  if (util.startsWith("pl-")) return `${prefix}pl`
  if (util.startsWith("pr-")) return `${prefix}pr`
  if (util.startsWith("pt-")) return `${prefix}pt`
  if (util.startsWith("pb-")) return `${prefix}pb`
  if (util.startsWith("gap-")) return `${prefix}gap`
  if (util === "rounded" || util.startsWith("rounded-")) return `${prefix}rounded`
  if (BORDER_W_RE.test(util)) return `${prefix}border-w`
  if (util.startsWith("border-") && !/^border-(?:t|b|l|r|x|y|collapse|solid|dashed|dotted|none)(?:-|$)/.test(util)) {
    return `${prefix}border-c`
  }
  if (util.startsWith("bg-") && !/^bg-(?:clip|gradient|none|repeat|no-repeat|center|cover|contain)/.test(util)) {
    return `${prefix}bg`
  }
  if (TEXT_SIZE_RE.test(util)) return `${prefix}text-size`
  if (util.startsWith("text-")) return `${prefix}text-color`
  if (RING_W_RE.test(util)) return `${prefix}ring-w`
  if (util.startsWith("ring-")) return `${prefix}ring-c`
  if (FONT_WEIGHT_RE.test(util)) return `${prefix}font-w`
  if (FONT_FAMILY_RE.test(util)) return `${prefix}font-f`
  if (util === "resize" || util.startsWith("resize-")) return `${prefix}resize`
  if (util === "shadow" || util.startsWith("shadow-")) return `${prefix}shadow`
  return null
}

function collectTokens(input: ClassValue, out: string[]): void {
  if (!input) return
  if (typeof input === "string") {
    for (const part of input.trim().split(/\s+/)) {
      if (part) out.push(part)
    }
    return
  }
  if (typeof input === "number") {
    out.push(String(input))
    return
  }
  if (Array.isArray(input)) {
    for (const item of input) collectTokens(item, out)
    return
  }
  if (typeof input === "object") {
    for (const [key, enabled] of Object.entries(input)) {
      if (enabled) collectTokens(key, out)
    }
  }
}

export function cn(...inputs: ClassValue[]): string {
  const tokens: string[] = []
  for (const input of inputs) collectTokens(input, tokens)

  const seenGroups = new Set<string>()
  const kept: string[] = []
  for (let i = tokens.length - 1; i >= 0; i--) {
    const token = tokens[i]
    const group = twGroup(token)
    if (group) {
      if (seenGroups.has(group)) continue
      seenGroups.add(group)
    }
    kept.push(token)
  }
  return kept.reverse().join(" ")
}
