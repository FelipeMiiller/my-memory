import http from "node:http"
import path from "node:path"
import { fileURLToPath } from "node:url"
import { test, expect, chromium, type BrowserContext, type Page, type Route } from "@playwright/test"

const __filename = fileURLToPath(import.meta.url)
const __dirname = path.dirname(__filename)
const EXTENSION_PATH = path.resolve(__dirname, "../dist")
const MCP_BASE = "http://localhost:8080"

const TINY_PNG_BASE64 =
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="

async function captureWriteNoteRoute(
  page: Page,
  capturedCalls: Array<{ name: string; arguments: Record<string, unknown> }>
): Promise<() => Promise<void>> {
  const handler = async (route: Route) => {
    const req = route.request()
    if (req.method() === "POST") {
      const postData = req.postData() || ""
      if (postData.includes('"memory_write_note"')) {
        const parsed = JSON.parse(postData) as {
          id?: unknown
          params?: { name?: string; arguments?: Record<string, unknown> }
        }
        const args = parsed.params?.arguments ?? {}
        capturedCalls.push({
          name: parsed.params?.name ?? "memory_write_note",
          arguments: args,
        })
        await route.fulfill({
          status: 200,
          contentType: "application/json",
          body: JSON.stringify({
            jsonrpc: "2.0",
            id: parsed.id ?? 1,
            result: {
              content: [
                {
                  type: "text",
                  text: `Nota gravada (simulado E2E): ${String(args.path ?? "")}`,
                },
              ],
              structuredContent: {
                path: String(args.path ?? ""),
                saved: true,
              },
            },
          }),
        })
        return
      }
    }
    await route.continue()
  }

  await page.route(`${MCP_BASE}/mcp`, handler)
  return async () => {
    await page.unroute(`${MCP_BASE}/mcp`, handler)
  }
}

