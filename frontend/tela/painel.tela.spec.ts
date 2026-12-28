import { expect, test, type Page } from '@playwright/test'

// Painel com a API simulada: os casos que o caminho feliz do E2E (e2e/painel.spec.ts) não alcança.
const ID = (n: number): string => `${String(n).padStart(8, '0')}-1111-4111-a111-111111111111`
const MODELO = ID(900)

const empresa = {
  id: ID(1), name: 'Ateliê Norte', active: true, collectionLabel: 'Coleção', itemLabel: 'Peça', collectionLabelPlural: 'Coleções', itemLabelPlural: 'Peças',
  steps: [{ status: 'IN_TRANSIT', label: 'A caminho' }, { status: 'STORED', label: 'No ateliê' }], createdAt: '2026-12-18T12:00:00.000000Z',
}
const modelo = { id: MODELO, collectionId: ID(800), name: 'Jaqueta X', code: 'JAQX', origin: null, description: null, editionSize: 50, attributes: [], generatedCount: 2, photoUrl: null as string | null }
const item = (n: number) => ({
  id: ID(n), name: 'Jaqueta X', sku: `JAQX-000${n}`, origin: null, lotCode: null, description: null, currentStatus: 'IN_WAREHOUSE', modelId: MODELO, collection: 'Inverno 2027',
  serialNumber: n, editionSize: 50, attributes: [], lastEvent: { status: 'STORED', location: null, timestamp: '2026-12-26T12:10:00.000000Z', onChainTxHash: n === 1 ? '0xab' : null },
})

type Resposta = Readonly<{ status?: number; body?: unknown }> | 'sem rede'
async function api(page: Page, role: string, extra: Readonly<Record<string, () => Resposta>> = {}): Promise<void> {
  const padrao: Readonly<Record<string, () => Resposta>> = {
    'POST /auth/panel/refresh': () => ({ body: { accessToken: 't', user: { id: ID(2), email: 'ana@atelienorte.example', role, active: true, companyId: role === 'PLATFORM' ? null : ID(1) } } }),
    'GET /company': () => ({ body: empresa }),
    'GET /companies': () => ({ body: [empresa] }),
    'GET /collections': () => ({ body: [{ id: ID(800), name: 'Inverno 2027', description: null, archived: false }] }),
    [`GET /collections/${ID(800)}`]: () => ({ body: { id: ID(800), name: 'Inverno 2027', description: null, archived: false } }),
    'GET /models': () => ({ body: [modelo] }),
    [`GET /models/${MODELO}`]: () => ({ body: modelo }),
    'GET /products': () => ({ body: [item(2), item(1)] }),
    'GET /products/summary': () => ({ body: { total: 2, byStatus: { IN_WAREHOUSE: 2 } } }),
  }
  await page.route('**/api/v1/**', (route) => {
    const chave = `${route.request().method()} ${new URL(route.request().url()).pathname.replace('/api/v1', '')}`
    const r = (extra[chave] ?? padrao[chave] ?? (() => ({ status: 404, body: { error: { code: 'not_found', message: chave } } })))()
    return r === 'sem rede' ? route.abort() : route.fulfill({ status: r.status ?? 200, contentType: 'application/json', body: JSON.stringify(r.body) })
  })
}

async function semRolagemLateral(page: Page): Promise<void> {
  const l = await page.evaluate(() => ({ conteudo: document.documentElement.scrollWidth, tela: window.innerWidth }))
  expect(l.conteudo, 'conteúdo mais largo que a tela').toBeLessThanOrEqual(l.tela)
}

test('item recusado aparece com o motivo, e os outros contam como registrados', async ({ page }) => {
  await api(page, 'OPERATOR', {
    'POST /events/batch': () => ({ body: { results: [{ productId: ID(2), event: { id: 'e' }, error: null }, { productId: ID(1), event: null, error: { code: 'event_out_of_order', message: 'o item já foi cancelado' } }] } }),
  })
  await page.goto('/painel/itens')
  await page.getByLabel('Marcar todos os itens do filtro').check()
  await page.getByRole('button', { name: 'Registrar etapa' }).click()
  await expect(page.getByText('Vendido')).toHaveCount(0) // a empresa não usa esta etapa
  await page.getByText('A caminho', { exact: true }).click()
  await page.getByRole('button', { name: 'Registrar em 2 itens' }).click()
  await expect(page.getByRole('heading', { name: '1 de 2 registrados' })).toBeVisible()
  await expect(page.getByText('JAQX-0001')).toBeVisible()
  await expect(page.getByText('o item já foi cancelado')).toBeVisible()
  await semRolagemLateral(page)
})

test('resposta da geração perdida: repetir usa a mesma chave e os códigos são emitidos de novo', async ({ page }) => {
  const chaves: string[] = []
  page.on('request', (r) => {
    if (r.method() === 'POST' && r.url().endsWith('/items')) chaves.push((r.postDataJSON() as { clientBatchId: string }).clientBatchId)
  })
  await api(page, 'ADMIN', {
    [`POST /models/${MODELO}/items`]: () => (chaves.length < 2 ? 'sem rede' : { status: 201, body: { firstSerial: 3, quantity: 1, items: [{ id: ID(3), sku: 'JAQX-0003', serialNumber: 3, secretCode: null }] } }),
    'POST /item-codes': () => ({ status: 201, body: { codes: [{ productId: ID(3), sku: 'JAQX-0003', secretCode: 'AAAA-BBBB-CCCC' }] } }),
  })
  await page.goto(`/painel/modelos/${MODELO}/gerar`)
  await page.getByLabel('Quantidade').fill('1')
  await page.getByRole('button', { name: 'Gerar 1 item' }).click()
  await expect(page.getByRole('alert')).toContainText('Sem conexão')
  await page.getByRole('button', { name: 'Gerar 1 item' }).click()
  await expect(page.getByLabel('Já imprimi ou salvei')).toBeDisabled()
  await page.getByRole('button', { name: 'Emitir códigos' }).click()
  await expect(page.getByRole('button', { name: 'Imprimir códigos' })).toBeVisible()
  expect(chaves[0]).toBe(chaves[1])
  await semRolagemLateral(page)
})

