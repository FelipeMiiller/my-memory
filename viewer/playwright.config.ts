import { defineConfig, devices } from "@playwright/test"

/**
 * Playwright E2E configuration for My-Memory Chrome Extension (MV3) (ADR-072 Pilar 2).
 * Loads the packaged extension from `viewer/dist` in Chromium and tests against
 * the active MCP server at http://localhost:8080.
 */
export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  workers: 1,
  reporter: "list",
  timeout: 30_000,
  expect: {
    timeout: 10_000,
  },
  use: {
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
