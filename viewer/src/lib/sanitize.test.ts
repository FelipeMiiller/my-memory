import { describe, expect, it } from "vitest"
import { sanitizeCapturedHtml } from "./sanitize"

describe("sanitizeCapturedHtml", () => {
  it("remove <script>, <iframe>, <object>, <embed> e <style>", () => {
    const dirty = [
      "<p>Intro</p>",
      "<script>alert('xss')</script>",
      '<iframe src="https://evil.test">fallback</iframe>',
      '<object data="evil.swf"></object>',
      '<embed src="evil.swf" />',
      "<style>body { display: none; }</style>",
      "<p>Fim</p>",
    ].join("")

    const clean = sanitizeCapturedHtml(dirty)
    expect(clean).toContain("<p>Intro</p>")
    expect(clean).toContain("<p>Fim</p>")
    expect(clean).not.toMatch(/<\s*script/i)
    expect(clean).not.toMatch(/<\s*iframe/i)
    expect(clean).not.toMatch(/<\s*object/i)
    expect(clean).not.toMatch(/<\s*embed/i)
    expect(clean).not.toMatch(/<\s*style/i)
    expect(clean).not.toContain("alert(")
  })

  it("neutraliza tags aninhadas e handlers inline on*=...", () => {
    const dirty =
      '<div onclick="steal()" onmouseover=\'x()\'><scr<script>x</script>ipt>bad</script><img src="https://cdn.example/a.png" onerror=alert(1) alt="foto"></div>'
    const clean = sanitizeCapturedHtml(dirty)

    expect(clean).not.toMatch(/\sonclick=/i)
    expect(clean).not.toMatch(/\sonmouseover=/i)
    expect(clean).not.toMatch(/\sonerror=/i)
    expect(clean).not.toMatch(/<\s*script/i)
    expect(clean).toContain('<img src="https://cdn.example/a.png" alt="foto">')
  })

  it("remove URIs javascript: e data:text/html inclusive com entidades/espaços", () => {
    const dirty = [
      '<a href="javascript:alert(1)">link1</a>',
      '<a href="  JaVaScRiPt:void(0)">link2</a>',
      '<a href="j&#97;vascript:alert(2)">link3</a>',
      '<a href="data:text/html,<script>alert(3)</script>">link4</a>',
      '<a href="https://example.com/docs" title="Docs">seguro</a>',
    ].join(" ")

    const clean = sanitizeCapturedHtml(dirty)
    expect(clean).not.toMatch(/javascript:/i)
    expect(clean).not.toMatch(/data:text\/html/i)
    expect(clean).toContain('<a href="https://example.com/docs" title="Docs">seguro</a>')
  })

  it("preserva HTML estrutural seguro e trunca sem cortar tags ao meio", () => {
    const safe =
      "<h1>Título</h1><h2>Sub</h2><ul><li><strong>Item</strong>: <code>mem index</code></li></ul><p>Texto</p>"
    expect(sanitizeCapturedHtml(safe)).toBe(safe)

    const longHtml = "<p>" + "a".repeat(100) + '</p><a href="https://example.com">link</a>'
    const truncated = sanitizeCapturedHtml(longHtml, 120)
    expect(truncated.length).toBeLessThanOrEqual(120)
    expect(truncated.endsWith("<a")).toBe(false)
    expect(sanitizeCapturedHtml("")).toBe("")
  })
})
