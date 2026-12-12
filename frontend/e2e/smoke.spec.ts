import { expect, test } from '@playwright/test'

// Smoke pós-deploy, somente leitura (docs/runbook.md, seção 6). Serve a qualquer ambiente:
//   E2E_BASE_URL=https://<dominio-do-ambiente> pnpm e2e smoke
// O teste de blockchain faz login, por isso pede E2E_ADMIN_EMAIL / E2E_ADMIN_PASSWORD e se pula sem eles.
const email = process.env['E2E_ADMIN_EMAIL']
const password = process.env['E2E_ADMIN_PASSWORD']

test('a aplicação responde em /healthz', async ({ request }) => {
  const res = await request.get('/healthz')
  expect(res.status()).toBe(200)
})

test('o domínio serve o App Link do Android com o pacote do app', async ({ request }) => {
  const res = await request.get('/.well-known/assetlinks.json')
  // 404 = ANDROID_CERT_SHA256 não configurado: o App Link não abre o app, mas o site funciona.
  test.skip(res.status() === 404, 'ANDROID_CERT_SHA256 não configurado neste ambiente')
  expect(res.status()).toBe(200)
  expect(JSON.stringify(await res.json())).toContain('com.tracknode.app')
})

test.describe('blockchain', () => {
  test.skip(email === undefined || password === undefined, 'defina E2E_ADMIN_EMAIL e E2E_ADMIN_PASSWORD')

  test('a API enxerga a rede e o contrato configurados', async ({ request }) => {
    const login = await request.post('/api/v1/auth/login', { data: { email, password } })
    expect(login.ok(), 'login do admin').toBeTruthy()
    const { accessToken } = (await login.json()) as { accessToken: string }

    const res = await request.get('/api/v1/blockchain/status', { headers: { Authorization: `Bearer ${accessToken}` } })
    expect(res.status()).toBe(200)
    const status = (await res.json()) as { enabled: boolean; reachable: boolean; contractVerified: boolean; pendingProofs: number }
    expect(status.enabled, 'ETH_RPC_URL configurado').toBe(true)
    expect(status.reachable, 'RPC respondendo').toBe(true)
    expect(status.contractVerified, 'contrato existe no endereço configurado').toBe(true)
  })
})
