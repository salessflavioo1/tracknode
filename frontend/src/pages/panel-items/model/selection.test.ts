import { expect, it } from 'vitest'
import { allPicked, toggle } from './selection'

it('marca, desmarca e só diz "todos" quando o filtro inteiro está marcado', () => {
  const a = { id: 'a', sku: 'A' }, b = { id: 'b', sku: 'B' }
  const one = toggle(new Map(), a)
  expect([...one]).toEqual([['a', 'A']])
  expect(toggle(one, a).size).toBe(0)
  const two = toggle(one, b)
  expect(allPicked(two, [a, b], 2)).toBe(true)
  expect(allPicked(two, [a, b], 18)).toBe(false) // há mais no filtro do que na tela
  expect(allPicked(one, [a, b], 2)).toBe(false)
  expect(allPicked(new Map(), [], 0)).toBe(false)
})