test('auditor só consulta', async ({ page }) => {
  await api(page, 'AUDITOR')
  await page.goto('/painel')
  await expect(page.getByRole('link', { name: 'Inverno 2027' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Adicionar' })).toHaveCount(0)
  await expect(page.getByRole('link', { name: 'Equipe' })).toHaveCount(0)
  await page.getByRole('link', { name: 'Peças' }).click()
  await expect(page.getByRole('link', { name: 'JAQX-0001' })).toBeVisible()
  await expect(page.getByRole('checkbox')).toHaveCount(0)
})

test('conta da plataforma vê só as empresas', async ({ page }) => {
  await api(page, 'PLATFORM')
  await page.goto('/painel')
  await expect(page.getByRole('cell', { name: 'Ateliê Norte', exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Criar empresa' })).toBeVisible()
  await semRolagemLateral(page)
})

test('servidor fora do ar não pede senha de novo: oferece tentar outra vez', async ({ page }) => {
  await api(page, 'ADMIN', { 'POST /auth/panel/refresh': () => 'sem rede' })
  await page.goto('/painel')
  await expect(page.getByRole('button', { name: 'Tentar de novo' })).toBeVisible()
  await expect(page.getByLabel('Senha')).toHaveCount(0)
})

test('foto do modelo: vai reduzida, em JPEG, e pode ser removida', async ({ page }) => {
  const foto = '/api/v1/public/photos/33333333-3333-4333-a333-333333333333'
  let atual: string | null = null
  let enviado: Readonly<{ tipo: string | undefined; bytes: number }> | null = null
  await api(page, 'OPERATOR', {
    [`GET /models/${MODELO}`]: () => ({ body: { ...modelo, photoUrl: atual } }),
    [`PUT /models/${MODELO}/photo`]: () => ({ body: { ...modelo, photoUrl: (atual = foto) } }),
    [`DELETE /models/${MODELO}/photo`]: () => ({ body: { ...modelo, photoUrl: (atual = null) } }),
  })
  page.on('request', (r) => {
    if (r.method() === 'PUT') enviado = { tipo: r.headers()['content-type'], bytes: r.postDataBuffer()?.length ?? 0 }
  })
  await page.goto(`/painel/modelos/${MODELO}`)
  await expect(page.getByRole('button', { name: 'Escolher foto' })).toBeVisible()
  await semRolagemLateral(page)
  const arquivo = page.getByLabel('Arquivo da foto')
  await arquivo.setInputFiles({ name: 'a.gif', mimeType: 'image/gif', buffer: Buffer.from('GIF89a') })
  await expect(page.getByText('Escolha uma foto em JPG ou PNG.')).toBeVisible()
  await arquivo.setInputFiles({ name: 'tela.png', mimeType: 'image/png', buffer: await page.screenshot() })
  await expect(page.getByRole('button', { name: 'Trocar foto' })).toBeVisible()
  expect(enviado).toMatchObject({ tipo: 'image/jpeg' })
  expect(enviado!.bytes).toBeGreaterThan(1000)
  await semRolagemLateral(page)
  await page.getByRole('button', { name: 'Remover' }).click()
  await expect(page.getByRole('button', { name: 'Escolher foto' })).toBeVisible()
})

test('posse no painel: sem dono emite código; com dono, só diz desde quando', async ({ page }) => {
  let posse: Readonly<Record<string, unknown>> = { hasOwner: false, since: null, notice: null, noticeAt: null }
  await api(page, 'OPERATOR', {
    [`GET /products/${ID(1)}`]: () => ({ body: item(1) }),
    [`GET /products/${ID(1)}/events`]: () => ({ body: [{ id: 'e', status: 'CLAIMED', location: null, description: null, timestamp: '2026-12-27T12:10:00.000000Z', onChainTxHash: null }] }),
    [`GET /products/${ID(1)}/ownership`]: () => ({ body: posse }),
  })
  await page.goto(`/painel/itens/${ID(1)}`)
  await expect(page.getByRole('heading', { name: 'Posse: sem dono' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Emitir código novo' })).toBeVisible()
  await expect(page.getByText('Registrado por um dono')).toBeVisible()
  posse = { hasOwner: true, since: '2026-12-27T12:10:00.000000Z', notice: 'STOLEN', noticeAt: '2026-12-28T12:10:00.000000Z' }
  await page.reload()
  await expect(page.getByRole('heading', { name: 'Posse: tem dono desde 27 dez 2026' })).toBeVisible()
  await expect(page.getByText('foi roubado em 28 dez 2026')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Emitir código novo' })).toHaveCount(0)
  await semRolagemLateral(page)
  await page.screenshot({ path: '../artifacts/screenshots/posse-painel.png', fullPage: true })
})
