import { afterEach, describe, expect, it, vi } from 'vitest'
import { getJson, parseRetryAfter } from './http'

const respond = (status: number, body?: unknown, headers: Record<string, string> = {}) =>
  vi.fn().mockResolvedValue(new Response(body === undefined ? null : JSON.stringify(body), { status, headers }))

afterEach(() => vi.unstubAllGlobals())

describe('getJson', () => {
  it('devolve o JSON em sucesso e não manda cookies', async () => {
    const f = respond(200, { a: 1 })
    vi.stubGlobal('fetch', f)
    const res = await getJson('/x')
    expect(res).toEqual({ ok: true, value: { a: 1 } })
    expect(f).toHaveBeenCalledWith('/api/v1/x', expect.objectContaining({ credentials: 'omit' }))
  })
  it.each([
    [404, { kind: 'not_found' }],
    [500, { kind: 'server', status: 500 }],
    [503, { kind: 'server', status: 503 }],
  ])('status %i vira %j', async (status, want) => {
    vi.stubGlobal('fetch', respond(status))
    expect(await getJson('/x')).toEqual({ ok: false, error: want })
  })
  it('429 traz o Retry-After', async () => {
    vi.stubGlobal('fetch', respond(429, {}, { 'Retry-After': '12' }))
    expect(await getJson('/x')).toEqual({ ok: false, error: { kind: 'rate_limited', retryAfterSeconds: 12 } })
  })
  it('falha de rede vira network', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')))
    expect(await getJson('/x')).toEqual({ ok: false, error: { kind: 'network' } })
  })
  it('corpo que não é JSON vira invalid_response', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response('<html>', { status: 200 })))
    expect(await getJson('/x')).toEqual({ ok: false, error: { kind: 'invalid_response' } })
  })
  it('cancelamento propaga, não vira falha de rede', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new DOMException('abortou', 'AbortError')))
    await expect(getJson('/x')).rejects.toThrow('abortou')
  })
})

describe('parseRetryAfter', () => {
  it.each([['12', 12], ['0', 0], [null, null], ['abc', null], ['-3', null], ['1.5', null]])('%s -> %s', (h, want) => {
    expect(parseRetryAfter(h)).toBe(want)
  })
})
