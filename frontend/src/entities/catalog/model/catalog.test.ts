import { expect, it } from 'vitest'
import { cleanAttributes, itemCode, progressOf, remaining, type Model } from './catalog'

const model = (generatedCount: number, editionSize: number | null): Model => ({
  id: 'm', collectionId: 'c', name: 'Jaqueta X', code: 'JAQX', origin: null, description: null, attributes: [], photoUrl: null, generatedCount, editionSize,
})

it('soma os modelos; um sem limite tira o total', () => {
  expect(progressOf([model(40, 50), model(0, 20)])).toEqual({ generated: 40, planned: 70 })
  expect(progressOf([model(40, 50), model(3, null)])).toEqual({ generated: 43, planned: null })
})
it('quanto ainda cabe num pedido', () => {
  expect([remaining(model(40, 50)), remaining(model(50, 50)), remaining(model(0, 1200)), remaining(model(9, null))]).toEqual([10, 0, 500, 500])
})
it('código como o servidor monta', () => {
  expect([itemCode('JAQX', 41), itemCode('JAQX', 12345)]).toEqual(['JAQX-0041', 'JAQX-12345'])
})
it('linha em branco some; pela metade é recusada', () => {
  expect(cleanAttributes([{ name: ' Tamanho ', value: 'G ' }, { name: '', value: ' ' }])).toEqual([{ name: 'Tamanho', value: 'G' }])
  expect(cleanAttributes([{ name: 'Tamanho', value: '' }])).toBeNull()
})
