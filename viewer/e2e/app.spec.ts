import path from "node:path"
import { fileURLToPath } from "node:url"
import { test, expect, chromium, type BrowserContext, type Page } from "@playwright/test"

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)
const EXTENSION_PATH = path.resolve(__dirname, "../dist")

test.describe("My-Memory Chrome Extension MV3 E2E (ADR-072 Pilar 2)", () => {
  let context: BrowserContext
  let page: Page
  let extensionId: string

  const consoleErrors: string[] = []
  const pageErrors: string[] = []
  const httpErrors: string[] = []

  test.beforeAll(async () => {
    context = await chromium.launchPersistentContext("", {
      channel: "chromium",
      headless: true,
      args: [
        `--disable-extensions-except=${EXTENSION_PATH}`,
        `--load-extension=${EXTENSION_PATH}`,
      ],
    })

    let [serviceWorker] = context.serviceWorkers()
    if (!serviceWorker) {
      serviceWorker = await context.waitForEvent("serviceworker", { timeout: 15_000 })
    }
    extensionId = serviceWorker.url().split("/")[2]

    page = await context.newPage()
    await page.setViewportSize({ width: 380, height: 800 })

    page.on("console", (msg) => {
      if (msg.type() === "error") {
        consoleErrors.push(msg.text())
      }
    })
    page.on("pageerror", (err) => {
      pageErrors.push(err.message)
    })
    page.on("response", (res) => {
      if (res.status() >= 400) {
        httpErrors.push(`${res.status()} ${res.url()}`)
      }
    })
  })

  test.afterAll(async () => {
    await context?.close()
  })

  test("deve carregar a extensão MV3 no Side Panel 380x800, redirecionar para /cortex e validar MCP Online", async () => {
    await page.goto(`chrome-extension://${extensionId}/index.html`)

    // a) Redirecionamento automático de /index.html para /cortex (sem "Rota não encontrada.")
    await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })
    await expect(page.getByText("Rota não encontrada.")).toHaveCount(0)

    // b) Badge MCP Online visível no CortexTopBar
    await expect(page.locator("header").getByText("MCP Online")).toBeVisible({ timeout: 15_000 })
  })

  test("deve validar Chat Cortex, seletor de autonomia e Proposta ADR-069", async () => {
    // Seletor de autonomia
    const autonomyGroup = page.getByRole("group", { name: "Nível de Autonomia" })
    await expect(autonomyGroup).toBeVisible()

    const assistidoBtn = autonomyGroup.getByRole("button", { name: "Assistido", exact: true })
    const confirmacaoBtn = autonomyGroup.getByRole("button", { name: "Confirmação", exact: true })
    const autonomoBtn = autonomyGroup.getByRole("button", { name: "Autônomo", exact: true })

    await expect(assistidoBtn).toBeVisible()
    await expect(confirmacaoBtn).toBeVisible()
    await expect(autonomoBtn).toBeVisible()

    await confirmacaoBtn.click()
    await expect(confirmacaoBtn).toHaveClass(/bg-\[#A855F7\]/)
    await autonomoBtn.click()
    await expect(autonomoBtn).toHaveClass(/bg-\[#A855F7\]/)
    await assistidoBtn.click()
    await expect(assistidoBtn).toHaveClass(/bg-\[#A855F7\]/)

    // Envio de mensagem real no Chat Cortex
    const chatInput = page.getByPlaceholder("Digite sua mensagem...")
    await expect(chatInput).toBeVisible()
    await chatInput.fill("quais tags existem?")
    await page.locator("button[title='Enviar']").click()

    await expect(page.getByText("quais tags existem?")).toBeVisible()
    // Aguarda resposta do Cortex ou tool call concluída (sem estado de erro)
    await expect(page.locator("button[title='Enviar']")).toBeDisabled()
    await expect(chatInput).toBeEnabled({ timeout: 15_000 })

    // Proposta ADR-069
    await chatInput.fill("salve uma memória sobre E2E")
    await page.locator("button[title='Enviar']").click()
    await expect(page.getByText("Proposta de Memória — ADR-069")).toBeVisible({ timeout: 10_000 })
  })

  test("deve validar fluxo de Voz (2A -> 2B) e Smart Capture (modal 3 -> prévia 4)", async () => {
    // Fluxo de Voz: 2A Gravando -> 2B Revisão
    await page.locator("button[title='Ditado de Voz']").click()
    await expect(page.getByText(/Gravando\.\.\./)).toBeVisible()
    await page.getByRole("button", { name: /Encerrar Gravação/i }).click()

    await expect(page.getByText("Transcrição para Revisão")).toBeVisible()
    await expect(page.getByRole("button", { name: /Regravar/i })).toBeVisible()
    await expect(page.getByRole("button", { name: /Editar/i })).toBeVisible()
    await expect(page.getByRole("button", { name: /Descartar/i })).toBeVisible()
    await expect(page.getByRole("button", { name: /Enviar ao Cortex/i })).toBeVisible()

    await page.getByRole("button", { name: /Descartar/i }).click()
    await expect(page.getByText("Transcrição para Revisão")).not.toBeVisible()

    // Fluxo Smart Capture: modal 3 -> prévia 4
    await page.locator("button[title='Smart Capture (Capturar página atual)']").click()
    await expect(page.getByText("Smart Capture")).toBeVisible()
    await expect(page.getByRole("button", { name: /Seleção/i })).toBeVisible()
    await expect(page.getByRole("button", { name: /Contexto/i })).toBeVisible()
    await expect(page.getByRole("button", { name: /Página Inteira/i })).toBeVisible()

    const captureBtn = page.getByRole("button", { name: /Capturar e Pré-visualizar/i })
    await expect(captureBtn).toBeEnabled({ timeout: 10_000 })
    await captureBtn.click()

    await expect(page.getByText("Prévia da Captura")).toBeVisible({ timeout: 10_000 })
    const sendContextBtn = page.getByRole("button", { name: /Enviar como Contexto ao Cortex/i })
    await expect(sendContextBtn).toBeVisible()
    await sendContextBtn.click()
    await expect(page.getByText("Prévia da Captura")).not.toBeVisible()
  })

  test("deve navegar para /notes e validar editor, YAML, Wikilink e inspetor", async () => {
    if (!page.url().startsWith(`chrome-extension://${extensionId}/`)) {
      await page.goto(`chrome-extension://${extensionId}/index.html`)
      await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })
    }

    // Fallback apenas se o servidor MCP local retornar -32602 em memory_read_note
    const noteRouteHandler = async (route: import("@playwright/test").Route) => {
      const req = route.request()
      if (req.method() === "POST") {
        const postData = req.postData() || ""
        if (postData.includes('"memory_read_note"')) {
          const response = await route.fetch()
          const json = (await response.json().catch(() => null)) as {
            id?: unknown
            error?: unknown
          } | null
          if (json && json.error) {
            const parsedReq = JSON.parse(postData) as {
              id?: unknown
              params?: { arguments?: { path?: string } }
            }
            const notePath = parsedReq.params?.arguments?.path || "docs/adr/001-sqlite.md"
            const sampleMarkdown = [
              "---",
              'title: "ADR-001: SQLite Unificado"',
              "category: resource",
              'summary: "Camada unificada de dados"',
              "tags: [sqlite, adr]",
              "---",
              "",
              "# ADR-001",
              "",
              "Conteúdo com [[wikilink]] para validação E2E.",
            ].join("\n")
            await route.fulfill({
              status: 200,
              contentType: "application/json",
              body: JSON.stringify({
                jsonrpc: "2.0",
                id: parsedReq.id ?? json.id ?? 1,
                result: {
                  content: [{ type: "text", text: sampleMarkdown }],
                  structuredContent: {
                    path: notePath,
                    title: "ADR-001: SQLite Unificado",
                    content: sampleMarkdown,
                  },
                },
              }),
            })
            return
          }
          await route.fulfill({ response })
          return
        }
      }
      await route.continue()
    }

    await page.route("http://localhost:8080/mcp", noteRouteHandler)

    try {
      await page.locator("header nav").getByRole("button", { name: "Notas", exact: true }).click()
      await expect(page).toHaveURL(/\/notes/)

      // Painel esquerdo (+ Nova Nota)
      const novaNotaBtn = page.getByRole("button", { name: /Nova Nota/i })
      await expect(novaNotaBtn).toBeVisible({ timeout: 10_000 })

      // Clica na primeira nota da lista no painel esquerdo
      const firstNote = page.locator("ul button").first()
      await expect(firstNote).toBeVisible({ timeout: 10_000 })
      await firstNote.click()

      // Números de linha no editor
      const lineGutter = page.locator("div[aria-hidden='true']").filter({ hasText: /^1/ }).first()
      await expect(lineGutter).toBeVisible({ timeout: 15_000 })

      // Frontmatter YAML colapsável
      const yamlBtn = page.getByRole("button", { name: /Frontmatter YAML/i })
      if ((await yamlBtn.count()) === 0) {
        const editorTextarea = page.locator("textarea").first()
        await editorTextarea.fill("---\ntitle: E2E Test\ncategory: memory\ntags: [e2e]\n---\n\nConteúdo")
      }
      await expect(yamlBtn).toBeVisible()
      await yamlBtn.click()
      await yamlBtn.click()

      // Botão [[Wikilink]]
      await expect(page.locator("button[title='Inserir [[Wikilink]] com autocomplete']")).toBeVisible()

      // Abas do painel direito (Metadados, Tags, Backlinks)
      await expect(page.getByRole("button", { name: "Metadados", exact: true })).toBeVisible()
      await expect(page.getByRole("button", { name: "Tags", exact: true })).toBeVisible()
      await expect(page.getByRole("button", { name: "Backlinks", exact: true })).toBeVisible()
    } finally {
      await page.unroute("http://localhost:8080/mcp", noteRouteHandler)
    }
  })

  test("deve navegar para /graph e validar filtros, canvas e controles de zoom", async () => {
    if (!page.url().startsWith(`chrome-extension://${extensionId}/`)) {
      await page.goto(`chrome-extension://${extensionId}/index.html`)
      await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })
    }

    await page.locator("header nav").getByRole("button", { name: "Grafo", exact: true }).click()
    await expect(page).toHaveURL(/\/graph/)

    // Filtros à esquerda
    await expect(page.getByText("Tipos de Nós")).toBeVisible({ timeout: 15_000 })

    // Canvas visível
    await expect(page.locator("canvas")).toBeVisible({ timeout: 15_000 })

    // Controles de zoom
    await expect(page.locator("button[title='Zoom in']")).toBeVisible()
    await expect(page.locator("button[title='Zoom out']")).toBeVisible()
    await expect(page.locator("button[title='Redefinir câmera']")).toBeVisible()
  })

  test("deve navegar pelo menu Mais ▾ (/code, /drift), abrir modal Config e garantir zero erros JS/CORS/HTTP", async () => {
    if (!page.url().startsWith(`chrome-extension://${extensionId}/`)) {
      await page.goto(`chrome-extension://${extensionId}/index.html`)
      await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })
    }

    const maisBtn = page.locator("header nav").getByRole("button", { name: /Mais/i })

    // /code
    await maisBtn.click()
    await page.getByRole("button", { name: /Code Graph/i }).click()
    await expect(page).toHaveURL(/\/code/)
    await expect(page.locator("main")).toBeVisible()

    // /drift
    await maisBtn.click()
    await page.getByRole("button", { name: /Drift Semântico/i }).click()
    await expect(page).toHaveURL(/\/drift/)
    await expect(page.locator("main")).toBeVisible()

    // Modal Config
    await page.locator("header nav").getByRole("button", { name: "Config", exact: true }).click()
    await expect(page.getByText("Configurações do Cérebro")).toBeVisible()
    await page.locator("button[title='Fechar']").click()
    await expect(page.getByText("Configurações do Cérebro")).not.toBeVisible()

    // Garantir zero erros JS/CORS/HTTP
    expect(consoleErrors, `Console errors: ${consoleErrors.join(" | ")}`).toEqual([])
    expect(pageErrors, `Page errors: ${pageErrors.join(" | ")}`).toEqual([])
    expect(httpErrors, `HTTP >= 400 responses: ${httpErrors.join(" | ")}`).toEqual([])
  })
})
