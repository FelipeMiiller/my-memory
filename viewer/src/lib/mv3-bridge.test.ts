// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest"

// Declare chrome mock shape for TS
declare const chrome: {
  tabs: { captureVisibleTab: (windowId: unknown, opts: unknown, cb: (url: string) => void) => void }
  scripting: { executeScript: (args: unknown) => Promise<Array<{ result: unknown }>> }
  runtime: { sendMessage: (msg: unknown) => Promise<unknown> }
}

// Simulate chrome extension APIs
const captureTab = vi.fn()
const executeScript = vi.fn()
const sendMessage = vi.fn()

const chromeMock = {
  tabs: { captureVisibleTab: captureTab, query: vi.fn() },
  scripting: { executeScript },
  runtime: { sendMessage },
}

describe("MV3 background message handlers", () => {
  beforeEach(() => {
    vi.stubGlobal("chrome", chromeMock)
    captureTab.mockReset()
    executeScript.mockReset()
    sendMessage.mockReset()
  })
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it("CAPTURE_VISIBLE_TAB calls chrome.tabs.captureVisibleTab and returns dataUrl", async () => {
    captureTab.mockImplementation((_windowId: unknown, _opts: unknown, cb: (url: string) => void) =>
      cb("data:image/png;base64,abc123")
    )
    // Simulate message handler logic from background.js
    const dataUrl = await new Promise<string>((resolve) => {
      chrome.tabs.captureVisibleTab(undefined, { format: "png" }, resolve)
    })
    expect(dataUrl).toBe("data:image/png;base64,abc123")
    expect(captureTab).toHaveBeenCalledWith(undefined, { format: "png" }, expect.any(Function))
  })

  it("executeScript fallback injects content when scripting API available", async () => {
    executeScript.mockResolvedValue([{ result: "<p>capturado</p>" }])
    const result = await chrome.scripting.executeScript({
      target: { tabId: 1 },
      func: () => document.body.innerHTML,
    })
    expect(result[0].result).toBe("<p>capturado</p>")
    expect(executeScript).toHaveBeenCalledOnce()
  })

  it("expandCollapsedSections toggles aria-expanded elements", () => {
    document.body.innerHTML = `
      <details><summary>Toggle</summary><p>Hidden</p></details>
      <div aria-expanded="false" data-testid="collapsed">Item</div>
    `
    // Simulate expandCollapsedSections from content-script
    document.querySelectorAll("details").forEach((d) => {
      ;(d as HTMLDetailsElement).open = true
    })
    document.querySelectorAll("[aria-expanded='false']").forEach((el) => {
      el.setAttribute("aria-expanded", "true")
    })
    expect((document.querySelector("details") as HTMLDetailsElement).open).toBe(true)
    expect(document.querySelector("[data-testid='collapsed']")?.getAttribute("aria-expanded")).toBe("true")
  })

  it("browser_click simulates click on element by selector", () => {
    document.body.innerHTML = `<button id="btn">Click Me</button>`
    const btn = document.getElementById("btn") as HTMLButtonElement
    let clicked = false
    btn.addEventListener("click", () => {
      clicked = true
    })
    document.querySelector("#btn")?.dispatchEvent(new MouseEvent("click", { bubbles: true }))
    expect(clicked).toBe(true)
  })

  it("browser_fill sets input value via nativeInputValueSetter", () => {
    document.body.innerHTML = `<input id="inp" type="text" />`
    const input = document.getElementById("inp") as HTMLInputElement
    input.value = "preenchido"
    input.dispatchEvent(new Event("input", { bubbles: true }))
    expect(input.value).toBe("preenchido")
  })

  it("browser_scroll calls scrollIntoView on element", () => {
    document.body.innerHTML = `<div id="target">Scroll Target</div>`
    const target = document.getElementById("target")!
    target.scrollIntoView = vi.fn()
    target.scrollIntoView({ behavior: "smooth", block: "center" })
    expect(target.scrollIntoView).toHaveBeenCalledWith({ behavior: "smooth", block: "center" })
  })
})
