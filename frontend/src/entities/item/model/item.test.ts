import { expect, it } from 'vitest'
import { countSituations, numberText, publicUrl } from './item'

it('totais por situação somam todos os status', () => {
  const byStatus = { CREATED: 1, IN_PRODUCTION: 2, IN_WAREHOUSE: 3, RETURNED: 4, IN_TRANSIT: 5, DELIVERED: 6, SOLD: 7, CANCELLED: 8 }
  expect(countSituations({ total: 36, byStatus })).toEqual({ here: 10, moving: 5, done: 13, cancelled: 8 })
})
it('número do item', () => {
  expect(numberText({ serialNumber: 14, editionSize: 50 })).toBe('14 de 50')
  expect(numberText({ serialNumber: 320, editionSize: null })).toBe('320')
  expect(numberText({ serialNumber: null, editionSize: null })).toBeNull()
})
it('endereço do QR igual ao do app', () => {
  expect(publicUrl('https://exemplo.test', 'AAAAAAAA-1111-4111-a111-111111111111')).toBe('https://exemplo.test/v/aaaaaaaa-1111-4111-a111-111111111111')
})
