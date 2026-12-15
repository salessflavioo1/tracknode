import { expect, test, type APIRequestContext } from '@playwright/test'

// Caminho crítico: produto criado pela API aparece na página pública que o QR abre.
// Precisa do back-end no ar. O teste de "sem registro" roda sem credenciais; o outro cria dados
// e por isso pede E2E_ADMIN_EMAIL / E2E_ADMIN_PASSWORD (sem eles ele se pula, nunca passa em falso).
const email = process.env['E2E_ADMIN_EMAIL']
const password = process.env['E2E_ADMIN_PASSWORD']
// Criar dados num ambiente publicado (E2E_BASE_URL) exige opt-in explícito: as mesmas credenciais
// servem ao smoke somente leitura, e um `pnpm e2e` sem filtro contra prod gravaria produtos e
// gastaria gás da mainnet com o registro on-chain.
const remote = process.env['E2E_BASE_URL'] !== undefined
const writesAllowed = !remote || process.env['E2E_ALLOW_WRITES'] === '1'

async function createProductWithEvent(request: APIRequestContext): Promise<{ id: string; name: string }> {
  const login = await request.post('/api/v1/auth/login', { data: { email, password } })
  expect(login.ok(), 'login do admin').toBeTruthy()
  const { accessToken } = (await login.json()) as { accessToken: string }
  const auth = { Authorization: `Bearer ${accessToken}` }

  const unique = `${Date.now()}${Math.floor(Math.random() * 1000)}`
  const name = `Produto E2E ${unique}`
  const created = await request.post('/api/v1/products', { headers: auth, data: { name, sku: `E2E${unique}`, lotCode: 'E2E-1', origin: 'Teste' } })
  expect(created.status()).toBe(201)
  const { id } = (await created.json()) as { id: string }

  const event = await request.post(`/api/v1/products/${id}/events`, {
    headers: auth,
    data: { status: 'MANUFACTURED', location: 'Fábrica E2E', clientEventId: crypto.randomUUID(), recordedAt: new Date().toISOString() },
  })
  expect(event.status()).toBe(201)
  return { id, name }
}

test('QR com produto inexistente mostra "Sem registro" e orientação', async ({ page }) => {
  await page.goto('/v/00000000-0000-4000-a000-000000000000')
  await expect(page.getByRole('heading', { name: 'Sem registro' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'O que você pode fazer' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Íntegro' })).toHaveCount(0)
})

test('QR com código malformado nem consulta o servidor', async ({ page }) => {
  let apiCalls = 0
  page.on('request', (r) => r.url().includes('/api/v1/') && apiCalls++)
  await page.goto('/v/isto-nao-e-um-uuid')
  await expect(page.getByRole('heading', { name: 'Sem registro' })).toBeVisible()
  expect(apiCalls).toBe(0)
})

test.describe('com dados criados pela API', () => {
  test.skip(email === undefined || password === undefined, 'defina E2E_ADMIN_EMAIL e E2E_ADMIN_PASSWORD')
  test.skip(!writesAllowed, 'ambiente remoto: cria dados só com E2E_ALLOW_WRITES=1 (nunca em prod)')

  test('produto novo mostra selo, linha do tempo e permite verificar de novo', async ({ page, request }) => {
    const { id, name } = await createProductWithEvent(request)
    await page.goto(`/v/${id}`)

    await expect(page.getByRole('heading', { level: 1, name })).toBeVisible()
    const seal = page.getByRole('status', { name: 'Selo de integridade' })
    // Com a blockchain no ar o selo é Íntegro; sem ela, Prova pendente. Nunca Adulterado.
    await expect(seal.getByRole('heading', { level: 2 })).toHaveText(/^(Íntegro|Prova pendente)$/)
    await expect(page.getByRole('heading', { name: 'Origem · Fabricado' })).toBeVisible()
    await expect(page.getByText('Fábrica E2E')).toBeVisible()

    await page.getByRole('button', { name: 'Verificar novamente' }).click()
    await expect(page.getByRole('button', { name: 'Verificar novamente' })).toBeEnabled()
    await expect(seal).toBeVisible()
  })
})
