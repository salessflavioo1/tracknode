import { describe, expect, it } from 'vitest'
import { parseRoute } from './routes'

const ID = '11111111-1111-4111-a111-111111111111'

describe('parseRoute', () => {
  it.each([
    ['/', { kind: 'home' }],
    ['', { kind: 'home' }],
    [`/v/${ID}`, { kind: 'verify', productId: ID }],
    [`/v/${ID}/`, { kind: 'verify', productId: ID }],
    [`/v/${ID.toUpperCase()}`, { kind: 'verify', productId: ID }],
    ['/v/123', { kind: 'unknown' }],
    ["/v/'%20OR%201=1--", { kind: 'unknown' }],
    [`/x/${ID}`, { kind: 'unknown' }],
    [`/v/${ID}/extra`, { kind: 'unknown' }],
    ['/v', { kind: 'unknown' }],
    ['/privacidade', { kind: 'privacy' }],
    ['/painel', { kind: 'panel' }],
    [`/painel/itens/${ID}`, { kind: 'panel' }],
  ])('%s', (path, want) => expect(parseRoute(path)).toEqual(want))
})
