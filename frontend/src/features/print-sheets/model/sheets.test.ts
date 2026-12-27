import { expect, it } from 'vitest'
import { inSheets, qrPath, sheetTitle, type Label } from './sheets'

const label = (serial: number | null): Label => ({ id: String(serial), sku: 'X', name: 'Jaqueta X', serial, edition: 50, details: [] })

it('dez por folha, sem perder nem repetir', () => {
  const xs = Array.from({ length: 23 }, (_, i) => i)
  const pages = inSheets(xs)
  expect(pages.map((p) => p.length)).toEqual([10, 10, 3])
  expect(pages.flat()).toEqual(xs)
})
it('título diz o intervalo da folha', () => {
  expect(sheetTitle([label(41), label(42), label(50)])).toBe('Jaqueta X, 41 a 50')
  expect(sheetTitle([label(14)])).toBe('Jaqueta X, 14')
  expect(sheetTitle([label(null)])).toBe('Jaqueta X')
})
it('QR do tamanho certo, com os três cantos de localização', () => {
  const { size, path } = qrPath('https://exemplo.test/v/aaaaaaaa-1111-4111-a111-111111111111')
  expect(size).toBe(33) // versão 4, correção M
  for (const [x, y] of [[0, 0], [size - 7, 0], [0, size - 7]]) expect(path).toContain(`M${x} ${y}h1v1h-1z`)
})
