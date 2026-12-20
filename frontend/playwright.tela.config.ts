import { existsSync } from 'node:fs'
import { defineConfig, devices } from '@playwright/test'

// Teste de tela leve (AGENTS.md, Testes): página pública de verificação num celular emulado, com a API
// simulada no navegador (page.route). Não precisa de back-end nem de banco e não roda no CI.
// A sessão roda antes do PR quando mexe em tela: pnpm tela (na pasta frontend/).
//
// Navegador: PW_CHROMIUM_PATH, se definido; senão o Chromium já instalado nas sessões na nuvem
// (/opt/pw-browsers/chromium), que pode ser de outra versão do Playwright; senão o que o
// `pnpm exec playwright install chromium` baixou.
const NUVEM = '/opt/pw-browsers/chromium'
const chromium = process.env['PW_CHROMIUM_PATH'] ?? (existsSync(NUVEM) ? NUVEM : undefined)

export default defineConfig({
  testDir: './tela',
  timeout: 20_000,
  retries: 0,
  use: {
    baseURL: 'http://127.0.0.1:5173',
    locale: 'pt-BR',
    trace: 'retain-on-failure',
    ...(chromium !== undefined && { launchOptions: { executablePath: chromium } }),
  },
  projects: [{ name: 'celular', use: { ...devices['Pixel 7'] } }],
  webServer: { command: 'pnpm dev --host 127.0.0.1', url: 'http://127.0.0.1:5173', reuseExistingServer: true, timeout: 60_000 },
})