test.describe("My-Memory Chrome Extension MV3 E2E (ADR-072 Pilar 2)", () => {
  let context: BrowserContext
  let page: Page
  let extensionId: string

  const consoleErrors: string[] = []
  const pageErrors: string[] = []
  const httpErrors: string[] = []
  const createdSessionIds = new Set<string>()
  let allowSimulatedHealthFailure = false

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
        const txt = msg.text()
        if (allowSimulatedHealthFailure && /503|ERR_FAILED|Failed to load resource/i.test(txt)) {
          return
        }
        consoleErrors.push(txt)
      }
    })
    page.on("pageerror", (err) => {
      pageErrors.push(err.message)
    })
    page.on("response", (res) => {
      if (res.url().startsWith(`${MCP_BASE}/api/cortex/chat`) && res.status() === 200) {
        void res
          .json()
          .then((body: { session_id?: string }) => {
            if (body?.session_id) createdSessionIds.add(body.session_id)
          })
          .catch(() => {})
      }
      if (res.status() >= 400) {
        if (allowSimulatedHealthFailure && res.url().startsWith(`${MCP_BASE}/health`)) {
          return
        }
        httpErrors.push(`${res.status()} ${res.url()}`)
      }
    })
  })

  test.afterAll(async () => {
    if (context) {
      for (const sid of createdSessionIds) {
        await context.request
          .delete(`${MCP_BASE}/api/cortex/sessions?id=${encodeURIComponent(sid)}`)
          .catch(() => {})
      }
    }
    await context?.close()
  })

  test("deve carregar a extensão MV3 no Side Panel 380x800, redirecionar para /cortex e validar MCP Online e Offline simulado", async () => {
    await page.goto(`chrome-extension://${extensionId}/index.html`)

    // a) Redirecionamento automático de /index.html para /cortex (sem "Rota não encontrada.")
    await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })
    await expect(page.getByText("Rota não encontrada.")).toHaveCount(0)

    // b) Badge MCP Online e switcher de repositório visíveis no CortexTopBar
    await expect(page.locator("header").getByText("MCP Online")).toBeVisible({ timeout: 15_000 })
    const repoSelect = page.getByLabel("Repositório Ativo")
    await expect(repoSelect).toBeVisible()
    await expect(repoSelect).toContainText("Cérebro (Obsidian)")
    await expect(repoSelect).toContainText("Repositório Local")

    // c) Estado simulado MCP Offline quando /health retorna 503 e recuperação limpa
    const offlineHandler = (route: Route) =>
      route.fulfill({
        status: 503,
        contentType: "application/json",
        body: JSON.stringify({ error: "MCP offline simulado" }),
      })
    allowSimulatedHealthFailure = true
    await page.route(`${MCP_BASE}/health`, offlineHandler)
    try {
      await page.goto(`chrome-extension://${extensionId}/index.html`)
      await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })
      await expect(page.locator("header").getByText("MCP Offline")).toBeVisible({ timeout: 15_000 })
    } finally {
      await page.unroute(`${MCP_BASE}/health`, offlineHandler)
      allowSimulatedHealthFailure = false
    }

    await page.goto(`chrome-extension://${extensionId}/index.html`)
    await expect(page.locator("header").getByText("MCP Online")).toBeVisible({ timeout: 15_000 })
  })

  test("deve validar tarefas multi-etapas do Cortex (approve_step, reject_step, pause, resume, cancel)", async () => {
    const createRes = await context.request.post(`${MCP_BASE}/api/cortex/tasks`, {
      data: {
        title: "Pipeline E2E Multi-etapas",
        status: "running",
        steps: [
          { id: "step_e2e_1", title: "Coletar contexto da aba", status: "pending" },
          { id: "step_e2e_2", title: "Validar proposta ADR-069", status: "pending" },
        ],
      },
    })
    expect(createRes.status()).toBe(201)
    const createdTask = (await createRes.json()) as { id: string }

    try {
      await page.goto(`chrome-extension://${extensionId}/index.html`)
      await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })

      await expect(page.getByText("Pipeline E2E Multi-etapas")).toBeVisible({ timeout: 10_000 })
      await expect(page.getByText("running · 0/2")).toBeVisible()
      await expect(page.getByText("Coletar contexto da aba")).toBeVisible()
      await expect(page.getByText("Validar proposta ADR-069")).toBeVisible()

      // Aprovar passo 1 -> 1/2
      await page.getByRole("button", { name: "Aprovar Passo" }).first().click()
      await expect(page.getByText("running · 1/2")).toBeVisible({ timeout: 10_000 })
      await expect(page.getByText("completed", { exact: true })).toBeVisible()

      // Rejeitar passo 2 -> status paused e botão Retomar
      await page.getByRole("button", { name: "Rejeitar" }).first().click()
      await expect(page.getByText("paused · 1/2")).toBeVisible({ timeout: 10_000 })
      await expect(page.getByText("rejected", { exact: true })).toBeVisible()

      const resumeBtn = page.getByRole("button", { name: "Retomar" }).first()
      await expect(resumeBtn).toBeVisible()
      await resumeBtn.click()
      await expect(page.getByText("running · 1/2")).toBeVisible({ timeout: 10_000 })

      const pauseBtn = page.getByRole("button", { name: "Pausar" }).first()
      await expect(pauseBtn).toBeVisible()
      await pauseBtn.click()
      await expect(page.getByText("paused · 1/2")).toBeVisible({ timeout: 10_000 })

      await page.getByRole("button", { name: /Cancelar/i }).first().click()
      await expect(page.getByText("Pipeline E2E Multi-etapas")).not.toBeVisible({ timeout: 10_000 })
    } finally {
      await context.request
        .post(`${MCP_BASE}/api/cortex/tasks/action`, {
          data: { task_id: createdTask.id, action: "cancel" },
        })
        .catch(() => {})
    }
  })

  test("deve validar fluxo de Voz (2A -> 2B) e Smart Capture em página HTML real com XSS sanitizado nas 5 abas", async () => {
    if (!page.url().includes("/cortex")) {
      await page.goto(`chrome-extension://${extensionId}/index.html`)
      await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })
    }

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

    // Servidor HTTP efêmero com HTML contendo vetores XSS, link e imagem reais
    const htmlServer = http.createServer((req, res) => {
      if (req.url === "/diagram.png") {
        res.writeHead(200, { "Content-Type": "image/png" })
        res.end(Buffer.from(TINY_PNG_BASE64, "base64"))
        return
      }
      const addr = htmlServer.address()
      const port = typeof addr === "object" && addr ? addr.port : 0
      res.writeHead(200, { "Content-Type": "text/html; charset=utf-8" })
      res.end(`<!doctype html>
<html lang="pt-BR">
<head><meta charset="utf-8"><title>Artigo Teste E2E</title></head>
<body>
  <main>
    <h1>Arquitetura Segura</h1>
    <p>Conteúdo principal capturado com segurança no E2E.</p>
    <script>alert(1)</script>
    <img src="http://127.0.0.1:${port}/diagram.png" alt="Diagrama E2E" onerror="alert(2)">
    <a href="http://127.0.0.1:${port}/docs">Documentação E2E</a>
  </main>
</body>
</html>`)
    })

    await new Promise<void>((resolve) => htmlServer.listen(0, "127.0.0.1", () => resolve()))
    const addr = htmlServer.address()
    const port = typeof addr === "object" && addr ? addr.port : 0
    const articlePage = await context.newPage()

    try {
      await articlePage.goto(`http://127.0.0.1:${port}/article.html`)
      await articlePage.waitForLoadState("domcontentloaded")
      await articlePage.bringToFront()

      // Fluxo Smart Capture: modal 3 -> prévia 4 sobre a aba HTML ativa
      await page.locator("button[title='Smart Capture (Capturar página atual)']").click()
      await expect(page.getByText("Smart Capture")).toBeVisible()
      await expect(page.getByText("Artigo Teste E2E")).toBeVisible({ timeout: 10_000 })
      await expect(page.getByRole("button", { name: /Seleção/i })).toBeVisible()
      await expect(page.getByRole("button", { name: /Contexto/i })).toBeVisible()
      await expect(page.getByRole("button", { name: /Página Inteira/i })).toBeVisible()
      await expect(page.getByRole("button", { name: "Capturar Screenshot" })).toBeVisible()

      const captureBtn = page.getByRole("button", { name: /Capturar e Pré-visualizar/i })
      await expect(captureBtn).toBeEnabled({ timeout: 10_000 })
      await captureBtn.click()

      await expect(page.getByText("Prévia da Captura")).toBeVisible({ timeout: 10_000 })
      await expect(page.getByRole("button", { name: "Capturar Screenshot" })).toBeVisible()

      // Valida todas as 5 abas da prévia: Resumo, Texto, HTML, Links, Mídias
      const tabResumo = page.getByRole("button", { name: "resumo", exact: true })
      const tabTexto = page.getByRole("button", { name: "texto", exact: true })
      const tabHtml = page.getByRole("button", { name: "html", exact: true })
      const tabLinks = page.getByRole("button", { name: /Links \(1\)/i })
      const tabMidias = page.getByRole("button", { name: /Mídias \(1\)/i })

      await expect(tabResumo).toBeVisible()
      await expect(tabTexto).toBeVisible()
      await expect(tabHtml).toBeVisible()
      await expect(tabLinks).toBeVisible()
      await expect(tabMidias).toBeVisible()

      await tabResumo.click()
      await expect(page.getByText(/Conteúdo principal capturado/)).toBeVisible()

      await tabTexto.click()
      await expect(page.getByText(/Arquitetura Segura/)).toBeVisible()

      await tabHtml.click()
      const htmlPre = page.locator("pre").last()
      await expect(htmlPre).toBeVisible()
      const capturedHtmlText = await htmlPre.textContent()
      expect(capturedHtmlText).toContain("Conteúdo principal capturado")
      expect(capturedHtmlText).not.toMatch(/<script/i)
      expect(capturedHtmlText).not.toContain("alert(1)")
      expect(capturedHtmlText).not.toMatch(/\bonerror\s*=/i)
      expect(capturedHtmlText).not.toContain("alert(2)")

      await tabLinks.click()
      await expect(page.getByText(/Documentação E2E/)).toBeVisible()

      await tabMidias.click()
      await expect(page.getByText(/Diagrama E2E/)).toBeVisible()

      const sendContextBtn = page.getByRole("button", { name: /Enviar como Contexto ao Cortex/i })
      await expect(sendContextBtn).toBeVisible()
      await sendContextBtn.click()
      await expect(page.getByText("Prévia da Captura")).not.toBeVisible()
      await expect(page.getByText(/Contexto:.*Artigo Teste E2E/)).toBeVisible()
    } finally {
      await articlePage.close().catch(() => {})
      htmlServer.closeAllConnections()
      await new Promise<void>((resolve) => htmlServer.close(() => resolve()))
    }
  })

  test("deve expor APENAS /cortex: as rotas da PWA não existem no plugin (ADR-074 §1)", async () => {
    await page.goto(`chrome-extension://${extensionId}/index.html`)
    await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })

    // A barra do plugin não oferece as rotas da PWA: o Side Panel é
    // captura + chat, não editor (ADR-070, ADR-074 §1).
    const header = page.locator("header")
    await expect(header.getByRole("button", { name: "Notas", exact: true })).toHaveCount(0)
    await expect(header.getByRole("button", { name: "Grafo", exact: true })).toHaveCount(0)
    await expect(header.getByRole("button", { name: "Mais", exact: true })).toHaveCount(0)

    // O que ele oferece: identidade, status do MCP, configuração e a
    // expansão para aba cheia.
    await expect(header.getByText("Cortex")).toBeVisible()
    await expect(header.getByText(/MCP (Online|Offline|Conectando)/)).toBeVisible()
    await expect(header.getByTitle("Configurações do Cérebro")).toBeVisible()
    await expect(header.getByTitle("Expandir em aba cheia")).toBeVisible()

    // A navegação direta para uma rota da PWA não entrega a tela da PWA:
    // o pacote da extensão não tem fallback de SPA, então o Chrome responde
    // `ERR_FILE_NOT_FOUND` — e o editor não aparece.
    await page.goto(`chrome-extension://${extensionId}/notes`).catch(() => {})
    await expect(page.getByText("Editor Markdown")).toHaveCount(0)

    await page.goto(`chrome-extension://${extensionId}/index.html`)
    await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })
  })

  test("deve validar Chat Cortex com tool_call real (memory_search) e Proposta ADR-069 com gating de escrita", async () => {
    test.setTimeout(60_000)
    await page.goto(`chrome-extension://${extensionId}/index.html`)
    await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })

    const writeNoteCalls: Array<{ name: string; arguments: Record<string, unknown> }> = []
    const unrouteWrite = await captureWriteNoteRoute(page, writeNoteCalls)

    try {
      // Seletor de autonomia
      const autonomyGroup = page.getByRole("group", { name: "Nível de Autonomia" })
      await expect(autonomyGroup).toBeVisible()

      const assistidoBtn = autonomyGroup.getByRole("button", { name: "Assistido", exact: true })
      const confirmacaoBtn = autonomyGroup.getByRole("button", { name: "Confirmação", exact: true })
      const autonomoBtn = autonomyGroup.getByRole("button", { name: "Autônomo", exact: true })

      await confirmacaoBtn.click()
      await expect(confirmacaoBtn).toHaveClass(/bg-\[#A855F7\]/)
      await autonomoBtn.click()
      await expect(autonomoBtn).toHaveClass(/bg-\[#A855F7\]/)
      await assistidoBtn.click()
      await expect(assistidoBtn).toHaveClass(/bg-\[#A855F7\]/)

      // Envio de mensagem real no Chat Cortex -> card tool_call memory_search
      const chatInput = page.getByPlaceholder("Digite sua mensagem...")
      await expect(chatInput).toBeVisible()

      const chat1Promise = page.waitForResponse(
        (r) => r.url() === `${MCP_BASE}/api/cortex/chat` && r.request().method() === "POST",
        { timeout: 25_000 }
      )
      await chatInput.fill("quais tags existem?")
      await page.locator("button[title='Enviar']").click()

      await expect(page.getByText("quais tags existem?")).toBeVisible()
      const chat1Res = await chat1Promise
      expect(chat1Res.status()).toBe(200)
      await expect(page.getByText("Tool Call: memory_search")).toBeVisible({ timeout: 10_000 })
      await expect(page.getByText("Executado via MCP")).toBeVisible()
      await expect(page.getByText(/Parâmetros:/)).toBeVisible()
      await expect(page.getByText(/Resultado:/)).toBeVisible()
      expect(writeNoteCalls.length).toBe(0)

      // Proposta ADR-069 com edição de campos e escrita apenas ao clicar em "Salvar no Cérebro"
      const chat2Promise = page.waitForResponse(
        (r) => r.url() === `${MCP_BASE}/api/cortex/chat` && r.request().method() === "POST",
        { timeout: 25_000 }
      )
      await chatInput.fill("salve uma memória sobre E2E")
      await page.locator("button[title='Enviar']").click()

      const chat2Res = await chat2Promise
      expect(chat2Res.status()).toBe(200)
      await expect(page.getByText("Proposta de Memória — ADR-069")).toBeVisible({ timeout: 10_000 })
      expect(writeNoteCalls.length).toBe(0)

      const proposalCard = page
        .locator("div.rounded-xl")
        .filter({ hasText: "Proposta de Memória — ADR-069" })
        .last()
      const proposalInputs = proposalCard.locator("input[type='text']")
      await proposalInputs.nth(0).fill("notes/e2e-proposta-teste.md")
      await proposalInputs.nth(1).fill("resource")
      await proposalInputs.nth(2).fill("#e2e, #cortex")

      // Ainda não houve chamada de escrita antes do clique explícito
      expect(writeNoteCalls.length).toBe(0)

      await proposalCard.getByRole("button", { name: /Salvar no Cérebro/i }).click()
      await expect(proposalCard.getByText("Salvo no Cérebro!")).toBeVisible({ timeout: 10_000 })
      expect(writeNoteCalls.length).toBe(1)
      expect(writeNoteCalls[0].arguments.path).toBe("notes/e2e-proposta-teste.md")
      expect(writeNoteCalls[0].arguments.note_type).toBe("resource")
      expect(writeNoteCalls[0].arguments.repository).toBe("repo_central")
      expect(writeNoteCalls[0].arguments.tags).toEqual(["e2e", "cortex"])
    } finally {
      await unrouteWrite()
      await context.request
        .put(`${MCP_BASE}/api/cortex/config`, {
          data: { autonomy: "confirmation", autonomy_mode: "confirmation" },
        })
        .catch(() => {})
    }

    // Garante zero erros JS/CORS/HTTP em toda a suíte
    expect(consoleErrors, `Console errors: ${consoleErrors.join(" | ")}`).toEqual([])
    expect(pageErrors, `Page errors: ${pageErrors.join(" | ")}`).toEqual([])
    expect(httpErrors, `HTTP >= 400 responses: ${httpErrors.join(" | ")}`).toEqual([])
  })
})