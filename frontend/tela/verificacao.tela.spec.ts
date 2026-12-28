import { expect, test, type Page } from '@playwright/test'
import { eventJson, itemJson, reportJson } from '../src/entities/verification/model/fixtures'

// Teste de tela leve (AGENTS.md, Testes): a página que o QR abre, num celular emulado, com a API simulada.
// Confere os estados que o usuário vê e que nada vaza da largura da tela. Fora do CI: pnpm tela.
const ID = '11111111-1111-4111-a111-111111111111'
const ROTA = `**/api/v1/public/verifications/${ID}`

async function simula(page: Page, status: number, corpo: unknown): Promise<void> {
  await page.route(ROTA, (route) => route.fulfill({ status, contentType: 'application/json', body: JSON.stringify(corpo) }))
}

async function semRolagemLateral(page: Page): Promise<void> {
  const larguras = await page.evaluate(() => ({ conteudo: document.documentElement.scrollWidth, tela: window.innerWidth }))
  expect(larguras.conteudo, 'conteúdo mais largo que a tela do celular').toBeLessThanOrEqual(larguras.tela)
}

const selos = [
  { nome: 'Íntegro', corpo: reportJson() },
  { nome: 'Prova pendente', corpo: reportJson({ seal: 'PENDING', events: [eventJson({ seal: 'PENDING', onChainTxHash: null, onChainChecked: false, onChainMatches: false })] }) },
  { nome: 'Adulterado', corpo: reportJson({ seal: 'TAMPERED', events: [eventJson({ seal: 'TAMPERED', localMatches: false })] }) },
] as const

for (const { nome, corpo } of selos) {
  test(`selo "${nome}": produto, selo com a palavra e linha do tempo cabem no celular`, async ({ page }) => {
    await simula(page, 200, corpo)
    await page.goto(`/v/${ID}`)
    await expect(page.getByRole('heading', { level: 1, name: 'Café especial torrado 250 g' })).toBeVisible()
    const selo = page.getByRole('status', { name: 'Selo de integridade' })
    await expect(selo.getByRole('heading', { level: 2 })).toHaveText(nome)
    await expect(page.getByRole('heading', { name: 'Recebimento · Armazenado' })).toBeVisible()
    await semRolagemLateral(page)
  })
}

test('produto inexistente (404) mostra "Sem registro" e orientação', async ({ page }) => {
  await simula(page, 404, { error: 'not_found' })
  await page.goto(`/v/${ID}`)
  await expect(page.getByRole('heading', { name: 'Sem registro' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'O que você pode fazer' })).toBeVisible()
  await semRolagemLateral(page)
})

test('servidor fora do ar não vira veredito: oferece tentar de novo', async ({ page }) => {
  await simula(page, 503, { error: 'unavailable' })
  await page.goto(`/v/${ID}`)
  await expect(page.getByRole('button', { name: 'Tentar novamente' })).toBeVisible()
  await expect(page.getByRole('heading', { name: /^(Íntegro|Adulterado|Prova pendente)$/ })).toHaveCount(0)
  await semRolagemLateral(page)
})

test('"Acesso da empresa" leva ao painel, só a partir da página inicial', async ({ page }) => {
  await simula(page, 200, reportJson())
  await page.goto(`/v/${ID}`)
  await expect(page.getByRole('status', { name: 'Selo de integridade' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Acesso da empresa' })).toHaveCount(0)

  await page.route('**/api/v1/auth/panel/refresh', (route) => route.fulfill({ status: 401, contentType: 'application/json', body: '{"error":{"code":"invalid_refresh_token","message":"Sessão expirada. Entre de novo."}}' }))
  await page.goto('/')
  await semRolagemLateral(page)
  await page.getByRole('link', { name: 'Acesso da empresa' }).click()
  await expect(page.getByRole('heading', { name: 'Painel da empresa' })).toBeVisible()
})

test('item numerado com foto cabe no celular; foto que não abre some', async ({ page }) => {
  await simula(page, 200, reportJson({ product: itemJson({ attributes: [{ name: 'Composição do tecido externo', value: 'Sarja'.repeat(12) }] }) }))
  const svg = '<svg xmlns="http://www.w3.org/2000/svg" width="300" height="400"><rect width="300" height="400" fill="#334155"/></svg>'
  await page.route('**/api/v1/public/photos/**', (route) => route.fulfill({ contentType: 'image/svg+xml', body: svg }))
  await page.goto(`/v/${ID}`)
  await expect(page.getByRole('img', { name: 'Foto do modelo Jaqueta X' })).toBeVisible()
  await expect(page.getByText('7 de 50')).toBeVisible()
  await semRolagemLateral(page)

  await page.route('**/api/v1/public/photos/**', (route) => route.fulfill({ status: 404, body: '' }))
  await page.reload()
  await expect(page.getByRole('heading', { level: 1, name: 'Jaqueta X' })).toBeVisible()
  await expect(page.getByRole('img', { name: 'Foto do modelo Jaqueta X' })).toHaveCount(0)
})

test('item com dono e aviso de roubo cabem no celular', async ({ page }) => {
  await simula(page, 200, reportJson({ product: itemJson({ photoUrl: null, ownership: { hasOwner: true, notice: null, noticeAt: null } }), events: [eventJson({ stage: 'OWNERSHIP', status: 'CLAIMED', location: null })] }))
  await page.goto(`/v/${ID}`)
  await expect(page.getByText('Tem dono')).toBeVisible()
  await semRolagemLateral(page)
  await page.screenshot({ path: '../artifacts/screenshots/posse-pagina-tem-dono.png', fullPage: true })

  await simula(page, 200, reportJson({ product: itemJson({ photoUrl: null, ownership: { hasOwner: true, notice: 'STOLEN', noticeAt: '2026-12-27T21:40:00.000000Z' } }) }))
  await page.reload()
  await expect(page.getByRole('alert')).toContainText('foi roubado')
  await semRolagemLateral(page)
  await page.screenshot({ path: '../artifacts/screenshots/posse-pagina-roubo.png', fullPage: true })
})

test('política de privacidade abre pelo endereço que o app usa', async ({ page }) => {
  await page.goto('/privacidade')
  await expect(page.getByRole('heading', { level: 1, name: 'Política de privacidade' })).toBeVisible()
  await semRolagemLateral(page)
  await page.screenshot({ path: '../artifacts/screenshots/politica-de-privacidade.png', fullPage: true })
})
