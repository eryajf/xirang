import { defineConfig } from '@playwright/test'

export default defineConfig({
  testDir: './tests/e2e',
  timeout: 30_000,
  use: {
    baseURL: process.env.XIRANG_E2E_BASE_URL || 'http://localhost:3006',
    trace: 'retain-on-failure'
  },
  webServer: process.env.XIRANG_E2E_BASE_URL
    ? undefined
    : {
        command: 'make preview',
        cwd: '..',
        url: 'http://127.0.0.1:3006',
        reuseExistingServer: true,
        timeout: 120_000
      }
})
