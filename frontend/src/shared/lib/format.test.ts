import { describe, expect, it } from 'vitest'
import { fixed5, formatCoordinates, formatDateTimeUtc, isUuid, pluralize, shortHash } from './format'

describe('formatDateTimeUtc', () => {
  it('formata em UTC, independente do fuso da máquina', () => {
    expect(formatDateTimeUtc('2026-12-05T11:20:00.123456Z')).toBe('05/12/2026 · 11:20 UTC')
    expect(formatDateTimeUtc('2026-12-05T08:20:00-03:00')).toBe('05/12/2026 · 11:20 UTC')
  })
  it('devolve o texto original quando não é data', () => {
    expect(formatDateTimeUtc('ontem')).toBe('ontem')
  })
})

describe('shortHash', () => {
  it('abrevia hash longo e mantém o curto', () => {
    expect(shortHash('9f3a1c0123456789abcdef0123456789abcdef0123456789abcdef0123e07b52')).toBe('9f3a1c…e07b52')
    expect(shortHash('abc')).toBe('abc')
    expect(shortHash('0123456789abc')).toBe('0123456789abc') // 13 = limite: não vale abreviar
  })
})

describe('fixed5 e coordenadas', () => {
  it('sempre cinco casas', () => {
    expect(fixed5(-2.5307)).toBe('-2.53070')
    expect(fixed5(0.5)).toBe('0.50000')
    expect(fixed5(44.30684)).toBe('44.30684')
  })
  it('não mostra "-0.00000"', () => {
    expect(fixed5(-0.000001)).toBe('0.00000')
  })
  it('formata o par', () => {
    expect(formatCoordinates(-2.5307, -44.3068)).toBe('GPS -2.53070, -44.30680')
  })
})

describe('isUuid', () => {
  it.each([
    ['11111111-1111-4111-a111-111111111111', true],
    ['AAAAAAAA-AAAA-4AAA-AAAA-AAAAAAAAAAAA', true],
    ['123', false],
    ["'; DROP TABLE products;--", false],
    ['11111111-1111-4111-a111-11111111111', false],
    ['', false],
  ])('%s -> %s', (input, want) => expect(isUuid(input)).toBe(want))
})

describe('pluralize', () => {
  it('singular e plural', () => {
    expect(pluralize(1, 'evento', 'eventos')).toBe('1 evento')
    expect(pluralize(3, 'evento', 'eventos')).toBe('3 eventos')
  })
})
