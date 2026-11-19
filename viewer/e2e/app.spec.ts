import { test, expect } from "@playwright/test"

test.describe("My-Memory Dashboard E2E", () => {
  test("deve carregar a página inicial (Overview)", async ({ page }) => {
    await page.goto("/")
    await expect(page).toHaveTitle(/My-Memory/i)

    // Verifica presença da barra de navegação principal
    const nav = page.locator("nav")
    await expect(nav).toBeVisible()
    await expect(page.getByRole("link", { name: /grafo/i })).toBeVisible()
  })

  test("deve carregar a página do Grafo com separação entre Central e Repositório", async ({ page }) => {
    await page.goto("/graph")

    // Painel do Grafo
    await expect(page.getByText("Grafo interativo")).toBeVisible()

    // Botoes de separação de escopo (ADR-061, ADR-062, ADR-068)
    const centralBtn = page.getByRole("button", { name: /Cofre Central \(Obsidian\)/i })
    const repoBtn = page.getByRole("button", { name: /Repositório \(Código \/ AST Graphify\)/i })
    const unificadoBtn = page.getByRole("button", { name: /Unificado/i })

    await expect(centralBtn).toBeVisible()
    await expect(repoBtn).toBeVisible()
    await expect(unificadoBtn).toBeVisible()

    // Canvas do grafo 2D deve estar presente
    const canvas = page.locator("canvas")
    await expect(canvas).toBeVisible({ timeout: 15000 })

    // Alternar para o escopo do repositório (Código / AST)
    await repoBtn.click()
    await expect(repoBtn).toHaveClass(/bg-background/)

    // Alternar de volta para o cofre central
    await centralBtn.click()
    await expect(centralBtn).toHaveClass(/bg-background/)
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
