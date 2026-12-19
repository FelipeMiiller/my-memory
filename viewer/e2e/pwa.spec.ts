import { test, expect, chromium, type BrowserContext, type Page, type Route } from "@playwright/test"

const MCP_BASE = "http://localhost:8080"

/**
 * E2E da **PWA** do My-Memory (ADR-074 �1).
 *
 * A PWA � a superf�cie completa: Cortex, Notas, Grafo, Code Graph e Drift.
 * Ela � servida pelo transporte HTTP do MCP a partir de `.mymemory/www/app/`
 * (publicada por `make viewer`, que compila `viewer/dist-pwa/`).
 *
 * O plugin Chrome tem su�te pr�pria (`app.spec.ts`): ele exp�e **apenas**
 * `/cortex`, porque � um agente de captura no navegador.
 */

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

test.describe("My-Memory PWA E2E (ADR-074 �1 � superf�cie completa)", () => {
  let context: BrowserContext
  let page: Page

  const consoleErrors: string[] = []
  const pageErrors: string[] = []

  test.beforeAll(async () => {
    context = await chromium.launchPersistentContext("", { channel: "chromium", headless: true })
    page = await context.newPage()
    await page.setViewportSize({ width: 1280, height: 900 })

    page.on("console", (msg) => {
      if (msg.type() === "error") consoleErrors.push(msg.text())
    })
    page.on("pageerror", (err) => {
      pageErrors.push(err.message)
    })
  })

  test.afterAll(async () => {
    await context?.close()
  })

  test("deve navegar para /notes sem fallback -32602 e validar editor Markdown, 13 botões, Wikilink dropdown, Backlinks à esquerda e + Nova Tag", async () => {
    if (!page.url().startsWith(`${MCP_BASE}/`)) {
      await page.goto(`${MCP_BASE}/index.html`)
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
    if (!page.url().startsWith(`${MCP_BASE}/`)) {
      await page.goto(`${MCP_BASE}/index.html`)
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
    if (!page.url().startsWith(`${MCP_BASE}/`)) {
      await page.goto(`${MCP_BASE}/index.html`)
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
      await page.goto(`${MCP_BASE}/index.html`)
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
})