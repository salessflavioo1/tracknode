import { defineConfig, devices } from '@playwright/test'

// E2E de caminho crítico (~5% da pirâmide). Precisa do back-end no ar e de um ADMIN:
//   E2E_ADMIN_EMAIL / E2E_ADMIN_PASSWORD (sem eles os testes se pulam, nunca passam em falso).
export default defineConfig({
  testDir: './e2e',
  timeout: 30_000,
  retries: 0,
  use: { baseURL: 'http://127.0.0.1:5173', locale: 'pt-BR', trace: 'retain-on-failure' },
  projects: [{ name: 'mobile', use: { ...devices['Pixel 7'] } }, { name: 'desktop', use: { ...devices['Desktop Chrome'] } }],
  webServer: { command: 'pnpm dev --host 127.0.0.1', url: 'http://127.0.0.1:5173', reuseExistingServer: true, timeout: 60_000 },
})
