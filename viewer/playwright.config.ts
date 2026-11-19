import { defineConfig, devices } from "@playwright/test"

/**
 * Playwright E2E configuration for My-Memory Dashboard (ADR-059, ADR-060, ADR-068).
 * Tests validate the SPA React dashboard served by the MCP HTTP server.
 */
export default defineConfig({
  testDir: "./e2e",
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: "list",
  timeout: 30000,
  expect: {
    timeout: 10000,
  },
  use: {
    baseURL: process.env.BASE_URL || "http://127.0.0.1:8080",
    trace: "on-first-retry",
    headless: true,
  },
  projects: [
    {
      name: "chromium",
      use: { ...devices["Desktop Chrome"] },
    },
  ],
})
