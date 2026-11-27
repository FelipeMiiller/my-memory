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

  test("deve navegar para /notes sem fallback -32602 e validar editor Markdown, 13 botões, Wikilink dropdown, Backlinks à esquerda e + Nova Tag", async () => {
    if (!page.url().startsWith(`chrome-extension://${extensionId}/`)) {
      await page.goto(`chrome-extension://${extensionId}/index.html`)
      await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })
    }

    const writeNoteCalls: Array<{ name: string; arguments: Record<string, unknown> }> = []
    const unrouteWrite = await captureWriteNoteRoute(page, writeNoteCalls)

    try {
      await page.locator("header nav").getByRole("button", { name: "Notas", exact: true }).click()
      await expect(page).toHaveURL(/\/notes/)

      // Título Editor Markdown sem nomenclatura legada
      await expect(page.getByText(/Editor Markdown/)).toBeVisible({ timeout: 10_000 })
      await expect(page.locator("body")).not.toContainText(
        new RegExp(["frank", "md"].join(""), "i")
      )

      // Validação estrita de todos os 13 botões da toolbar Markdown
      const expectedToolbarTitles = [
        "H1",
        "H2",
        "H3",
        "Negrito (B)",
        "Itálico (I)",
        "Tachado (S)",
        "Bullet List",
        "Task List",
        "Blockquote",
        "Código (</>)",
        "Bloco Estruturado ({})",
        "Callout / Texto (T)",
        "Inserir [[Wikilink]] com autocomplete",
      ]
      for (const title of expectedToolbarTitles) {
        await expect(page.locator(`button[title='${title}']`)).toBeVisible()
      }

      // Painel esquerdo (+ Nova Nota) e validação estrita de path relativo
      const novaNotaBtn = page.getByRole("button", { name: /Nova Nota/i })
      await expect(novaNotaBtn).toBeVisible({ timeout: 10_000 })
      await novaNotaBtn.click()

      const newNoteInput = page.getByPlaceholder("notes/meu-novo-assunto.md")
      await expect(newNoteInput).toBeVisible()
      await newNoteInput.fill("C:\\evil.md")
      await page.getByRole("button", { name: "Criar Nota", exact: true }).click()
      await expect(page.getByRole("alert")).toBeVisible()

      await newNoteInput.fill("../evil.md")
      await page.getByRole("button", { name: "Criar Nota", exact: true }).click()
      await expect(page.getByRole("alert")).toBeVisible()

      await page.getByRole("button", { name: "Cancelar", exact: true }).click()
      await expect(newNoteInput).not.toBeVisible()

      // Painel esquerdo: seção Backlinks visível e interativa via Tags do Vault
      await expect(page.getByText("Tags do Vault")).toBeVisible({ timeout: 15_000 })
      await expect(page.getByText("Backlinks", { exact: true }).first()).toBeVisible()

      // Filtra pasta docs e abre nota real (docs/ARCHITECTURE.md) sem stub de memory_read_note
      await page.getByPlaceholder("Filtrar pasta (ex: docs/adr)").fill("docs")
      const archBtn = page.locator("ul button", { hasText: "docs/ARCHITECTURE.md" }).first()
      await expect(archBtn).toBeVisible({ timeout: 15_000 })
      await archBtn.click()

      // Números de linha no editor carregados do conteúdo real
      const lineGutter = page.locator("div[aria-hidden='true']").filter({ hasText: /^1/ }).first()
      await expect(lineGutter).toBeVisible({ timeout: 15_000 })
      await expect(page.getByPlaceholder(/Digite seu markdown aqui/i)).toHaveValue(
        /Arquitetura do My-Memory/
      )

      // Frontmatter YAML colapsável (conteúdo de chunks do índice vem sem quebras de linha)
      const yamlBtn = page.getByRole("button", { name: /Frontmatter YAML/i })
      if ((await yamlBtn.count()) === 0) {
        await page
          .getByPlaceholder(/Digite seu markdown aqui/i)
          .fill(
            "---\ntitle: Arquitetura do My-Memory\ncategory: resource\ntags: [architecture, e2e]\n---\n\n# Arquitetura do My-Memory\n\nConteúdo validado."
          )
      }
      await expect(yamlBtn).toBeVisible()
      await yamlBtn.click()
      await yamlBtn.click()

      // Alternância Leitura / Split / Editor
      const leituraBtn = page.getByRole("button", { name: "Leitura", exact: true })
      const splitBtn = page.getByRole("button", { name: "Split", exact: true })
      const editorBtn = page.getByRole("button", { name: "Editor", exact: true })
      const editorTextarea = page.getByPlaceholder(/Digite seu markdown aqui/i)

      await leituraBtn.click()
      await expect(editorTextarea).not.toBeVisible()
      await expect(page.locator(".markdown-body")).toBeVisible()

      await editorBtn.click()
      await expect(editorTextarea).toBeVisible()
      await expect(page.locator(".markdown-body")).not.toBeVisible()

      await splitBtn.click()
      await expect(editorTextarea).toBeVisible()
      await expect(page.locator(".markdown-body")).toBeVisible()

      // Botão [[Wikilink]] dispara autocomplete real via /api/cortex/notes/wikilinks
      const wikilinkBtn = page.locator("button[title='Inserir [[Wikilink]] com autocomplete']")
      await wikilinkBtn.click()
      await expect(page.getByText("Sugestões de [[Wikilink]]")).toBeVisible({ timeout: 10_000 })
      const firstSuggestion = page
        .locator("div.shadow-xl")
        .filter({ hasText: "Sugestões de [[Wikilink]]" })
        .locator("ul button")
        .first()
      await expect(firstSuggestion).toBeVisible({ timeout: 10_000 })
      await firstSuggestion.click()
      await expect(editorTextarea).toHaveValue(/\[\[[^\]]+\]\]/)

      // Aba Tags -> + Nova Tag atualiza YAML e chama memory_write_note exibindo 🟢 Salvo
      await page.getByRole("button", { name: "Metadados", exact: true }).click()
      await expect(page.getByRole("button", { name: "Backlinks", exact: true })).toBeVisible()
      await page.getByRole("button", { name: "Tags", exact: true }).click()

      await page.getByPlaceholder("#nova-tag").fill("#e2e-tag-teste")
      await page.getByRole("button", { name: "+ Nova Tag" }).click()
      await expect(page.getByText("🟢 Salvo")).toBeVisible({ timeout: 10_000 })
      expect(writeNoteCalls.length).toBeGreaterThanOrEqual(1)
      const tagWriteCall = writeNoteCalls[writeNoteCalls.length - 1]
      expect(tagWriteCall.arguments.path).toBe("docs/ARCHITECTURE.md")
      expect(tagWriteCall.arguments.tags).toContain("e2e-tag-teste")

      // Botões H1 e Task List + Banner de Proposta de Alteração (ADR-069)
      await page.locator("button[title='H1']").click()
      await expect(editorTextarea).toHaveValue(/# Título H1/)
      await page.locator("button[title='Task List']").click()
      await expect(editorTextarea).toHaveValue(/- \[ \] Tarefa/)

      await editorTextarea.fill(
        "---\ntitle: Proposta E2E\nproposta: true\ntarget_files: [docs/README.md]\n---\n\nConteúdo da proposta"
      )
      await expect(page.getByText("Proposta de Alteração (ADR-069)")).toBeVisible()

      // Alternância de repositório no CortexTopBar -> banner somente leitura e Tags do Vault + Backlinks à esquerda
      const repoSelect = page.getByLabel("Repositório Ativo")
      const localOptionValue = await repoSelect.evaluate((el: HTMLSelectElement) => {
        const opt = Array.from(el.options).find((o) => o.value !== "repo_central")
        return opt?.value ?? ""
      })
      expect(localOptionValue).not.toBe("")
      await repoSelect.selectOption(localOptionValue)
      await expect(page.getByText("Repositório Somente Leitura (ADR-069)")).toBeVisible()
      await expect(novaNotaBtn).toBeDisabled()

      // Limpa filtro de pasta e seleciona tag do repositório local para popular Backlinks à esquerda
      await page.getByPlaceholder("Filtrar pasta (ex: docs/adr)").fill("")
      const tagsVaultPanel = page
        .locator("section")
        .filter({ has: page.getByRole("heading", { name: "Tags do Vault" }) })
      const firstVaultTag = tagsVaultPanel.locator("button").first()
      await expect(firstVaultTag).toBeVisible({ timeout: 15_000 })
      await firstVaultTag.click()
      await expect(page.getByText(/[1-9]\d* referências/)).toBeVisible({ timeout: 10_000 })

      await repoSelect.selectOption("repo_central")
      await expect(page.getByText("Repositório Somente Leitura (ADR-069)")).not.toBeVisible()
      await expect(novaNotaBtn).toBeEnabled()
    } finally {
      await unrouteWrite()
    }
  })

  test("deve navegar para /graph, selecionar nó no Canvas, inspecionar Triptych (Drift/Code) e abrir nota no editor", async () => {
    if (!page.url().startsWith(`chrome-extension://${extensionId}/`)) {
      await page.goto(`chrome-extension://${extensionId}/index.html`)
      await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })
    }

    await page.locator("header nav").getByRole("button", { name: "Grafo", exact: true }).click()
    await expect(page).toHaveURL(/\/graph/)

    // Seletor de escopo canônico e sincronização com CortexTopBar
    const centralScopeBtn = page.getByRole("button", { name: "Cérebro (Obsidian)", exact: true })
    const localScopeBtn = page.getByRole("button", { name: "Repositório Local", exact: true })
    const unifiedScopeBtn = page.getByRole("button", { name: "Unificado", exact: true })
    const repoSelect = page.getByLabel("Repositório Ativo")

    await expect(centralScopeBtn).toBeVisible({ timeout: 15_000 })
    await expect(localScopeBtn).toBeVisible()
    await expect(unifiedScopeBtn).toBeVisible()

    // Filtros à esquerda e Canvas visível
    await expect(page.getByText("Tipos de Nós")).toBeVisible({ timeout: 15_000 })
    const canvas = page.locator("canvas")
    await expect(canvas).toBeVisible({ timeout: 15_000 })

    // Controles de zoom
    await expect(page.locator("button[title='Zoom in']")).toBeVisible()
    await expect(page.locator("button[title='Zoom out']")).toBeVisible()
    await expect(page.locator("button[title='Redefinir câmera']")).toBeVisible()

    // Seleciona um nó real desenhado no Canvas (fora das barras de overlay)
    const selectAnyRenderedNode = async () => {
      await canvas.scrollIntoViewIfNeeded()
      await page.waitForTimeout(700)
      const candidates = await page.evaluate(() => {
        const c = document.querySelector("canvas")
        if (!c) return [] as Array<[number, number]>
        const ctx = c.getContext("2d")
        if (!ctx) return [] as Array<[number, number]>
        const dpr = window.devicePixelRatio || 1
        const w = c.width
        const h = c.height
        const data = ctx.getImageData(0, 0, w, h).data
        const hits: Array<[number, number]> = []
        const yMin = Math.floor(80 * dpr)
        const yMax = Math.floor(380 * dpr)
        const xMin = Math.floor(20 * dpr)
        const xMax = Math.floor((w / dpr - 20) * dpr)
        for (let y = yMin; y < yMax; y += 8) {
          for (let x = xMin; x < xMax; x += 8) {
            const idx = (y * w + x) * 4
            const r = data[idx]
            const g = data[idx + 1]
            const b = data[idx + 2]
            if ((r > 40 || g > 40 || b > 55) && !(r > 230 && g > 230 && b > 230)) {
              hits.push([Math.round(x / dpr), Math.round(y / dpr)])
            }
          }
        }
        return hits
      })

      for (let i = 0; i < Math.min(candidates.length, 30); i++) {
        const [px, py] = candidates[i]
        await canvas.click({ position: { x: px, y: py } })
        if (
          await page
            .getByRole("button", { name: "Abrir Nota no Editor" })
            .isVisible()
            .catch(() => false)
        ) {
          return true
        }
      }
      return false
    }

    const selectedInCentral = await selectAnyRenderedNode()
    expect(selectedInCentral).toBe(true)

    // Verifica todas as seções do Triptych Inspector
    await expect(page.getByText("Triptych Inspector", { exact: true })).toBeVisible()
    await expect(page.getByRole("button", { name: "Abrir Nota no Editor" })).toBeVisible()
    await expect(page.getByText(/Backlinks \(\d+\)/)).toBeVisible()
    await expect(page.getByText(/Forward Links \(\d+\)/)).toBeVisible()
    await expect(page.getByText("Semantic Drift", { exact: true })).toBeVisible()
    await expect(page.getByText(/Code Graph links \(\d+\)/)).toBeVisible()

    // Alternar escopo Repositório Local -> Unificado -> selecionar nó e abrir no editor
    await localScopeBtn.click()
    await expect(localScopeBtn).toHaveClass(/font-semibold/)
    await expect(repoSelect).not.toHaveValue("repo_central")
    await expect(canvas).toBeVisible({ timeout: 15_000 })

    await unifiedScopeBtn.click()
    await expect(unifiedScopeBtn).toHaveClass(/font-semibold/)
    await expect(canvas).toBeVisible({ timeout: 15_000 })

    const selectedInUnified = await selectAnyRenderedNode()
    expect(selectedInUnified).toBe(true)
    await page.getByRole("button", { name: "Abrir Nota no Editor" }).click()
    await expect(page).toHaveURL(/\/notes\?path=/, { timeout: 10_000 })

    await page.locator("header nav").getByRole("button", { name: "Grafo", exact: true }).click()
    await expect(page).toHaveURL(/\/graph/)
    await centralScopeBtn.click()
    await expect(centralScopeBtn).toHaveClass(/font-semibold/)
    await expect(repoSelect).toHaveValue("repo_central")
  })

  test("deve navegar pelo menu Mais ▾ (/code, /drift), persistir autonomia e LLM DB com segredo mascarado no Config", async () => {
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

    // Snapshot da config original para restauração limpa em finally
    const origCfgRes = await context.request.get(`${MCP_BASE}/api/cortex/config`)
    expect(origCfgRes.status()).toBe(200)
    const origCfg = (await origCfgRes.json()) as {
      autonomy: string
      llm_provider: string
      llm_base_url: string
      llm_model: string
      has_api_key: boolean
    }

    const secretKey = "sk-e2e-test-secret-9876"

    try {
      // Modal Config: PIN errado -> PIN '1234' -> editar Autonomia e LLM DB -> salvar
      await page.locator("header nav").getByRole("button", { name: "Config", exact: true }).click()
      await expect(page.getByText("Configurações do Cérebro")).toBeVisible()

      const pinInput = page.getByPlaceholder("Digite o PIN de acesso...")
      const accessBtn = page.getByRole("button", { name: /Acessar Configurações/i })

      await pinInput.fill("9999")
      await accessBtn.click()
      await expect(page.getByText(/PIN incorreto/i)).toBeVisible()

      await pinInput.fill("1234")
      await accessBtn.click()
      await expect(page.getByText(/Sincronização com GitHub/i)).toBeVisible()

      await page.getByLabel("Autonomia do Cortex").selectOption("autonomous")
      await page.getByLabel("Provedor LLM").selectOption("openai")
      await page.getByLabel("URL Base LLM").fill("https://api.openai.com/v1")
      await page.getByLabel("Modelo LLM").fill("gpt-4o-mini")
      await page.getByLabel("API Key LLM").fill(secretKey)

      const putPromise = page.waitForResponse(
        (r) => r.url() === `${MCP_BASE}/api/cortex/config` && r.request().method() === "PUT"
      )
      await page.getByRole("button", { name: /Salvar Configurações/i }).click()
      const putRes = await putPromise
      expect(putRes.status()).toBe(200)
      const putBodyText = await putRes.text()
      expect(putBodyText).not.toContain(secretKey)

      await expect(page.getByText("Configurações do Cérebro salvas com sucesso!")).toBeVisible({
        timeout: 10_000,
      })
      await page.locator("button[title='Fechar']").click()

      // Recarrega e verifica que GET e DOM nunca expõem o segredo em texto claro
      await page.goto(`chrome-extension://${extensionId}/index.html`)
      await expect(page).toHaveURL(/\/cortex/, { timeout: 15_000 })
      await expect(page.locator("header").getByText("MCP Online")).toBeVisible({ timeout: 15_000 })

      const getRes = await context.request.get(`${MCP_BASE}/api/cortex/config`)
      expect(getRes.status()).toBe(200)
      const getText = await getRes.text()
      expect(getText).not.toContain(secretKey)
      const getJson = JSON.parse(getText) as {
        autonomy: string
        llm_provider: string
        llm_model: string
        has_api_key: boolean
        llm_api_key_masked?: string
      }
      expect(getJson.autonomy).toBe("autonomous")
      expect(getJson.llm_provider).toBe("openai")
      expect(getJson.llm_model).toBe("gpt-4o-mini")
      expect(getJson.has_api_key).toBe(true)

      await page.locator("header nav").getByRole("button", { name: "Config", exact: true }).click()
      await page.getByPlaceholder("Digite o PIN de acesso...").fill("1234")
      await page.getByRole("button", { name: /Acessar Configurações/i }).click()

      await expect(page.getByLabel("Autonomia do Cortex")).toHaveValue("autonomous")
      await expect(page.getByLabel("Provedor LLM")).toHaveValue("openai")
      await expect(page.getByLabel("Modelo LLM")).toHaveValue("gpt-4o-mini")
      await expect(page.getByText(/Chave ativa:/)).toBeVisible({ timeout: 10_000 })
      await expect(page.getByLabel("API Key LLM")).toHaveValue("")
      expect(await page.content()).not.toContain(secretKey)

      // Fluxo Bloquear e Sair
      const lockBtn = page.getByRole("button", { name: "Bloquear e Sair", exact: true })
      await expect(lockBtn).toBeVisible()
      await lockBtn.click()
      await expect(page.getByPlaceholder("Digite o PIN de acesso...")).toBeVisible()

      await page.locator("button[title='Fechar']").click()
      await expect(page.getByText("Configurações do Cérebro")).not.toBeVisible()
    } finally {
      await context.request
        .put(`${MCP_BASE}/api/cortex/config`, {
          data: {
            autonomy: origCfg.autonomy || "confirmation",
            autonomy_mode: origCfg.autonomy || "confirmation",
            llm_provider: origCfg.llm_provider || "builtin",
            llm_base_url: origCfg.llm_base_url || "",
            llm_model: origCfg.llm_model || "",
            clear_api_key: !origCfg.has_api_key,
          },
        })
        .catch(() => {})
    }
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
