import { expect, it } from 'vitest'
import { formatDay, formatWhen } from './when'

it('hoje, neste ano e em outro ano', () => {
  const now = new Date(2026, 11, 27, 18, 0)
  expect(formatWhen(new Date(2026, 11, 27, 9, 5).toISOString(), now)).toBe('Hoje, 09:05')
  expect(formatWhen(new Date(2026, 11, 26, 14, 32).toISOString(), now)).toBe('26 dez, 14:32')
  expect(formatWhen(new Date(2025, 0, 2, 14, 32).toISOString(), now)).toBe('2 jan 2025, 14:32')
  expect(formatWhen('ontem', now)).toBe('ontem')
  expect(formatDay(new Date(2026, 11, 18).toISOString())).toBe('18 dez 2026')
})
