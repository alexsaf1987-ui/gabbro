import { defineConfig } from '@playwright/test'

// E2E-контур: Playwright локально в WSL (TEST_PLAN.md), НЕ на VPS.
// Стек (postgres+migrate+seed+backend+vite+заглушки внешних API) поднимает
// e2e/scripts/run-e2e.sh — здесь только конфигурация тестов.
export default defineConfig({
  testDir: './tests',
  timeout: 60_000,
  expect: { timeout: 10_000 },
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: [['list']],
  use: {
    baseURL: 'http://localhost:5173',
    headless: true,
    viewport: { width: 1280, height: 900 },
    locale: 'ru-RU',
    trace: 'retain-on-failure',
  },
})