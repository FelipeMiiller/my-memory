import { test, expect } from "@playwright/test"

test.describe("My-Memory Dashboard E2E", () => {
  test("deve carregar a página inicial (Overview)", async ({ page }) => {
    await page.goto("/")
    await expect(page).toHaveTitle(/My-Memory/i)

    // Verifica presença da barra de navegação principal na sidebar
    const nav = page.locator("nav")
    await expect(nav).toBeVisible()
    await expect(page.getByRole("link", { name: /grafo/i })).toBeVisible()
  })

  test("deve exibir sidebar estilo shadcn/ui e listar repositórios", async ({ page }) => {
    await page.goto("/")

    // Sidebar deve estar visível
    const sidebar = page.locator("aside")
    await expect(sidebar).toBeVisible()

    // Marca my-memory
    await expect(sidebar.getByRole("link", { name: /my-memory/i })).toBeVisible()

    // Seção de Repositórios na sidebar lista os repositórios detectados
    await expect(sidebar.getByText("Repositórios").first()).toBeVisible()
    await expect(sidebar.getByText(/Cofre Central \(Obsidian\)/i).first()).toBeVisible()
    await expect(sidebar.getByText(/Repositório Local/i).first()).toBeVisible()

    // Testar o Switcher de Repositório (dropdown de alternar repositório)
    const switcherBtn = sidebar.locator("button[aria-expanded]")
    await expect(switcherBtn).toBeVisible()
    await switcherBtn.click()

    // O dropdown de seleção de repositório abre e lista as opções
    await expect(sidebar.getByText("Alternar Repositório")).toBeVisible()
    await expect(sidebar.getByText("repo_central").first()).toBeVisible()

    // Clicar no repositório local na lista de repositórios da sidebar
    const repoItemBtn = sidebar.locator("div:has(> div:text-is('Repositórios')) >> button:has-text('Repositório Local')")
    await repoItemBtn.click()

    // Valida que o topbar atualizou o repositório ativo e o badge de escopo
    await expect(page.locator("header").getByText("repo_e4c8f3b1a2d5")).toBeVisible()
    await expect(page.locator("header").getByText(/Repositório \(Código AST\)/i)).toBeVisible()
  })

  test("deve carregar a página do Grafo com separação entre Central e Repositório", async ({ page }) => {
    await page.goto("/graph")

    // Painel do Grafo
    await expect(page.getByRole("heading", { name: /grafo interativo/i })).toBeVisible()

    // Botoes de separação de escopo no painel do Grafo (ADR-061, ADR-062, ADR-068)
    const main = page.locator("main")
    const centralBtn = main.getByRole("button", { name: "Cofre Central (Obsidian)", exact: true })
    const repoBtn = main.getByRole("button", { name: "Repositório (Código / AST Graphify)", exact: true })
    const unificadoBtn = main.getByRole("button", { name: "Unificado", exact: true })

    await expect(centralBtn).toBeVisible()
    await expect(repoBtn).toBeVisible()
    await expect(unificadoBtn).toBeVisible()

    // Canvas do grafo 2D deve estar presente
    const canvas = page.locator("canvas")
    await expect(canvas).toBeVisible({ timeout: 15000 })

    // Valida que o escopo inicial é 'central' e o repositório é 'repo_central'
    const scopeStat = page.locator("div:has(> p:text-is('Escopo')) >> p").nth(1)
    const repoStat = page.locator("div:has(> p:text-is('Repositório')) >> p").nth(1)
    const nodesStat = page.locator("div:has(> p:text-is('Nós')) >> p").nth(1)
    const edgesStat = page.locator("div:has(> p:text-is('Arestas')) >> p").nth(1)

    await expect(scopeStat).toHaveText("central", { timeout: 10000 })
    await expect(repoStat).toHaveText(/repo_central/i)
    const centralNodesText = await nodesStat.innerText()
    const centralEdgesText = await edgesStat.innerText()
    const centralNodes = parseInt(centralNodesText, 10)
    const centralEdges = parseInt(centralEdgesText, 10)

    console.log(`[E2E] Cofre Central -> Nós: ${centralNodes}, Arestas: ${centralEdges}, Repositório: repo_central`)
    expect(centralNodes).toBeGreaterThan(0)
    expect(centralEdges).toBeGreaterThan(0)

    // Alternar para o escopo do repositório (Código / AST Graphify)
    // Escuta a requisição MCP correspondente com scope='repo'
    const repoRequestPromise = page.waitForRequest(
      (req) =>
        req.url().includes("/mcp") &&
        req.postData()?.includes('"scope":"repo"') === true,
      { timeout: 10000 }
    )
    await repoBtn.click()
    await repoRequestPromise

    // Valida que o botão ficou ativo e os tiles de métricas atualizaram para o repo
    await expect(repoBtn).toHaveClass(/bg-background/)
    await expect(scopeStat).toHaveText("repo", { timeout: 10000 })
    await expect(repoStat).toHaveText(/repo_e4c8f3b1a2d5/i)

    const repoNodesText = await nodesStat.innerText()
    const repoEdgesText = await edgesStat.innerText()
    const repoNodes = parseInt(repoNodesText, 10)
    const repoEdges = parseInt(repoEdgesText, 10)

    console.log(`[E2E] Repositório Código -> Nós: ${repoNodes}, Arestas: ${repoEdges}, Repositório: repo_e4c8f3b1a2d5`)
    expect(repoNodes).toBeGreaterThan(0)
    expect(repoEdges).toBeGreaterThan(0)

    // PROVA DE SEPARAÇÃO: Contagem de nós e arestas é completamente diferente
    expect(centralNodes).not.toBe(repoNodes)
    expect(centralEdges).not.toBe(repoEdges)

    // Alternar de volta para o cofre central
    const centralRequestPromise = page.waitForRequest(
      (req) =>
        req.url().includes("/mcp") &&
        req.postData()?.includes('"scope":"central"') === true,
      { timeout: 10000 }
    )
    await centralBtn.click()
    await centralRequestPromise

    await expect(centralBtn).toHaveClass(/bg-background/)
    await expect(scopeStat).toHaveText("central", { timeout: 10000 })
    await expect(repoStat).toHaveText(/repo_central/i)
    await expect(nodesStat).toHaveText(centralNodesText)
  })

  test("deve navegar para a página de Notas", async ({ page }) => {
    await page.goto("/notes")
    await expect(page.locator("body")).toBeVisible()
    // A rota /notes deve carregar sem erros de runtime
    const heading = page.locator("h1, h2, h3").first()
    await expect(heading).toBeVisible({ timeout: 10000 })
  })

  test("deve navegar para a página de Código (AST Code Graph)", async ({ page }) => {
    await page.goto("/code")
    await expect(page.locator("body")).toBeVisible()
    const heading = page.locator("h1, h2, h3").first()
    await expect(heading).toBeVisible({ timeout: 10000 })
  })
})
