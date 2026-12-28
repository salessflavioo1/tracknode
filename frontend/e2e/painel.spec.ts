import { mkdirSync } from 'node:fs'
import { expect, test, type Page } from '@playwright/test'

// Caminho crítico do painel, com o back-end no ar: entrar, cadastrar, gerar, imprimir e registrar em vários itens.
// Cria dados, então contra ambiente publicado só roda com E2E_ALLOW_WRITES=1 (só em hml, nunca em prod).
const email = process.env['E2E_ADMIN_EMAIL']
const password = process.env['E2E_ADMIN_PASSWORD']
const remote = process.env['E2E_BASE_URL'] !== undefined

test.skip(email === undefined || password === undefined, 'defina E2E_ADMIN_EMAIL e E2E_ADMIN_PASSWORD')
test.skip(remote && process.env['E2E_ALLOW_WRITES'] !== '1', 'cria dados: exige E2E_ALLOW_WRITES=1')

const PASTA = '../artifacts/screenshots'

async function tela(page: Page, nome: string): Promise<void> {
  const larguras = await page.evaluate(() => ({ conteudo: document.documentElement.scrollWidth, janela: window.innerWidth }))
  expect(larguras.conteudo, `${nome}: conteúdo mais largo que a janela`).toBeLessThanOrEqual(larguras.janela)
  if (remote) return // captura só com dado fictício
  mkdirSync(PASTA, { recursive: true })
  await page.screenshot({ path: `${PASTA}/real-${test.info().project.name}-${nome}.png`, fullPage: true })
}

test('da entrada ao registro em vários itens', async ({ page }) => {
  test.setTimeout(60_000)
  const sufixo = crypto.randomUUID().slice(0, 6).toUpperCase()
  const grupo = `Inverno ${sufixo}`
  // Com a janela visível (--headed), o diálogo de impressão do sistema travaria o teste.
  let impressoes = 0
  await page.exposeFunction('contarImpressao', () => void impressoes++)
  await page.addInitScript('window.print = () => void window.contarImpressao()')

  await page.goto('/painel')
  await expect(page.getByRole('button', { name: 'Entrar' })).toBeVisible()
  await tela(page, '01-entrar')
  await page.getByLabel('E-mail').fill(email ?? '')
  await page.getByLabel('Senha').fill(password ?? '')
  await page.getByRole('button', { name: 'Entrar' }).click()

  await page.getByRole('button', { name: 'Adicionar' }).click()
  await page.getByLabel('Nome').fill(grupo)
  await page.getByLabel('Descrição (opcional)').fill('Alfaiataria em sarja e lã')
  await page.getByRole('button', { name: 'Salvar' }).click()
  await expect(page.getByRole('link', { name: grupo })).toBeVisible()
  await tela(page, '02-grupos')
  await page.getByRole('link', { name: grupo }).click()

  await page.getByRole('link', { name: 'Novo modelo' }).click()
  await page.getByLabel('Nome', { exact: true }).fill('Jaqueta X')
  await page.getByLabel('Código').fill(`J${sufixo}`)
  await page.getByLabel('Origem').fill('São Paulo, SP')
  await page.getByLabel('Tiragem').fill('50')
  await page.getByRole('button', { name: 'Adicionar característica' }).click()
  await page.getByRole('textbox', { name: 'Característica 1' }).fill('Tecido')
  await page.getByLabel('Valor 1').fill('Sarja 100% algodão')
  await tela(page, '03-modelo-novo')
  await page.getByRole('button', { name: 'Salvar modelo' }).click()

  await page.getByRole('link', { name: 'Gerar itens' }).click()
  await page.getByLabel('Quantidade').fill('12')
  await page.getByRole('textbox', { name: 'Característica 1' }).fill('Tamanho')
  await page.getByLabel('Valor 1').fill('G')
  await tela(page, '04-gerar')
  await page.getByRole('button', { name: 'Gerar 12 itens' }).click()

  await expect(page.getByRole('heading', { name: '12 itens gerados: 1 a 12' })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Concluir' })).toBeDisabled()
  await tela(page, '05-folhas')
  await page.getByRole('button', { name: 'Imprimir códigos' }).click()
  await expect(page.locator('.print-area .code__value')).toHaveCount(12)
  await expect(page.locator('.print-area .code__value').first()).toHaveText(/^([A-Z2-9]{4}-){2}[A-Z2-9]{4}$/)
  if (!remote) await page.pdf({ path: `${PASTA}/real-folha-codigos.pdf`, preferCSSPageSize: true })
  await page.getByRole('button', { name: 'Imprimir QRs' }).click()
  await expect(page.locator('.print-area .tag svg')).toHaveCount(12)
  if (!remote) await page.pdf({ path: `${PASTA}/real-folha-qrs.pdf`, preferCSSPageSize: true })
  await expect.poll(() => impressoes).toBe(2)
  await page.getByLabel('Já imprimi ou salvei').check()
  await page.getByRole('button', { name: 'Concluir' }).click()

  await expect(page.getByRole('heading', { name: '12 de 50 itens gerados' })).toBeVisible()

  await page.getByRole('navigation', { name: 'Painel' }).getByRole('link').nth(1).click()
  await page.getByLabel('Buscar').fill(`j${sufixo.toLowerCase()}`)
  await expect(page.getByText('A primeira caixa marca todos os 12 itens')).toBeVisible()
  await page.getByLabel('Marcar todos os itens do filtro').check()
  await expect(page.getByText('12 selecionados')).toBeVisible()
  await tela(page, '06-itens-selecionados')
  await page.getByRole('button', { name: 'Registrar etapa' }).click()
  await page.getByText('Em trânsito', { exact: true }).click()
  await page.getByLabel('Local (opcional)').fill('São Paulo')
  await page.getByRole('button', { name: 'Registrar em 12 itens' }).click()
  await expect(page.getByRole('heading', { name: '12 de 12 registrados' })).toBeVisible()
  await tela(page, '07-registrado')
  await page.getByRole('button', { name: 'Voltar' }).click()

  // Recarregar a página mantém a sessão, que vem do cookie.
  await page.reload()
  await page.getByRole('link', { name: `J${sufixo}-0007` }).click()
  await expect(page.getByRole('heading', { name: '7 de 50' })).toBeVisible()
  await expect(page.getByText('Em trânsito')).toBeVisible()
  await expect(page.getByText('Prova pendente').or(page.getByText('Íntegro')).first()).toBeVisible()
  await tela(page, '08-item')
  await page.getByRole('button', { name: 'Emitir código novo' }).click()
  await page.getByRole('button', { name: 'Trocar o código' }).click()
  await expect(page.getByText('ele não aparece de novo')).toBeVisible()

  await page.getByRole('link', { name: 'Jaqueta X' }).click()
  await expect(page.getByText('Em movimento: 12')).toBeVisible()
  await tela(page, '09-modelo')
  await page.getByRole('link', { name: 'Equipe' }).click()
  await expect(page.getByText('Você', { exact: true })).toBeVisible()
  await tela(page, '10-equipe')
  await page.getByRole('link', { name: 'Ajustes' }).click()
  await expect(page.getByLabel('Nome de Armazenado')).toBeVisible()
  await tela(page, '11-ajustes')

  await page.getByRole('button', { name: 'Sair' }).click()
  await expect(page.getByRole('heading', { name: 'Painel da empresa' })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('button', { name: 'Entrar' })).toBeVisible()
})
