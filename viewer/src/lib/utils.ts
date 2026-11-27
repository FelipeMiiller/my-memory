export type ClassValue =
  | string
  | number
  | boolean
  | null
  | undefined
  | ClassValue[]
  | Record<string, boolean | null | undefined>

const PREFIX_GROUPS: ReadonlyArray<readonly [string, string]> = [
  ["min-h-", "min-h"],
  ["min-w-", "min-w"],
  ["h-", "h"],
  ["w-", "w"],
  ["px-", "px"],
  ["py-", "py"],
  ["pl-", "pl"],
  ["pr-", "pr"],
  ["pt-", "pt"],
  ["pb-", "pb"],
  ["p-", "p"],
  ["gap-", "gap"],
  ["rounded-", "rounded"],
  ["ring-", "ring-c"],
  ["shadow-", "shadow"],
]

const TEXT_SIZE_RE = /^text-(?:xs|sm|base|lg|xl|[2-9]xl|\[[\d.]+(?:px|rem|em)\])$/
const FONT_WEIGHT_RE = /^font-(?:thin|extralight|light|normal|medium|semibold|bold|extrabold|black)$/
const BORDER_W_RE = /^border(?:-(?:0|2|4|8|\[\d+px\]))?$/

function twGroup(token: string): string | null {
  const colon = token.lastIndexOf(":")
  const [prefix, util] = colon === -1 ? ["", token] : [token.slice(0, colon + 1), token.slice(colon + 1)]
  for (const [p, g] of PREFIX_GROUPS) if (util.startsWith(p)) return prefix + g
  if (util === "rounded") return prefix + "rounded"
  if (util === "shadow") return prefix + "shadow"
  if (BORDER_W_RE.test(util)) return prefix + "border-w"
  if (util.startsWith("border-") && !/^border-(?:t|b|l|r|x|y|collapse|solid|dashed|dotted|none)(?:-|$)/.test(util)) {
    return prefix + "border-c"
  }
  if (util.startsWith("bg-") && !/^bg-(?:clip|gradient|none|repeat|no-repeat|center|cover|contain)/.test(util)) {
    return prefix + "bg"
  }
  if (TEXT_SIZE_RE.test(util)) return prefix + "text-size"
  if (util.startsWith("text-")) return prefix + "text-color"
  if (FONT_WEIGHT_RE.test(util)) return prefix + "font-w"
  return null
}

function collectTokens(input: ClassValue, out: string[]): void {
  if (!input) return
  if (typeof input === "string") {
    for (const part of input.trim().split(/\s+/)) if (part) out.push(part)
  } else if (typeof input === "number") {
    out.push(String(input))
  } else if (Array.isArray(input)) {
    for (const item of input) collectTokens(item, out)
  } else if (typeof input === "object") {
    for (const [key, enabled] of Object.entries(input)) if (enabled) collectTokens(key, out)
  }
}

export function cn(...inputs: ClassValue[]): string {
  const tokens: string[] = []
  for (const input of inputs) collectTokens(input, tokens)
  const seen = new Set<string>()
  const kept: string[] = []
  for (let i = tokens.length - 1; i >= 0; i--) {
    const token = tokens[i]
    const group = twGroup(token)
    if (group) {
      if (seen.has(group)) continue
      seen.add(group)
    }
    kept.push(token)
  }
  return kept.reverse().join(" ")
}
